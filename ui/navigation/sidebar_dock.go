package navigation

import (
	"fmt"

	"github.com/amuluze/kite/ui"
)

// SidebarItem is one navigation entry in a Sidebar.
//
// SidebarItem is part of the opt-in navigation component package
// and may change before it reaches the stable API baseline.
type SidebarItem struct {
	// ID is the stable item identifier written to the active signal.
	ID string
	// Label is the visible entry text.
	Label string
	// Badge is optional trailing text (for example a count or status).
	Badge string
	// Disabled disables selection and skips keyboard navigation.
	Disabled bool
	// OnSelect runs after the item becomes active.
	OnSelect func()
}

// SidebarOptions configures a Sidebar.
//
// SidebarOptions is part of the opt-in navigation component
// package and may change before it reaches the stable API baseline.
type SidebarOptions struct {
	// Title is an optional heading above the items.
	Title string
	// Label is the accessible name of the navigation group.
	Label string
	// Width is the sidebar width in points (<= 0 defaults to 200).
	Width float64
	// Disabled disables every item.
	Disabled bool
	// Key optionally assigns a stable key prefix to items.
	Key string
	// OnChange runs after a user selection changes active.
	OnChange func(string)
}

// Sidebar renders a vertical navigation panel bound to active. Items expose
// button roles, keyboard Enter/Space activation, Up/Down/Home/End focus
// movement, selected styling (accent bar plus glyph), and disabled state.
//
// Sidebar composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func Sidebar(items []SidebarItem, active *ui.Signal[string], opts SidebarOptions) *ui.Node {
	m := metrics()
	sig := active
	if sig == nil {
		sig = ui.NewSignal("")
	}
	width := opts.Width
	if width <= 0 {
		width = 200
	}
	entries := append([]SidebarItem(nil), items...)
	var rowNodes []*ui.Node
	enabled := func(i int) bool {
		return i >= 0 && i < len(entries) && !entries[i].Disabled && !opts.Disabled
	}
	focusRelative := func(from, dir int) {
		n := len(entries)
		if n == 0 {
			return
		}
		start := from
		if start < 0 {
			if dir > 0 {
				start = -1
			} else {
				start = n
			}
		}
		for k := 1; k <= n; k++ {
			i := ((start+dir*k)%n + n) % n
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

	root := ui.Column().
		Key(opts.Key).
		Width(width).
		FillHeight().
		Align(ui.AlignStretch).
		Gap(m.SpaceXS).
		Pad(m.SpaceSM).
		Background(ui.ThemeSurface).
		Border(1, ui.ThemeBorder).
		Radius(m.RadiusControl).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, defaultLabel(opts.Title, "Sidebar"))).
		Disabled(opts.Disabled).
		OnKey(func(ev ui.KeyEvent) bool {
			if opts.Disabled {
				return false
			}
			switch ev.Key {
			case "Down", "ArrowDown":
				focusRelative(focusedIndex(), 1)
				return true
			case "Up", "ArrowUp":
				focusRelative(focusedIndex(), -1)
				return true
			case "Home":
				focusRelative(-1, 1)
				return true
			case "End":
				focusRelative(len(entries), -1)
				return true
			}
			return false
		})
	root.Children(func() {
		if opts.Title != "" {
			ui.Text(opts.Title).
				Foreground(ui.ThemeMuted).
				FontSize(m.FontSizeCaption).
				Bold()
		}
		for i, item := range entries {
			idx := i
			it := item
			activeCond := ui.Condition(func(*ui.Node) bool { return sig.Get() == it.ID })
			row := ui.ButtonBase().
				FillWidth().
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
					ui.MinHeight(m.RowHeight),
					ui.Background(ui.ColorClear),
					ui.Radius(m.RadiusSmall),
					ui.BorderWidth(2),
					ui.BorderColor(ui.ColorClear),
					ui.PaddingXY(m.SpaceXS, m.SpaceXS/2),
				).
				Style(
					ui.StyleWhen(activeCond, ui.Background(ui.ThemeSurfaceAlt), ui.BorderColor(ui.ThemeAccent)),
					ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
					ui.StyleWhen(ui.Focused(), ui.BorderColor(ui.ThemeFocus)),
				)
			row.Children(func() {
				ui.Row().FillWidth().Align(ui.AlignCenter).Gap(m.SpaceXS).Children(func() {
					ui.Text(func() string {
						if sig.Get() == it.ID {
							return "▸"
						}
						return " "
					}).Foreground(ui.ThemeAccent).FontSize(m.FontSizeCaption)
					ui.Text(it.Label).
						Foreground(ui.ThemeText).
						FontSize(m.FontSizeBody).
						Grow(1)
					if it.Badge != "" {
						ui.Text(it.Badge).
							Foreground(ui.ThemeMuted).
							FontSize(m.FontSizeCaption)
					}
				})
			})
			row.OnClick(func() { selectItem(idx) })
			rowNodes = append(rowNodes, row)
		}
	})
	return root
}

