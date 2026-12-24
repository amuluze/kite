package bundle

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeAtomicFixture(t *testing.T) (parent, target, stageRoot, stageApp string) {
	t.Helper()
	parent = t.TempDir()
	target = filepath.Join(parent, "My.app")
	stageRoot = filepath.Join(parent, ".kite-bundle-teststage")
	stageApp = filepath.Join(stageRoot, "My.app")
	for _, pair := range [][2]string{{target, "OLD"}, {stageApp, "NEW"}} {
		app, marker := pair[0], pair[1]
		if err := os.MkdirAll(filepath.Join(app, "Contents", "MacOS"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte("<plist/>"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(app, "Contents", "MacOS", "Bin"), []byte(marker), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return parent, target, stageRoot, stageApp
}

func assertDirHasNoKiteBackups(t *testing.T, parent string) {
	t.Helper()
	entries, err := os.ReadDir(parent)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".kite-backup-") {
			t.Errorf("leftover backup entry %s after atomic replace", e.Name())
		}
	}
}

func readMarker(t *testing.T, app string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(app, "Contents", "MacOS", "Bin"))
	if err != nil {
		t.Fatalf("read marker: %v", err)
	}
	return string(b)
}

func TestReplaceBundleAtomicallyFirstRenameFails(t *testing.T) {
	t.Parallel()
	parent, target, _, stageApp := makeAtomicFixture(t)
	calls := 0
	err := replaceBundleAtomically(target, stageApp, func(oldp, newp string) error {
		calls++
		return errors.New("injected rename failure 1")
	})
	if err == nil || calls != 1 {
		t.Fatalf("expected failure on call 1, err=%v calls=%d", err, calls)
	}
	if got := readMarker(t, target); got != "OLD" {
		t.Fatalf("old target modified after failed first rename: %q", got)
	}
	if _, err := os.Stat(stageApp); err != nil {
		t.Fatalf("stage bundle should still be in place after failed rename: %v", err)
	}
	assertDirHasNoKiteBackups(t, parent)
}

func TestReplaceBundleAtomicallySecondRenameRollsBack(t *testing.T) {
	t.Parallel()
	parent, target, _, stageApp := makeAtomicFixture(t)
	calls := 0
	err := replaceBundleAtomically(target, stageApp, func(oldp, newp string) error {
		calls++
		if calls == 2 {
			return errors.New("injected second rename failure")
		}
		return os.Rename(oldp, newp)
	})
	if err == nil {
		t.Fatal("expected publish error when second rename fails")
	}
	if calls != 3 {
		t.Fatalf("expected 3 renames (target->backup, stage->target fail, rollback), got %d", calls)
	}
	if got := readMarker(t, target); got != "OLD" {
		t.Fatalf("rollback did not restore original bundle marker: %q", got)
	}
	if strings.Contains(err.Error(), "backup preserved at") {
		t.Fatalf("error should not claim leftover backup when rollback succeeded: %v", err)
	}
	assertDirHasNoKiteBackups(t, parent)
}

func TestReplaceBundleAtomicallyRollbackAlsoFailsPreservesBackup(t *testing.T) {
	t.Parallel()
	parent, target, _, stageApp := makeAtomicFixture(t)
	calls := 0
	err := replaceBundleAtomically(target, stageApp, func(oldp, newp string) error {
		calls++
		if calls == 1 {
			return os.Rename(oldp, newp) // real move target -> backup
		}
		return errors.New("filesystem stuck")
	})
	if err == nil || calls != 3 {
		t.Fatalf("expected failure with 3 attempts, err=%v calls=%d", err, calls)
	}
	if _, statErr := os.Stat(target); !os.IsNotExist(statErr) {
		t.Fatalf("target unexpectedly present in simulated rollback failure: %v", statErr)
	}
	entries, readErr := os.ReadDir(parent)
	if readErr != nil {
		t.Fatal(err)
	}
	var backups []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".kite-backup-") {
			backups = append(backups, filepath.Join(parent, e.Name()))
		}
	}
	if len(backups) != 1 {
		t.Fatalf("expected exactly one preserved backup dir, got %v", backups)
	}
	// Inside backup must be the original app directory (or the app itself depending on naming).
	backupApp := filepath.Join(backups[0], "My.app")
	if _, statErr := os.Stat(filepath.Join(backupApp, "Contents", "Info.plist")); statErr != nil {
		backupApp = backups[0]
	}
	if got := readMarker(t, backupApp); got != "OLD" {
		t.Fatalf("preserved backup does not contain original bundle: %q", got)
	}
	if !strings.Contains(err.Error(), backups[0]) {
		t.Fatalf("error must name preserved backup path %q, got: %v", backups[0], err)
	}
}

func TestReplaceBundleAtomicallyFreshAndPreflightRecheck(t *testing.T) {
	t.Parallel()
	t.Run("fresh target publish", func(t *testing.T) {
		parent := t.TempDir()
		stageRoot := filepath.Join(parent, "stage")
		stageApp := filepath.Join(stageRoot, "New.app")
		if err := os.MkdirAll(filepath.Join(stageApp, "Contents"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(stageApp, "Contents", "Info.plist"), []byte("<plist/>"), 0o644); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(parent, "New.app")
		if err := replaceBundleAtomically(target, stageApp, os.Rename); err != nil {
			t.Fatalf("fresh rename failed: %v", err)
		}
		if _, err := os.Stat(filepath.Join(target, "Contents", "Info.plist")); err != nil {
			t.Fatalf("target missing after fresh publish: %v", err)
		}
		if _, err := os.Stat(stageApp); !os.IsNotExist(err) {
			t.Fatal("stage app still exists after successful rename")
		}
	})

	t.Run("marker recheck before touching target", func(t *testing.T) {
		_, target, _, stageApp := makeAtomicFixture(t)
		// Remove marker: target becomes a non-bundle user directory that must not be moved.
		if err := os.Remove(filepath.Join(target, "Contents", "Info.plist")); err != nil {
			t.Fatal(err)
		}
		calls := 0
		err := replaceBundleAtomically(target, stageApp, func(oldp, newp string) error {
			calls++
			return os.Rename(oldp, newp)
		})
		if err == nil || calls != 0 {
			t.Fatalf("expected preflight marker rejection without rename, err=%v calls=%d", err, calls)
		}
		if _, statErr := os.Stat(target); statErr != nil {
			t.Fatalf("protected non-bundle directory was moved: %v", statErr)
		}
	})
}
