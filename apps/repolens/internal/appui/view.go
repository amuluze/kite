package appui

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/amuluze/kite/apps/repolens/internal/gitsvc"
	"github.com/amuluze/kite/apps/repolens/internal/updsvc"
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/display"
	"github.com/amuluze/kite/update"
)

type refNode struct {
	Key      string
	Label    string
	Kind     string
	RefName  string
	Children []refNode
}

type recentRow struct {
	Idx  int
	Path string
}

func parseDiffRows(raw string) []diffRow {
	files := gitsvc.ParseUnifiedDiff(raw)
	rows := make([]diffRow, 0, 256)
	id := 0
	for _, f := range files {
		for _, ln := range f.Lines {
			num := ""
			switch ln.Kind {
			case ' ', '+':
				if ln.NewLine > 0 {
					num = strconv.Itoa(ln.NewLine)
				} else if ln.OldLine > 0 {
					num = strconv.Itoa(ln.OldLine)
				}
			case '-':
				if ln.OldLine > 0 {
					num = strconv.Itoa(ln.OldLine)
				}
			}
			key := strconv.Itoa(id) + ":" + string(ln.Kind) + ":" + num
			rows = append(rows, diffRow{Key: key, Num: num, Text: ln.Text, Kind: ln.Kind})
			id++
		}
	}
	return rows
}

func diffForeground(kind byte) any {
	switch kind {
	case '+':
		return ui.ThemeSuccess
	case '-':
		return ui.ThemeError
	case '@':
		return ui.ThemeAccent
	default:
		return ui.ThemeText
	}
}

func buildRefRoots(branches []gitsvc.Branch, showRemote bool) []refNode {
	var local, remote, tags []refNode
	for _, b := range branches {
		switch b.Kind {
		case "local":
			local = append(local, refNode{Key: "local:" + b.Name, Label: b.Name, Kind: b.Kind, RefName: b.Name})
		case "remote":
			if showRemote {
				remote = append(remote, refNode{Key: "remote:" + b.Name, Label: b.Name, Kind: b.Kind, RefName: b.Name})
			}
		case "tag":
			tags = append(tags, refNode{Key: "tag:" + b.Name, Label: b.Name, Kind: b.Kind, RefName: b.Name})
		}
	}
	roots := []refNode{{Key: "group:local", Label: fmt.Sprintf("本地分支 (%d)", len(local)), Kind: "group", Children: local}}
	if showRemote {
		roots = append(roots, refNode{Key: "group:remote", Label: fmt.Sprintf("远程分支 (%d)", len(remote)), Kind: "group", Children: remote})
	}
	roots = append(roots, refNode{Key: "group:tag", Label: fmt.Sprintf("标签 (%d)", len(tags)), Kind: "group", Children: tags})
	return roots
}

func buildSidebar(m *Model) *ui.Node {
	var tree *ui.Node
	sidebar := ui.Column().Fill().Pad(6).Gap(6).Key("rl-sidebar")
	sidebar.Children(func() {
		ui.Row().FillWidth().Gap(6).Align(ui.AlignCenter).Children(func() {
			ui.Text("Refs").Bold()
			ui.Spacer()
			ui.Button("全部展开").Key("rl-tree-expand").OnClick(func() { tree.ExpandAll() })
			ui.Button("全部收起").Key("rl-tree-collapse").OnClick(func() { tree.CollapseAll() })
		})
		tree = ui.Tree(
			func() []refNode { return buildRefRoots(m.branchesSig.Get(), m.ShowRemoteBranchesSig.Get()) },
			func(n refNode) []refNode { return n.Children },
			func(n refNode) string { return n.Key },
			func(n refNode) string { return n.Label },
			m.treeSelectedSig,
		).RowHeight(26).Grow(1).FillWidth().Key("rl-refs-tree").Typeahead(true)
		tree.ExpandAll()
		ui.Row().FillWidth().Gap(6).Align(ui.AlignCenter).Children(func() {
			ui.Button("清理分支…").Key("rl-cleanup-open").OnClick(m.OpenCleanupDialog)
			ui.Text(func() string { return worktreeSummary(m.WorktreeStatusSig.Get()) }).Foreground(ui.ThemeMuted).Grow(1).MaxLines(1, true)
		})
	})
	return sidebar
}

func (m *Model) copySelectedHash() {
	var hashes []string
	for _, h := range m.SelectedHashesSig.Peek() {
		if h != "" {
			hashes = append(hashes, h)
		}
	}
	if len(hashes) == 0 {
		if h := m.SelectedHashSig.Peek(); h != "" {
			hashes = []string{h}
		}
	}
	if len(hashes) == 0 {
		return
	}
	text := strings.Join(hashes, "\n")
	m.mu.Lock()
	eng := m.eng
	m.mu.Unlock()
	if eng != nil && eng.WriteClipboardText(text) {
		if len(hashes) == 1 {
			m.Notify("已复制提交哈希", ui.ToastSuccess)
		} else {
			m.Notify(fmt.Sprintf("已复制 %d 个提交哈希", len(hashes)), ui.ToastSuccess)
		}
	} else {
		m.Notify("剪贴板不可用，未能复制哈希", ui.ToastWarning)
	}
}

