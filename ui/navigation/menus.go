package navigation

import (
	"fmt"

	"github.com/amuluze/kite/ui"
)

// NavigationMenuItem is one entry in a NavigationMenu.
//
// NavigationMenuItem is part of the opt-in navigation component
// package and may change before it reaches the stable API baseline.
type NavigationMenuItem struct {
	// ID is the stable item identifier written to the active signal.
	ID string
	// Label is the visible item text.
	Label string
	// Disabled disables selection and keyboard navigation.
	Disabled bool
	// OnSelect runs after the item becomes active.
	OnSelect func()
}

// NavigationMenuOptions configures a NavigationMenu.
//
// NavigationMenuOptions is part of the opt-in navigation
// component package and may change before it reaches the stable API baseline.
type NavigationMenuOptions struct {
	// Label is the accessible name of the navigation group.
	Label string
	// Disabled disables every item.
	Disabled bool
	// Key optionally assigns a stable key prefix to items.
	Key string
	// OnChange runs after a user selection changes active.
	OnChange func(string)
}

// NavigationMenu renders a horizontal navigation bar bound to active. Items
// expose button roles, Enter/Space activation, Left/Right/Home/End focus
// movement, selected marker bar plus accessibility state, and disabled state.
//
// NavigationMenu composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func NavigationMenu(items []NavigationMenuItem, active *ui.Signal[string], opts NavigationMenuOptions) *ui.Node {
	m := metrics()
	sig := active
	if sig == nil {
		sig = ui.NewSignal("")
	}
	entries := append([]NavigationMenuItem(nil), items...)
	var rowNodes []*ui.Node
	enabled := func(i int) bool {
		return i >= 0 && i < len(entries) && !entries[i].Disabled && !opts.Disabled
	}
	focusRelative := func(from, dir int) {
		n := len(entries)
		for k := 1; k <= n; k++ {
			i := ((from+dir*k)%n + n) % n
			if enabled(i) && i < len(rowNodes) && rowNodes[i] != nil {
				rowNodes[i].RequestFocus()
				return
			}
		}
	}
	focusedIndex := func() int {
		for i, n := range rowNodes {
			if n != nil && n.IsFocused() {
				return i
			}
		}
		return -1
	}
	selectItem := func(i int) {
		if !enabled(i) {
			return
		}
		item := entries[i]
		if sig.Peek() != item.ID {
			sig.Set(item.ID)
			if opts.OnChange != nil {
				opts.OnChange(item.ID)
			}
		}
		if item.OnSelect != nil {
			item.OnSelect()
		}
	}
	root := ui.Row().
		Key(opts.Key).
		Align(ui.AlignCenter).
		Gap(m.SpaceXS).
		Pad(m.SpaceXS).
		Background(ui.ThemeSurface).
		Border(1, ui.ThemeBorder).
		Radius(m.RadiusControl).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Navigation menu")).
		Disabled(opts.Disabled).
		OnKey(func(ev ui.KeyEvent) bool {
			if opts.Disabled {
				return false
			}
			switch ev.Key {
			case "Right", "ArrowRight":
				focusRelative(focusedIndex(), 1)
				return true
			case "Left", "ArrowLeft":
				focusRelative(focusedIndex(), -1)
				return true
			case "Home":
				focusRelative(len(entries), -1)
				return true
			case "End":
				focusRelative(-1, 1)
				return true
			}
			return false
		})
	root.Children(func() {
		for i, item := range entries {
			idx := i
			it := item
			activeCond := ui.Condition(func(*ui.Node) bool { return sig.Get() == it.ID })
			btn := ui.ButtonBase().
				Key(subKey(opts.Key, fmt.Sprintf("-item-%d", idx))).
				AccessibilityLabel(it.Label).
				AccessibilityValue(func() string {
					if sig.Get() == it.ID {
						return "1"
					}
					return "0"
				}).
				Disabled(opts.Disabled || it.Disabled).
				BaseStyle(
					ui.Background(ui.ColorClear),
					ui.Radius(m.RadiusSmall),
					ui.PaddingXY(m.SpaceSM, m.SpaceXS),
					ui.BorderWidth(2),
					ui.BorderColor(ui.ColorClear),
				).
				Style(
					ui.StyleWhen(activeCond, ui.Background(ui.ThemeSurfaceAlt), ui.BorderColor(ui.ThemeAccent)),
					ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
					ui.StyleWhen(ui.Focused(), ui.BorderColor(ui.ThemeFocus)),
				)
			btn.Children(func() {
				ui.Column().Align(ui.AlignCenter).Gap(2).Children(func() {
					ui.Text(it.Label).FontSize(m.FontSizeBody).Foreground(ui.ThemeText)
					bar := ui.Row().
						Width(18).
						Height(2).
						Radius(1)
					bar.Style(ui.StyleWhen(activeCond, ui.Background(ui.ThemeAccent)))
				})
			})
			btn.OnClick(func() { selectItem(idx) })
			rowNodes = append(rowNodes, btn)
		}
	})
	return root
}

