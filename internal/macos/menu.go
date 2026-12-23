//go:build darwin && !ios

package macos

import (
	"errors"
	"sync"
	"sync/atomic"

	"github.com/amuluze/kite/ui"
)

const (
	nsKeyMaskShift = 1 << 17
	nsKeyMaskCtrl  = 1 << 18
	nsKeyMaskAlt   = 1 << 19
	nsKeyMaskCmd   = 1 << 20
)

// MenuItemSpec and MenuSpec are the native equivalents of kite.MenuItem/Menu,
// kept in internal/macos so ui stays platform-independent.
// Validate optionally supplies dynamic availability for built-in editing
// commands during NSMenu validation; static Disabled always takes precedence.
type MenuItemSpec struct {
	Title     string
	Shortcut  string
	Modifiers ui.Modifiers
	Checked   bool
	Disabled  bool
	Separator bool
	Items     []MenuItemSpec
	OnClick   func()
	Validate  func() bool
}

type MenuSpec struct {
	Title string
	Items []MenuItemSpec
}

type menuEntry struct {
	click    func()
	disabled bool
	validate func() bool
}

var (
	menuCallbackMu sync.Mutex
	menuEntries    = map[int]menuEntry{}
	menuTagSeq     atomic.Int64
)

func putMenuEntry(entry menuEntry) int {
	tag := int(menuTagSeq.Add(1))
	menuCallbackMu.Lock()
	menuEntries[tag] = entry
	menuCallbackMu.Unlock()
	return tag
}

func clearMenuTags(tags []int) {
	menuCallbackMu.Lock()
	for _, tag := range tags {
		delete(menuEntries, tag)
	}
	menuCallbackMu.Unlock()
}

func runMenuItemAction(sender id) {
	if sender == 0 {
		return
	}
	tag := sendInt(sender, "tag")
	if tag <= 0 {
		return
	}
	menuCallbackMu.Lock()
	entry, ok := menuEntries[tag]
	menuCallbackMu.Unlock()
	if ok && entry.click != nil {
		entry.click()
	}
}

// validateMenuItemEnabled is KiteAppDelegate's validateMenuItem: implementation.
// It combines static Disabled with the item's dynamic validator and updates
// NSMenuItem.isEnabled so AppKit's menu UI and key-equivalent checks agree.
func validateMenuItemEnabled(item id) bool {
	if item == 0 {
		return false
	}
	tag := sendInt(item, "tag")
	if tag <= 0 {
		return sendBool(item, "isEnabled")
	}
	menuCallbackMu.Lock()
	entry, ok := menuEntries[tag]
	menuCallbackMu.Unlock()
	if !ok {
		return sendBool(item, "isEnabled")
	}
	enabled := !entry.disabled
	if enabled && entry.validate != nil {
		enabled = entry.validate()
	}
	send(item, "setEnabled:", boolArg(enabled))
	return enabled
}

func shortcutMask(m ui.Modifiers) uintptr {
	if m == 0 {
		return nsKeyMaskCmd
	}
	var mask uintptr
	if m&ui.ModShift != 0 {
		mask |= nsKeyMaskShift
	}
	if m&ui.ModCtrl != 0 {
		mask |= nsKeyMaskCtrl
	}
	if m&ui.ModAlt != 0 {
		mask |= nsKeyMaskAlt
	}
	if m&ui.ModCmd != 0 {
		mask |= nsKeyMaskCmd
	}
	return mask
}

func initMenu(title string) id {
	ns := nsString(title)
	m := send(send(class("NSMenu"), "alloc"), "initWithTitle:", uintptr(ns))
	release(ns)
	// Auto-validation asks KiteAppDelegate validateMenuItem:, which honors
	// explicit Disabled as well as dynamic built-in command availability.
	send(m, "setAutoenablesItems:", 1)
	return m
}

