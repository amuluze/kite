package appui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/amuluze/kite/apps/repolens/internal/gitsvc"
	"github.com/amuluze/kite/apps/repolens/internal/prefs"
	"github.com/amuluze/kite/ui"
)

type repoSnapshot struct {
	repo      *gitsvc.Repo
	root      string
	name      string
	head      string
	branches  []gitsvc.Branch
	status    gitsvc.WorktreeStatus
	commits   []gitsvc.Commit
	originURL string
	ref       string
	limit     int
}

// collectSnapshot runs independent read-only git queries concurrently so
// opening/refreshing a repo completes in one parallel round of git processes
// instead of 5-6 serialized process spawns. Safe to call from a worker goroutine.
func (m *Model) collectSnapshot(ctx context.Context, rp *gitsvc.Repo, ref string, limit, skip int, author, since string, includeRemote bool) (repoSnapshot, error) {
	if ref == "" {
		ref = "HEAD"
	}
	snap := repoSnapshot{repo: rp, root: rp.Root, name: rp.Name, ref: ref, limit: limit}
	var (
		wg          sync.WaitGroup
		head        string
		headErr     error
		branches    []gitsvc.Branch
		branchesErr error
		status      gitsvc.WorktreeStatus
		statusErr   error
		commits     []gitsvc.Commit
		commitsErr  error
		originURL   string
	)
	wg.Add(5)
	go func() {
		defer wg.Done()
		head, headErr = rp.HeadBranch(ctx)
	}()
	go func() {
		defer wg.Done()
		branches, branchesErr = rp.Branches(ctx, includeRemote)
	}()
	go func() {
		defer wg.Done()
		status, statusErr = rp.Status(ctx)
	}()
	go func() {
		defer wg.Done()
		commits, commitsErr = rp.Commits(ctx, ref, limit, skip, author, since)
	}()
	go func() {
		defer wg.Done()
		if remotes, err := rp.Remotes(ctx); err == nil {
			originURL = remotes["origin"]
		}
	}()
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return snap, err
	}
	if headErr != nil {
		return snap, headErr
	}
	if branchesErr != nil {
		return snap, branchesErr
	}
	if statusErr != nil {
		return snap, statusErr
	}
	if commitsErr != nil {
		return snap, commitsErr
	}
	snap.head = head
	snap.branches = branches
	snap.status = status
	snap.commits = commits
	snap.originURL = originURL
	return snap, nil
}

func branchOptions(branches []gitsvc.Branch, includeRemote bool) []string {
	opts := make([]string, 0, len(branches))
	seen := make(map[string]bool, len(branches))
	for _, b := range branches {
		if b.Kind == "remote" && !includeRemote {
			continue
		}
		if b.Kind != "local" && b.Kind != "remote" {
			continue
		}
		if b.Name == "" || seen[b.Name] {
			continue
		}
		seen[b.Name] = true
		opts = append(opts, b.Name)
	}
	return opts
}

func worktreeSummary(st gitsvc.WorktreeStatus) string {
	if st.Clean {
		return "工作区干净"
	}
	n := len(st.Unstaged)
	for _, e := range st.Staged {
		found := false
		for _, u := range st.Unstaged {
			if u.Path == e.Path {
				found = true
				break
			}
		}
		if !found {
			n++
		}
	}
	n += len(st.Untracked)
	return fmt.Sprintf("%d 个变更", n)
}