// MenubarItem declares one entry in a MenubarMenu.
//
// MenubarItem is part of the opt-in navigation component package
// and may change before it reaches the stable API baseline.
type MenubarItem struct {
	// Label is the visible row text.
	Label string
	// Disabled disables the row.
	Disabled bool
	// Separator renders a divider instead of an interactive row.
	Separator bool
	// OnSelect runs after the row is activated and the menu closes.
	OnSelect func()
}

// MenubarMenu declares one top-level menu in a Menubar.
//
// MenubarMenu is part of the opt-in navigation component package
// and may change before it reaches the stable API baseline.
type MenubarMenu struct {
	// Label is the trigger text.
	Label string
	// Disabled disables the trigger.
	Disabled bool
	// Items are the menu rows and separators.
	Items []MenubarItem
}

// MenubarOptions configures a Menubar.
//
// MenubarOptions is part of the opt-in navigation component
// package and may change before it reaches the stable API baseline.
type MenubarOptions struct {
	// Label is the accessible name of the menubar.
	Label string
	// Disabled disables every menu trigger.
	Disabled bool
	// Width is the menu panel width in points (<= 0 defaults to 220).
	Width float64
	// Key optionally assigns a stable key prefix to triggers and items.
	Key string
}

// Menubar renders an in-window menubar with Popover menus anchored to each
// top-level trigger. Opening one menu closes the others; clicking an item closes
// the menu before running its callback; disabled triggers/items are inert and
// Escape or outside presses are handled by the core Popover contract. For the
// native macOS application menu use the root kite App.SetMenu API instead.
//
// Menubar composes public Kite controls for opt-in use and remains
// experimental until validated and promoted.
func Menubar(menus []MenubarMenu, opts MenubarOptions) *ui.Node {
	m := metrics()
	width := opts.Width
	if width <= 0 {
		width = 220
	}
	seen := append([]MenubarMenu(nil), menus...)
	opens := make([]*ui.Signal[bool], len(seen))
	for i := range opens {
		opens[i] = ui.NewSignal(false)
	}
	var triggers []*ui.Node
	closeOthers := func(except int) {
		for i, sig := range opens {
			if i != except && sig.Peek() {
				sig.Set(false)
			}
		}
	}
	openAt := func(i int) {
		if opts.Disabled || i < 0 || i >= len(seen) || seen[i].Disabled {
			return
		}
		if opens[i].Peek() {
			opens[i].Set(false)
			return
		}
		closeOthers(i)
		opens[i].Set(true)
		if i < len(triggers) && triggers[i] != nil {
			triggers[i].RequestFocus()
		}
	}
	focusRelative := func(from, dir int) {
		n := len(seen)
		for k := 1; k <= n; k++ {
			i := ((from+dir*k)%n + n) % n
			if !seen[i].Disabled && !opts.Disabled && i < len(triggers) && triggers[i] != nil {
				triggers[i].RequestFocus()
				return
			}
		}
	}
	focusedIndex := func() int {
		for i, n := range triggers {
			if n != nil && n.IsFocused() {
				return i
			}
		}
		return -1
	}

	root := ui.Row().
		Key(opts.Key).
		Align(ui.AlignCenter).
		Gap(m.SpaceXS).
		Pad(m.SpaceXS).
		Background(ui.ThemeSurface).
		Border(1, ui.ThemeBorder).
		Radius(m.RadiusControl).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Menubar")).
		Disabled(opts.Disabled).
		OnKey(func(ev ui.KeyEvent) bool {
			if opts.Disabled {
				return false
			}
			switch ev.Key {
			case "Right", "ArrowRight":
				focusRelative(focusedIndex(), 1)
				return true
			case "Left", "ArrowLeft":
				focusRelative(focusedIndex(), -1)
				return true
			case "Home":
				focusRelative(len(seen), -1)
				return true
			case "End":
				focusRelative(-1, 1)
				return true
			}
			return false
		})
	root.Children(func() {
		for i, menu := range seen {
			idx := i
			mm := menu
			open := opens[idx]
			trigger := ui.ButtonBase().
				Key(subKey(opts.Key, fmt.Sprintf("-menu-%d", idx))).
				AccessibilityLabel(mm.Label).
				AccessibilityValue(func() string {
					if open.Get() {
						return "1"
					}
					return "0"
				}).
				Disabled(opts.Disabled || mm.Disabled).
				BaseStyle(
					ui.Background(ui.ColorClear),
					ui.Radius(m.RadiusSmall),
					ui.PaddingXY(m.SpaceSM, m.SpaceXS),
					ui.BorderWidth(1),
					ui.BorderColor(ui.ColorClear),
				).
				Style(
					ui.StyleWhen(ui.Condition(func(*ui.Node) bool { return open.Get() }), ui.Background(ui.ThemeSurfaceAlt)),
					ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
					ui.StyleWhen(ui.Focused(), ui.BorderColor(ui.ThemeFocus)),
				)
			trigger.Children(func() {
				ui.Text(mm.Label).Foreground(ui.ThemeText).FontSize(m.FontSizeBody)
			})
			trigger.OnClick(func() { openAt(idx) })
			trigger.OnKey(func(ev ui.KeyEvent) bool {
				switch ev.Key {
				case "Down", "ArrowDown":
					if !open.Peek() {
						openAt(idx)
					}
					return true
				case "Escape":
					if open.Peek() {
						open.Set(false)
						return true
					}
				}
				return false
			})
			trigger.Popover(open, ui.PopoverOptions{Width: width, Placement: ui.PopoverBottom}, func() {
				panel := ui.Column().
					FillWidth().
					Align(ui.AlignStretch).
					Gap(m.SpaceXS / 2).
					Key(subKey(opts.Key, fmt.Sprintf("-panel-%d", idx)))
				panel.Children(func() {
					for j, item := range mm.Items {
						ii := j
						it := item
						if it.Separator {
							ui.Row().
								FillWidth().
								Height(1).
								MarginXY(0, m.SpaceXS).
								Background(ui.ThemeBorder).
								Key(subKey(opts.Key, fmt.Sprintf("-separator-%d-%d", idx, ii)))
							continue
						}
						row := ui.ButtonBase().
							FillWidth().
							Key(subKey(opts.Key, fmt.Sprintf("-item-%d-%d", idx, ii))).
							AccessibilityLabel(it.Label).
							Disabled(it.Disabled).
							BaseStyle(
								ui.Background(ui.ColorClear),
								ui.Radius(m.RadiusSmall),
								ui.PaddingXY(m.SpaceSM, m.SpaceXS),
								ui.FontSize(m.FontSizeBody),
							).
							Style(
								ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
								ui.StyleWhen(ui.Focused(), ui.Background(ui.ThemeHover), ui.BorderColor(ui.ThemeFocus)),
							)
						row.Children(func() {
							label := ui.Text(it.Label).FontSize(m.FontSizeBody).Foreground(ui.ThemeText)
							if it.Disabled {
								label.Foreground(ui.ThemeMuted)
							}
						})
						row.OnClick(func() {
							if it.Disabled {
								return
							}
							if open.Peek() {
								open.Set(false)
							}
							if it.OnSelect != nil {
								it.OnSelect()
							}
						})
					}
				})
			})
			triggers = append(triggers, trigger)
		}
	})
	return root
}
