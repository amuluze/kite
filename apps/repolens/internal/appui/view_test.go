package appui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/amuluze/kite/apps/repolens/internal/gitsvc"
	"github.com/amuluze/kite/apps/repolens/internal/prefs"
	"github.com/amuluze/kite/apps/repolens/internal/updsvc"
	"github.com/amuluze/kite/ui"
)

func assertNoDiagnostics(t *testing.T, tr *ui.Tester) {
	t.Helper()
	if got := tr.Untracked(); len(got) != 0 {
		t.Errorf("Untracked diagnostics: %v", got)
	}
	if got := tr.OwnedWrites(); len(got) != 0 {
		t.Errorf("OwnedWrites diagnostics: %v", got)
	}
	if got := tr.StaticEffects(); len(got) != 0 {
		t.Errorf("StaticEffects diagnostics: %v", got)
	}
	if got := tr.ViewRuns(); got != 1 {
		t.Errorf("ViewRuns = %d, want 1", got)
	}
}

// waitUI pumps the UI queue and checks cond until true or a wall-clock deadline.
// Condition-based (no blind sleeps): sleeps 5ms only between idle pumps to give
// real git child processes wall time to finish under -race.
func waitUI(t *testing.T, tr *ui.Tester, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		tr.Pump()
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timeout waiting for %s (texts=%v)", msg, tr.Texts())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestWelcomeOpenDialogAndRecentRepos(t *testing.T) {
	repoA := makeRepoA(t)
	var picked string
	m := newTestModel(t, func(c *Config) {
		c.Hooks.OpenDirectoryDialog = func() (string, bool) { return picked, true }
	})
	picked = repoA

	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	if !tr.HasText("RepoLens") || tr.FindKey("rl-open-repo") == nil {
		t.Fatal("welcome page should render title and open button")
	}
	if !tr.ClickKey("rl-open-repo") {
		t.Fatal("ClickKey rl-open-repo failed")
	}
	waitUI(t, tr, func() bool {
		return m.InFlight() == 0 && m.RepoPathSig.Peek() == repoA
	}, "repo A open from dialog")
	if len(m.CommitsSig.Peek()) != 2 || !tr.HasText("添加中文说明") {
		t.Fatalf("expected repo A commits loaded in Table, commits=%d texts=%v", len(m.CommitsSig.Peek()), tr.Texts())
	}
	opts := m.BranchOptionsSig.Peek()
	hasBranch := func(name string) bool {
		for _, o := range opts {
			if o == name {
				return true
			}
		}
		return false
	}
	if !hasBranch("main") || !hasBranch("feature-a") {
		t.Fatalf("BranchOptions missing branches: %v", opts)
	}
	loaded, err := prefs.Load(m.PrefsPath())
	if err != nil || len(loaded.RecentRepos) == 0 {
		t.Fatalf("RecentRepos not persisted: %v %+v", err, loaded)
	}
	if !strings.Contains(m.RepoTitleSig.Peek(), AppName+" — ") {
		t.Fatalf("RepoTitle = %q", m.RepoTitleSig.Peek())
	}

	// Close repo -> welcome with recent item key -> reopen via recent button.
	m.CloseRepo()
	tr.Pump()
	if tr.FindKey("rl-recent-0") == nil {
		t.Fatal("expected rl-recent-0 button on welcome page")
	}
	if !tr.HasText(repoA) {
		t.Fatalf("expected exact recent repo path text %q on welcome page: %v", repoA, tr.Texts())
	}
	if !tr.ClickKey("rl-recent-0") {
		t.Fatal("ClickKey rl-recent-0 failed")
	}
	waitUI(t, tr, func() bool { return m.InFlight() == 0 && m.RepoPathSig.Peek() == repoA }, "recent repo reopen")
	assertNoDiagnostics(t, tr)
}

