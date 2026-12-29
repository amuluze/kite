package overlay

import (
	"fmt"

	"github.com/amuluze/kite/ui"
)

const (
	dropdownMenuKey = "ui-dropdown-menu"
	dropdownItemKey = "ui-dropdown-item-%d"
)

// DropdownMenuItem declares one entry in a DropdownMenu.
type DropdownMenuItem struct {
	// Label is the visible item text.
	Label string
	// Key optionally assigns a stable lookup key; when empty the menu assigns
	// "ui-dropdown-item-<index>".
	Key string
	// Disabled marks the row non-interactive and skips it during keyboard
	// navigation.
	Disabled bool
	// Separator renders a horizontal divider instead of a selectable item.
	Separator bool
	// OnSelect runs after the menu closes when the item is activated by click,
	// keyboard, or accessibility action.
	OnSelect func()
}

// DropdownMenuOptions configures a DropdownMenu.
type DropdownMenuOptions struct {
	// Items are the selectable rows and separators rendered in order.
	Items []DropdownMenuItem
	// Content optionally declares custom menu content rendered below Items. The
	// callback runs once per opened menu instance.
	Content func()
	// Placement selects the preferred side of the anchor (default PopoverBottom).
	Placement ui.PopoverPlacement
	// Width is the panel width in points (<= 0 defaults to 220).
	Width float64
	// Offset is the gap between anchor and panel in points (0 defaults to 6).
	Offset float64
	// ToggleOnClick makes trigger clicks toggle the menu when a caller-supplied
	// open signal is used. When open is nil the trigger is always a toggle
	// trigger.
	ToggleOnClick bool
	// Disabled disables the trigger and prevents the menu from opening.
	Disabled bool
	// DisableOutsideClose keeps the menu open on presses outside panel/anchor.
	DisableOutsideClose bool
	// DisableEscapeClose keeps the menu open on Escape.
	DisableEscapeClose bool
	// OnClose receives every popover close reason after the open signal updates.
	OnClose func(ui.PopoverCloseReason)
}

// DropdownMenu anchors a menu panel to trigger and returns trigger.
// If trigger is nil, an inert zero-size anchor node is created and returned for
// placement; if open is nil, an internal signal is created and trigger clicks
// toggle the menu. With a caller-supplied open signal, trigger activation is
// left to the caller unless ToggleOnClick is set.
//
// Menu rows reuse ButtonBase for click/keyboard/AX behavior. Opening focuses the
// first enabled item; Up/Down/Home/End and Tab/Shift+Tab move focus among
// enabled items, Enter/Space activate the focused item, and Escape/outside press
// follow the core Popover contract. Activating an item closes the menu before
// running its OnSelect callback. Stable keys: the menu root is "ui-dropdown-menu"
// and items default to "ui-dropdown-item-<index>".
func DropdownMenu(trigger *ui.Node, open *ui.Signal[bool], opts DropdownMenuOptions) *ui.Node {
	if trigger == nil {
		trigger = ui.Column()
	}
	internal := open == nil
	if internal {
		open = ui.NewSignal(false)
	}
	if opts.Disabled {
		trigger.Disabled(true)
		open = ui.NewSignal(false)
	}
	if internal || opts.ToggleOnClick {
		trigger.OnClick(func() {
			if opts.Disabled {
				return
			}
			open.Set(!open.Peek())
		})
	}
	m := ui.DefaultTheme.Metrics
	width := opts.Width
	if width <= 0 {
		width = 220
	}
	trigger.Popover(open, ui.PopoverOptions{
		Placement:           opts.Placement,
		Width:               width,
		Offset:              opts.Offset,
		DisableOutsideClose: opts.DisableOutsideClose,
		DisableEscapeClose:  opts.DisableEscapeClose,
		OnClose:             opts.OnClose,
	}, func() {
		type entry struct {
			node     *ui.Node
			disabled bool
		}
		var entries []entry
		root := ui.Column().FillWidth().Align(ui.AlignStretch).Gap(m.SpaceXS / 2).Key(dropdownMenuKey)
		root.Children(func() {
			for i, item := range opts.Items {
				if item.Separator {
					ui.Row().FillWidth().Height(1).MarginXY(0, m.SpaceXS).
						Background(ui.ThemeBorder).Key(fmt.Sprintf("ui-dropdown-separator-%d", i))
					continue
				}
				key := item.Key
				if key == "" {
					key = fmt.Sprintf(dropdownItemKey, i)
				}
				row := ui.ButtonBase().FillWidth().Key(key).
					BaseStyle(
						ui.Radius(m.RadiusControl),
						ui.PaddingXY(m.SpaceSM, m.SpaceXS),
						ui.FontSize(m.FontSizeBody),
					).
					Style(
						ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
						ui.StyleWhen(ui.Focused(), ui.Background(ui.ThemeHover),
							ui.BorderColor(ui.ThemeFocus), ui.BorderWidth(1)),
					).
					AccessibilityLabel(item.Label).
					Disabled(item.Disabled)
				row.Children(func() {
					label := ui.Text(item.Label).FontSize(m.FontSizeBody).Foreground(ui.ThemeText)
					if item.Disabled {
						label.Foreground(ui.ThemeMuted)
					}
				})
				row.OnClick(func() {
					if open.Peek() {
						open.Set(false)
					}
					if item.OnSelect != nil {
						item.OnSelect()
					}
				})
				entries = append(entries, entry{node: row, disabled: item.Disabled})
			}
			if opts.Content != nil {
				opts.Content()
			}
		})
		if len(entries) == 0 {
			return
		}
		focusIndex := func() int {
			for i, e := range entries {
				if e.node.IsFocused() {
					return i
				}
			}
			return -1
		}
		focusAt := func(start, step int) {
			n := len(entries)
			if n == 0 {
				return
			}
			for k := 0; k < n; k++ {
				i := ((start+step*k)%n + n) % n
				if !entries[i].disabled {
					entries[i].node.RequestFocus()
					return
				}
			}
		}
		first := -1
		for i, e := range entries {
			if !e.disabled {
				first = i
				break
			}
		}
		if first >= 0 {
			entries[first].node.RequestFocus()
		}
		move := func(delta int) {
			cur := focusIndex()
			if cur < 0 {
				if delta > 0 {
					focusAt(0, 1)
				} else {
					focusAt(len(entries)-1, -1)
				}
				return
			}
			focusAt(cur+delta, delta)
		}
		root.OnKey(func(ev ui.KeyEvent) bool {
			if focusIndex() < 0 {
				return false
			}
			switch ev.Key {
			case "Down":
				move(1)
				return true
			case "Up":
				move(-1)
				return true
			case "Home":
				if len(entries) > 0 {
					focusAt(0, 1)
				}
				return true
			case "End":
				if len(entries) > 0 {
					focusAt(len(entries)-1, -1)
				}
				return true
			case "Tab":
				if opts.Content != nil {
					return false
				}
				if ev.Mods&ui.ModShift != 0 {
					move(-1)
				} else {
					move(1)
				}
				return true
			}
			return false
		})
	})
	return trigger
}
