package kite

import "github.com/amuluze/kite/ui"

// Menu is one top-level menu in the application menu bar. On macOS the first
// menu occupies the application menu position (its visible title is managed
// by the system).
type Menu struct {
	Title string
	Items []MenuItem
}

// MenuItem describes an entry in a Menu or a nested submenu. Exactly one
// content form applies per entry:
//   - Separator: renders a separator line.
//   - Items != nil: renders a submenu titled Title; OnClick is ignored.
//   - Otherwise: a command item that invokes OnClick when selected.
//
// Shortcut is the AppKit key equivalent (for example "q" or ","). A non-empty
// Shortcut with zero Modifiers defaults to Command. Checked draws a checkmark
// and Disabled greys out the item (menus do not auto-override these states).
type MenuItem struct {
	Title     string
	Shortcut  string
	Modifiers ui.Modifiers
	Checked   bool
	Disabled  bool
	Separator bool
	Items     []MenuItem
	OnClick   func()
}