func (m *Model) buildWelcome() {
	col := ui.Column().Fill().Align(ui.AlignCenter).Justify(ui.JustifyCenter).Gap(12).Pad(32).Key("rl-welcome")
	col.Children(func() {
		ui.Title("RepoLens")
		ui.Text("纯 Go 无 cgo Git 仓库工作台，基于 Kite 构建")
		ui.PrimaryButton("打开仓库…").Key("rl-open-repo").OnClick(m.OpenRepoFromDialog)
		ui.Show(func() bool { return m.RepoErrorSig.Get() != "" }, func() {
			ui.Text(m.RepoErrorSig.Get()).Foreground(ui.ThemeError).Key("rl-repo-error")
		})
		ui.Text("最近仓库").Bold()
		ui.List(
			func() []recentRow {
				paths := m.recentReposSig.Get()
				out := make([]recentRow, 0, len(paths))
				for i, p := range paths {
					out = append(out, recentRow{Idx: i, Path: p})
				}
				return out
			},
			func(r recentRow) int { return r.Idx },
			func(r ui.ListRow[recentRow]) {
				item := r.Item()
				ui.Button(item.Path).Tooltip("点击打开最近仓库").Key("rl-recent-" + strconv.Itoa(item.Idx)).FillWidth().OnClick(func() {
					m.OpenRepoAsync(item.Path)
				})
			},
		).RowHeight(38).Width(560).Height(220).Key("rl-recent-list")
	})
}

func (m *Model) buildToolbar() *ui.Node {
	bar := ui.Row().FillWidth().Align(ui.AlignCenter).Gap(8).PadXY(10, 8).Border(1, ui.ThemeBorder)
	bar.Children(func() {
		ui.Button("打开仓库…").Key("rl-open-repo").OnClick(m.OpenRepoFromDialog)
		ui.Button("刷新").Key("rl-refresh").Tooltip("刷新 (⌘R)").OnClick(m.RefreshAsync)
		ui.Button("Fetch").Key("rl-fetch").Tooltip("git fetch origin").OnClick(m.FetchAsync)
		ui.Combobox(m.BranchOptionsSig, m.SelectedBranchSig).Key("rl-branch-combobox").Width(200)
		ui.Button("新建分支").Key("rl-new-branch").OnClick(func() { m.OpenNewBranchDialog("") })
		infoBtn := ui.Button("仓库信息 ▾").Key("rl-repo-info-btn").OnClick(func() {
			m.RepoInfoOpenSig.Set(!m.RepoInfoOpenSig.Peek())
		})
		infoBtn.Popover(m.RepoInfoOpenSig, ui.PopoverOptions{
			Placement: ui.PopoverBottom,
			Width:     360,
		}, func() {
			m.buildRepoInfoPopover()
		})
		ui.Spacer()
		display.Badge("Kite")
		ui.Button("设置").Key("rl-settings-btn").OnClick(func() {
			if fn := m.cfg.Hooks.OpenSettingsWindow; fn != nil {
				fn()
			}
		})
	})
	return bar
}

func (m *Model) buildCommitPane() *ui.Node {
	cols := []ui.TableColumn[gitsvc.Commit]{
		{
			Title: "提交说明", Weight: 5.0, Sortable: true, Resizable: true, MinWidth: 160,
			Value: func(c gitsvc.Commit) string { return c.Subject },
			Less:  func(a, b gitsvc.Commit) bool { return a.Subject < b.Subject },
		},
		{
			Title: "作者", Weight: 1.4, Sortable: true, Resizable: true, MinWidth: 80,
			Value: func(c gitsvc.Commit) string { return c.Author },
			Less:  func(a, b gitsvc.Commit) bool { return a.Author < b.Author },
		},
		{
			Title: "短哈希", Weight: 2.0, Resizable: true, MinWidth: 80,
			Value: func(c gitsvc.Commit) string { return c.ShortHash },
		},
	}

	col := ui.Column().Fill().Gap(4)
	col.Children(func() {
		ui.Row().FillWidth().Gap(6).PadXY(6, 4).Align(ui.AlignCenter).Children(func() {
			ui.TextInput(m.authorInputSig).Key("rl-author-filter").Placeholder("按作者过滤，回车生效").Grow(1).OnSubmit(m.applyAuthorFilter)
			ui.DateInput(m.SinceDateSig, ui.DateInputOptions{
				Placeholder:    "起始日期 YYYY-MM-DD",
				InvalidMessage: "日期格式应为 YYYY-MM-DD",
			}).Key("rl-since-date").Width(190)
			ui.Button("清除").Key("rl-author-clear").OnClick(m.clearAuthorFilter)
		})

		tableWrap := ui.Column().Grow(1).FillWidth()
		tableWrap.ContextMenu(
			ui.MenuItem{Title: "复制选中提交哈希", OnClick: m.copySelectedHash},
			ui.MenuItem{Title: "从此提交新建分支…", OnClick: func() { m.OpenNewBranchDialog(m.SelectedHashSig.Peek()) }},
			ui.MenuItem{Title: "刷新仓库", OnClick: m.RefreshAsync},
		)
		tableWrap.Children(func() {
			ui.TableMulti(cols, m.CommitsSig, func(c gitsvc.Commit) string { return c.Hash }, m.SelectedHashesSig).
				CopyText(func(c gitsvc.Commit) string { return c.Hash }).
				Key("rl-commit-table").Fill().Grow(1)
		})
		// Keep ContextMenu on the outer container (re-attach explicitly).

		ui.Row().FillWidth().Gap(8).PadXY(6, 4).Align(ui.AlignCenter).Children(func() {
			ui.Text(m.StatusTextSig).Grow(1).MaxLines(1, true)
			ui.Show(func() bool { return m.InFlightSig.Get() > 0 }, func() {
				ui.Text("处理中…").Foreground(ui.ThemeAccent)
			})
			ui.Button("加载更多").Key("rl-load-more").OnClick(m.LoadMoreCommitsAsync)
		})
	})
	return col
}

