package navigation

import "github.com/amuluze/kite/ui"

// AnchorItem describes one entry in a page table-of-contents
// list.
type AnchorItem struct {
	// Label is the visible entry text.
	Label string
	// Disabled prevents selecting this entry.
	Disabled bool
}

// AnchorOptions configures an Anchor table-of-contents list.
type AnchorOptions struct {
	// Items lists the entries in display order.
	Items []AnchorItem
	// Active binds the selected index to an external signal. When nil the
	// component owns an internal signal initialized from DefaultActive.
	Active *ui.Signal[int]
	// DefaultActive sets the initial index when Active is nil. Values are
	// clamped to the item range.
	DefaultActive int
	// OnSelect runs with the selected index and item on click, keyboard
	// selection, or accessibility press.
	OnSelect func(index int, item AnchorItem)
	// Disabled disables the whole list.
	Disabled bool
	// Label overrides the accessibility label of the navigation group.
	Label string
	// Key assigns a stable key prefix to the root and entry nodes.
	Key string
}

// Anchor renders a page table-of-contents navigation list whose
// active entry is tracked by index. The active entry is marked by a filled
// glyph, heavier weight and accent styling, and exposes an accessibility value
// of "current". Pointer click, Enter/Space and Up/Down/Home/End select entries.
func Anchor(opts AnchorOptions) *ui.Node {
	m := metrics()
	total := len(opts.Items)
	active := opts.Active
	if active == nil {
		active = ui.NewSignal(clampIndex(opts.DefaultActive, total))
	}
	current := ui.NewMemo(func() int {
		return clampIndex(active.Get(), total)
	})
	enabled := make([]bool, total)
	nodes := make([]*ui.Node, total)
	for i, item := range opts.Items {
		enabled[i] = !opts.Disabled && !item.Disabled
	}

	activate := func(index int) {
		if index < 0 || index >= total || !enabled[index] {
			return
		}
		active.Set(index)
		if opts.OnSelect != nil {
			opts.OnSelect(index, opts.Items[index])
		}
	}
	move := func(index int) {
		if index < 0 || index >= total || !enabled[index] {
			return
		}
		if nodes[index] != nil {
			nodes[index].RequestFocus()
		}
		if current.Peek() != index {
			active.Set(index)
			if opts.OnSelect != nil {
				opts.OnSelect(index, opts.Items[index])
			}
		}
	}

	root := ui.Column().Key(opts.Key).Gap(m.SpaceXS).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "On this page")).
		Align(ui.AlignStart).
		Disabled(opts.Disabled)
	root.Children(func() {
		for i, item := range opts.Items {
			index := i
			it := item
			activeCond := func() bool { return current.Get() == index }
			entry := ui.ButtonBase().
				Key(indexedKey(opts.Key, "item", index)).
				Gap(m.SpaceXS).
				OnClick(func() { activate(index) }).
				Disabled(opts.Disabled || it.Disabled).
				Role(ui.AXRoleLink).
				AccessibilityLabel(defaultLabel(it.Label, "Entry")).
				AccessibilityValue(func() string {
					if current.Get() == index {
						return "current"
					}
					return ""
				}).
				OnKey(func(ev ui.KeyEvent) bool {
					switch ev.Key {
					case "Up":
						move(moveEnabled(enabled, index, -1))
						return true
					case "Down":
						move(moveEnabled(enabled, index, 1))
						return true
					case "Home":
						move(firstEnabled(enabled))
						return true
					case "End":
						move(lastEnabled(enabled))
						return true
					}
					if isActivateSpace(ev) {
						activate(index)
						return true
					}
					return false
				}).
				Children(func() {
					marker := ui.Text(func() string {
						if current.Get() == index {
							return "●"
						}
						return "○"
					}).Foreground(ui.ThemeMuted)
					conditionalStyle(marker, activeCond, ui.Foreground(ui.ThemeAccent))
					title := ui.Text(defaultLabel(it.Label, "Entry"))
					conditionalStyle(title, activeCond,
						ui.FontWeightOf(ui.WeightSemibold),
						ui.Foreground(ui.ThemeAccent),
					)
				})
			styleButton(entry, m.SpaceSM, m.SpaceXS)
			conditionalStyle(entry, activeCond,
				ui.Background(ui.ThemeSurfaceAlt),
				ui.BorderColor(ui.ThemeAccent),
			)
			entry.Style(ui.StyleWhen(ui.Focused(), ui.BorderWidth(2), ui.BorderColor(ui.ThemeFocus)))
			nodes[index] = entry
		}
		if total == 0 {
			ui.Text("No entries").FontSize(m.FontSizeCaption).Foreground(ui.ThemeMuted)
		}
	})
	return root
}