func TestCommitSelectionDetailDiffAndCopy(t *testing.T) {
	repoA := makeRepoA(t)
	m := newTestModel(t, nil)
	if err := m.OpenRepoSync(context.Background(), repoA); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	cb := &fakeClipboard{}
	tr.Engine().SetClipboard(cb)

	var target gitsvc.Commit
	for _, c := range m.CommitsSig.Peek() {
		if c.Subject == "添加中文说明" {
			target = c
		}
	}
	if target.Hash == "" {
		t.Fatal("target commit not found")
	}

	m.SelectedHashSig.Set(target.Hash)
	m.detailTabSig.Set("概览")
	tr.Pump()
	waitUI(t, tr, func() bool { return tr.HasTextContaining("正文第一行") }, "commit body in overview")
	if !tr.HasText(target.ShortHash) {
		t.Fatalf("expected short hash %q drawn in overview", target.ShortHash)
	}

	if !tr.ClickKey("rl-copy-hash") {
		t.Fatal("rl-copy-hash not clickable")
	}
	if cb.ReadText() != target.Hash {
		t.Fatalf("clipboard got %q, want %q", cb.ReadText(), target.Hash)
	}
	if m.Toaster().Count() == 0 {
		t.Fatal("expected success toast after copying hash")
	}

	m.detailTabSig.Set("Diff")
	tr.Pump()
	waitUI(t, tr, func() bool { return tr.HasText("beta-line-新增内容") }, "diff added line without marker")
	// DiffContext change re-fetches automatically via Async source key.
	m.DiffContextSig.Set(1)
	tr.Pump()
	waitUI(t, tr, func() bool { return tr.HasText("beta-line-新增内容") }, "diff context refresh")

	m.detailTabSig.Set("文件")
	tr.Pump()
	waitUI(t, tr, func() bool { return tr.HasTextContaining("README.md") }, "files tab listing README.md")
	if !tr.ClickKey("rl-file-README.md") {
		t.Fatal("file row button not clickable")
	}
	if m.detailTabSig.Peek() != "Diff" || m.diffSpecSig.Peek().Mode != diffModeCommitFile {
		t.Fatal("clicking file row should switch to single-file Diff")
	}
	waitUI(t, tr, func() bool { return tr.HasText("beta-line-新增内容") }, "single-file diff line")
	if tr.FindKey("rl-diff-full") == nil {
		t.Fatal("expected rl-diff-full button on file diff")
	}
	tr.ClickKey("rl-diff-full")
	if m.diffSpecSig.Peek().Mode != diffModeCommit {
		t.Fatal("rl-diff-full did not reset diffSpec to full commit diff")
	}
	assertNoDiagnostics(t, tr)
}

func TestParentCommitJumpAndTableClick(t *testing.T) {
	repoA := makeRepoA(t)
	m := newTestModel(t, nil)
	if err := m.OpenRepoSync(context.Background(), repoA); err != nil {
		t.Fatal(err)
	}
	commits := m.CommitsSig.Peek()
	parentHash := ""
	for _, c := range commits {
		if len(c.Parents) > 0 {
			parentHash = c.Parents[0]
			break
		}
	}
	if parentHash == "" {
		t.Fatal("expected a commit with parents")
	}
	m.SelectedHashSig.Set(commits[0].Hash)
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	waitUI(t, tr, func() bool { return tr.FindKey("rl-parent-"+shortHash7(parentHash)) != nil }, "parent jump button rendered")
	if !tr.ClickKey("rl-parent-" + shortHash7(parentHash)) {
		t.Fatal("parent button not clickable")
	}
	if m.SelectedHashSig.Peek() != parentHash {
		t.Fatalf("parent button did not update SelectedHashSig: %q", m.SelectedHashSig.Peek())
	}
	waitUI(t, tr, func() bool {
		return tr.HasText("初始提交") && m.SelectedHashSig.Peek() == parentHash
	}, "parent commit detail after jump")

	// Table row click selects a real row from CommitsSig.
	m.selectCommit("")
	m.detailTabSig.Set("概览")
	tr.Pump()
	tr.ClickKey("rl-commit-table")
	if m.SelectedHashSig.Peek() == "" {
		t.Fatal("clicking commit table did not select a row")
	}
	assertNoDiagnostics(t, tr)
}

