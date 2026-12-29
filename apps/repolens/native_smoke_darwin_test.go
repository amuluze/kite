//go:build darwin

package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/amuluze/kite/app"
	"github.com/amuluze/kite/apps/repolens/internal/appui"
	"github.com/amuluze/kite/ui"
)

const nativeSmokeEnv = "KITE_REPOLENS_NATIVE_SMOKE"

func TestNativeMainThreadWindowSmoke(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), nativeSmokeEnv+"=1")
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("native smoke child timed out after 30s:\n%s", out)
	}
	if err != nil {
		t.Fatalf("native smoke child failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "REPOLENS_NATIVE_SMOKE_OK") {
		t.Fatalf("native smoke child missing OK marker:\n%s", out)
	}
}

func smokeRunGit(dir string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C", "GIT_PAGER=cat")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git %v: %w: %s", args, err, stderr.String())
	}
	return nil
}

func makeSmokeGitRepo(root string) (string, error) {
	repoDir := filepath.Join(root, "smoke-repo")
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		return "", err
	}
	if err := smokeRunGit(repoDir, "init", "-b", "main"); err != nil {
		if err := smokeRunGit(repoDir, "init"); err != nil {
			return "", err
		}
		if err := smokeRunGit(repoDir, "checkout", "-b", "main"); err != nil {
			return "", err
		}
	}
	for _, kv := range [][2]string{
		{"user.name", "Smoke Tester"},
		{"user.email", "smoke@example.com"},
		{"commit.gpgsign", "false"},
		{"core.autocrlf", "false"},
	} {
		if err := smokeRunGit(repoDir, "config", kv[0], kv[1]); err != nil {
			return "", err
		}
	}
	for i := 1; i <= 3; i++ {
		rel := fmt.Sprintf("file%d.txt", i)
		data := []byte(fmt.Sprintf("line one\nline two (commit %d)\n", i))
		if err := os.WriteFile(filepath.Join(repoDir, rel), data, 0o644); err != nil {
			return "", err
		}
		if err := smokeRunGit(repoDir, "add", rel); err != nil {
			return "", err
		}
		if err := smokeRunGit(repoDir, "commit", "-m", fmt.Sprintf("commit %d", i)); err != nil {
			return "", err
		}
	}
	return repoDir, nil
}

func pumpSmokeEngine(w *app.Window, iterations int) ui.Scene {
	var sc ui.Scene
	for range iterations {
		sc = w.Engine().Scene(float64(appui.DefaultWindowWidth), float64(appui.DefaultWindowHeight), 2)
		ui.DrainPosted()
		time.Sleep(5 * time.Millisecond)
	}
	return sc
}

// runNativeSmokeChild executes on the initial OS main thread (TestMain locked
// it). It creates a hidden real NSWindow running appui.Model and exercises
// CoreText scene generation, a real git repo open, Dialog/Toast overlays,
// theme switching and window frame persistence using only public APIs.
func runNativeSmokeChild() (err error) {
	root, err := os.MkdirTemp("", "repolens-native-smoke-*")
	if err != nil {
		return fmt.Errorf("mktemp: %w", err)
	}
	defer os.RemoveAll(root)

	repoDir, err := makeSmokeGitRepo(root)
	if err != nil {
		return fmt.Errorf("create git repo: %w", err)
	}

	a := app.NewApp()
	rt, err := newAppRuntime(a, runtimeOptions{
		ConfigDir:        filepath.Join(root, "config"),
		Version:          buildVersion,
		EnableStatusItem: false,
	})
	if err != nil {
		return fmt.Errorf("newAppRuntime (main-thread NewWindow failed?): %w", err)
	}
	w := rt.mainWin
	if w == nil {
		return fmt.Errorf("main window is nil after newAppRuntime")
	}
	w.Hide()

	if sc := w.Engine().Scene(float64(appui.DefaultWindowWidth), float64(appui.DefaultWindowHeight), 2); len(sc.Ops) == 0 {
		return fmt.Errorf("initial Scene produced 0 draw ops on real NSWindow engine")
	}

	if a.MenuHandle("menu-refresh") == nil || a.MenuHandle("menu-theme-dark") == nil {
		return fmt.Errorf("custom menu bar handles missing for menu-refresh / menu-theme-dark")
	}

	m := rt.model
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := m.OpenRepoSync(ctx, repoDir); err != nil {
		return fmt.Errorf("OpenRepoSync: %w", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for m.InFlight() != 0 && time.Now().Before(deadline) {
		pumpSmokeEngine(w, 1)
	}
	pumpSmokeEngine(w, 3)

	if m.InFlight() != 0 {
		return fmt.Errorf("InFlight() = %d, expected 0 after repo load settled", m.InFlight())
	}
	if m.RepoPathSig.Peek() == "" {
		return fmt.Errorf("RepoPathSig still empty after OpenRepoSync")
	}
	if got := len(m.CommitsSig.Peek()); got < 3 {
		return fmt.Errorf("CommitsSig loaded %d commits, expected >= 3", got)
	}
	sc := pumpSmokeEngine(w, 2)
	if len(sc.Ops) == 0 {
		return fmt.Errorf("workbench Scene produced 0 draw ops after opening repo")
	}

	// ApplyThemeMode hook must switch native window theme mode.
	m.SetThemeMode("dark")
	if w.ThemeMode() != app.ThemeDark {
		return fmt.Errorf("window ThemeMode = %v, want ThemeDark after SetThemeMode(dark)", w.ThemeMode())
	}
	m.SetThemeMode("system")

	// New branch Dialog + Toast notification overlays render without panic.
	m.OpenNewBranchDialog("HEAD")
	pumpSmokeEngine(w, 2)
	if !m.NewBranchOpenSig.Peek() {
		return fmt.Errorf("NewBranchOpenSig not true after OpenNewBranchDialog")
	}
	if sc := w.Engine().Scene(float64(appui.DefaultWindowWidth), float64(appui.DefaultWindowHeight), 2); len(sc.Ops) == 0 {
		return fmt.Errorf("Dialog overlay Scene produced 0 ops")
	}
	m.NewBranchOpenSig.Set(false)
	m.Notify("hello", ui.ToastSuccess)
	pumpSmokeEngine(w, 3)

	// Native window frame save/restore round trip.
	frameFile := filepath.Join(root, "smoke-frame.json")
	if err := w.SaveWindowFrame(frameFile); err != nil {
		return fmt.Errorf("SaveWindowFrame: %w", err)
	}
	data, err := os.ReadFile(frameFile)
	if err != nil {
		return fmt.Errorf("read saved frame: %w", err)
	}
	if len(data) == 0 || !bytes.Contains(data, []byte(`"width"`)) {
		return fmt.Errorf("saved frame JSON unexpected content: %s", data)
	}
	if err := w.RestoreWindowFrame(frameFile); err != nil {
		return fmt.Errorf("RestoreWindowFrame: %w", err)
	}
	// Stop background tasks and timers cleanly. Do NOT call a.Quit() here:
	// NSApp terminate: exits via C exit(0) before TestMain prints the OK marker.
	// TestMain's immediate os.Exit(0) tears down the hidden NSWindow and process.
	rt.closeAll()
	return nil
}
