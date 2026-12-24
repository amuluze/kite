package kite

import "sync"

// StatusItemOptions configures a macOS menu-bar status item (NSStatusItem).
// Clicking the status item opens its attached native menu (Menus). SymbolName,
// when non-empty, sets an SF Symbol template-style image on the status button;
// otherwise Title text is shown. Tooltip is shown on hover.
type StatusItemOptions struct {
	Title      string
	Tooltip    string
	SymbolName string
	Menus      []Menu
}

// StatusItem is a menu-bar status item handle. Close is idempotent and cleans
// up its native NSMenu callback tags and NSStatusItem registration.
type StatusItem struct {
	closeOnce  sync.Once
	closeFn    func()
	setTitleFn func(string)
	setMenuFn  func(...Menu) error
}

// SetTitle updates the status item's text title. Safe on nil or closed handles.
func (s *StatusItem) SetTitle(title string) {
	if s == nil || s.setTitleFn == nil {
		return
	}
	s.setTitleFn(title)
}

// SetMenu replaces the status item's native dropdown menu in place (no need to
// recreate the NSStatusItem). Returns an error on nil or closed status item.
func (s *StatusItem) SetMenu(menus ...Menu) error {
	if s == nil || s.setMenuFn == nil {
		return errStatusItemClosed
	}
	return s.setMenuFn(menus...)
}

// Close removes the status item from the menu bar and releases its resources.
// Safe to call multiple times or on nil receivers.
func (s *StatusItem) Close() {
	if s == nil {
		return
	}
	s.closeOnce.Do(func() {
		if s.closeFn != nil {
			s.closeFn()
		}
	})
}