func asyncErrorFallback(err error, reset func()) {
	ui.Column().FillWidth().Gap(8).Pad(8).Children(func() {
		ui.Wrap("操作失败: " + errString(err)).Foreground(ui.ThemeError)
		ui.Button("重试").Key("rl-async-retry").OnClick(func() { reset() })
	})
}

func errString(err error) string {
	if err == nil {
		return "未知错误"
	}
	return err.Error()
}

func (m *Model) buildOverviewPanel(detailAsync *ui.Async[gitsvc.CommitDetail]) *ui.Node {
	return ui.Errored(asyncErrorFallback, func() {
		ui.Loading(func() {
			ui.Text("加载提交详情…")
		}, func() {
			ui.Show(func() bool { return detailAsync.Get().Commit.Hash == "" }, func() {
				ui.Text("选择一条提交查看详情").Foreground(ui.ThemeMuted)
			}, func() {
				ui.Scroll().Grow(1).FillWidth().Children(func() {
					ui.Column().FillWidth().Gap(8).Pad(4).Children(func() {
						ui.Title(func() string { return detailAsync.Get().Commit.Subject }).Key("rl-detail-subject")
						ui.Text(func() string {
							c := detailAsync.Get().Commit
							return c.Author + " <" + c.Email + ">"
						})
						ui.Text(func() string { return detailAsync.Get().Commit.Date.Format("2006-01-02 15:04") })
						ui.Row().Gap(8).Align(ui.AlignCenter).Children(func() {
							ui.Text(func() string { return detailAsync.Get().Commit.ShortHash }).Selectable()
							ui.Button("复制完整哈希").Key("rl-copy-hash").OnClick(m.copySelectedHash)
						})
						ui.Row().Gap(8).Align(ui.AlignCenter).Children(func() {
							ui.Button("从此提交新建分支").Key("rl-branch-from-commit").OnClick(func() {
								m.OpenNewBranchDialog(m.SelectedHashSig.Peek())
							})
							ui.Button("查看 Diff").Key("rl-goto-diff").OnClick(func() { m.detailTabSig.Set("Diff") })
						})
						ui.Text(func() string {
							d := detailAsync.Get()
							totalA, totalD, bin := 0, 0, 0
							for _, f := range d.Files {
								if f.Added < 0 || f.Deleted < 0 {
									bin++
									continue
								}
								totalA += f.Added
								totalD += f.Deleted
							}
							return fmt.Sprintf("%d 个文件，+%d / -%d（二进制 %d）", len(d.Files), totalA, totalD, bin)
						}).Foreground(ui.ThemeMuted)

						ui.Text("父提交（点击跳转）").Bold()
						ui.List(
							func() []string { return detailAsync.Get().Commit.Parents },
							func(p string) string { return p },
							func(r ui.ListRow[string]) {
								p := r.Item()
								ui.Row().FillWidth().Align(ui.AlignCenter).Children(func() {
									ui.Button("父提交 " + shortHash7(p)).Key("rl-parent-" + shortHash7(p)).OnClick(func() {
										m.selectCommit(p)
									})
								})
							},
						).RowHeight(30).FillWidth().Height(64)

						ui.Text("提交正文").Bold()
						ui.Wrap(func() string {
							b := detailAsync.Get().Body
							if b == "" {
								return "（无正文）"
							}
							return b
						}).FillWidth().Selectable()
					})
				})
			})
		})
	})
}