func (m *Model) applySnapshot(snap repoSnapshot, selectBranch string) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.repo = snap.repo
	m.querySeq++
	m.mu.Unlock()

	m.RepoPathSig.Set(snap.root)
	m.RepoErrorSig.Set("")
	m.branchesSig.Set(append([]gitsvc.Branch(nil), snap.branches...))
	m.BranchOptionsSig.Set(branchOptions(snap.branches, m.ShowRemoteBranchesSig.Peek()))
	m.remoteURLSig.Set(snap.originURL)
	activeRef := snap.ref
	if activeRef == "" || activeRef == "HEAD" {
		if snap.head != "" {
			activeRef = snap.head
		} else {
			activeRef = "HEAD"
		}
	}
	if selectBranch == "" || selectBranch == "HEAD" {
		selectBranch = activeRef
	}
	m.activeRefSig.Set(activeRef)
	m.SelectedBranchSig.Set(selectBranch)
	m.WorktreeStatusSig.Set(snap.status)
	m.CommitsSig.Set(append([]gitsvc.Commit{}, snap.commits...))
	m.hasMoreSig.Set(len(snap.commits) >= snap.limit)
	m.mu.Lock()
	m.loadingMore = false
	m.mu.Unlock()

	hash := ""
	if len(snap.commits) > 0 {
		hash = snap.commits[0].Hash
	}
	m.SelectedHashSig.Set(hash)
	m.diffSpecSig.Set(diffSpec{Mode: diffModeCommit})
	m.RepoTitleSig.Set(updateRepoTitle(snap.name, snap.head))
	m.StatusTextSig.Set(fmt.Sprintf("共 %d 条提交 · %s", len(snap.commits), worktreeSummary(snap.status)))
	m.resetCleanupState()
}

func (m *Model) recordRecentRepo(root string) {
	if root == "" {
		return
	}
	m.recentReposSig.Set(prefs.AddRecent(m.recentReposSig.Peek(), root, 10))
	if err := m.SaveSettings(); err != nil {
		m.Notify("保存最近仓库失败: "+err.Error(), ui.ToastWarning)
	}
}

// OpenRepoFromDialog invokes Hooks.OpenDirectoryDialog and opens the chosen path.
func (m *Model) OpenRepoFromDialog() {
	h := m.cfg.Hooks.OpenDirectoryDialog
	if h == nil {
		m.Notify("未配置目录选择面板，可将仓库文件夹拖入窗口打开", ui.ToastInfo)
		return
	}
	path, ok := h()
	if ok && strings.TrimSpace(path) != "" {
		m.OpenRepoAsync(path)
	}
}

// OpenRepoAsync opens path in the background; a newer OpenRepoAsync cancels and
// invalidates any earlier open so late results are dropped.
func (m *Model) OpenRepoAsync(path string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	ctx, gen, ok := m.taskStartFreshRepo()
	if !ok {
		return
	}
	m.querySeqLockBump()
	limit := m.maxCommitsLimit()
	author := m.authorFilterAppliedSig.Peek()
	since := m.sinceFilterAppliedSig.Peek()
	includeRemote := m.ShowRemoteBranchesSig.Peek()
	go func() {
		rp, err := m.runner.Open(ctx, path)
		if err != nil {
			m.postUI(func() {
				m.finishTask(gen, func() {
					m.RepoErrorSig.Set(err.Error())
				})
			})
			return
		}
		snap, err := m.collectSnapshot(ctx, rp, "HEAD", limit, 0, author, since, includeRemote)
		m.postUI(func() {
			m.finishTask(gen, func() {
				if err != nil {
					m.RepoErrorSig.Set(err.Error())
					return
				}
				m.applySnapshot(snap, snap.head)
				m.detailTabSig.Set("概览")
				m.recordRecentRepo(snap.root)
				if m.AutoFetchOnOpenSig.Peek() {
					m.FetchAsync()
				}
			})
		})
	}()
}

func (m *Model) querySeqLockBump() {
	m.mu.Lock()
	m.querySeq++
	m.mu.Unlock()
}

// OpenRepoSync synchronously opens and loads a repository on the calling thread.
// Call on the UI/test thread without a concurrent Pump running other callbacks.
func (m *Model) OpenRepoSync(ctx context.Context, path string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	path = strings.TrimSpace(path)
	if path == "" {
		err := errors.New("仓库路径为空")
		m.RepoErrorSig.Set(err.Error())
		return err
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return context.Canceled
	}
	if m.taskCancel != nil {
		m.taskCancel()
	}
	m.taskCtx, m.taskCancel = context.WithCancel(context.Background())
	m.repoGen++
	gen := m.repoGen
	m.querySeq++
	m.mu.Unlock()

	rp, err := m.runner.Open(ctx, path)
	if err != nil {
		m.RepoErrorSig.Set(err.Error())
		return err
	}
	snap, err := m.collectSnapshot(ctx, rp, "HEAD", m.maxCommitsLimit(), 0, m.authorFilterAppliedSig.Peek(), m.sinceFilterAppliedSig.Peek(), m.ShowRemoteBranchesSig.Peek())
	if err != nil {
		m.RepoErrorSig.Set(err.Error())
		return err
	}
	m.mu.Lock()
	if m.closed || m.repoGen != gen {
		m.mu.Unlock()
		return context.Canceled
	}
	m.mu.Unlock()
	m.applySnapshot(snap, snap.head)
	m.detailTabSig.Set("概览")
	m.recordRecentRepo(snap.root)
	m.notifyStateChanged()
	return nil
}

