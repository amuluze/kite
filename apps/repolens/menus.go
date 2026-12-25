package main

import (
	"fmt"
	"strings"

	"github.com/amuluze/kite"
	"github.com/amuluze/kite/apps/repolens/internal/appui"
	"github.com/amuluze/kite/ui"
)

// repoDependentMenuKeys are menu items that only make sense with an open repo.
var repoDependentMenuKeys = []string{
	"menu-close-repo",
	"menu-refresh",
	"menu-fetch",
	"menu-new-branch",
	"menu-checkout-selected",
	"menu-load-more",
}

func recentMenuSignature(recent []string) string {
	return strings.Join(recent, "\x00")
}

func (r *appRuntime) recentMenuItems() []kite.MenuItem {
	recent := r.model.SnapshotPrefs().RecentRepos
	if len(recent) == 0 {
		return []kite.MenuItem{{Title: "（无最近打开的仓库）", Disabled: true}}
	}
	items := make([]kite.MenuItem, 0, len(recent))
	for i, p := range recent {
		path := p // capture loop variable copy per closure
		items = append(items, kite.MenuItem{
			Title: path,
			Key:   fmt.Sprintf("menu-recent-%d", i),
			OnClick: func() {
				r.focusMain()
				r.model.OpenRepoAsync(path)
			},
		})
	}
	return items
}

// buildMainMenus builds the application menu bar: App, File, Edit (Kite's
// built-in MenuAction items preserved verbatim), Repository, View, Window, Help.
func (r *appRuntime) buildMainMenus() []kite.Menu {
	m := r.model
	mode := m.ThemeModeSig.Peek()
	hasRepo := m.RepoPathSig.Peek() != ""

	// Start from DefaultMainMenu to keep native selectors and the 7 built-in
	// Edit MenuAction items (Undo/Redo/Cut/Copy/Paste/SelectAll).
	base := kite.DefaultMainMenu()
	var defaultEdit, defaultWindow kite.Menu
	if len(base) >= 3 {
		defaultEdit = base[1]
		defaultWindow = base[2]
	} else {
		defaultEdit = kite.Menu{Title: "Edit"}
		defaultWindow = kite.Menu{Title: "Window"}
	}

	appItems := []kite.MenuItem{
		{
			Title: "关于 RepoLens",
			Key:   "menu-about",
			OnClick: func() {
				r.focusMain()
				m.AboutOpenSig.Set(true)
			},
		},
		{
			Title: "检查更新…",
			Key:   "menu-check-updates",
			OnClick: func() {
				r.focusMain()
				m.OpenUpdateDialog()
			},
		},
		{Separator: true},
		{
			Title:     "设置…",
			Shortcut:  ",",
			Modifiers: ui.ModCmd,
			Key:       "menu-settings",
			OnClick:   r.openSettingsWindow,
		},
		{Separator: true},
	}
	// Preserve Hide / Hide Others / Show All / separator / Quit with original
	// system Selectors from DefaultMainMenu's app menu (indices 2..6).
	if len(base) > 0 && len(base[0].Items) >= 7 {
		appItems = append(appItems, base[0].Items[2:]...)
	} else {
		appItems = append(appItems,
			kite.MenuItem{Title: "隐藏 RepoLens", Selector: "hide:", Shortcut: "h", Modifiers: ui.ModCmd},
			kite.MenuItem{Selector: "terminate:", Title: "退出 RepoLens", Shortcut: "q", Modifiers: ui.ModCmd},
		)
	}
	fileMenu := kite.Menu{
		Title: "File",
		Items: []kite.MenuItem{
			{
				Title:     "打开仓库…",
				Shortcut:  "o",
				Modifiers: ui.ModCmd,
				Key:       "menu-open-repo",
				OnClick:   func() { m.OpenRepoFromDialog() },
			},
			{
				Title: "最近打开",
				Key:   "menu-recent",
				Items: r.recentMenuItems(),
			},
			{Separator: true},
			{
				Title:    "关闭仓库",
				Key:      "menu-close-repo",
				Disabled: !hasRepo,
				OnClick:  m.CloseRepo,
			},
		},
	}

	repoMenu := kite.Menu{
		Title: "Repository",
		Items: []kite.MenuItem{
			{
				Title:     "刷新",
				Shortcut:  "r",
				Modifiers: ui.ModCmd,
				Key:       "menu-refresh",
				Disabled:  !hasRepo,
				OnClick:   m.RefreshAsync,
			},
			{
				Title:     "Fetch origin",
				Shortcut:  "f",
				Modifiers: ui.ModCmd | ui.ModShift,
				Key:       "menu-fetch",
				Disabled:  !hasRepo,
				OnClick:   m.FetchAsync,
			},
			{
				Title:     "新建分支…",
				Shortcut:  "b",
				Modifiers: ui.ModCmd,
				Key:       "menu-new-branch",
				Disabled:  !hasRepo,
				OnClick:   func() { m.OpenNewBranchDialog("") },
			},
			{
				Title:    "切换到选中的分支",
				Key:      "menu-checkout-selected",
				Disabled: !hasRepo,
				OnClick:  func() { m.RequestCheckout(m.SelectedBranchSig.Peek()) },
			},
			{
				Title:    "加载更多提交",
				Key:      "menu-load-more",
				Disabled: !hasRepo,
				OnClick:  m.LoadMoreCommitsAsync,
			},
		},
	}

	viewMenu := kite.Menu{
		Title: "View",
		Items: []kite.MenuItem{
			{
				Title: "外观",
				Key:   "menu-appearance",
				Items: []kite.MenuItem{
					{
						Title:   "跟随系统",
						Key:     "menu-theme-system",
						Checked: mode == "system" || mode == "",
						OnClick: func() { m.SetThemeMode("system") },
					},
					{
						Title:   "浅色",
						Key:     "menu-theme-light",
						Checked: mode == "light",
						OnClick: func() { m.SetThemeMode("light") },
					},
					{
						Title:   "深色",
						Key:     "menu-theme-dark",
						Checked: mode == "dark",
						OnClick: func() { m.SetThemeMode("dark") },
					},
				},
			},
		},
	}

	helpMenu := kite.Menu{
		Title: "Help",
		Items: []kite.MenuItem{
			{
				Title:     "键盘快捷键",
				Shortcut:  "/",
				Modifiers: ui.ModCmd | ui.ModShift,
				Key:       "menu-shortcuts",
				OnClick: func() {
					r.focusMain()
					m.ShortcutsOpenSig.Set(true)
				},
			},
		},
	}

	return []kite.Menu{
		{Title: appui.AppName, Items: appItems},
		fileMenu,
		defaultEdit,
		repoMenu,
		viewMenu,
		defaultWindow,
		helpMenu,
	}
}

