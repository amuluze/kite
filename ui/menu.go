package ui

// MenuAction selects a built-in text editing command for a MenuItem. Commands
// run on the UI thread and route to the focused text widget (or a window's
// focused text widget for application menus).
type MenuAction uint8

const (
	// MenuActionNone leaves MenuItem as a normal OnClick item.
	MenuActionNone MenuAction = iota
	// MenuActionUndo undoes the last text edit (Cmd+Z semantics).
	MenuActionUndo
	// MenuActionRedo redoes an undone edit (Shift+Cmd+Z semantics).
	MenuActionRedo
	// MenuActionCut cuts selected text to the clipboard (disabled for passwords).
	MenuActionCut
	// MenuActionCopy copies selected text in text widgets (disabled for
	// passwords) or selected rows in focused List/Table/Tree containers.
	MenuActionCopy
	// MenuActionPaste pastes clipboard text into the selection.
	MenuActionPaste
	// MenuActionSelectAll selects all text in a focused text widget, or all
	// current rows in a focused multi-select List/TableMulti/TreeMulti.
	MenuActionSelectAll
)

// MenuItem describes a native menu entry. Exactly one content form applies:
//   - Separator: renders a separator line.
//   - Items != nil: renders a submenu titled Title; OnClick is ignored.
//   - Otherwise: a command item that invokes OnClick when selected.
//
// Shortcut is the AppKit key equivalent (for example "q" or ","). A non-empty
// Shortcut with zero Modifiers defaults to Command on macOS. Checked draws a
// checkmark. Disabled greys out the item; items with a built-in Action also
// enable/disable dynamically through native menu validation.
// Action selects a built-in editing command and takes precedence over OnClick
// when used through App.SetMenu or Node.ContextMenu.
type MenuItem struct {
	Title     string
	Shortcut  string
	Modifiers Modifiers
	Action    MenuAction
	Checked   bool
	Disabled  bool
	Separator bool
	Items     []MenuItem
	OnClick   func()
	// Key is an optional stable identifier used by App.MenuHandle(key) to
	// update Checked/Disabled/Title in place without rebuilding the menu bar.
	Key string
	// Selector, when non-empty and Action is MenuActionNone, uses a native
	// AppKit action selector with a nil target (first responder chain, e.g.
	// "terminate:", "performClose:", "hide:") instead of OnClick.
	Selector string
}

func cloneMenuItems(items []MenuItem) []MenuItem {
	if items == nil {
		return nil
	}
	out := make([]MenuItem, len(items))
	for i, it := range items {
		out[i] = it
		out[i].Items = cloneMenuItems(it.Items)
	}
	return out
}