// CloseRepo cancels background repo tasks and returns to the welcome screen.
func (m *Model) CloseRepo() {
	m.mu.Lock()
	if m.taskCancel != nil {
		m.taskCancel()
	}
	m.taskCtx, m.taskCancel = context.WithCancel(context.Background())
	m.repoGen++
	m.querySeq++
	m.repo = nil
	m.loadingMore = false
	m.mu.Unlock()

	m.RepoPathSig.Set("")
	m.RepoTitleSig.Set(AppName)
	m.RepoErrorSig.Set("")
	m.branchesSig.Set([]gitsvc.Branch{})
	m.BranchOptionsSig.Set([]string{})
	m.SelectedBranchSig.Set("")
	m.activeRefSig.Set("")
	m.CommitsSig.Set([]gitsvc.Commit{})
	m.SelectedHashSig.Set("")
	m.WorktreeStatusSig.Set(gitsvc.WorktreeStatus{Clean: true})
	m.StatusTextSig.Set("未打开仓库")
	m.treeSelectedSig.Set("")
	m.remoteURLSig.Set("")
	m.diffSpecSig.Set(diffSpec{Mode: diffModeCommit})
	m.hasMoreSig.Set(true)
	m.NewBranchOpenSig.Set(false)
	m.CheckoutConfirmOpenSig.Set(false)
	m.CheckoutTargetSig.Set("")
	m.RepoInfoOpenSig.Set(false)
	m.resetCleanupState()
	if err := m.SaveSettings(); err != nil {
		m.Notify("保存偏好失败: "+err.Error(), ui.ToastWarning)
	}
	m.notifyStateChanged()
}

func (m *Model) applyRefresh(snap repoSnapshot, keepHash string) {
	m.branchesSig.Set(append([]gitsvc.Branch(nil), snap.branches...))
	m.BranchOptionsSig.Set(branchOptions(snap.branches, m.ShowRemoteBranchesSig.Peek()))
	m.remoteURLSig.Set(snap.originURL)
	m.WorktreeStatusSig.Set(snap.status)
	m.CommitsSig.Set(append([]gitsvc.Commit{}, snap.commits...))
	m.hasMoreSig.Set(len(snap.commits) >= snap.limit)
	if keepHash == "" {
		if len(snap.commits) > 0 {
			keepHash = snap.commits[0].Hash
		}
	}
	m.SelectedHashSig.Set(keepHash)
	m.RepoTitleSig.Set(updateRepoTitle(snap.name, snap.head))
	m.StatusTextSig.Set(fmt.Sprintf("共 %d 条提交 · %s", len(snap.commits), worktreeSummary(snap.status)))
	m.pruneCleanupSelection(snap.branches)
	m.diffReloadSig.Update(func(v int) int { return v + 1 })
}

// RefreshAsync refreshes branches, worktree status, and the first page of commits.
func (m *Model) RefreshAsync() {
	rp := m.currentRepo()
	if rp == nil {
		return
	}
	ctx, gen, ok := m.taskStart()
	if !ok {
		return
	}
	m.mu.Lock()
	m.querySeq++
	qseq := m.querySeq
	m.mu.Unlock()
	limit := m.maxCommitsLimit()
	author := m.authorFilterAppliedSig.Peek()
	since := m.sinceFilterAppliedSig.Peek()
	includeRemote := m.ShowRemoteBranchesSig.Peek()
	ref := m.activeRefSig.Peek()
	if ref == "" {
		ref = "HEAD"
	}
	go func() {
		snap, err := m.collectSnapshot(ctx, rp, ref, limit, 0, author, since, includeRemote)
		m.postUI(func() {
			m.finishTask(gen, func() {
				m.mu.Lock()
				staleQuery := qseq != m.querySeq
				m.mu.Unlock()
				if err != nil {
					m.Notify("刷新失败: "+err.Error(), ui.ToastError)
					return
				}
				if staleQuery {
					return
				}
				m.applyRefresh(snap, m.SelectedHashSig.Peek())
			})
		})
	}()
}

