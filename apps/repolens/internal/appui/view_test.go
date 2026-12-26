package appui

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/amuluze/kite/apps/repolens/internal/gitsvc"
	"github.com/amuluze/kite/apps/repolens/internal/prefs"
	"github.com/amuluze/kite/apps/repolens/internal/updsvc"
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/update"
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

func promptButtonEnabled(tr *ui.Tester, label string) (enabled, found bool) {
	nodes := tr.FindAX(ui.AXRoleButton, label)
	if len(nodes) == 0 {
		return false, false
	}
	return nodes[0].Enabled, true
}

func sceneTextOp(scene ui.Scene, text string) (ui.Op, bool) {
	for _, op := range scene.Ops {
		if op.Kind == ui.OpText || op.Kind == ui.OpTextMono {
			if op.Text == text {
				return op, true
			}
		}
	}
	return ui.Op{}, false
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
	if got := diffForeground('+'); got != ui.ThemeSuccess {
		t.Fatalf("diffForeground('+') = %v, want ui.ThemeSuccess", got)
	}
	scene := tr.Scene()
	addedOp, ok := sceneTextOp(scene, "beta-line-新增内容")
	if !ok || addedOp.Kind != ui.OpTextMono || addedOp.Color != ui.Hex("#1a7f37") {
		t.Fatalf("added diff text op = %+v (found=%v), want OpTextMono with light ThemeSuccess #1a7f37", addedOp, ok)
	}
	monoLineNum, monoOtherText := false, false
	for _, op := range scene.Ops {
		if op.Kind != ui.OpTextMono || op.Text == "beta-line-新增内容" || op.Text == "" {
			continue
		}
		if op.Color == ui.DefaultTheme.Muted {
			monoLineNum = true
		}
		monoOtherText = true
	}
	if !monoLineNum || !monoOtherText {
		t.Fatalf("diff line numbers/other rows must render as OpTextMono (lineNum=%v other=%v)", monoLineNum, monoOtherText)
	}
	tr.Engine().SetTheme(ui.DarkTheme)
	tr.Pump()
	darkOp, ok := sceneTextOp(tr.Scene(), "beta-line-新增内容")
	if !ok || darkOp.Kind != ui.OpTextMono || darkOp.Color != ui.Hex("#3fb950") {
		t.Fatalf("dark added diff text op = %+v (found=%v), want OpTextMono with dark ThemeSuccess #3fb950", darkOp, ok)
	}
	tr.Engine().SetTheme(ui.DefaultTheme)
	tr.Pump()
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
	if m.SinceDateSig.Peek() != "" || m.sinceFilterAppliedSig.Peek() != "" || m.authorInputSig.Peek() != "" {
		t.Fatalf("clear must reset author and since inputs/applied: since=%q applied=%q author=%q", m.SinceDateSig.Peek(), m.sinceFilterAppliedSig.Peek(), m.authorInputSig.Peek())
	}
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
	tr.Pump()
	if !tr.HasText("system 跟随系统 / light 浅色 / dark 深色") {
		t.Fatalf("theme help text missing from SettingsView: %v", tr.Texts())
	}
	if tr.FindKey("rl-set-theme") == nil {
		t.Fatal("theme RadioGroup key missing")
	}
	if !tr.ClickText("light") {
		t.Fatalf("light radio option not clickable: %v", tr.Texts())
	}
	tr.Pump()
	if m.ThemeModeSig.Peek() != "light" {
		t.Fatalf("RadioGroup click did not select light: %q", m.ThemeModeSig.Peek())
	}
	if !tr.ClickKey("rl-set-save") {
		t.Fatal("rl-set-save not clickable")
	}
	tr.Pump()
	if !m.UpdaterService().Available() {
		t.Fatalf("expected available updater after valid save, err=%s", m.settingsErrSig.Peek())
	}
	p0, err := prefs.Load(m.PrefsPath())
	if err != nil || p0.AppcastURL != validURL || p0.UpdaterPublicKeyHex != validPub || p0.ThemeMode != "light" {
		t.Fatalf("persisted prefs mismatch: %+v err=%v", p0, err)
	}
	if len(appliedThemes) == 0 || appliedThemes[len(appliedThemes)-1] != "light" {
		t.Fatalf("ApplyThemeMode not invoked for light: %v", appliedThemes)
	}
	if !tr.HasText("设置已保存") {
		t.Fatalf("expected saved confirmation text in SettingsView: %v", tr.Texts())
	}
	if !tr.ClickText("dark") {
		t.Fatalf("dark radio option not clickable: %v", tr.Texts())
	}
	tr.Pump()
	if m.ThemeModeSig.Peek() != "dark" {
		t.Fatalf("RadioGroup click did not select dark: %q", m.ThemeModeSig.Peek())
	}
	if !tr.ClickKey("rl-set-save") {
		t.Fatal("rl-set-save not clickable after dark selection")
	}
	tr.Pump()
	p1, err := prefs.Load(m.PrefsPath())
	if err != nil || p1.AppcastURL != validURL || p1.UpdaterPublicKeyHex != validPub || p1.ThemeMode != "dark" {
		t.Fatalf("persisted prefs mismatch: %+v err=%v", p1, err)
	}
	if len(appliedThemes) == 0 || appliedThemes[len(appliedThemes)-1] != "dark" {
		t.Fatalf("ApplyThemeMode not invoked for dark: %v", appliedThemes)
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
	settingsCalls := 0
	m := newTestModel(t, func(c *Config) {
		c.Hooks.OpenSettingsWindow = func() { settingsCalls++ }
	})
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
	if tr.FindKey("rl-update-open-settings") == nil || tr.FindKey("rl-update-check") != nil {
		t.Fatal("unavailable update dialog should show open-settings button and no prompt actions")
	}
	if !tr.ClickKey("rl-update-open-settings") || settingsCalls != 1 {
		t.Fatalf("rl-update-open-settings failed: settingsCalls=%d", settingsCalls)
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
	// serviceGenSig change must refresh the embedded UpdatePromptView content.
	if !tr.HasTextContaining("尚未检查更新") {
		t.Fatalf("updater status text did not reactively update after service rebuild: %v", tr.Texts())
	}
	if tr.FindKey("rl-update-check") == nil || tr.FindKey("rl-update-open-settings") != nil {
		t.Fatalf("available update prompt not mounted after valid reconfigure: %v", tr.Texts())
	}
	if !tr.ClickKey("rl-update-settings") || settingsCalls != 2 {
		t.Fatalf("rl-update-settings failed: settingsCalls=%d", settingsCalls)
	}
	_ = updsvc.ProgressPercent(0.5)
	assertNoDiagnostics(t, tr)
}

func TestSinceDateFilterAutoApplyInvalidAndClear(t *testing.T) {
	repo := makeDatedRepo(t)
	stateChanges := 0
	m := newTestModel(t, func(c *Config) {
		c.Hooks.OnStateChanged = func() { stateChanges++ }
	})
	if err := m.OpenRepoSync(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	if len(m.CommitsSig.Peek()) != 3 {
		t.Fatalf("dated repo should load 3 commits, got %d", len(m.CommitsSig.Peek()))
	}
	if !tr.ClickKey("rl-since-date") {
		t.Fatal("rl-since-date not clickable")
	}
	tr.Type("2025-02-15")
	waitUI(t, tr, func() bool {
		cs := m.CommitsSig.Peek()
		return m.InFlight() == 0 && len(cs) == 1 && cs[0].Subject == "Mar commit"
	}, "valid since date auto-applied")
	if m.SinceDateSig.Peek() != "2025-02-15" || m.sinceFilterAppliedSig.Peek() != "2025-02-15" {
		t.Fatalf("since signals mismatch: raw=%q applied=%q", m.SinceDateSig.Peek(), m.sinceFilterAppliedSig.Peek())
	}
	if p := m.SnapshotPrefs(); p.SinceDate != "2025-02-15" {
		t.Fatalf("SnapshotPrefs SinceDate = %q", p.SinceDate)
	}

	// Clear button resets date filter and restores all commits.
	if !tr.ClickKey("rl-author-clear") {
		t.Fatal("rl-author-clear not clickable")
	}
	waitUI(t, tr, func() bool { return m.InFlight() == 0 && len(m.CommitsSig.Peek()) == 3 }, "clear restores all dated commits")
	if m.SinceDateSig.Peek() != "" || m.sinceFilterAppliedSig.Peek() != "" {
		t.Fatalf("clear did not reset since filter: raw=%q applied=%q", m.SinceDateSig.Peek(), m.sinceFilterAppliedSig.Peek())
	}

	// Invalid calendar date shows inline DateInput error without loading or
	// changing the list.
	tr.Pump()
	if !tr.ClickKey("rl-since-date") {
		t.Fatal("rl-since-date not clickable after clear")
	}
	beforeChanges := stateChanges
	tr.Type("2025-02-30")
	tr.Pump()
	if m.SinceDateSig.Peek() != "2025-02-30" {
		t.Fatalf("invalid date not kept in input signal: %q", m.SinceDateSig.Peek())
	}
	if !tr.HasText("日期格式应为 YYYY-MM-DD") {
		t.Fatalf("inline DateInput error missing: %v", tr.Texts())
	}
	if m.sinceFilterAppliedSig.Peek() != "" || m.InFlight() != 0 || len(m.CommitsSig.Peek()) != 3 {
		t.Fatalf("invalid date triggered load/filter: applied=%q inFlight=%d commits=%d", m.sinceFilterAppliedSig.Peek(), m.InFlight(), len(m.CommitsSig.Peek()))
	}
	if stateChanges != beforeChanges {
		t.Fatalf("invalid date changed model state (%d -> %d)", beforeChanges, stateChanges)
	}
	if !tr.ClickKey("rl-author-clear") {
		t.Fatal("rl-author-clear not clickable from invalid date")
	}
	waitUI(t, tr, func() bool { return m.InFlight() == 0 && len(m.CommitsSig.Peek()) == 3 }, "clear invalid date")
	if m.SinceDateSig.Peek() != "" || tr.HasText("日期格式应为 YYYY-MM-DD") {
		t.Fatalf("invalid date error not cleared: raw=%q texts=%v", m.SinceDateSig.Peek(), tr.Texts())
	}

	// Author submit applies the current author together with a valid since date.
	if !tr.ClickKey("rl-author-filter") {
		t.Fatal("rl-author-filter not clickable")
	}
	tr.Type("Alice")
	if !tr.ClickKey("rl-since-date") {
		t.Fatal("rl-since-date not clickable for combined filter")
	}
	tr.Type("2025-02-01")
	waitUI(t, tr, func() bool {
		cs := m.CommitsSig.Peek()
		return m.InFlight() == 0 && len(cs) == 2 && cs[0].Subject == "Mar commit" && cs[1].Subject == "Feb commit"
	}, "since-only filter before author submit")
	if !tr.ClickKey("rl-author-filter") {
		t.Fatal("rl-author-filter not clickable after date entry")
	}
	tr.Press("Enter")
	waitUI(t, tr, func() bool {
		cs := m.CommitsSig.Peek()
		return m.InFlight() == 0 && len(cs) == 1 && cs[0].Subject == "Feb commit"
	}, "author+since Enter filter")
	if m.authorFilterAppliedSig.Peek() != "Alice" || m.sinceFilterAppliedSig.Peek() != "2025-02-01" {
		t.Fatalf("applied filters mismatch: author=%q since=%q", m.authorFilterAppliedSig.Peek(), m.sinceFilterAppliedSig.Peek())
	}
	if !tr.ClickKey("rl-author-clear") {
		t.Fatal("rl-author-clear not clickable after combined filter")
	}
	waitUI(t, tr, func() bool { return m.InFlight() == 0 && len(m.CommitsSig.Peek()) == 3 }, "final clear restores all")
	assertNoDiagnostics(t, tr)
}

func TestCommitTableColumnResizeDrag(t *testing.T) {
	repoA := makeRepoA(t)
	m := newTestModel(t, nil)
	if err := m.OpenRepoSync(context.Background(), repoA); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()
	tr.Pump()

	sceneBefore := tr.Scene()
	subjectBefore, ok1 := sceneTextOp(sceneBefore, "提交说明")
	authorBefore, ok2 := sceneTextOp(sceneBefore, "作者")
	hashBefore, ok3 := sceneTextOp(sceneBefore, "短哈希")
	bobBefore, ok4 := sceneTextOp(sceneBefore, "Bob")
	aliceBefore, ok5 := sceneTextOp(sceneBefore, "Alice")
	initialBefore, ok6 := sceneTextOp(sceneBefore, "初始提交")
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 {
		t.Fatalf("commit table texts missing before drag: %v", tr.Texts())
	}
	if bobBefore.Y >= aliceBefore.Y {
		t.Fatalf("expected Bob row above Alice row before drag: bob=%+v alice=%+v", bobBefore, aliceBefore)
	}

	tbl := tr.FindKey("rl-commit-table")
	if tbl == nil {
		t.Fatal("rl-commit-table key missing")
	}
	tb := tbl.Bounds()
	if tb.W <= 0 {
		t.Fatalf("table bounds invalid: %+v", tb)
	}
	boundary := tb.X + tb.W*(5.0/8.4)
	y := tb.Y + 14 // header row is 28pt high by default theme metrics
	// Drag the first boundary left so the first column shrinks and the second
	// grows while both stay within their configured minimum widths.
	const dx = -60.0
	tr.Drag(boundary, y, boundary+dx, y)

	sceneAfter := tr.Scene()
	subjectAfter, _ := sceneTextOp(sceneAfter, "提交说明")
	authorAfter, _ := sceneTextOp(sceneAfter, "作者")
	hashAfter, _ := sceneTextOp(sceneAfter, "短哈希")
	bobAfter, _ := sceneTextOp(sceneAfter, "Bob")
	aliceAfter, _ := sceneTextOp(sceneAfter, "Alice")
	initialAfter, _ := sceneTextOp(sceneAfter, "初始提交")
	if diff := subjectAfter.X - subjectBefore.X; diff < -0.5 || diff > 0.5 {
		t.Fatalf("first column title X changed by %v after resizing second boundary", diff)
	}
	if got := authorAfter.X - authorBefore.X; got < dx-1.5 || got > dx+1.5 {
		t.Fatalf("author header title X shift = %v, want ~%v", got, dx)
	}
	if diff := hashAfter.X - hashBefore.X; diff < -0.5 || diff > 0.5 {
		t.Fatalf("third column title X changed by %v after resizing first boundary", diff)
	}
	if got := bobAfter.X - bobBefore.X; got < dx-2 || got > dx+2 {
		t.Fatalf("author cell text X shift = %v, want ~%v", got, dx)
	}
	if diff := aliceAfter.X - aliceBefore.X; diff < dx-2 || diff > dx+2 {
		t.Fatalf("second author cell text X shift = %v, want ~%v", diff, dx)
	}
	if diff := initialAfter.X - initialBefore.X; diff < -1.5 || diff > 1.5 {
		t.Fatalf("first-column cell text X changed by %v during second-column resize", diff)
	}
	if bobAfter.Y >= aliceAfter.Y {
		t.Fatalf("column resize reordered rows: bob=%+v alice=%+v", bobAfter, aliceAfter)
	}
	assertNoDiagnostics(t, tr)
}

func TestCleanupBranchesMultiSelectConfirmAndDelete(t *testing.T) {
	repo := makeCleanupRepo(t, false)
	m := newTestModel(t, nil)
	if err := m.OpenRepoSync(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	roots := m.cleanupBranchRoots()
	names := make([]string, len(roots))
	for i, r := range roots {
		names[i] = r.RefName
	}
	if !slices.Equal(names, []string{"merged-one", "merged-two"}) {
		t.Fatalf("cleanup roots = %v, want [merged-one merged-two] (current main excluded)", names)
	}

	if !tr.ClickKey("rl-cleanup-open") {
		t.Fatal("rl-cleanup-open not clickable")
	}
	tr.Pump()
	if !m.CleanupOpenSig.Peek() || m.CleanupConfirmOpenSig.Peek() {
		t.Fatalf("cleanup dialog state wrong: open=%v confirm=%v", m.CleanupOpenSig.Peek(), m.CleanupConfirmOpenSig.Peek())
	}
	if !tr.HasText("已选 0 个分支") {
		t.Fatalf("initial selection count text missing: %v", tr.Texts())
	}
	if enabled, found := promptButtonEnabled(tr, "删除所选…"); !found || enabled {
		t.Fatalf("delete button should be disabled with no selection: found=%v enabled=%v", found, enabled)
	}
	tree := tr.FindKey("rl-cleanup-tree")
	if tree == nil {
		t.Fatal("rl-cleanup-tree missing")
	}
	b := tree.Bounds()
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("cleanup tree bounds invalid: %+v", b)
	}
	x := b.X + b.W/2
	tr.Click(x, b.Y+14)
	tr.Pump()
	if got := m.CleanupSelectedSig.Peek(); !slices.Equal(got, []string{"merged-one"}) {
		t.Fatalf("plain click selection = %v, want [merged-one]", got)
	}
	if !tr.HasText("已选 1 个分支") {
		t.Fatalf("selection count did not update to 1: %v", tr.Texts())
	}
	tr.ClickWithMods(x, b.Y+28+14, ui.ModCmd)
	tr.Pump()
	if got := m.CleanupSelectedSig.Peek(); !slices.Equal(got, []string{"merged-one", "merged-two"}) {
		t.Fatalf("cmd click multi-selection = %v", got)
	}
	if !tr.HasText("已选 2 个分支") {
		t.Fatalf("selection count did not update to 2: %v", tr.Texts())
	}
	if enabled, found := promptButtonEnabled(tr, "删除所选…"); !found || !enabled {
		t.Fatalf("delete button should enable with selection: found=%v enabled=%v", found, enabled)
	}

	// Context menu MenuActionCopy on TreeMulti copies the selected branch labels.
	cb := &fakeClipboard{}
	tr.Engine().SetClipboard(cb)
	menuItems := tr.Engine().ContextMenuAt(x, b.Y+14)
	if len(menuItems) != 1 || menuItems[0].Title != "复制选中分支名" || menuItems[0].Action != ui.MenuActionCopy {
		t.Fatalf("cleanup tree context menu items = %+v, want MenuActionCopy item", menuItems)
	}
	if !tr.Engine().CanPerformMenuAction(ui.MenuActionCopy) || !tr.Engine().PerformMenuAction(ui.MenuActionCopy) {
		t.Fatal("MenuActionCopy should route on focused TreeMulti with selected branches")
	}
	if cb.text != "merged-one\nmerged-two" {
		t.Fatalf("copied branch labels = %q, want %q", cb.text, "merged-one\nmerged-two")
	}

	if !tr.ClickKey("rl-cleanup-delete") {
		t.Fatal("rl-cleanup-delete not clickable")
	}
	tr.Pump()
	if !m.CleanupConfirmOpenSig.Peek() || !m.CleanupOpenSig.Peek() {
		t.Fatalf("confirm dialog state wrong: confirm=%v open=%v", m.CleanupConfirmOpenSig.Peek(), m.CleanupOpenSig.Peek())
	}
	if !tr.HasTextContaining("将删除以下 2 个本地分支") || !tr.HasTextContaining("merged-two") {
		t.Fatalf("confirm dialog summary missing: %v", tr.Texts())
	}
	tr.Press("Escape")
	tr.Pump()
	if m.CleanupConfirmOpenSig.Peek() || !m.CleanupOpenSig.Peek() {
		t.Fatalf("Escape should close only the top confirmation: confirm=%v open=%v", m.CleanupConfirmOpenSig.Peek(), m.CleanupOpenSig.Peek())
	}
	if got := m.CleanupSelectedSig.Peek(); !slices.Equal(got, []string{"merged-one", "merged-two"}) {
		t.Fatalf("Escape cleared selection: %v", got)
	}

	if !tr.ClickKey("rl-cleanup-delete") {
		t.Fatal("rl-cleanup-delete not clickable after Escape")
	}
	tr.Pump()
	if !tr.ClickKey("rl-cleanup-confirm-cancel") {
		t.Fatal("rl-cleanup-confirm-cancel not clickable")
	}
	tr.Pump()
	if m.CleanupConfirmOpenSig.Peek() || !m.CleanupOpenSig.Peek() {
		t.Fatalf("confirm cancel wrong: confirm=%v open=%v", m.CleanupConfirmOpenSig.Peek(), m.CleanupOpenSig.Peek())
	}

	if !tr.ClickKey("rl-cleanup-delete") {
		t.Fatal("rl-cleanup-delete not clickable before confirm")
	}
	tr.Pump()
	if !tr.ClickKey("rl-cleanup-confirm") {
		t.Fatal("rl-cleanup-confirm not clickable")
	}
	waitUI(t, tr, func() bool {
		return m.InFlight() == 0 && !m.CleanupOpenSig.Peek() && !m.CleanupConfirmOpenSig.Peek()
	}, "cleanup branches finish")
	if len(m.CleanupSelectedSig.Peek()) != 0 {
		t.Fatalf("selection not cleared after cleanup: %v", m.CleanupSelectedSig.Peek())
	}
	branchList := runGit(t, repo, "branch", "--format=%(refname:short)")
	lines := strings.Fields(branchList)
	if !slices.Contains(lines, "main") || slices.Contains(lines, "merged-one") || slices.Contains(lines, "merged-two") {
		t.Fatalf("git branch list after cleanup = %v", lines)
	}
	for _, b := range m.branchesSig.Peek() {
		if b.Kind == "local" && (b.Name == "merged-one" || b.Name == "merged-two") {
			t.Fatalf("branchesSig still has deleted branch: %+v", m.branchesSig.Peek())
		}
	}
	if m.Toaster().Count() == 0 || !tr.HasTextContaining("已删除 2 个本地分支") {
		t.Fatalf("cleanup success toast missing: count=%d texts=%v", m.Toaster().Count(), tr.Texts())
	}
	if len(m.cleanupBranchRoots()) != 0 {
		t.Fatalf("cleanup roots should be empty after deleting all selectable branches: %v", m.cleanupBranchRoots())
	}

	if !tr.ClickKey("rl-cleanup-open") {
		t.Fatal("rl-cleanup-open not clickable after cleanup")
	}
	tr.Pump()
	tr.Press("Escape")
	tr.Pump()
	if m.CleanupOpenSig.Peek() {
		t.Fatal("Escape did not close cleanup dialog")
	}
	assertNoDiagnostics(t, tr)
}

func TestCleanupBranchesReportsPartialFailure(t *testing.T) {
	repo := makeCleanupRepo(t, true)
	m := newTestModel(t, nil)
	if err := m.OpenRepoSync(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	roots := m.cleanupBranchRoots()
	names := make([]string, len(roots))
	for i, r := range roots {
		names[i] = r.RefName
	}
	if !slices.Equal(names, []string{"merged-one", "merged-two", "unmerged-one"}) {
		t.Fatalf("cleanup roots = %v", names)
	}
	if !tr.ClickKey("rl-cleanup-open") {
		t.Fatal("rl-cleanup-open not clickable")
	}
	tr.Pump()
	tree := tr.FindKey("rl-cleanup-tree")
	b := tree.Bounds()
	x := b.X + b.W/2
	tr.Click(x, b.Y+14)                         // merged-one
	tr.ClickWithMods(x, b.Y+2*28+14, ui.ModCmd) // unmerged-one
	tr.Pump()
	if got := m.CleanupSelectedSig.Peek(); !slices.Equal(got, []string{"merged-one", "unmerged-one"}) {
		t.Fatalf("selection = %v", got)
	}
	tr.ClickKey("rl-cleanup-delete")
	tr.Pump()
	if !tr.ClickKey("rl-cleanup-confirm") {
		t.Fatal("rl-cleanup-confirm not clickable")
	}
	waitUI(t, tr, func() bool {
		return m.InFlight() == 0 && !m.CleanupOpenSig.Peek() && !m.CleanupConfirmOpenSig.Peek()
	}, "partial cleanup finish")
	branchList := strings.Fields(runGit(t, repo, "branch", "--format=%(refname:short)"))
	if slices.Contains(branchList, "merged-one") {
		t.Fatalf("merged-one should be deleted: %v", branchList)
	}
	if !slices.Contains(branchList, "unmerged-one") || !slices.Contains(branchList, "merged-two") {
		t.Fatalf("remaining branches wrong: %v", branchList)
	}
	if !tr.HasTextContaining("失败 1 个") || !tr.HasTextContaining("not fully merged") {
		t.Fatalf("failure summary toast missing: %v", tr.Texts())
	}
	assertNoDiagnostics(t, tr)
}

func TestUpdatePromptDialogStatesButtonsAndInstallError(t *testing.T) {
	settingsCalls := 0
	m := newTestModel(t, func(c *Config) {
		c.AppcastURL = "https://example.com/appcast.xml"
		c.PublicKeyHex = strings.Repeat("01", 32)
		c.Hooks.OpenSettingsWindow = func() { settingsCalls++ }
	})
	if !m.UpdaterService().Available() {
		t.Fatal("expected available updater from config")
	}
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	defer m.Close()

	m.UpdateDialogOpenSig.Set(true)
	tr.Pump()
	for _, key := range []string{"rl-update-status", "rl-update-version", "rl-update-progress", "rl-update-check", "rl-update-download", "rl-update-install", "rl-update-cancel", "rl-update-settings", "rl-update-close"} {
		if tr.FindKey(key) == nil {
			t.Fatalf("update prompt key %q missing: %v", key, tr.Texts())
		}
	}
	if tr.FindKey("rl-update-error") != nil {
		t.Fatal("error node should be hidden in idle state")
	}
	if !tr.HasText("尚未检查更新") || !tr.HasText("当前版本 1.2.3-test") || !tr.HasText("0%") {
		t.Fatalf("idle update prompt texts wrong: %v", tr.Texts())
	}
	assertButtons := func(stage string, check, download, install bool) {
		t.Helper()
		checks := []struct {
			label string
			want  bool
		}{
			{"检查更新", check},
			{"下载更新", download},
			{"重启并安装", install},
			{"取消", true},
			{"打开设置", true},
		}
		for _, c := range checks {
			enabled, found := promptButtonEnabled(tr, c.label)
			if !found {
				t.Fatalf("%s: button %q not found in AX snapshot", stage, c.label)
			}
			if enabled != c.want {
				t.Fatalf("%s: button %q enabled=%v, want %v", stage, c.label, enabled, c.want)
			}
		}
	}
	assertButtons("idle", true, false, false)

	if !tr.ClickKey("rl-update-settings") || settingsCalls != 1 {
		t.Fatalf("rl-update-settings click failed: calls=%d", settingsCalls)
	}

	ms := m.UpdaterService().Model()
	ms.State.Set(update.StateAvailable)
	ms.Version.Set("9.9.9")
	ms.Progress.Set(0.42)
	tr.Pump()
	if !tr.HasText("发现新版本 9.9.9") || !tr.HasText("当前版本 1.2.3-test · 目标版本 9.9.9") || !tr.HasText("42%") {
		t.Fatalf("available state texts wrong: %v", tr.Texts())
	}
	assertButtons("available", true, true, false)

	ms.State.Set(update.StateReady)
	ms.Progress.Set(1)
	tr.Pump()
	if !tr.HasText("更新已就绪，重启后生效") || !tr.HasText("100%") {
		t.Fatalf("ready state texts wrong: %v", tr.Texts())
	}
	assertButtons("ready", false, false, true)

	if !tr.ClickKey("rl-update-install") {
		t.Fatal("rl-update-install not clickable")
	}
	tr.Pump()
	errorNode := tr.FindKey("rl-update-error")
	if errorNode == nil || !tr.HasTextContaining("no verified download ready to install") {
		t.Fatalf("OnInstall failure not displayed: node=%v texts=%v", errorNode != nil, tr.Texts())
	}

	ms.State.Set(update.StateError)
	ms.ErrorMessage.Set("boom")
	tr.Pump()
	if !tr.HasText("更新检查或下载失败") || !tr.HasText("boom") {
		t.Fatalf("error state texts wrong: %v", tr.Texts())
	}
	assertButtons("error", true, false, false)

	if !tr.ClickKey("rl-update-cancel") {
		t.Fatal("rl-update-cancel not clickable")
	}

	// Replacing an available service must rebuild the embedded prompt with the
	// new model rather than keeping the previous model's state.
	m.PublicKeyHexSig.Set(strings.Repeat("02", 32))
	if err := m.ApplyUpdaterSettings(); err != nil {
		t.Fatalf("ApplyUpdaterSettings failed: %v", err)
	}
	tr.Pump()
	if !tr.HasText("尚未检查更新") || tr.HasTextContaining("目标版本 9.9.9") {
		t.Fatalf("prompt did not rebuild for replaced service: %v", tr.Texts())
	}
	if tr.FindKey("rl-update-error") != nil {
		t.Fatal("rebuilt prompt should clear stale error")
	}
	assertButtons("replaced idle", true, false, false)

	if !tr.ClickKey("rl-update-close") || m.UpdateDialogOpenSig.Peek() {
		t.Fatal("rl-update-close did not close update dialog")
	}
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
	if tr.ClickKey("rl-cleanup-open") {
		tr.Pump()
		tr.Press("Escape")
		tr.Pump()
		if m.CleanupOpenSig.Peek() {
			t.Fatal("cleanup dialog did not close on Escape")
		}
	}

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