func (m *Model) buildDiffPanel(diffAsync *ui.Async[diffPayload]) *ui.Node {
	return ui.Errored(asyncErrorFallback, func() {
		ui.Loading(func() {
			ui.Text("加载 Diff…").Key("rl-diff-loading")
		}, func() {
			col := ui.Column().Fill().Gap(6).Pad(4)
			col.Children(func() {
				ui.Row().FillWidth().Gap(8).Align(ui.AlignCenter).Children(func() {
					ui.Text(func() string { return diffAsync.Get().Label }).Grow(1).MaxLines(1, true)
					ui.Show(func() bool { return m.diffSpecSig.Get().Mode != diffModeCommit }, func() {
						ui.Button("返回完整提交 Diff").Key("rl-diff-full").OnClick(func() {
							m.diffSpecSig.Set(diffSpec{Mode: diffModeCommit})
						})
					})
				})
				ui.Show(func() bool { return len(diffAsync.Get().Rows) == 0 }, func() {
					ui.Text("暂无 Diff 内容").Foreground(ui.ThemeMuted)
				}, func() {
					ui.List(
						func() []diffRow { return diffAsync.Get().Rows },
						func(r diffRow) string { return r.Key },
						func(r ui.ListRow[diffRow]) {
							ui.Row().FillWidth().Gap(8).Align(ui.AlignCenter).Children(func() {
								ui.Text(func() string { return r.Item().Num }).Width(44).Foreground(ui.ThemeMuted).FontSize(m.DiffFontSizeSig).Monospace()
								ui.Text(func() string { return r.Item().Text }).
									Foreground(diffForeground(r.Item().Kind)).
									FontSize(m.DiffFontSizeSig).
									Monospace().
									MaxLines(1, false).
									Grow(1)
							})
						},
					).RowHeight(20).Fill().Key("rl-diff-list")
				})
			})
		})
	})
}

func (m *Model) buildFilesPanel(detailAsync *ui.Async[gitsvc.CommitDetail]) *ui.Node {
	return ui.Errored(asyncErrorFallback, func() {
		ui.Loading(func() {
			ui.Text("加载文件列表…")
		}, func() {
			ui.List(
				func() []gitsvc.CommitFile { return detailAsync.Get().Files },
				func(f gitsvc.CommitFile) string { return f.Status + ":" + f.Path },
				func(r ui.ListRow[gitsvc.CommitFile]) {
					f := r.Item()
					stats := "二进制"
					if f.Added >= 0 || f.Deleted >= 0 {
						stats = fmt.Sprintf("+%d/-%d", f.Added, f.Deleted)
					}
					ui.Button(fmt.Sprintf("%s  %s  (%s)", f.Status, f.Path, stats)).Key("rl-file-" + f.Path).FillWidth().OnClick(func() {
						m.selectCommitFileDiff(f.Path)
					})
				},
			).RowHeight(32).Fill().Key("rl-files-list")
		})
	})
}

type workFileRow struct {
	Key    string
	Label  string
	Path   string
	Staged bool
	Untrk  bool
}

func workFileRows(st gitsvc.WorktreeStatus) []workFileRow {
	out := make([]workFileRow, 0, len(st.Staged)+len(st.Unstaged)+len(st.Untracked))
	for _, e := range st.Staged {
		out = append(out, workFileRow{Key: "S:" + e.Path, Label: "已暂存 [" + trimXYCode(e.Code) + "] " + e.Path, Path: e.Path, Staged: true})
	}
	for _, e := range st.Unstaged {
		out = append(out, workFileRow{Key: "U:" + e.Path, Label: "未暂存 [" + trimXYCode(e.Code) + "] " + e.Path, Path: e.Path, Staged: false})
	}
	for _, p := range st.Untracked {
		out = append(out, workFileRow{Key: "?:" + p, Label: "未跟踪 [??] " + p, Path: p, Untrk: true})
	}
	return out
}

func (m *Model) buildWorktreePanel() *ui.Node {
	col := ui.Column().Fill().Gap(8).Pad(4)
	col.Children(func() {
		ui.Row().FillWidth().Gap(8).Align(ui.AlignCenter).Children(func() {
			ui.Text(func() string {
				st := m.WorktreeStatusSig.Get()
				return fmt.Sprintf("分支 %s · 暂存 %d · 未暂存 %d · 未跟踪 %d", st.Branch, len(st.Staged), len(st.Unstaged), len(st.Untracked))
			}).Grow(1)
			ui.Button("刷新状态").Key("rl-status-refresh").OnClick(m.refreshStatusAsync)
		})
		ui.List(
			func() []workFileRow { return workFileRows(m.WorktreeStatusSig.Get()) },
			func(r workFileRow) string { return r.Key },
			func(r ui.ListRow[workFileRow]) {
				it := r.Item()
				ui.Button(it.Label).Key("rl-workfile-" + it.Path).FillWidth().OnClick(func() {
					if it.Untrk {
						m.Notify("未跟踪文件请先暂存后再查看 diff", ui.ToastInfo)
						return
					}
					m.selectWorktreeDiff(it.Path, it.Staged)
				})
			},
		).RowHeight(32).Fill().Key("rl-worktree-list")
	})
	return col
}

func trimXYCode(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "?"
	}
	return s
}

