package appui

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/amuluze/kite/apps/repolens/internal/prefs"
	"github.com/amuluze/kite/ui"
)

func gitAvailable(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	base := []string{"-C", dir, "-c", "user.name=TestUser", "-c", "user.email=test@example.com"}
	cmd := exec.Command("git", append(base, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func runGitAs(t *testing.T, dir, name, email, subject string, extra ...string) string {
	t.Helper()
	base := []string{"-C", dir, "-c", "user.name=" + name, "-c", "user.email=" + email, "commit"}
	if subject != "" {
		base = append(base, "-m", subject)
	}
	base = append(base, extra...)
	cmd := exec.Command("git", base...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_AUTHOR_NAME="+name, "GIT_AUTHOR_EMAIL="+email, "GIT_COMMITTER_NAME="+name, "GIT_COMMITTER_EMAIL="+email)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git commit failed: %v\n%s", err, out)
	}
	return runGit(t, dir, "rev-parse", "HEAD")
}

func runGitAsAt(t *testing.T, dir, date, name, email, subject string) {
	t.Helper()
	args := []string{"-C", dir, "-c", "user.name=" + name, "-c", "user.email=" + email, "commit", "-m", subject}
	cmd := exec.Command("git", args...)
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0", "LC_ALL=C",
		"GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date,
		"GIT_AUTHOR_NAME="+name, "GIT_AUTHOR_EMAIL="+email,
		"GIT_COMMITTER_NAME="+name, "GIT_COMMITTER_EMAIL="+email,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git commit failed: %v\n%s", err, out)
	}
}

func makeDatedRepo(t *testing.T) string {
	t.Helper()
	gitAvailable(t)
	dir := filepath.Join(t.TempDir(), "dated")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "init", "-b", "main")
	commits := []struct {
		date, name, email, subject string
	}{
		{"2025-01-10T12:00:00+00:00", "Alice", "alice@example.com", "Jan commit"},
		{"2025-02-10T12:00:00+00:00", "Alice", "alice@example.com", "Feb commit"},
		{"2025-03-10T12:00:00+00:00", "Bob", "bob@example.com", "Mar commit"},
	}
	for _, c := range commits {
		if err := os.WriteFile(filepath.Join(dir, "f.txt"), []byte(c.subject+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		runGit(t, dir, "add", "f.txt")
		runGitAsAt(t, dir, c.date, c.name, c.email, c.subject)
	}
	return repoTopLevel(t, dir)
}

func makeCleanupRepo(t *testing.T, withUnmerged bool) string {
	t.Helper()
	gitAvailable(t)
	dir := filepath.Join(t.TempDir(), "cleanup")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "base.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "base.txt")
	runGitAs(t, dir, "TestUser", "test@example.com", "base commit")
	runGit(t, dir, "branch", "merged-one")
	runGit(t, dir, "branch", "merged-two")
	if withUnmerged {
		runGit(t, dir, "checkout", "-b", "unmerged-one")
		if err := os.WriteFile(filepath.Join(dir, "extra.txt"), []byte("extra\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		runGit(t, dir, "add", "extra.txt")
		runGitAs(t, dir, "TestUser", "test@example.com", "unmerged work")
		runGit(t, dir, "checkout", "main")
	}
	return repoTopLevel(t, dir)
}

func repoTopLevel(t *testing.T, dir string) string {
	t.Helper()
	return runGit(t, dir, "rev-parse", "--show-toplevel")
}

// makeRepoA builds a repo with diverged main / feature-a branches, two authors,
// multi-line Chinese commit body, a tag v1.0.0 and clean worktree.
func makeRepoA(t *testing.T) string {
	t.Helper()
	gitAvailable(t)
	dir := filepath.Join(t.TempDir(), "repoA")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "init", "-b", "main")
	runGit(t, dir, "remote", "add", "origin", "https://example.com/org/repo-a.git")

	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("alpha-line\nshared\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "README.md")
	runGitAs(t, dir, "Alice", "alice@example.com", "初始提交")

	runGit(t, dir, "checkout", "-b", "feature-a")
	if err := os.WriteFile(filepath.Join(dir, "feature.txt"), []byte("feature line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "feature.txt")
	runGitAs(t, dir, "Carol", "carol@example.com", "特性分支提交")

	runGit(t, dir, "checkout", "main")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("beta-line-新增内容\nshared\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "README.md")
	runGitAs(t, dir, "Bob", "bob@example.com", "添加中文说明\n\n正文第一行\n正文第二行")
	runGit(t, dir, "tag", "v1.0.0")
	return repoTopLevel(t, dir)
}

func makeRepoB(t *testing.T) string {
	t.Helper()
	gitAvailable(t)
	dir := filepath.Join(t.TempDir(), "repoB")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "init", "-b", "trunk-b")
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("from repo b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "b.txt")
	runGitAs(t, dir, "Dora", "dora@example.com", "仓库B独有提交")
	return repoTopLevel(t, dir)
}

func headBranchOf(t *testing.T, dir string) string {
	t.Helper()
	return runGit(t, dir, "symbolic-ref", "--short", "HEAD")
}

type fakeClipboard struct {
	mu   sync.Mutex
	text string
}

func (f *fakeClipboard) ReadText() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.text
}

func (f *fakeClipboard) WriteText(s string) {
	f.mu.Lock()
	f.text = s
	f.mu.Unlock()
}

func newTestModel(t *testing.T, cfgMut func(*Config)) *Model {
	t.Helper()
	cfg := Config{
		ConfigDir: filepath.Join(t.TempDir(), "cfg", "nested"),
		Version:   "1.2.3-test",
	}
	if cfgMut != nil {
		cfgMut(&cfg)
	}
	m, err := NewModel(cfg)
	if err != nil {
		t.Fatalf("NewModel failed: %v", err)
	}
	t.Cleanup(m.Close)
	return m
}

func TestExportedConstantsAndInitialSignals(t *testing.T) {
	if AppName != "RepoLens" || DefaultBundleID != "com.kite.repolens" {
		t.Fatalf("unexpected constants: %q %q", AppName, DefaultBundleID)
	}
	if DefaultWindowWidth != 1280 || DefaultWindowHeight != 800 || DefaultMinWidth != 960 || DefaultMinHeight != 600 {
		t.Fatalf("unexpected window defaults")
	}
	m := newTestModel(t, nil)
	sigs := []any{
		m.ThemeModeSig, m.ShowRemoteBranchesSig, m.AutoCheckUpdatesSig, m.AutoFetchOnOpenSig,
		m.DiffContextSig, m.DiffFontSizeSig, m.MaxCommitsChoiceSig, m.AppcastURLSig,
		m.PublicKeyHexSig, m.SidebarRatioSig, m.DetailRatioSig, m.RepoPathSig,
		m.RepoTitleSig, m.RepoErrorSig, m.BranchOptionsSig, m.SelectedBranchSig,
		m.SinceDateSig, m.CommitsSig, m.SelectedHashSig, m.SelectedHashesSig, m.WorktreeStatusSig, m.StatusTextSig,
		m.InFlightSig, m.NewBranchOpenSig, m.NewBranchNameSig, m.NewBranchStartSig,
		m.NewBranchErrorSig, m.CheckoutConfirmOpenSig, m.CheckoutTargetSig,
		m.AboutOpenSig, m.ShortcutsOpenSig, m.UpdateDialogOpenSig, m.RepoInfoOpenSig,
		m.CleanupOpenSig, m.CleanupSelectedSig, m.CleanupConfirmOpenSig,
	}
	for i, s := range sigs {
		if s == nil {
			t.Fatalf("nil exported signal at %d", i)
		}
	}
	if m.Toaster() != nil {
		t.Fatal("Toaster must be nil before MainView mounts")
	}
	m.Notify("no toaster", ui.ToastInfo) // must be a safe no-op
	if m.RepoTitleSig.Peek() != AppName {
		t.Fatalf("initial RepoTitle = %q", m.RepoTitleSig.Peek())
	}
	if m.SinceDateSig.Peek() != "" {
		t.Fatalf("initial SinceDateSig = %q, want empty", m.SinceDateSig.Peek())
	}
	if m.UpdaterService() == nil || m.UpdaterService().Available() {
		t.Fatal("default updater service must be non-nil and unconfigured")
	}
	if got := m.PrefsPath(); filepath.Dir(got) != m.configDir || !strings.HasSuffix(got, "prefs.json") {
		t.Fatalf("PrefsPath = %q", got)
	}
	if len(KeyboardShortcuts()) == 0 {
		t.Fatal("KeyboardShortcuts must not be empty")
	}
}

func TestCorruptPrefsFallbackWarning(t *testing.T) {
	cfgDir := filepath.Join(t.TempDir(), "cfg")
	if err := os.MkdirAll(cfgDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "prefs.json"), []byte("{not-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := NewModel(Config{ConfigDir: cfgDir})
	if err != nil {
		t.Fatalf("NewModel with corrupt prefs failed: %v", err)
	}
	defer m.Close()
	if m.ThemeModeSig.Peek() != "system" || m.MaxCommitsChoiceSig.Peek() != "500" {
		t.Fatal("corrupt prefs should fall back to defaults")
	}
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	waitUI(t, tr, func() bool { return m.Toaster() != nil && m.Toaster().Count() >= 1 }, "startup corrupt-prefs toast after MainView mount")
	if !tr.HasTextContaining("偏好文件损坏已重置默认") {
		t.Fatalf("expected corrupt prefs message in scene, got texts: %v", tr.Texts())
	}
}

func TestPureModelSyncLifecycle(t *testing.T) {
	gitAvailable(t)
	repoA := makeRepoA(t)
	m := newTestModel(t, nil)
	ctx := context.Background()

	if err := m.OpenRepoSync(ctx, repoA); err != nil {
		t.Fatalf("OpenRepoSync failed: %v", err)
	}
	if m.RepoPathSig.Peek() != repoA || len(m.CommitsSig.Peek()) != 2 {
		t.Fatalf("unexpected open state: path=%q commits=%d", m.RepoPathSig.Peek(), len(m.CommitsSig.Peek()))
	}
	if m.WorktreeStatusSig.Peek().Clean != true {
		t.Fatal("expected clean worktree initially")
	}
	if err := m.CheckoutBranchSync(ctx, "feature-a"); err != nil {
		t.Fatalf("CheckoutBranchSync failed: %v", err)
	}
	if headBranchOf(t, repoA) != "feature-a" || m.SelectedBranchSig.Peek() != "feature-a" {
		t.Fatalf("checkout branch not applied: %s", headBranchOf(t, repoA))
	}
	if got := m.CommitsSig.Peek(); len(got) != 2 || got[0].Subject != "特性分支提交" {
		t.Fatalf("feature-a commits unexpected: %+v", got)
	}

	// SubmitNewBranchSync validation and creation.
	m.NewBranchNameSig.Set("")
	if err := m.SubmitNewBranchSync(ctx); err == nil || m.NewBranchErrorSig.Peek() == "" {
		t.Fatal("empty branch name must fail with validation error")
	}
	m.NewBranchNameSig.Set("feature/sync-created")
	m.NewBranchStartSig.Set("HEAD")
	if err := m.SubmitNewBranchSync(ctx); err != nil {
		t.Fatalf("SubmitNewBranchSync failed: %v", err)
	}
	if headBranchOf(t, repoA) != "feature/sync-created" {
		t.Fatalf("expected HEAD on new branch, got %s", headBranchOf(t, repoA))
	}

	// LoadMore with small history (< page size) does not start extra task.
	m.LoadMoreCommitsAsync()
	if m.InFlight() != 0 {
		t.Fatalf("LoadMore should be a no-op when no more pages, InFlight=%d", m.InFlight())
	}

	if err := m.RefreshSync(ctx); err != nil {
		t.Fatalf("RefreshSync failed: %v", err)
	}
	m.CloseRepo()
	if m.RepoPathSig.Peek() != "" || m.RepoTitleSig.Peek() != AppName {
		t.Fatal("CloseRepo did not reset to welcome state")
	}
	loaded, err := prefs.Load(m.PrefsPath())
	if err != nil {
		t.Fatalf("reload prefs: %v", err)
	}
	if len(loaded.RecentRepos) == 0 {
		t.Fatal("CloseRepo must preserve RecentRepos in prefs")
	}
}

func TestFetchAsyncLocalRemoteAndStateChangedHook(t *testing.T) {
	gitAvailable(t)
	repoA := makeRepoA(t)
	// Local bare remote in a temp dir -> fetch runs locally without network.
	bareDir := filepath.Join(t.TempDir(), "origin.git")
	runGit(t, repoA, "init", "--bare", bareDir)
	runGit(t, repoA, "remote", "set-url", "origin", bareDir)
	runGit(t, repoA, "push", "origin", "main")

	// Push a new branch from a clone so fetch sees a new remote-tracking branch.
	cloneDir := filepath.Join(t.TempDir(), "clone")
	runGit(t, filepath.Dir(cloneDir), "clone", bareDir, cloneDir)
	runGit(t, cloneDir, "checkout", "-b", "remote-feature")
	if err := os.WriteFile(filepath.Join(cloneDir, "r.txt"), []byte("r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, cloneDir, "add", "r.txt")
	runGitAs(t, cloneDir, "RemoteAuthor", "r@example.com", "远程新分支提交")
	runGit(t, cloneDir, "push", "origin", "remote-feature")

	var mu sync.Mutex
	stateCalls := 0
	m := newTestModel(t, func(c *Config) {
		c.Hooks.OnStateChanged = func() {
			mu.Lock()
			stateCalls++
			mu.Unlock()
		}
	})
	if err := m.OpenRepoSync(context.Background(), repoA); err != nil {
		t.Fatal(err)
	}
	m.FetchAsync()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		ui.DrainPosted()
		if m.InFlight() == 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	ui.DrainPosted()
	if m.InFlight() != 0 {
		t.Fatalf("FetchAsync InFlight stuck at %d", m.InFlight())
	}
	foundRemote := false
	for _, b := range m.branchesSig.Peek() {
		if b.Kind == "remote" && strings.Contains(b.Name, "remote-feature") {
			foundRemote = true
		}
	}
	if !foundRemote {
		t.Fatalf("expected fetched remote-tracking branch after FetchAsync, branches=%+v", m.branchesSig.Peek())
	}
	mu.Lock()
	calls := stateCalls
	mu.Unlock()
	if calls == 0 {
		t.Fatal("Hooks.OnStateChanged was never called on main-thread state updates")
	}
}

func TestRapidOpenRepoRaceAndInFlightConvergence(t *testing.T) {
	gitAvailable(t)
	repoA := makeRepoA(t)
	repoB := makeRepoB(t)
	m := newTestModel(t, nil)

	// Open A then B rapidly without mounting MainView (uses ui.Post fallback).
	m.OpenRepoAsync(repoA)
	m.OpenRepoAsync(repoB)

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		ui.DrainPosted()
		if m.InFlight() == 0 && m.RepoPathSig.Peek() == repoB {
			break
		}
		runtime.Gosched()
	}
	ui.DrainPosted()
	if m.InFlight() != 0 {
		t.Fatalf("InFlight did not return to 0: %d", m.InFlight())
	}
	if m.RepoPathSig.Peek() != repoB {
		t.Fatalf("expected repo B to win race, got %q", m.RepoPathSig.Peek())
	}
	commits := m.CommitsSig.Peek()
	if len(commits) != 1 || commits[0].Subject != "仓库B独有提交" {
		t.Fatalf("unexpected commits from repo B: %+v", commits)
	}

	// Also verify A -> B -> A with Sync B finishing while A async is in flight.
	m.OpenRepoAsync(repoA)
	if err := m.OpenRepoSync(context.Background(), repoB); err != nil {
		t.Fatal(err)
	}
	deadline2 := time.Now().Add(10 * time.Second)
	for m.InFlight() > 0 && time.Now().Before(deadline2) {
		ui.DrainPosted()
		runtime.Gosched()
	}
	ui.DrainPosted()
	if m.RepoPathSig.Peek() != repoB || m.InFlight() != 0 {
		t.Fatalf("late A result was not dropped: path=%q inFlight=%d", m.RepoPathSig.Peek(), m.InFlight())
	}
}
