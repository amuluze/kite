package prefs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"testing"
)

func TestDefaultValues(t *testing.T) {
	d := Default()
	if d.ThemeMode != "system" || !d.ShowRemoteBranches || d.AutoFetchOnOpen || d.AutoCheckUpdates {
		t.Fatalf("unexpected default booleans/theme: %+v", d)
	}
	if d.MaxCommits != 500 || d.DiffContextLines != 3 || d.DiffFontSize != 12 || d.SidebarRatio != 0.24 || d.ListRatio != 0.42 {
		t.Fatalf("unexpected default numeric prefs: %+v", d)
	}
	if d.RecentRepos == nil || len(d.RecentRepos) != 0 {
		t.Fatalf("RecentRepos must be non-nil empty slice, got %#v", d.RecentRepos)
	}
	if d.AuthorFilter != "" || d.SinceDate != "" || d.AppcastURL != "" || d.UpdaterPublicKeyHex != "" || d.LastRepoPath != "" {
		t.Fatalf("expected empty default string fields: %+v", d)
	}
}

func TestLoadMissingSaveAndFalseOverride(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "prefs.json")

	p, err := Load(path)
	if err != nil || !reflect.DeepEqual(p, Default()) {
		t.Fatalf("missing file Load = %+v, %v; want Default()", p, err)
	}

	custom := Default()
	custom.ShowRemoteBranches = false // explicitly override default true
	custom.ThemeMode = "dark"
	custom.MaxCommits = 800
	custom.SinceDate = "2025-02-15"
	custom.RecentRepos = []string{t.TempDir()}
	if err := Save(path, custom); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load after Save failed: %v", err)
	}
	if got.ShowRemoteBranches {
		t.Fatal("ShowRemoteBranches=false was overwritten by default true")
	}
	if got.ThemeMode != "dark" || got.MaxCommits != 800 || got.SinceDate != "2025-02-15" || !reflect.DeepEqual(got.RecentRepos, custom.RecentRepos) {
		t.Fatalf("loaded prefs mismatch: %+v", got)
	}

	// Raw JSON with explicit false must override default true as well.
	rawPath := filepath.Join(dir, "raw.json")
	if err := os.WriteFile(rawPath, []byte(`{"show_remote_branches": false, "unknown_future_field": 42}`), 0o600); err != nil {
		t.Fatal(err)
	}
	rawGot, err := Load(rawPath)
	if err != nil || rawGot.ShowRemoteBranches {
		t.Fatalf("raw false override failed: %+v err=%v", rawGot, err)
	}
	if rawGot.SinceDate != "" {
		t.Fatalf("legacy prefs without since_date = %q, want empty", rawGot.SinceDate)
	}
}