// RefreshSync synchronously refreshes the open repository on the calling thread.
func (m *Model) RefreshSync(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	rp := m.currentRepo()
	if rp == nil {
		return errors.New("未打开仓库")
	}
	ref := m.activeRefSig.Peek()
	if ref == "" {
		ref = "HEAD"
	}
	snap, err := m.collectSnapshot(ctx, rp, ref, m.maxCommitsLimit(), 0, m.authorFilterAppliedSig.Peek(), m.sinceFilterAppliedSig.Peek(), m.ShowRemoteBranchesSig.Peek())
	if err != nil {
		return err
	}
	m.mu.Lock()
	m.querySeq++
	m.mu.Unlock()
	m.applyRefresh(snap, m.SelectedHashSig.Peek())
	m.notifyStateChanged()
	return nil
}

// FetchAsync runs `git fetch origin` in the background, then refreshes branches
// and notifies success or failure via a Toast.
func (m *Model) FetchAsync() {
	rp := m.currentRepo()
	if rp == nil {
		m.Notify("请先打开仓库再 Fetch", ui.ToastInfo)
		return
	}
	ctx, gen, ok := m.taskStart()
	if !ok {
		return
	}
	includeRemote := m.ShowRemoteBranchesSig.Peek()
	go func() {
		err := rp.Fetch(ctx, "origin")
		var branches []gitsvc.Branch
		if err == nil {
			branches, _ = rp.Branches(ctx, includeRemote)
		}
		m.postUI(func() {
			m.finishTask(gen, func() {
				if err != nil {
					m.Notify("Fetch 失败: "+err.Error(), ui.ToastError)
					return
				}
				m.branchesSig.Set(append([]gitsvc.Branch(nil), branches...))
				m.BranchOptionsSig.Set(branchOptions(branches, m.ShowRemoteBranchesSig.Peek()))
				m.pruneCleanupSelection(branches)
				m.Notify("Fetch origin 完成", ui.ToastSuccess)
			})
		})
	}()
}

// reloadCommitsAsync reloads commits from skip=0 for the current active ref and
// applied author filter, discarding out-of-order query results.
func (m *Model) reloadCommitsAsync() {
	rp := m.currentRepo()
	if rp == nil {
		return
	}
	ctx, gen, ok := m.taskStart()
	if !ok {
		return
	}
	ref := m.activeRefSig.Peek()
	if ref == "" {
		ref = "HEAD"
	}
	limit := m.maxCommitsLimit()
	author := m.authorFilterAppliedSig.Peek()
	since := m.sinceFilterAppliedSig.Peek()
	m.mu.Lock()
	m.querySeq++
	qseq := m.querySeq
	m.mu.Unlock()
	go func() {
		commits, err := rp.Commits(ctx, ref, limit, 0, author, since)
		m.postUI(func() {
			m.finishTask(gen, func() {
				m.mu.Lock()
				staleQuery := qseq != m.querySeq
				m.mu.Unlock()
				if staleQuery {
					return
				}
				if err != nil {
					m.StatusTextSig.Set("加载提交失败: " + err.Error())
					m.Notify("加载提交失败: "+err.Error(), ui.ToastError)
					return
				}
				m.CommitsSig.Set(append([]gitsvc.Commit{}, commits...))
				m.hasMoreSig.Set(len(commits) >= limit)
				sel := m.SelectedHashSig.Peek()
				found := false
				for _, c := range commits {
					if c.Hash == sel {
						found = true
						break
					}
				}
				if !found {
					if len(commits) > 0 {
						m.SelectedHashSig.Set(commits[0].Hash)
					} else {
						m.SelectedHashSig.Set("")
					}
				}
				m.StatusTextSig.Set(fmt.Sprintf("共 %d 条提交 · %s", len(commits), worktreeSummary(m.WorktreeStatusSig.Peek())))
			})
		})
	}()
}

