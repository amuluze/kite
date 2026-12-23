package kite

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