func (m *Model) buildRepoInfoPopover() {
	col := ui.Column().FillWidth().Gap(8)
	col.Children(func() {
		ui.Text("仓库信息").Bold()
		ui.Text("路径").Foreground(ui.ThemeMuted)
		ui.HorizontalScroll().FillWidth().Children(func() {
			ui.Text(func() string { return m.RepoPathSig.Get() }).Key("rl-repo-info-path")
		})
		ui.Text(func() string {
			b := m.WorktreeStatusSig.Get().Branch
			if b == "" {
				b = m.SelectedBranchSig.Get()
			}
			return "当前分支: " + b
		})
		ui.Wrap(func() string {
			u := m.remoteURLSig.Get()
			if u == "" {
				return "Remote origin: （未配置）"
			}
			return "Remote origin: " + u
		}).Key("rl-repo-info-remote")
		ui.Text(func() string {
			return fmt.Sprintf("已加载 %d 条提交 · %s", len(m.CommitsSig.Get()), worktreeSummary(m.WorktreeStatusSig.Get()))
		})

		ui.Show(func() bool { _, _, ok := m.githubOwnerRepo(); return ok }, func() {
			ui.Button("在浏览器打开 GitHub").Key("rl-open-github").OnClick(m.openExternalGitHub)
			ghAsync := ui.NewAsync(func() ghKey {
				m.RepoPathSig.Get()
				owner, repo, ok := m.githubOwnerRepo()
				return ghKey{Owner: owner, Repo: repo, Enabled: ok}
			}, func(ctx context.Context, k ghKey) (gitsvc.GitHubRepoInfo, error) {
				if !k.Enabled || k.Owner == "" || k.Repo == "" {
					return gitsvc.GitHubRepoInfo{}, nil
				}
				return gitsvc.FetchGitHubRepoInfo(ctx, "", k.Owner, k.Repo, nil)
			})
			ui.Errored(func(err error, reset func()) {
				ui.Column().Gap(6).Children(func() {
					ui.Text("GitHub 信息暂不可用（离线或限流）").Foreground(ui.ThemeError)
					ui.Button("重试").Key("rl-gh-retry").OnClick(func() { reset() })
				})
			}, func() {
				ui.Loading(func() {
					ui.Text("正在加载 GitHub 信息…")
				}, func() {
					ui.Column().Gap(4).Children(func() {
						ui.Text(func() string {
							info := ghAsync.Get()
							if info.FullName == "" {
								return "GitHub 信息暂不可用（离线或限流）"
							}
							return fmt.Sprintf("%s · Stars %d · Open issues %d", info.FullName, info.Stars, info.OpenIssues)
						})
						ui.Text(func() string { return "默认分支: " + ghAsync.Get().DefaultBranch })
						ui.Wrap(func() string { return ghAsync.Get().Description })
					})
				})
			})
		}, func() {
			ui.Wrap("非 GitHub 远程仓库（可用 git remote 添加 origin 后重试）").Foreground(ui.ThemeMuted)
		})
	})
}

func (m *Model) buildWorkbench(detailAsync *ui.Async[gitsvc.CommitDetail], diffAsync *ui.Async[diffPayload]) {
	col := ui.Column().Fill().Gap(0).Key("rl-workbench")
	col.Children(func() {
		m.buildToolbar()
		body := ui.Column().Grow(1).FillWidth()
		body.Children(func() {
			sidebar := buildSidebar(m)
			mid := m.buildCommitPane()
			right := ui.Column().Fill().Gap(4).Pad(6)
			right.Children(func() {
				ui.Tabs([]string{"概览", "Diff", "文件", "工作区"}, m.detailTabSig).Key("rl-detail-tabs").FillWidth()
				panels := ui.Column().Grow(1).FillWidth()
				panels.Children(func() {
					ui.Show(func() bool { return m.detailTabSig.Get() == "概览" }, func() {
						m.buildOverviewPanel(detailAsync)
					})
					ui.Show(func() bool { return m.detailTabSig.Get() == "Diff" }, func() {
						m.buildDiffPanel(diffAsync)
					})
					ui.Show(func() bool { return m.detailTabSig.Get() == "文件" }, func() {
						m.buildFilesPanel(detailAsync)
					})
					ui.Show(func() bool { return m.detailTabSig.Get() == "工作区" }, func() {
						m.buildWorktreePanel()
					})
				})
			})
			inner := ui.Splitter(ui.Horizontal, mid, right, m.DetailRatioSig).Fill()
			ui.Splitter(ui.Horizontal, sidebar, inner, m.SidebarRatioSig).Fill()
		})
	})
}