// LoadMoreCommitsAsync appends the next page of commits using skip=len(loaded).
func (m *Model) LoadMoreCommitsAsync() {
	rp := m.currentRepo()
	if rp == nil {
		return
	}
	m.mu.Lock()
	if m.loadingMore || m.closed {
		m.mu.Unlock()
		return
	}
	m.mu.Unlock()
	if !m.hasMoreSig.Peek() {
		m.StatusTextSig.Set("没有更多提交")
		return
	}
	ctx, gen, ok := m.taskStart()
	if !ok {
		return
	}
	m.mu.Lock()
	m.loadingMore = true
	m.mu.Unlock()

	skip := len(m.CommitsSig.Peek())
	ref := m.activeRefSig.Peek()
	if ref == "" {
		ref = "HEAD"
	}
	limit := m.maxCommitsLimit()
	author := m.authorFilterAppliedSig.Peek()
	since := m.sinceFilterAppliedSig.Peek()
	m.mu.Lock()
	qseq := m.querySeq
	m.mu.Unlock()

	go func() {
		page, err := rp.Commits(ctx, ref, limit, skip, author, since)
		m.postUI(func() {
			m.mu.Lock()
			m.loadingMore = false
			m.mu.Unlock()
			m.finishTask(gen, func() {
				m.mu.Lock()
				staleQuery := qseq != m.querySeq
				m.mu.Unlock()
				if staleQuery {
					return
				}
				if err != nil {
					m.Notify("加载更多失败: "+err.Error(), ui.ToastError)
					return
				}
				cur := m.CommitsSig.Peek()
				next := make([]gitsvc.Commit, 0, len(cur)+len(page))
				next = append(next, cur...)
				next = append(next, page...)
				m.CommitsSig.Set(next)
				m.hasMoreSig.Set(len(page) >= limit)
				if len(page) == 0 {
					m.StatusTextSig.Set(fmt.Sprintf("已加载全部 %d 条提交，没有更多", len(next)))
				} else {
					m.StatusTextSig.Set(fmt.Sprintf("共 %d 条提交（已加载全部或部分） · %s", len(next), worktreeSummary(m.WorktreeStatusSig.Peek())))
				}
			})
		})
	}()
}

func (m *Model) applyAuthorFilter() {
	ui.Batch(func() {
		m.authorFilterAppliedSig.Set(m.authorInputSig.Peek())
		if d, ok := parseSinceFilter(m.SinceDateSig.Peek()); ok {
			m.sinceFilterAppliedSig.Set(d)
		}
	})
	m.reloadCommitsAsync()
}

func (m *Model) clearAuthorFilter() {
	ui.Batch(func() {
		m.authorInputSig.Set("")
		m.authorFilterAppliedSig.Set("")
		m.SinceDateSig.Set("")
		m.sinceFilterAppliedSig.Set("")
	})
	m.reloadCommitsAsync()
}

// applySinceFilter applies a valid SinceDateSig change from the UI watcher;
// malformed values leave the previously applied filter and list untouched.
func (m *Model) applySinceFilter(raw string) {
	d, ok := parseSinceFilter(raw)
	if !ok || m.sinceFilterAppliedSig.Peek() == d {
		return
	}
	m.sinceFilterAppliedSig.Set(d)
	m.reloadCommitsAsync()
}

// selectRef switches the commit log view to ref (branch/tag/remote name).
func (m *Model) selectRef(ref string) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return
	}
	m.SelectedBranchSig.Set(ref)
	if m.activeRefSig.Peek() == ref {
		return
	}
	m.activeRefSig.Set(ref)
	m.reloadCommitsAsync()
}

// selectCommit sets the selected commit hash and resets file diff overrides.
func (m *Model) selectCommit(hash string) {
	m.diffSpecSig.Set(diffSpec{Mode: diffModeCommit})
	m.SelectedHashSig.Set(hash)
}

func (m *Model) selectWorktreeDiff(path string, staged bool) {
	if path == "" {
		return
	}
	m.diffSpecSig.Set(diffSpec{Mode: diffModeWorktree, Path: path, Staged: staged})
	m.detailTabSig.Set("Diff")
}

func (m *Model) selectCommitFileDiff(path string) {
	if path == "" {
		return
	}
	m.diffSpecSig.Set(diffSpec{Mode: diffModeCommitFile, Path: path})
	m.detailTabSig.Set("Diff")
}

