//go:build darwin && !ios

package macos

import (
	"errors"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// StatusItemOptions configures a menu-bar status item (NSStatusItem).
type StatusItemOptions struct {
	Title      string
	Tooltip    string
	SymbolName string // optional SF Symbol name (macOS 11+); Title used if empty/no symbol
	Menus      []MenuSpec
}

var (
	statusMsgOnce     sync.Once
	msgStatusItemInit func(bar id, s objc.SEL, length float64) id
)

// StatusItem wraps a retained NSStatusItem with an optional native NSMenu.
type StatusItem struct {
	bar    id
	si     id
	menu   id
	tags   []int
	closed atomic.Bool
	target id
}

// NewStatusItem creates a status item whose native NSMenu actions target this App's delegate.
func (a *App) NewStatusItem(opts StatusItemOptions) (*StatusItem, error) {
	if a == nil || a.app == 0 {
		return nil, errors.New("kite: app not initialized")
	}
	return NewStatusItem(a.delegate, opts)
}

// NewStatusItem creates a system status-bar item. It must be called on the main
// thread (AppKit status bar requirement).
func NewStatusItem(target id, opts StatusItemOptions) (*StatusItem, error) {
	if !isMainThread() {
		return nil, errors.New("kite: NewStatusItem must be called on the main thread")
	}
	statusMsgOnce.Do(func() {
		load()
		purego.RegisterFunc(&msgStatusItemInit, msgSendAddr)
	})
	bar := send(class("NSStatusBar"), "systemStatusBar")
	if bar == 0 {
		return nil, errors.New("kite: NSStatusBar.systemStatusBar unavailable")
	}
	// NSVariableStatusItemLength = -1.0
	si := msgStatusItemInit(bar, sel("statusItemWithLength:"), -1.0)
	if si == 0 {
		return nil, errors.New("kite: statusItemWithLength failed")
	}
	retain(si)
	st := &StatusItem{bar: bar, si: si, target: target}
	st.SetTitle(opts.Title)
	if opts.Tooltip != "" {
		s := nsString(opts.Tooltip)
		if btn := send(si, "button"); btn != 0 {
			send(btn, "setToolTip:", uintptr(s))
		}
		release(s)
	}
	if opts.SymbolName != "" {
		s := nsString(opts.SymbolName)
		img := send(class("NSImage"), "imageWithSystemSymbolName:accessibilityDescription:", uintptr(s), 0)
		release(s)
		if img != 0 {
			if btn := send(si, "button"); btn != 0 {
				send(btn, "setImage:", uintptr(img))
			}
		}
	}
	if len(opts.Menus) > 0 {
		if err := st.SetMenu(opts.Menus); err != nil {
			st.Close()
			return nil, err
		}
	}
	return st, nil
}

// SetTitle updates the status item button's text title.
func (s *StatusItem) SetTitle(title string) {
	if s == nil || s.closed.Load() || s.si == 0 {
		return
	}
	btn := send(s.si, "button")
	if btn == 0 {
		return
	}
	ns := nsString(title)
	msgSetTitle(btn, sel("setTitle:"), ns)
	release(ns)
}

// SetMenu builds and attaches a native NSMenu to the status item (shown on click).
func (s *StatusItem) SetMenu(menus []MenuSpec) error {
	if s == nil || s.closed.Load() || s.si == 0 {
		return errors.New("kite: status item is closed")
	}
	if !isMainThread() {
		return errors.New("kite: StatusItem.SetMenu must be called on the main thread")
	}
	// Build menu using target delegate so kiteMenuItemAction: reaches runMenuItemAction.
	m := initMenu("")
	var tags []int
	buildMenuItems(m, menusToItems(menus), s.target, &tags)
	if s.menu != 0 {
		send(s.si, "setMenu:", 0)
		clearMenuTags(s.tags)
		release(s.menu)
	}
	s.menu = m // retained from initMenu
	s.tags = tags
	send(s.si, "setMenu:", uintptr(m))
	return nil
}

func menusToItems(menus []MenuSpec) []MenuItemSpec {
	var out []MenuItemSpec
	for i, m := range menus {
		if i > 0 {
			out = append(out, MenuItemSpec{Separator: true})
		}
		out = append(out, m.Items...)
	}
	return out
}

// Handle returns the underlying NSStatusItem pointer as uintptr (0 after Close).
func (s *StatusItem) Handle() uintptr {
	if s == nil || s.closed.Load() {
		return 0
	}
	return uintptr(s.si)
}

// Close removes the status item from the system status bar, unregisters its
// menu callback tags and releases retained ObjC references. Idempotent.
func (s *StatusItem) Close() {
	if s == nil || !s.closed.CompareAndSwap(false, true) {
		return
	}
	if s.si != 0 {
		send(s.bar, "removeStatusItem:", uintptr(s.si))
	}
	if s.tags != nil {
		clearMenuTags(s.tags)
		s.tags = nil
	}
	if s.menu != 0 {
		release(s.menu)
		s.menu = 0
	}
	if s.si != 0 {
		release(s.si)
		s.si = 0
	}
}