func (m *Model) mountDialogs(rootCol *ui.Node) {
	rootCol.Dialog(m.NewBranchOpenSig, ui.DialogOptions{Title: "新建分支", Width: 460}, func() {
		ui.Column().FillWidth().Gap(4).Children(func() {
			ui.FormField("新分支名称",
				ui.TextInput(m.NewBranchNameSig).Key("rl-new-branch-name").Placeholder("feature/...").OnSubmit(m.SubmitNewBranchAsync),
			).FieldError(m.NewBranchErrorSig)
			ui.FormField("起始位置 (分支/提交哈希)",
				ui.TextInput(m.NewBranchStartSig).Key("rl-new-branch-start"),
			)
			ui.Row().Gap(8).Justify(ui.JustifyEnd).FillWidth().Children(func() {
				ui.Button("取消").Key("rl-new-branch-cancel").OnClick(func() { m.NewBranchOpenSig.Set(false) })
				ui.PrimaryButton("创建并切换").Key("rl-new-branch-submit").OnClick(m.SubmitNewBranchAsync)
			})
		})
	})

	rootCol.Dialog(m.CheckoutConfirmOpenSig, ui.DialogOptions{
		Title: "确认切换分支", Width: 440,
		OnClose: func(ui.DialogCloseReason) { m.CheckoutTargetSig.Set("") },
	}, func() {
		ui.Column().FillWidth().Gap(12).Children(func() {
			ui.Text(func() string { return "目标分支：" + m.CheckoutTargetSig.Get() })
			ui.Wrap(func() string {
				st := m.WorktreeStatusSig.Get()
				n := len(st.Staged) + len(st.Unstaged) + len(st.Untracked)
				return fmt.Sprintf("当前工作区有 %d 个未提交变更文件/条目，直接切换可能导致冲突。确认仍要切换到该分支？", n)
			})
			ui.Row().Gap(8).Justify(ui.JustifyEnd).FillWidth().Children(func() {
				ui.Button("取消").Key("rl-checkout-cancel").OnClick(func() {
					m.CheckoutConfirmOpenSig.Set(false)
					m.CheckoutTargetSig.Set("")
				})
				ui.PrimaryButton("确认切换").Key("rl-checkout-confirm").OnClick(func() {
					target := m.CheckoutTargetSig.Peek()
					m.CheckoutConfirmOpenSig.Set(false)
					m.CheckoutBranchAsync(target)
				})
			})
		})
	})

	rootCol.Dialog(m.AboutOpenSig, ui.DialogOptions{Title: "关于 RepoLens", Width: 420}, func() {
		ui.Column().FillWidth().Gap(8).Children(func() {
			ui.Title(AppName)
			ui.Text("版本 " + m.version).Key("rl-about-version")
			ui.Wrap("纯 Go 无 cgo Git 工作台，基于 Kite 构建")
			ui.Text("Bundle ID: " + DefaultBundleID).Foreground(ui.ThemeMuted)
		})
	})

	rootCol.Dialog(m.ShortcutsOpenSig, ui.DialogOptions{Title: "键盘快捷键", Width: 520}, func() {
		ui.Column().FillWidth().Gap(8).Children(func() {
			for _, sc := range KeyboardShortcuts() {
				sc := sc
				ui.Row().FillWidth().Gap(16).Children(func() {
					ui.Text(sc[0]).Width(110).Foreground(ui.ThemeAccent)
					ui.Text(sc[1]).Grow(1)
				})
			}
		})
	})

	rootCol.Dialog(m.CleanupOpenSig, ui.DialogOptions{
		Title: "清理本地分支", Width: 460,
		OnClose: func(ui.DialogCloseReason) {
			m.CleanupConfirmOpenSig.Set(false)
			m.CleanupSelectedSig.Set([]string{})
		},
	}, func() {
		ui.Column().FillWidth().Gap(8).Children(func() {
			ui.Text("选择要删除的本地分支（当前分支不可选，仅删除已合并分支）。").Foreground(ui.ThemeMuted)
			ui.TreeMulti(
				m.cleanupBranchRoots,
				func(refNode) []refNode { return nil },
				func(n refNode) string { return n.RefName },
				func(n refNode) string { return n.Label },
				m.CleanupSelectedSig,
			).RowHeight(28).Height(220).FillWidth().ContextMenu(
				ui.MenuItem{Title: "复制选中分支名", Shortcut: "C", Modifiers: ui.ModCmd, Action: ui.MenuActionCopy},
			).Key("rl-cleanup-tree")
			ui.Text(func() string { return fmt.Sprintf("已选 %d 个分支", len(m.CleanupSelectedSig.Get())) }).Key("rl-cleanup-count")
			ui.Row().Gap(8).Justify(ui.JustifyEnd).FillWidth().Children(func() {
				ui.Button("取消").Key("rl-cleanup-cancel").OnClick(func() { m.CleanupOpenSig.Set(false) })
				ui.Show(func() bool { return len(m.CleanupSelectedSig.Get()) > 0 && !m.cleanupBusySig.Get() }, func() {
					ui.PrimaryButton("删除所选…").Key("rl-cleanup-delete").OnClick(func() { m.CleanupConfirmOpenSig.Set(true) })
				}, func() {
					ui.PrimaryButton("删除所选…").Key("rl-cleanup-delete").Disabled(true)
				})
			})
		})
	})

	rootCol.Dialog(m.CleanupConfirmOpenSig, ui.DialogOptions{Title: "确认删除本地分支", Width: 420}, func() {
		ui.Column().FillWidth().Gap(10).Children(func() {
			ui.Wrap(func() string {
				sel := m.CleanupSelectedSig.Get()
				return fmt.Sprintf("将删除以下 %d 个本地分支：\n%s", len(sel), strings.Join(sel, "\n"))
			})
			ui.Wrap("仅已合并到当前分支的分支会被删除；未合并分支会失败并保留。").Foreground(ui.ThemeMuted)
			ui.Row().Gap(8).Justify(ui.JustifyEnd).FillWidth().Children(func() {
				ui.Button("取消").Key("rl-cleanup-confirm-cancel").OnClick(func() { m.CleanupConfirmOpenSig.Set(false) })
				ui.PrimaryButton("确认删除").Key("rl-cleanup-confirm").OnClick(m.ConfirmCleanupBranches)
			})
		})
	})

	rootCol.Dialog(m.UpdateDialogOpenSig, ui.DialogOptions{Title: "软件更新", Width: 500}, func() {
		ui.Column().FillWidth().Gap(10).Children(func() {
			ui.Show(func() bool {
				m.serviceGenSig.Get()
				s := m.UpdaterService()
				return s.Available() && s.Model() != nil
			}, func() {
				ui.DynamicOn(func() int { return m.serviceGenSig.Get() }, func(int) {
					s := m.UpdaterService()
					if !s.Available() || s.Model() == nil {
						return
					}
					update.UpdatePromptView(s.Model(), update.UpdatePromptOptions{
						Title:          "软件更新",
						Width:          500,
						CurrentVersion: func() string { return m.version },
						VersionText: func(cur, target string) string {
							switch {
							case cur != "" && target != "":
								return "当前版本 " + cur + " · 目标版本 " + target
							case cur != "":
								return "当前版本 " + cur
							case target != "":
								return "目标版本 " + target
							default:
								return ""
							}
						},
						StatusText: updsvc.StatusText,
						OnInstall:  func() error { return m.UpdaterService().InstallAndRelaunch() },
						OnOpenSettings: func() {
							if fn := m.cfg.Hooks.OpenSettingsWindow; fn != nil {
								fn()
							}
						},
						Labels: update.UpdatePromptLabels{
							Check:        "检查更新",
							Download:     "下载更新",
							Install:      "重启并安装",
							Cancel:       "取消",
							OpenSettings: "打开设置",
						},
						KeyPrefix: "rl-update",
					})
				})
			}, func() {
				ui.Wrap(m.updUnavailableText).Foreground(ui.ThemeMuted).Key("rl-update-unavailable")
				ui.Button("打开设置").Key("rl-update-open-settings").OnClick(func() {
					if fn := m.cfg.Hooks.OpenSettingsWindow; fn != nil {
						fn()
					}
				})
			})
			ui.Row().Gap(8).Justify(ui.JustifyEnd).FillWidth().Children(func() {
				ui.Button("关闭").Key("rl-update-close").OnClick(func() { m.UpdateDialogOpenSig.Set(false) })
			})
		})
	})
}