// RequestCheckout checks out immediately on a clean worktree, or opens the
// confirmation dialog when there are uncommitted changes.
func (m *Model) RequestCheckout(branch string) {
	if strings.TrimSpace(branch) == "" {
		return
	}
	if m.WorktreeStatusSig.Peek().Clean {
		m.CheckoutBranchAsync(branch)
		return
	}
	m.CheckoutTargetSig.Set(branch)
	m.CheckoutConfirmOpenSig.Set(true)
}

func (m *Model) applyCheckout(snap repoSnapshot, branch string) {
	m.applySnapshot(snap, branch)
	m.CheckoutConfirmOpenSig.Set(false)
	m.CheckoutTargetSig.Set("")
	m.detailTabSig.Set("概览")
}

// CheckoutBranchAsync switches branches in the background.
func (m *Model) CheckoutBranchAsync(branch string) {
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return
	}
	rp := m.currentRepo()
	if rp == nil {
		return
	}
	ctx, gen, ok := m.taskStart()
	if !ok {
		return
	}
	limit := m.maxCommitsLimit()
	author := m.authorFilterAppliedSig.Peek()
	since := m.sinceFilterAppliedSig.Peek()
	includeRemote := m.ShowRemoteBranchesSig.Peek()
	go func() {
		err := rp.Checkout(ctx, branch)
		var snap repoSnapshot
		if err == nil {
			snap, err = m.collectSnapshot(ctx, rp, branch, limit, 0, author, since, includeRemote)
		}
		m.postUI(func() {
			m.finishTask(gen, func() {
				if err != nil {
					m.Notify("切换分支失败: "+err.Error(), ui.ToastError)
					return
				}
				m.applyCheckout(snap, branch)
				m.Notify("已切换到分支 "+branch, ui.ToastSuccess)
			})
		})
	}()
}

// CheckoutBranchSync switches branches synchronously on the calling thread.
func (m *Model) CheckoutBranchSync(ctx context.Context, branch string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return errors.New("分支名为空")
	}
	rp := m.currentRepo()
	if rp == nil {
		return errors.New("未打开仓库")
	}
	if err := rp.Checkout(ctx, branch); err != nil {
		return err
	}
	snap, err := m.collectSnapshot(ctx, rp, branch, m.maxCommitsLimit(), 0, m.authorFilterAppliedSig.Peek(), m.sinceFilterAppliedSig.Peek(), m.ShowRemoteBranchesSig.Peek())
	if err != nil {
		return err
	}
	m.applyCheckout(snap, branch)
	m.Notify("已切换到分支 "+branch, ui.ToastSuccess)
	m.notifyStateChanged()
	return nil
}

// OpenNewBranchDialog opens the new-branch dialog with a clean form state.
func (m *Model) OpenNewBranchDialog(startPoint string) {
	if strings.TrimSpace(startPoint) == "" {
		startPoint = "HEAD"
	}
	m.NewBranchNameSig.Set("")
	m.NewBranchErrorSig.Set("")
	m.NewBranchStartSig.Set(startPoint)
	m.NewBranchOpenSig.Set(true)
}

// SubmitNewBranchAsync validates locally then creates and checks out the branch
// in the background. Failures surface in NewBranchErrorSig with dialog open.
func (m *Model) SubmitNewBranchAsync() {
	name := strings.TrimSpace(m.NewBranchNameSig.Peek())
	if name == "" {
		m.NewBranchErrorSig.Set("分支名称不能为空")
		return
	}
	start := strings.TrimSpace(m.NewBranchStartSig.Peek())
	if start == "" {
		start = "HEAD"
	}
	rp := m.currentRepo()
	if rp == nil {
		m.NewBranchErrorSig.Set("未打开仓库，无法创建分支")
		return
	}
	ctx, gen, ok := m.taskStart()
	if !ok {
		return
	}
	limit := m.maxCommitsLimit()
	author := m.authorFilterAppliedSig.Peek()
	since := m.sinceFilterAppliedSig.Peek()
	includeRemote := m.ShowRemoteBranchesSig.Peek()
	go func() {
		err := rp.CreateBranch(ctx, name, start, true)
		var snap repoSnapshot
		if err == nil {
			snap, err = m.collectSnapshot(ctx, rp, name, limit, 0, author, since, includeRemote)
		}
		m.postUI(func() {
			m.finishTask(gen, func() {
				if err != nil {
					m.NewBranchErrorSig.Set(err.Error())
					return
				}
				m.applyCheckout(snap, name)
				m.NewBranchErrorSig.Set("")
				m.NewBranchOpenSig.Set(false)
				m.Notify("已创建并切换分支 "+name, ui.ToastSuccess)
			})
		})
	}()
}