func TestAuthorFilterInputAndClear(t *testing.T) {
	repoA := makeRepoA(t)
	m := newTestModel(t, nil)
	if err := m.OpenRepoSync(context.Background(), repoA); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	if !tr.ClickKey("rl-author-filter") {
		t.Fatal("rl-author-filter not clickable")
	}
	tr.Type("Alice")
	if m.authorInputSig.Peek() != "Alice" {
		t.Fatalf("typing did not update author input: %q", m.authorInputSig.Peek())
	}
	tr.Press("Enter")
	waitUI(t, tr, func() bool {
		cs := m.CommitsSig.Peek()
		return m.InFlight() == 0 && len(cs) == 1 && cs[0].Author == "Alice"
	}, "author filter narrowing to Alice")
	tr.ClickKey("rl-author-clear")
	waitUI(t, tr, func() bool { return m.InFlight() == 0 && len(m.CommitsSig.Peek()) == 2 }, "author clear restore")
	assertNoDiagnostics(t, tr)
}

func TestBranchComboboxPartialTypeAndSelect(t *testing.T) {
	repoA := makeRepoA(t)
	m := newTestModel(t, nil)
	if err := m.OpenRepoSync(context.Background(), repoA); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	initialRef := m.activeRefSig.Peek()
	if !tr.ClickKey("rl-branch-combobox") {
		t.Fatal("branch combobox not clickable")
	}
	for range 12 {
		tr.Press("Backspace")
	}
	tr.Type("feat")
	tr.Pump()
	if m.SelectedBranchSig.Peek() != initialRef || m.activeRefSig.Peek() != initialRef {
		t.Fatalf("partial filter text must not change branch selection: sel=%q ref=%q", m.SelectedBranchSig.Peek(), m.activeRefSig.Peek())
	}
	if m.RepoErrorSig.Peek() != "" {
		t.Fatalf("partial filter text triggered git error: %q", m.RepoErrorSig.Peek())
	}

	tr.Press("Enter")
	waitUI(t, tr, func() bool {
		return m.activeRefSig.Peek() == "feature-a" && len(m.CommitsSig.Peek()) == 2 && m.InFlight() == 0
	}, "Combobox commit switching active ref to feature-a")
	if m.CommitsSig.Peek()[0].Subject != "特性分支提交" {
		t.Fatalf("expected feature-a commit, got %q", m.CommitsSig.Peek()[0].Subject)
	}
	assertNoDiagnostics(t, tr)
}

func TestNewBranchDialogValidationAndSuccess(t *testing.T) {
	repoA := makeRepoA(t)
	m := newTestModel(t, nil)
	if err := m.OpenRepoSync(context.Background(), repoA); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	tr.ClickKey("rl-new-branch")
	if !m.NewBranchOpenSig.Peek() || tr.FindKey("ui-dialog-card") == nil {
		t.Fatal("new branch dialog did not open")
	}
	tr.ClickKey("rl-new-branch-submit")
	tr.Pump()
	if m.NewBranchErrorSig.Peek() == "" || !m.NewBranchOpenSig.Peek() || m.InFlight() != 0 {
		t.Fatalf("empty name should show FieldError and stay open: err=%q open=%v inFlight=%d", m.NewBranchErrorSig.Peek(), m.NewBranchOpenSig.Peek(), m.InFlight())
	}
	if !tr.HasTextContaining("分支名称不能为空") {
		t.Fatalf("FieldError message not drawn: %v", tr.Texts())
	}

	tr.ClickKey("rl-new-branch-name")
	tr.Type("feature/dialog-created")
	tr.ClickKey("rl-new-branch-submit")
	waitUI(t, tr, func() bool { return !m.NewBranchOpenSig.Peek() && m.InFlight() == 0 }, "new branch dialog close")
	if headBranchOf(t, repoA) != "feature/dialog-created" {
		t.Fatalf("HEAD not switched to new branch: %s", headBranchOf(t, repoA))
	}
	if m.Toaster().Count() == 0 || !tr.HasTextContaining("已创建并切换分支") {
		t.Fatal("expected success toast after creating branch")
	}

	m.OpenNewBranchDialog("HEAD")
	m.NewBranchNameSig.Set("invalid..name~~")
	tr.Pump()
	tr.ClickKey("rl-new-branch-submit")
	waitUI(t, tr, func() bool { return m.NewBranchErrorSig.Peek() != "" && m.InFlight() == 0 }, "invalid branch error")
	if !m.NewBranchOpenSig.Peek() {
		t.Fatal("dialog must remain open on async create failure")
	}
	tr.ClickKey("ui-dialog-close")
	if m.NewBranchOpenSig.Peek() {
		t.Fatal("ui-dialog-close did not close dialog")
	}
	assertNoDiagnostics(t, tr)
}