// MainView returns the main RepoLens window view function. It builds once;
// welcome/workbench and detail tabs switch via ui.Show branches.
func (m *Model) MainView() func() {
	return func() {
		ctx := ui.CurrentContext()
		rootCol := ui.Column().Fill().Key("rl-main")
		// Dragging a repository directory anywhere onto the window opens it.
		rootCol.OnDropFiles(func(paths []string) {
			if len(paths) > 0 {
				m.OpenRepoAsync(paths[0])
			}
		})

		m.mu.Lock()
		if ctx != nil {
			m.eng = ctx.Engine()
		}
		warns := append([]string(nil), m.startupMsg...)
		m.startupMsg = nil
		m.mu.Unlock()

		toaster := ui.NewToaster(rootCol)
		m.mu.Lock()
		m.toaster = toaster
		m.mu.Unlock()

		if len(warns) > 0 && ctx != nil {
			ctx.Post(func() {
				for _, w := range warns {
					m.Notify(w, ui.ToastWarning)
				}
			})
		}

		detailAsync := ui.NewAsync(func() detailKey {
			return detailKey{RepoRoot: m.RepoPathSig.Get(), Hash: m.SelectedHashSig.Get()}
		}, func(ctx context.Context, k detailKey) (gitsvc.CommitDetail, error) {
			if k.RepoRoot == "" || k.Hash == "" {
				return gitsvc.CommitDetail{}, nil
			}
			rp := m.currentRepo()
			if rp == nil || rp.Root != k.RepoRoot {
				return gitsvc.CommitDetail{}, nil
			}
			return rp.CommitDetail(ctx, k.Hash)
		})

		diffAsync := ui.NewAsync(func() diffKey {
			return diffKey{
				RepoRoot: m.RepoPathSig.Get(),
				Hash:     m.SelectedHashSig.Get(),
				Spec:     m.diffSpecSig.Get(),
				Ctx:      int(math.Round(m.DiffContextSig.Get())),
				Reload:   m.diffReloadSig.Get(),
			}
		}, func(ctx context.Context, k diffKey) (diffPayload, error) {
			if k.RepoRoot == "" {
				return diffPayload{}, nil
			}
			rp := m.currentRepo()
			if rp == nil || rp.Root != k.RepoRoot {
				return diffPayload{}, nil
			}
			var (
				raw   string
				err   error
				label string
			)
			switch k.Spec.Mode {
			case diffModeWorktree:
				if k.Spec.Path == "" {
					return diffPayload{}, nil
				}
				raw, err = rp.FileDiff(ctx, k.Spec.Path, k.Spec.Staged)
				stageLabel := "未暂存"
				if k.Spec.Staged {
					stageLabel = "已暂存"
				}
				label = "工作区差异（" + stageLabel + "）· " + k.Spec.Path
			case diffModeCommitFile:
				if k.Hash == "" || k.Spec.Path == "" {
					return diffPayload{}, nil
				}
				raw, err = rp.CommitDiff(ctx, k.Hash, k.Spec.Path, k.Ctx)
				label = "文件差异 · " + k.Spec.Path + " @ " + shortHash7(k.Hash)
			default:
				if k.Hash == "" {
					return diffPayload{}, nil
				}
				raw, err = rp.CommitDiff(ctx, k.Hash, "", k.Ctx)
				label = "提交 Diff · " + shortHash7(k.Hash)
			}
			if err != nil {
				return diffPayload{}, err
			}
			return diffPayload{Label: label, Rows: parseDiffRows(raw)}, nil
		})

		// Bridge non-reactive or external selection sources without writing in
		// Effects: ui.Watch runs callbacks in untracked scope.
		ui.Watch(m.SelectedHashSig.Get, func(hash, _ string) {
			// Selecting another commit resets any single-file/worktree override
			// only when the override belongs to a commit context.
			sp := m.diffSpecSig.Peek()
			if sp.Mode == diffModeCommitFile {
				m.diffSpecSig.Set(diffSpec{Mode: diffModeCommit})
			}
		})
		// Two-way convergence between TableMulti's []string selection and the
		// single primary hash driving the detail preview. All callbacks run in
		// ui.Watch untracked scope (plus a post-mount initial sync) and write only
		// on actual change.
		syncHashesFromPrimary := func(hash string) {
			cur := m.SelectedHashesSig.Peek()
			if hash == "" {
				if len(cur) > 0 {
					m.SelectedHashesSig.Set(nil)
				}
				return
			}
			if !slices.Contains(cur, hash) {
				m.SelectedHashesSig.Set([]string{hash})
			}
		}
		ui.Watch(m.SelectedHashSig.Get, func(hash, _ string) { syncHashesFromPrimary(hash) })
		if ctx != nil {
			// Defer initial reconciliation outside view build (WatchOn(true) would
			// write synchronously during view build and trip OwnedWrites diag).
			ctx.Post(func() { syncHashesFromPrimary(m.SelectedHashSig.Peek()) })
		}
		ui.Watch(func() string { return strings.Join(m.SelectedHashesSig.Get(), "\n") }, func(joined, _ string) {
			var keys []string
			if joined != "" {
				keys = strings.Split(joined, "\n")
			}
			if len(keys) == 0 {
				if m.SelectedHashSig.Peek() != "" {
					m.SelectedHashSig.Set("")
				}
				return
			}
			if m.SelectedHashSig.Peek() != keys[0] {
				m.SelectedHashSig.Set(keys[0])
			}
		})
		ui.Watch(m.treeSelectedSig.Get, func(key, _ string) {
			switch {
			case len(key) > 6 && key[:6] == "local:":
				m.selectRef(key[6:])
			case len(key) > 7 && key[:7] == "remote:":
				m.selectRef(key[7:])
			case len(key) > 4 && key[:4] == "tag:":
				m.selectRef(key[4:])
			}
		})
		ui.Watch(m.SelectedBranchSig.Get, func(v, _ string) {
			if v == "" {
				return
			}
			if m.activeRefSig.Peek() == v {
				return
			}
			m.activeRefSig.Set(v)
			m.reloadCommitsAsync()
		})
		ui.Watch(m.SinceDateSig.Get, func(v, _ string) {
			m.applySinceFilter(v)
		})
		ui.Watch(m.ShowRemoteBranchesSig.Get, func(v, _ bool) {
			m.BranchOptionsSig.Set(branchOptions(m.branchesSig.Peek(), v))
			if rp := m.currentRepo(); rp != nil {
				m.RefreshAsync()
			}
		})

		m.mountDialogs(rootCol)
		rootCol.Children(func() {
			ui.Show(func() bool { return m.RepoPathSig.Get() != "" }, func() {
				m.buildWorkbench(detailAsync, diffAsync)
			}, func() {
				m.buildWelcome()
			})
		})
	}
}