func (r *appRuntime) buildStatusMenus() []kite.Menu {
	m := r.model
	return []kite.Menu{{
		Title: appui.AppName,
		Items: []kite.MenuItem{
			{
				Title:   "显示主窗口",
				Key:     "status-show-main",
				OnClick: r.focusMain,
			},
			{
				Title:   "打开仓库…",
				Key:     "status-open-repo",
				OnClick: func() { m.OpenRepoFromDialog() },
			},
			{
				Title: "刷新仓库",
				Key:   "status-refresh",
				OnClick: func() {
					if m.RepoPathSig.Peek() != "" {
						m.RefreshAsync()
					}
				},
			},
			{
				Title: "新建分支…",
				Key:   "status-new-branch",
				OnClick: func() {
					if m.RepoPathSig.Peek() != "" {
						r.focusMain()
						m.OpenNewBranchDialog("")
					}
				},
			},
			{
				Title: "软件更新…",
				Key:   "status-update",
				OnClick: func() {
					r.focusMain()
					m.OpenUpdateDialog()
				},
			},
			{Separator: true},
			{
				Title: "退出 RepoLens",
				Key:   "status-quit",
				OnClick: func() {
					_ = m.SaveSettings()
					r.a.Quit()
				},
			},
		},
	}}
}

func (r *appRuntime) installMenus() error {
	r.recentSig = recentMenuSignature(r.model.SnapshotPrefs().RecentRepos)
	if err := r.a.SetMenu(r.buildMainMenus()...); err != nil {
		return fmt.Errorf("repolens: set main menu: %w", err)
	}
	r.menuInstalled = true
	return nil
}

// syncState refreshes window title, menu Checked/Disabled flags, the dynamic
// "Recent" submenu (only on list change) and status item title (only on change).
func (r *appRuntime) syncState() {
	if r.model == nil {
		return
	}
	if r.mainWin != nil {
		r.mainWin.SetTitle(r.currentWindowTitle())
	}

	if sig := recentMenuSignature(r.model.SnapshotPrefs().RecentRepos); sig != r.recentSig || !r.menuInstalled {
		if err := r.installMenus(); err != nil {
			// Never fail a state callback; next state change retries SetMenu.
			return
		}
	}

	hasRepo := r.model.RepoPathSig.Peek() != ""
	for _, key := range repoDependentMenuKeys {
		// Always resolve a fresh handle: SetMenu bumps the generation and
		// stale handles silently do nothing.
		if h := r.a.MenuHandle(key); h != nil {
			h.SetDisabled(!hasRepo)
		}
	}

	mode := r.model.ThemeModeSig.Peek()
	themeChecks := map[string]bool{
		"menu-theme-system": mode == "system" || mode == "",
		"menu-theme-light":  mode == "light",
		"menu-theme-dark":   mode == "dark",
	}
	for key, checked := range themeChecks {
		if h := r.a.MenuHandle(key); h != nil {
			h.SetChecked(checked)
		}
	}

	if r.statusItem != nil {
		short := r.statusShortTitle()
		if short != r.lastStatusTitle {
			r.statusItem.SetTitle(short)
			r.lastStatusTitle = short
		}
	}
}