// DockItem is one entry in a Dock.
//
// DockItem is part of the opt-in navigation component package and
// may change before it reaches the stable API baseline.
type DockItem struct {
	// ID is the stable item identifier written to the active signal.
	ID string
	// Label is the accessible name.
	Label string
	// Glyph is the visible icon text; empty falls back to the label.
	Glyph string
	// Disabled disables selection.
	Disabled bool
	// OnSelect runs after the item becomes active.
	OnSelect func()
}

// DockOptions configures a Dock.
//
// DockOptions is part of the opt-in navigation component package
// and may change before it reaches the stable API baseline.
type DockOptions struct {
	// Label is the accessible name of the dock.
	Label string
	// Disabled disables every item.
	Disabled bool
	// Key optionally assigns a stable key prefix to items.
	Key string
	// OnChange runs after a user selection changes active.
	OnChange func(string)
}

// Dock renders a horizontal icon rail bound to active. Items are button-shaped
// with accessible labels, selection indicator, Left/Right keyboard focus
// movement, and disabled state.
//
// Dock composes public Kite controls for opt-in use and remains
// experimental until validated and promoted.
func Dock(items []DockItem, active *ui.Signal[string], opts DockOptions) *ui.Node {
	m := metrics()
	sig := active
	if sig == nil {
		sig = ui.NewSignal("")
	}
	entries := append([]DockItem(nil), items...)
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
		Justify(ui.JustifyCenter).
		Gap(m.SpaceXS).
		Pad(m.SpaceXS).
		Background(ui.ThemeSurface).
		Border(1, ui.ThemeBorder).
		Radius(m.RadiusLarge).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Dock")).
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
			glyph := it.Glyph
			if glyph == "" {
				glyph = it.Label
			}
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
					ui.Background(ui.ThemeSurfaceAlt),
					ui.Radius(m.RadiusControl),
					ui.PaddingXY(m.SpaceSM, m.SpaceXS),
					ui.BorderWidth(2),
					ui.BorderColor(ui.ColorClear),
				).
				Style(
					ui.StyleWhen(activeCond, ui.Background(ui.ThemeHover), ui.BorderColor(ui.ThemeAccent)),
					ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
					ui.StyleWhen(ui.Focused(), ui.BorderColor(ui.ThemeFocus)),
				)
			btn.Children(func() {
				ui.Column().Align(ui.AlignCenter).Gap(2).Children(func() {
					ui.Text(glyph).FontSize(m.FontSizeTitle).Foreground(ui.ThemeText).TextAlign(ui.TextCenter)
					ui.Text(func() string {
						if sig.Get() == it.ID {
							return "•"
						}
						return " "
					}).FontSize(m.FontSizeCaption).Foreground(ui.ThemeAccent).TextAlign(ui.TextCenter)
				})
			})
			btn.OnClick(func() { selectItem(idx) })
			rowNodes = append(rowNodes, btn)
		}
	})
	return root
}