func TestDirtyCheckoutConfirmAndCancel(t *testing.T) {
	repoA := makeRepoA(t)
	m := newTestModel(t, nil)
	if err := m.OpenRepoSync(context.Background(), repoA); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	if err := os.WriteFile(filepath.Join(repoA, "untracked.txt"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := m.RefreshSync(context.Background()); err != nil {
		t.Fatal(err)
	}
	if m.WorktreeStatusSig.Peek().Clean {
		t.Fatal("worktree should be dirty")
	}

	m.RequestCheckout("feature-a")
	tr.Pump()
	if !m.CheckoutConfirmOpenSig.Peek() || m.CheckoutTargetSig.Peek() != "feature-a" {
		t.Fatal("dirty checkout should open confirmation dialog")
	}
	tr.ClickKey("rl-checkout-cancel")
	if m.CheckoutConfirmOpenSig.Peek() || m.CheckoutTargetSig.Peek() != "" || headBranchOf(t, repoA) != "main" {
		t.Fatal("cancel did not abort checkout cleanly")
	}

	m.RequestCheckout("feature-a")
	tr.Pump()
	if !tr.ClickKey("rl-checkout-confirm") {
		t.Fatal("rl-checkout-confirm not clickable")
	}
	waitUI(t, tr, func() bool {
		return m.InFlight() == 0 && !m.CheckoutConfirmOpenSig.Peek() && m.SelectedBranchSig.Peek() == "feature-a"
	}, "confirmed checkout to feature-a")
	if got := headBranchOf(t, repoA); got != "feature-a" {
		t.Fatalf("expected HEAD on feature-a after confirm, got %s", got)
	}

	// Clean RequestCheckout bypasses confirm dialog.
	if err := os.Remove(filepath.Join(repoA, "untracked.txt")); err != nil {
		t.Fatal(err)
	}
	if err := m.RefreshSync(context.Background()); err != nil {
		t.Fatal(err)
	}
	m.RequestCheckout("main")
	if m.CheckoutConfirmOpenSig.Peek() {
		t.Fatal("clean checkout must not open confirmation dialog")
	}
	waitUI(t, tr, func() bool { return m.InFlight() == 0 && m.SelectedBranchSig.Peek() == "main" }, "clean checkout to main")
	if got := headBranchOf(t, repoA); got != "main" {
		t.Fatalf("expected HEAD on main, got %s", got)
	}
	assertNoDiagnostics(t, tr)
}

func TestWorktreeTabAndStatusRefresh(t *testing.T) {
	repoA := makeRepoA(t)
	if err := os.WriteFile(filepath.Join(repoA, "staged.txt"), []byte("staged content\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repoA, "add", "staged.txt")
	if err := os.WriteFile(filepath.Join(repoA, "README.md"), []byte("unstaged worktree edit\nshared\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(t, nil)
	if err := m.OpenRepoSync(context.Background(), repoA); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	m.detailTabSig.Set("工作区")
	tr.Pump()
	if !tr.HasTextContaining("未跟踪 0") && !tr.HasTextContaining("暂存") {
		t.Fatalf("worktree summary not rendered: %v", tr.Texts())
	}
	if tr.ClickKey("rl-status-refresh") {
		waitUI(t, tr, func() bool { return m.InFlight() == 0 }, "status refresh")
	}
	if tr.ClickKey("rl-workfile-README.md") {
		if m.detailTabSig.Peek() != "Diff" || m.diffSpecSig.Peek().Mode != diffModeWorktree {
			t.Fatal("worktree file click should open worktree diff mode")
		}
		waitUI(t, tr, func() bool { return tr.HasTextContaining("unstaged worktree edit") }, "worktree file diff line")
	} else {
		t.Fatal("worktree file row button not found/clickable")
	}
	assertNoDiagnostics(t, tr)
}

func TestRepoInfoPopoverOutsideClickAndGitHubHook(t *testing.T) {
	repoA := makeRepoA(t)
	var openedURL string
	m := newTestModel(t, func(c *Config) {
		c.Hooks.OpenExternalURL = func(raw string) { openedURL = raw }
	})
	if err := m.OpenRepoSync(context.Background(), repoA); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	tr.ClickKey("rl-repo-info-btn")
	if !m.RepoInfoOpenSig.Peek() || tr.FindKey("ui-popover-panel") == nil {
		t.Fatal("popover did not open from toolbar button")
	}
	if !tr.HasText(repoA) {
		t.Fatalf("full repo path text not drawn in popover: %v", tr.Texts())
	}
	if !tr.HasTextContaining("Remote origin:") {
		t.Fatalf("remote origin URL not drawn: %v", tr.Texts())
	}

	tr.Click(4, 795)
	tr.Pump()
	if m.RepoInfoOpenSig.Peek() || tr.FindKey("ui-popover-panel") != nil {
		t.Fatal("outside click should close popover")
	}

	// Programmatic open + Escape close.
	m.RepoInfoOpenSig.Set(true)
	tr.Pump()
	tr.Press("Escape")
	tr.Pump()
	if m.RepoInfoOpenSig.Peek() {
		t.Fatal("Escape should close popover and reset RepoInfoOpenSig")
	}

	m.remoteURLSig.Set("git@github.com:octocat/Hello-World.git")
	m.openExternalGitHub()
	if openedURL != "https://github.com/octocat/Hello-World" {
		t.Fatalf("OpenExternalURL got %q", openedURL)
	}
	assertNoDiagnostics(t, tr)
}

func TestToastLifecycleVirtualClockAndSettingsHook(t *testing.T) {
	repoA := makeRepoA(t)
	settingsCalls := 0
	m := newTestModel(t, func(c *Config) {
		c.Hooks.OpenSettingsWindow = func() { settingsCalls++ }
	})
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	tr.SetClock(time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC))
	m.Notify("持久测试通知", ui.ToastSuccess)
	tr.Pump()
	if m.Toaster().Count() != 1 || !tr.HasText("持久测试通知") {
		t.Fatalf("toast not visible: count=%d texts=%v", m.Toaster().Count(), tr.Texts())
	}
	tr.Advance(2 * time.Second)
	if m.Toaster().Count() != 1 {
		t.Fatal("toast should still be visible before 4s")
	}
	tr.Advance(3 * time.Second)
	if m.Toaster().Count() != 0 || tr.FindKey("ui-toast-item") != nil {
		t.Fatal("toast should auto-dismiss after virtual clock advances past 4s")
	}

	if err := m.OpenRepoSync(context.Background(), repoA); err != nil {
		t.Fatal(err)
	}
	tr.Pump()
	tr.ClickKey("rl-settings-btn")
	if settingsCalls != 1 {
		t.Fatalf("OpenSettingsWindow hook called %d times", settingsCalls)
	}
	assertNoDiagnostics(t, tr)
}

// TestAsyncOpenRepoAndNewBranchViaTester exercises async OpenRepo and new-branch
// flows through Tester with wall-clock deadline pumping (real git subprocesses
// must never be waited on with a tiny virtual-time budget).
func TestAsyncOpenRepoAndNewBranchViaTester(t *testing.T) {
	repoA := makeRepoA(t)
	m := newTestModel(t, func(c *Config) {
		c.Hooks.OpenDirectoryDialog = func() (string, bool) { return repoA, true }
	})
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	tr.ClickKey("rl-open-repo")
	waitUI(t, tr, func() bool { return m.InFlight() == 0 && m.RepoPathSig.Peek() == repoA }, "async OpenRepo")

	m.OpenNewBranchDialog("")
	m.NewBranchNameSig.Set("feature/tester-waitfor")
	tr.Pump()
	tr.ClickKey("rl-new-branch-submit")
	waitUI(t, tr, func() bool { return !m.NewBranchOpenSig.Peek() && m.InFlight() == 0 }, "SubmitNewBranch via Tester")
	assertNoDiagnostics(t, tr)
}

func TestSetThemeModeNormalizeAndPersist(t *testing.T) {
	var modes []string
	m := newTestModel(t, func(c *Config) {
		c.Hooks.ApplyThemeMode = func(mode string) { modes = append(modes, mode) }
	})
	m.SetThemeMode("bogus")
	if m.ThemeModeSig.Peek() != "system" || modes[len(modes)-1] != "system" {
		t.Fatal("invalid theme mode must normalize to system")
	}
	m.SetThemeMode("light")
	if m.ThemeModeSig.Peek() != "light" {
		t.Fatal("light theme mode not applied")
	}
	p, err := prefs.Load(m.PrefsPath())
	if err != nil || p.ThemeMode != "light" {
		t.Fatalf("theme mode not persisted: %+v err=%v", p, err)
	}
}

func TestSettingsViewUpdaterAndThemePersistence(t *testing.T) {
	var appliedThemes []string
	m := newTestModel(t, func(c *Config) {
		c.Hooks.ApplyThemeMode = func(mode string) { appliedThemes = append(appliedThemes, mode) }
	})
	tr := ui.NewTester(m.SettingsView(), 960, 1800)
	defer tr.Engine().Close()
	defer m.Close()

	validURL := "https://example.com/appcast.xml"
	validPub := strings.Repeat("ab", 32)
	m.AppcastURLSig.Set(validURL)
	m.PublicKeyHexSig.Set(validPub)
	m.ThemeModeSig.Set("dark")
	tr.Pump()
	if !tr.ClickKey("rl-set-save") {
		t.Fatal("rl-set-save not clickable")
	}
	tr.Pump()
	if !m.UpdaterService().Available() {
		t.Fatalf("expected available updater after valid save, err=%s", m.settingsErrSig.Peek())
	}
	p1, err := prefs.Load(m.PrefsPath())
	if err != nil || p1.AppcastURL != validURL || p1.UpdaterPublicKeyHex != validPub || p1.ThemeMode != "dark" {
		t.Fatalf("persisted prefs mismatch: %+v err=%v", p1, err)
	}
	if len(appliedThemes) == 0 || appliedThemes[len(appliedThemes)-1] != "dark" {
		t.Fatalf("ApplyThemeMode not invoked: %v", appliedThemes)
	}
	if !tr.HasText("设置已保存") {
		t.Fatalf("expected saved confirmation text in SettingsView: %v", tr.Texts())
	}
	oldSvc := m.UpdaterService()

	m.PublicKeyHexSig.Set("not-valid-hex")
	tr.Pump()
	tr.ClickKey("rl-set-save")
	tr.Pump()
	if m.settingsErrSig.Peek() == "" {
		t.Fatal("invalid pubkey must set settingsErrSig")
	}
	if m.UpdaterService() != oldSvc {
		t.Fatal("invalid updater settings must not replace active service")
	}
	p2, _ := prefs.Load(m.PrefsPath())
	if p2.UpdaterPublicKeyHex != validPub {
		t.Fatalf("invalid pubkey overwrote persisted prefs: %q", p2.UpdaterPublicKeyHex)
	}

	m.AppcastURLSig.Set("")
	m.PublicKeyHexSig.Set(validPub)
	tr.Pump()
	tr.ClickKey("rl-set-save")
	tr.Pump()
	if m.UpdaterService().Available() {
		t.Fatal("empty AppcastURL must yield Available()==false")
	}
	p3, err := prefs.Load(m.PrefsPath())
	if err != nil || p3.AppcastURL != "" {
		t.Fatalf("cleared AppcastURL not persisted: %+v err=%v", p3, err)
	}

	m2, err := NewModel(Config{ConfigDir: m.configDir})
	if err != nil {
		t.Fatal(err)
	}
	defer m2.Close()
	if m2.AppcastURLSig.Peek() != "" || m2.ThemeModeSig.Peek() != "dark" {
		t.Fatalf("reloaded model signals mismatch: appcast=%q theme=%q", m2.AppcastURLSig.Peek(), m2.ThemeModeSig.Peek())
	}
	assertNoDiagnostics(t, tr)
}

func TestUpdaterDialogUnconfiguredAndReconfigure(t *testing.T) {
	m := newTestModel(t, nil)
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	m.OpenUpdateDialog()
	tr.Pump()
	if !m.UpdateDialogOpenSig.Peek() || m.UpdaterService().Available() {
		t.Fatal("expected update dialog open with unavailable service")
	}
	if !tr.HasTextContaining("未配置 Appcast 地址或 Ed25519 公钥") {
		t.Fatalf("unavailable reason not shown in Update dialog: %v", tr.Texts())
	}
	tr.ClickKey("rl-update-close")
	if m.UpdateDialogOpenSig.Peek() {
		t.Fatal("update close button did not close dialog")
	}

	m.StartUpdateCheck()
	tr.Pump()
	if !m.UpdateDialogOpenSig.Peek() || m.Toaster().Count() == 0 {
		t.Fatal("StartUpdateCheck on unconfigured service should open dialog and Toast")
	}

	s1 := m.UpdaterService()
	gen1 := m.serviceGenSig.Peek()
	m.AppcastURLSig.Set("http://insecure.example.com/appcast.xml")
	m.PublicKeyHexSig.Set(strings.Repeat("01", 32))
	if err := m.ApplyUpdaterSettings(); err == nil {
		t.Fatal("non-HTTPS Appcast URL must be rejected")
	}
	if m.UpdaterService() != s1 || m.serviceGenSig.Peek() != gen1 {
		t.Fatal("failed ApplyUpdaterSettings must keep old service and generation")
	}

	m.AppcastURLSig.Set("https://example.com/appcast.xml")
	m.PublicKeyHexSig.Set(strings.Repeat("01", 32))
	if err := m.ApplyUpdaterSettings(); err != nil {
		t.Fatalf("valid ApplyUpdaterSettings failed: %v", err)
	}
	if !m.UpdaterService().Available() || m.serviceGenSig.Peek() == gen1 {
		t.Fatal("valid ApplyUpdaterSettings must swap service and bump generation")
	}
	tr.Pump()
	// serviceGenSig change must refresh reactive Text(m.updStatusText) in place.
	if !tr.HasTextContaining("尚未检查更新") {
		t.Fatalf("updater status text did not reactively update after service rebuild: %v", tr.Texts())
	}
	_ = updsvc.ProgressPercent(0.5)
	assertNoDiagnostics(t, tr)
}

func TestMainViewDiagnosticsAcrossTabsDialogsAndClose(t *testing.T) {
	repoA := makeRepoA(t)
	m := newTestModel(t, nil)
	if err := m.OpenRepoSync(context.Background(), repoA); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()

	for _, tab := range []string{"概览", "Diff", "文件", "工作区"} {
		m.detailTabSig.Set(tab)
		tr.Pump()
		waitUI(t, tr, func() bool { return m.InFlight() == 0 }, "idle on tab "+tab)
	}
	m.detailTabSig.Set("工作区")
	tr.Pump()
	tr.ClickKey("rl-status-refresh")
	waitUI(t, tr, func() bool { return m.InFlight() == 0 }, "status refresh idle")

	tr.ClickKey("rl-tree-expand")
	tr.ClickKey("rl-tree-collapse")
	m.detailTabSig.Set("概览")
	tr.Pump()

	m.AboutOpenSig.Set(true)
	tr.Pump()
	tr.Press("Escape")
	tr.Pump()
	m.ShortcutsOpenSig.Set(true)
	tr.Pump()
	tr.ClickKey("ui-dialog-close")
	tr.Pump()
	m.OpenNewBranchDialog("")
	tr.Pump()
	tr.ClickKey("rl-new-branch-cancel")
	tr.Pump()

	m.OpenRepoAsync(repoA)
	m.Close()
	deadline := time.Now().Add(10 * time.Second)
	for m.InFlight() > 0 && time.Now().Before(deadline) {
		tr.Pump()
		time.Sleep(5 * time.Millisecond)
	}
	m.Close()
	if m.InFlight() != 0 {
		t.Fatalf("InFlight did not converge to 0 after Close: %d", m.InFlight())
	}
	assertNoDiagnostics(t, tr)
}