func buildMenuItems(menu id, specs []MenuItemSpec, target id, tags *[]int) {
	for _, spec := range specs {
		if spec.Separator {
			// separatorItem is autoreleased; addItem retains it for the pool drain.
			send(menu, "addItem:", uintptr(send(class("NSMenuItem"), "separatorItem")))
			continue
		}
		title := nsString(spec.Title)
		key := nsString(spec.Shortcut)
		action := sel("kiteMenuItemAction:")
		item := send(send(class("NSMenuItem"), "alloc"), "initWithTitle:action:keyEquivalent:", uintptr(title), uintptr(action), uintptr(key))
		release(title)
		release(key)
		send(item, "setTarget:", uintptr(target))

		if spec.Items != nil {
			sub := initMenu(spec.Title)
			buildMenuItems(sub, spec.Items, target, tags)
			send(item, "setSubmenu:", uintptr(sub))
			release(sub)
		} else {
			send(item, "setKeyEquivalentModifierMask:", shortcutMask(spec.Modifiers))
			if spec.Checked {
				send(item, "setState:", 1)
			} else {
				send(item, "setState:", 0)
			}
			enabled := !spec.Disabled
			if enabled && spec.Validate != nil {
				enabled = spec.Validate()
			}
			send(item, "setEnabled:", boolArg(enabled))
			if spec.OnClick != nil || spec.Validate != nil {
				tag := putMenuEntry(menuEntry{click: spec.OnClick, disabled: spec.Disabled, validate: spec.Validate})
				send(item, "setTag:", uintptr(tag))
				*tags = append(*tags, tag)
			}
		}
		send(menu, "addItem:", uintptr(item))
		release(item)
	}
}

// buildMenuBar builds a retained NSMenu (caller releases). Pass target objects
// implementing kiteMenuItemAction: and validateMenuItem: (KiteAppDelegate).
func buildMenuBar(menus []MenuSpec, target id) (bar id, tags []int) {
	withPool(func() {
		bar = initMenu("")
		for _, m := range menus {
			sub := initMenu(m.Title)
			buildMenuItems(sub, m.Items, target, &tags)
			title := nsString(m.Title)
			emptyKey := nsString("")
			top := send(send(class("NSMenuItem"), "alloc"), "initWithTitle:action:keyEquivalent:", uintptr(title), 0, uintptr(emptyKey))
			release(title)
			release(emptyKey)
			send(top, "setSubmenu:", uintptr(sub))
			send(bar, "addItem:", uintptr(top))
			release(top)
			release(sub)
		}
	})
	return bar, tags
}

func buildContextMenu(specs []MenuItemSpec, target id) (menu id, tags []int) {
	withPool(func() {
		menu = initMenu("")
		buildMenuItems(menu, specs, target, &tags)
	})
	return menu, tags
}

// ShowContextMenu presents an AppKit context menu at the native right-click
// NSEvent. popUpContextMenu runs modally, so tags and menu storage are cleaned
// as soon as it returns. Must be called on the main thread.
func (w *Window) ShowContextMenu(event uintptr, specs []MenuItemSpec) {
	if w == nil || w.closed.Load() || w.view == 0 || w.app == nil || w.app.delegate == 0 ||
		event == 0 || len(specs) == 0 || !isMainThread() {
		return
	}
	menu, tags := buildContextMenu(specs, w.app.delegate)
	if sendInt(menu, "numberOfItems") == 0 {
		clearMenuTags(tags)
		release(menu)
		return
	}
	send(class("NSMenu"), "popUpContextMenu:withEvent:forView:", uintptr(menu), event, uintptr(w.view))
	clearMenuTags(tags)
	release(menu)
}

// SetMenu replaces the NSApplication main menu. It must run on the main thread.
func (a *App) SetMenu(menus []MenuSpec) error {
	if a == nil || a.app == 0 {
		return errors.New("kite: app not initialized")
	}
	if !isMainThread() {
		return errors.New("kite: SetMenu must be called on the main thread")
	}
	bar, tags := buildMenuBar(menus, a.delegate)
	send(a.app, "setMainMenu:", uintptr(bar))
	release(bar) // NSApplication retains the main menu.
	clearMenuTags(a.menuTags)
	a.menuTags = tags
	return nil
}
