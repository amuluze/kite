package app

import "github.com/amuluze/kite/ui"

// Menu is one top-level menu in the application menu bar. On macOS the first
// menu occupies the application menu position (its visible title is managed
// by the system).
type Menu struct {
	Title string
	Items []MenuItem
}

// MenuItem is an alias for ui.MenuItem, shared by application menus and node
// context menus.
type MenuItem = ui.MenuItem

// DefaultMainMenu returns Kite's standard macOS main menu structure: an
// application menu (About, Hide, Hide Others, Show All, Quit), an Edit menu
// wired to ui.MenuAction editing commands, and a Window menu (Minimize, Zoom,
// Close via performClose: so OnShouldClose runs, and Bring All to Front).
// NewApp installs this menu by default; App.SetDefaultMenu(false) or
// App.SetMenu(...) replaces it. Returned slices are freshly allocated per call.
func DefaultMainMenu() []Menu {
	return []Menu{
		{
			Title: "Kite",
			Items: []MenuItem{
				{Title: "About Kite", Selector: "orderFrontStandardAboutPanel:", Key: "app.about"},
				{Separator: true},
				{Title: "Hide Kite", Selector: "hide:", Shortcut: "h", Modifiers: ui.ModCmd, Key: "app.hide"},
				{Title: "Hide Others", Selector: "hideOtherApplications:", Shortcut: "h", Modifiers: ui.ModCmd | ui.ModAlt, Key: "app.hide-others"},
				{Title: "Show All", Selector: "unhideAllApplications:", Key: "app.show-all"},
				{Separator: true},
				{Title: "Quit Kite", Selector: "terminate:", Shortcut: "q", Modifiers: ui.ModCmd, Key: "app.quit"},
			},
		},
		{
			Title: "Edit",
			Items: []MenuItem{
				{Title: "Undo", Action: ui.MenuActionUndo, Shortcut: "z", Modifiers: ui.ModCmd},
				{Title: "Redo", Action: ui.MenuActionRedo, Shortcut: "z", Modifiers: ui.ModCmd | ui.ModShift},
				{Separator: true},
				{Title: "Cut", Action: ui.MenuActionCut, Shortcut: "x", Modifiers: ui.ModCmd},
				{Title: "Copy", Action: ui.MenuActionCopy, Shortcut: "c", Modifiers: ui.ModCmd},
				{Title: "Paste", Action: ui.MenuActionPaste, Shortcut: "v", Modifiers: ui.ModCmd},
				{Title: "Select All", Action: ui.MenuActionSelectAll, Shortcut: "a", Modifiers: ui.ModCmd},
			},
		},
		{
			Title: "Window",
			Items: []MenuItem{
				{Title: "Minimize", Selector: "performMiniaturize:", Shortcut: "m", Modifiers: ui.ModCmd},
				{Title: "Zoom", Selector: "performZoom:"},
				{Title: "Close", Selector: "performClose:", Shortcut: "w", Modifiers: ui.ModCmd},
				{Separator: true},
				{Title: "Bring All to Front", Selector: "arrangeInFront:"},
			},
		},
	}
}

// MenuHandle updates one native menu item in place without rebuilding the
// menu bar. Obtain one from App.MenuHandle(key) using MenuItem.Key. A handle is
// bound to the menu bar generation that produced it: after App.SetMenu or
// SetDefaultMenu replaces the menu bar, older handles return false and do
// nothing. All methods return false for nil receivers or missing items.
type MenuHandle struct {
	setCheckedFn  func(bool) bool
	setDisabledFn func(bool) bool
	setTitleFn    func(string) bool
}

// SetChecked updates the menu item's checkmark state in place. Returns false
// when the handle is nil, stale or the key is not present in the current bar.
func (h *MenuHandle) SetChecked(checked bool) bool {
	if h == nil || h.setCheckedFn == nil {
		return false
	}
	return h.setCheckedFn(checked)
}

// SetDisabled enables or disables the menu item in place and updates its
// auto-validation availability. Returns false for nil/stale handles.
func (h *MenuHandle) SetDisabled(disabled bool) bool {
	if h == nil || h.setDisabledFn == nil {
		return false
	}
	return h.setDisabledFn(disabled)
}

// SetTitle changes the menu item's visible title in place. Returns false for
// nil/stale handles.
func (h *MenuHandle) SetTitle(title string) bool {
	if h == nil || h.setTitleFn == nil {
		return false
	}
	return h.setTitleFn(title)
}