func TestLoadCorruptedAndUnreadable(t *testing.T) {
	dir := t.TempDir()
	badPath := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(badPath, []byte("{not valid json"), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := Load(badPath)
	if err == nil {
		t.Fatal("expected error for corrupted JSON")
	}
	if !reflect.DeepEqual(p, Default()) {
		t.Fatalf("corrupted JSON must return Default() prefs, got %+v", p)
	}

	// Reading a directory fails with non-nil error and safe Default().
	p2, err := Load(dir)
	if err == nil {
		t.Fatal("expected error reading directory as file")
	}
	if !reflect.DeepEqual(p2, Default()) {
		t.Fatalf("unreadable Load must return Default(), got %+v", p2)
	}
}

func TestNormalizedClampsAndRecentRepos(t *testing.T) {
	abs1 := filepath.Clean(t.TempDir())
	abs2 := filepath.Clean(t.TempDir())
	rel := filepath.Join("relative", "repo")
	p := Prefs{
		ThemeMode:        "neon",
		SinceDate:        "2025-02-30",
		MaxCommits:       10,
		DiffContextLines: -3,
		DiffFontSize:     99,
		SidebarRatio:     0.001,
		ListRatio:        0.99,
		RecentRepos:      []string{"", abs1, abs1 + string(filepath.Separator) + ".", rel, abs2, abs1},
	}
	n := p.Normalized()
	if n.ThemeMode != "system" {
		t.Fatalf("invalid ThemeMode not normalized: %q", n.ThemeMode)
	}
	if n.SinceDate != "" {
		t.Fatalf("invalid SinceDate not cleared: %q", n.SinceDate)
	}
	if n.MaxCommits != 50 || n.DiffContextLines != 0 || n.DiffFontSize != 20 || n.SidebarRatio != 0.05 || n.ListRatio != 0.9 {
		t.Fatalf("clamps wrong: %+v", n)
	}
	wantRecent := []string{abs1, abs2}
	if !reflect.DeepEqual(n.RecentRepos, wantRecent) {
		t.Fatalf("RecentRepos normalized = %v, want %v", n.RecentRepos, wantRecent)
	}

	// Lower bounds and 10-item cap on recent repos.
	low := Prefs{MaxCommits: 99999, DiffContextLines: 100, DiffFontSize: 1}.Normalized()
	if low.MaxCommits != 5000 || low.DiffContextLines != 50 || low.DiffFontSize != 10 {
		t.Fatalf("upper clamps wrong: %+v", low)
	}
	many := make([]string, 15)
	base := t.TempDir()
	for i := range many {
		many[i] = filepath.Join(base, fmt.Sprintf("r%d", i))
	}
	capP := Prefs{RecentRepos: many}.Normalized()
	if len(capP.RecentRepos) != 10 {
		t.Fatalf("RecentRepos cap = %d, want 10", len(capP.RecentRepos))
	}
	empty := Prefs{}.Normalized()
	if empty.RecentRepos == nil {
		t.Fatal("Normalized RecentRepos must never be nil")
	}
}

func TestSaveAtomicOverwritePermissionsAndNoTempLeftovers(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cfgdir")
	path := filepath.Join(dir, "prefs.json")

	p1 := Default()
	p1.ThemeMode = "light"
	p1.SinceDate = " 2024-02-29 "
	if err := Save(path, p1); err != nil {
		t.Fatal(err)
	}
	p2 := Default()
	p2.ThemeMode = "dark"
	p2.AuthorFilter = "alice"
	if err := Save(path, p2); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil || got.ThemeMode != "dark" || got.AuthorFilter != "alice" {
		t.Fatalf("atomic overwrite did not replace value: %+v err=%v", got, err)
	}
	if got.SinceDate != "" {
		t.Fatalf("overwriting prefs kept previous SinceDate: %+v", got)
	}
	// A valid leap-day survives normalization and a save/load roundtrip.
	p3 := Default()
	p3.SinceDate = "2024-02-29"
	if err := Save(path, p3); err != nil {
		t.Fatal(err)
	}
	got3, err := Load(path)
	if err != nil || got3.SinceDate != "2024-02-29" {
		t.Fatalf("valid SinceDate roundtrip = %q err=%v", got3.SinceDate, err)
	}
	p4 := Default()
	p4.SinceDate = "2024-2-9"
	if n4 := p4.Normalized(); n4.SinceDate != "" {
		t.Fatalf("unpadded SinceDate not cleared: %q", n4.SinceDate)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 || raw[len(raw)-1] != '\n' || raw[0] != '{' {
		t.Fatalf("expected indented JSON with trailing newline, got %q", raw)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("saved file is not valid JSON: %v", err)
	}

	if runtime.GOOS != "windows" {
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != 0o600 {
			t.Fatalf("file perm = %o, want 600", fi.Mode().Perm())
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "prefs.json" {
			t.Fatalf("unexpected leftover file in prefs dir: %s", e.Name())
		}
	}

	// Failure case: path whose parent is a regular file must fail without corrupting anything.
	fileAsDir := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(fileAsDir, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Save(filepath.Join(fileAsDir, "sub", "prefs.json"), p1); err == nil {
		t.Fatal("expected error when parent directory cannot be created")
	}
}

func TestConcurrentSaveNoTornJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "prefs.json")
	const workers = 12
	const iters = 25

	type pair struct {
		author string
		max    int
	}
	written := make(map[pair]bool)
	var pairMu sync.Mutex

	var wg sync.WaitGroup
	errCh := make(chan error, workers*iters)
	for w := range workers {
		wg.Go(func() {
			for i := range iters {
				p := Default()
				p.AuthorFilter = fmt.Sprintf("worker-%d-%d", w, i)
				p.MaxCommits = 100 + w
				pairMu.Lock()
				written[pair{p.AuthorFilter, p.MaxCommits}] = true
				pairMu.Unlock()
				if err := Save(path, p); err != nil {
					errCh <- err
					return
				}
			}
		})
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("final concurrent Load failed: %v", err)
	}
	if !written[pair{got.AuthorFilter, got.MaxCommits}] {
		t.Fatalf("torn write: combination %+v was never written together", pair{got.AuthorFilter, got.MaxCommits})
	}
	// Directory must not accumulate temp files.
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("expected only prefs.json after concurrent writes, got %v (%v)", entries, err)
	}
}

func TestAddRecentAndConfigDir(t *testing.T) {
	a := filepath.Clean(t.TempDir())
	b := filepath.Clean(t.TempDir())

	l1 := AddRecent(nil, a, 10)
	if !reflect.DeepEqual(l1, []string{a}) {
		t.Fatalf("AddRecent nil = %v", l1)
	}
	l2 := AddRecent(l1, b, 10)
	if !reflect.DeepEqual(l2, []string{b, a}) {
		t.Fatalf("AddRecent prepend = %v", l2)
	}
	// Re-adding existing moves it to top without duplicates.
	l3 := AddRecent(l2, a+string(filepath.Separator)+".", 10)
	if !reflect.DeepEqual(l3, []string{a, b}) {
		t.Fatalf("AddRecent dedupe top = %v", l3)
	}
	// Empty repoPath returns normalized original list.
	l4 := AddRecent([]string{"rel/bad", a, a}, "", 10)
	if !reflect.DeepEqual(l4, []string{a}) {
		t.Fatalf("AddRecent empty path cleanup = %v", l4)
	}
	// Default max 10 when max <= 0.
	many := AddRecent(nil, "", 0)
	if many == nil || len(many) != 0 {
		t.Fatalf("expected non-nil empty slice, got %v", many)
	}
	base := t.TempDir()
	long := []string{}
	for i := 0; i < 15; i++ {
		long = append(long, filepath.Join(base, fmt.Sprintf("p%d", i)))
	}
	capped := AddRecent(long, long[14], 0)
	if len(capped) != 10 || capped[0] != long[14] {
		t.Fatalf("expected cap at 10 with latest first, got %v", capped)
	}

	// Isolated UserConfigDir per OS.
	cfgHome := t.TempDir()
	switch runtime.GOOS {
	case "windows":
		t.Setenv("LOCALAPPDATA", cfgHome)
	case "darwin":
		t.Setenv("HOME", cfgHome)
	default:
		t.Setenv("XDG_CONFIG_HOME", cfgHome)
	}
	dir, err := ConfigDir("")
	if err != nil {
		t.Fatalf("ConfigDir(\"\") failed: %v", err)
	}
	if filepath.Base(dir) != "RepoLens" || !filepath.IsAbs(dir) {
		t.Fatalf("unexpected ConfigDir: %q", dir)
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		t.Fatalf("ConfigDir did not create directory: %v", err)
	}
	custom, err := ConfigDir("CustomApp")
	if err != nil || filepath.Base(custom) != "CustomApp" {
		t.Fatalf("ConfigDir custom failed: %q %v", custom, err)
	}
}