// SubmitNewBranchSync validates and creates/checks out the branch synchronously.
func (m *Model) SubmitNewBranchSync(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	name := strings.TrimSpace(m.NewBranchNameSig.Peek())
	if name == "" {
		err := errors.New("分支名称不能为空")
		m.NewBranchErrorSig.Set(err.Error())
		return err
	}
	start := strings.TrimSpace(m.NewBranchStartSig.Peek())
	if start == "" {
		start = "HEAD"
	}
	rp := m.currentRepo()
	if rp == nil {
		err := errors.New("未打开仓库，无法创建分支")
		m.NewBranchErrorSig.Set(err.Error())
		return err
	}
	if err := rp.CreateBranch(ctx, name, start, true); err != nil {
		m.NewBranchErrorSig.Set(err.Error())
		return err
	}
	snap, err := m.collectSnapshot(ctx, rp, name, m.maxCommitsLimit(), 0, m.authorFilterAppliedSig.Peek(), m.sinceFilterAppliedSig.Peek(), m.ShowRemoteBranchesSig.Peek())
	if err != nil {
		return err
	}
	m.applyCheckout(snap, name)
	m.NewBranchErrorSig.Set("")
	m.NewBranchOpenSig.Set(false)
	m.Notify("已创建并切换分支 "+name, ui.ToastSuccess)
	m.notifyStateChanged()
	return nil
}

func (m *Model) refreshStatusAsync() {
	rp := m.currentRepo()
	if rp == nil {
		return
	}
	ctx, gen, ok := m.taskStart()
	if !ok {
		return
	}
	go func() {
		st, err := rp.Status(ctx)
		m.postUI(func() {
			m.finishTask(gen, func() {
				if err != nil {
					m.Notify("刷新工作区状态失败: "+err.Error(), ui.ToastError)
					return
				}
				m.WorktreeStatusSig.Set(st)
				m.StatusTextSig.Set(fmt.Sprintf("工作区状态已刷新 · %s", worktreeSummary(st)))
			})
		})
	}()
}

func (m *Model) resetCleanupState() {
	m.CleanupOpenSig.Set(false)
	m.CleanupConfirmOpenSig.Set(false)
	m.CleanupSelectedSig.Set([]string{})
	m.cleanupBusySig.Set(false)
}

// pruneCleanupSelection drops selected names that no longer name a deletable
// local branch (for example after refresh, checkout, or branch deletion).
func (m *Model) pruneCleanupSelection(branches []gitsvc.Branch) {
	sel := m.CleanupSelectedSig.Peek()
	if len(sel) == 0 {
		return
	}
	current := m.WorktreeStatusSig.Peek().Branch
	if current == "" {
		current = m.SelectedBranchSig.Peek()
	}
	allowed := make(map[string]bool, len(branches))
	for _, b := range branches {
		if b.Kind == "local" && b.Name != current {
			allowed[b.Name] = true
		}
	}
	out := make([]string, 0, len(sel))
	seen := make(map[string]bool, len(sel))
	for _, name := range sel {
		if allowed[name] && !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	if !slices.Equal(out, sel) {
		m.CleanupSelectedSig.Set(out)
	}
}

// cleanupBranchRoots lists local branches other than the current branch as the
// TreeMulti roots for the cleanup dialog. Reads reactive signals so the dialog
// updates after a refresh.
func (m *Model) cleanupBranchRoots() []refNode {
	branches := m.branchesSig.Get()
	current := m.WorktreeStatusSig.Get().Branch
	if current == "" {
		current = m.SelectedBranchSig.Get()
	}
	roots := make([]refNode, 0, len(branches))
	for _, b := range branches {
		if b.Kind != "local" || b.Name == current {
			continue
		}
		roots = append(roots, refNode{Key: "local:" + b.Name, Label: b.Name, Kind: b.Kind, RefName: b.Name})
	}
	return roots
}

// OpenCleanupDialog opens the local-branch cleanup dialog with no selection.
func (m *Model) OpenCleanupDialog() {
	if m.currentRepo() == nil {
		m.Notify("请先打开仓库再清理分支", ui.ToastInfo)
		return
	}
	m.CleanupSelectedSig.Set([]string{})
	m.CleanupConfirmOpenSig.Set(false)
	m.CleanupOpenSig.Set(true)
}

// ConfirmCleanupBranches deletes the selected local branches in the background
// with safe `git branch -d` calls, then refreshes the branch list, closes the
// dialogs, clears the selection and reports a success/failure summary toast.
func (m *Model) ConfirmCleanupBranches() {
	if m.cleanupBusySig.Peek() {
		return
	}
	rp := m.currentRepo()
	if rp == nil {
		m.Notify("未打开仓库，无法删除分支", ui.ToastWarning)
		m.CleanupConfirmOpenSig.Set(false)
		return
	}
	current := m.WorktreeStatusSig.Peek().Branch
	if current == "" {
		current = m.SelectedBranchSig.Peek()
	}
	allowed := make(map[string]bool)
	for _, b := range m.branchesSig.Peek() {
		if b.Kind == "local" && b.Name != current {
			allowed[b.Name] = true
		}
	}
	names := make([]string, 0)
	seen := make(map[string]bool)
	for _, name := range m.CleanupSelectedSig.Peek() {
		if allowed[name] && !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		m.Notify("没有可删除的本地分支", ui.ToastWarning)
		m.CleanupConfirmOpenSig.Set(false)
		return
	}
	ctx, gen, ok := m.taskStart()
	if !ok {
		return
	}
	includeRemote := m.ShowRemoteBranchesSig.Peek()
	m.cleanupBusySig.Set(true)
	m.CleanupConfirmOpenSig.Set(false)
	go func() {
		var deleted, failed []string
		for _, name := range names {
			if err := rp.DeleteBranch(ctx, name); err != nil {
				failed = append(failed, fmt.Sprintf("%s: %v", name, err))
				continue
			}
			deleted = append(deleted, name)
		}
		branches, branchErr := rp.Branches(ctx, includeRemote)
		m.postUI(func() {
			m.finishTask(gen, func() {
				m.cleanupBusySig.Set(false)
				if branchErr == nil {
					m.branchesSig.Set(append([]gitsvc.Branch(nil), branches...))
					m.BranchOptionsSig.Set(branchOptions(branches, m.ShowRemoteBranchesSig.Peek()))
				}
				m.CleanupSelectedSig.Set([]string{})
				m.CleanupConfirmOpenSig.Set(false)
				m.CleanupOpenSig.Set(false)

				msg := ""
				kind := ui.ToastSuccess
				switch {
				case len(failed) == 0 && len(deleted) > 0:
					msg = fmt.Sprintf("已删除 %d 个本地分支：%s", len(deleted), strings.Join(deleted, "、"))
				case len(failed) > 0 && len(deleted) > 0:
					msg = fmt.Sprintf("已删除 %d 个本地分支，失败 %d 个：%s", len(deleted), len(failed), strings.Join(failed, "；"))
					kind = ui.ToastWarning
				case len(failed) > 0:
					msg = fmt.Sprintf("删除本地分支失败（%d 个）：%s", len(failed), strings.Join(failed, "；"))
					kind = ui.ToastError
				default:
					msg = "没有可删除的本地分支"
					kind = ui.ToastInfo
				}
				if branchErr != nil {
					msg += "；刷新分支列表失败: " + branchErr.Error()
					kind = ui.ToastError
				}
				m.Notify(msg, kind)
			})
		})
	}()
}

func (m *Model) githubOwnerRepo() (string, string, bool) {
	return gitsvc.ParseGitHubOwnerRepo(m.remoteURLSig.Get())
}

func (m *Model) openExternalGitHub() {
	owner, repo, ok := m.githubOwnerRepo()
	if !ok {
		return
	}
	if fn := m.cfg.Hooks.OpenExternalURL; fn != nil {
		fn("https://github.com/" + owner + "/" + repo)
	}
}
