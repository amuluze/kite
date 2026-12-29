package inputs

import "github.com/amuluze/kite/ui"

// ToggleGroupOptions configures a single- or multi-select ToggleGroup.
//
// ToggleGroupOptions is part of the opt-in inputs component
// package and may change before it reaches the stable API baseline.
type ToggleGroupOptions struct {
	// Disabled disables all items in the group.
	Disabled bool
	// AllowEmpty lets a single-select group clear its selection by activating
	// or clicking the already-selected item.
	AllowEmpty bool
	// Label is the accessible name for the group.
	Label string
}

// ToggleGroup returns a single-select toggle button group bound to selected.
// Clicking an item selects it; arrows move selection and focus with wrapping,
// Home/End select the first/last item, and Enter/Space activate the focused
// item. The group exposes AXRadioGroup/AXRadioButton roles.
//
// ToggleGroup composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func ToggleGroup(options []string, selected *ui.Signal[string], opts ToggleGroupOptions) *ui.Node {
	metrics := ui.DefaultTheme.Metrics
	if selected == nil {
		selected = ui.NewSignal("")
	}
	labels := append([]string(nil), options...)
	label := defaultLabel(opts.Label, "Toggle group")

	root := ui.Row().
		Gap(metrics.SpaceXS).
		Align(ui.AlignCenter).
		Role(ui.AXRoleRadioGroup).
		AccessibilityLabel(label).
		Disabled(opts.Disabled)

	items := make([]*ui.Node, len(labels))
	root.Children(func() {
		for i, option := range labels {
			index := i
			opt := option
			active := ui.Condition(func(n *ui.Node) bool { return selected.Get() == opt })
			onHover := ui.Condition(func(n *ui.Node) bool {
				return selected.Get() == opt && ui.Hovered()(n)
			})
			offHover := ui.Condition(func(n *ui.Node) bool {
				return selected.Get() != opt && ui.Hovered()(n)
			})
			onPressed := ui.Condition(func(n *ui.Node) bool {
				return selected.Get() == opt && ui.Pressed()(n)
			})
			offPressed := ui.Condition(func(n *ui.Node) bool {
				return selected.Get() != opt && ui.Pressed()(n)
			})
			item := ui.Row().
				Focusable().
				Align(ui.AlignCenter).
				Justify(ui.JustifyCenter).
				MinHeight(metrics.ControlHeight).
				Role(ui.AXRoleRadioButton).
				AccessibilityLabel(opt).
				AccessibilityValue(func() string {
					if selected.Get() == opt {
						return "1"
					}
					return "0"
				}).
				BaseStyle(
					ui.Background(ui.ThemeSurfaceAlt),
					ui.Radius(metrics.RadiusControl),
					ui.BorderWidth(2),
					ui.BorderColor(ui.ColorClear),
					ui.PaddingXY(metrics.SpaceMD, metrics.SpaceXS),
				).
				Style(
					ui.StyleWhen(active, ui.Background(ui.ThemeAccent), ui.BorderColor(ui.ThemeAccent)),
					ui.StyleWhen(offHover, ui.Background(ui.ThemeHover)),
					ui.StyleWhen(onHover, ui.Background(ui.ThemeAccentHover)),
					ui.StyleWhen(offPressed, ui.Background(ui.ThemePressed)),
					ui.StyleWhen(onPressed, ui.Background(ui.ThemeAccentPressed)),
					ui.StyleWhen(ui.Focused(), ui.BorderColor(ui.ThemeFocus)),
				)
			item.Children(func() {
				ui.Text(opt).
					FontSize(metrics.FontSizeBody).
					BaseStyle(ui.Foreground(ui.ThemeText)).
					Style(
						ui.StyleWhen(active, ui.Foreground(ui.ThemeOnAccent), ui.FontWeightOf(ui.WeightSemibold)),
					)
			})
			items[index] = item
		}
	})

	selectAt := func(index int) {
		if index < 0 || index >= len(items) {
			return
		}
		opt := labels[index]
		target := opt
		if opts.AllowEmpty && selected.Peek() == opt {
			target = ""
		}
		if selected.Peek() != target {
			selected.Set(target)
		}
		items[index].RequestFocus()
	}

	for i := range items {
		index := i
		item := items[index]
		item.OnClick(func() {
			opt := labels[index]
			target := opt
			if opts.AllowEmpty && selected.Peek() == opt {
				target = ""
			}
			if selected.Peek() != target {
				selected.Set(target)
			}
			item.RequestFocus()
		})
		item.OnKey(func(ev ui.KeyEvent) bool {
			count := len(items)
			if count == 0 {
				return false
			}
			switch ev.Key {
			case "Left", "Up":
				selectAt((index - 1 + count) % count)
				return true
			case "Right", "Down":
				selectAt((index + 1) % count)
				return true
			case "Home":
				selectAt(0)
				return true
			case "End":
				selectAt(count - 1)
				return true
			case "Enter", " ":
				selectAt(index)
				return true
			case "":
				if ev.Text == " " {
					selectAt(index)
					return true
				}
			}
			return false
		})
	}
	return root
}

// ToggleGroupMulti returns a multi-select toggle button group bound to selected.
// Activating an item adds or removes it while preserving the order of options;
// arrow keys and Home/End move focus between items, and Enter/Space toggle the
// focused item. The group exposes AXGroup and each item exposes AXCheckBox with
// value "1" or "0".
//
// ToggleGroupMulti composes public Kite controls for opt-in use
// and remains experimental until validated and promoted.
func ToggleGroupMulti(options []string, selected *ui.Signal[[]string], opts ToggleGroupOptions) *ui.Node {
	metrics := ui.DefaultTheme.Metrics
	if selected == nil {
		selected = ui.NewSignalFunc([]string(nil), equalStringSlice)
	}
	labels := append([]string(nil), options...)
	label := defaultLabel(opts.Label, "Toggle group")

	root := ui.Row().
		Gap(metrics.SpaceXS).
		Align(ui.AlignCenter).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(label).
		Disabled(opts.Disabled)

	items := make([]*ui.Node, len(labels))
	root.Children(func() {
		for i, option := range labels {
			index := i
			opt := option
			active := ui.Condition(func(n *ui.Node) bool { return containsString(selected.Get(), opt) })
			onHover := ui.Condition(func(n *ui.Node) bool {
				return containsString(selected.Get(), opt) && ui.Hovered()(n)
			})
			offHover := ui.Condition(func(n *ui.Node) bool {
				return !containsString(selected.Get(), opt) && ui.Hovered()(n)
			})
			onPressed := ui.Condition(func(n *ui.Node) bool {
				return containsString(selected.Get(), opt) && ui.Pressed()(n)
			})
			offPressed := ui.Condition(func(n *ui.Node) bool {
				return !containsString(selected.Get(), opt) && ui.Pressed()(n)
			})
			item := ui.Row().
				Focusable().
				Align(ui.AlignCenter).
				Justify(ui.JustifyCenter).
				MinHeight(metrics.ControlHeight).
				Role(ui.AXRoleCheckBox).
				AccessibilityLabel(opt).
				AccessibilityValue(func() string {
					if containsString(selected.Get(), opt) {
						return "1"
					}
					return "0"
				}).
				BaseStyle(
					ui.Background(ui.ThemeSurfaceAlt),
					ui.Radius(metrics.RadiusControl),
					ui.BorderWidth(2),
					ui.BorderColor(ui.ColorClear),
					ui.PaddingXY(metrics.SpaceMD, metrics.SpaceXS),
				).
				Style(
					ui.StyleWhen(active, ui.Background(ui.ThemeAccent), ui.BorderColor(ui.ThemeAccent)),
					ui.StyleWhen(offHover, ui.Background(ui.ThemeHover)),
					ui.StyleWhen(onHover, ui.Background(ui.ThemeAccentHover)),
					ui.StyleWhen(offPressed, ui.Background(ui.ThemePressed)),
					ui.StyleWhen(onPressed, ui.Background(ui.ThemeAccentPressed)),
					ui.StyleWhen(ui.Focused(), ui.BorderColor(ui.ThemeFocus)),
				)
			item.Children(func() {
				ui.Text(opt).
					FontSize(metrics.FontSizeBody).
					BaseStyle(ui.Foreground(ui.ThemeText)).
					Style(
						ui.StyleWhen(active, ui.Foreground(ui.ThemeOnAccent), ui.FontWeightOf(ui.WeightSemibold)),
					)
			})
			items[index] = item
		}
	})

	toggleAt := func(index int) {
		if index < 0 || index >= len(items) {
			return
		}
		opt := labels[index]
		cur := selected.Peek()
		present := containsString(cur, opt)
		next := make([]string, 0, len(cur))
		for _, candidate := range labels {
			on := containsString(cur, candidate)
			if candidate == opt {
				on = !present
			}
			if on {
				next = append(next, candidate)
			}
		}
		for _, extra := range cur {
			if !containsString(labels, extra) && !containsString(next, extra) {
				next = append(next, extra)
			}
		}
		selected.Set(next)
		items[index].RequestFocus()
	}

	for i := range items {
		index := i
		item := items[index]
		item.OnClick(func() { toggleAt(index) })
		item.OnKey(func(ev ui.KeyEvent) bool {
			count := len(items)
			if count == 0 {
				return false
			}
			switch ev.Key {
			case "Left", "Up":
				items[(index-1+count)%count].RequestFocus()
				return true
			case "Right", "Down":
				items[(index+1)%count].RequestFocus()
				return true
			case "Home":
				items[0].RequestFocus()
				return true
			case "End":
				items[count-1].RequestFocus()
				return true
			case "Enter", " ":
				toggleAt(index)
				return true
			case "":
				if ev.Text == " " {
					toggleAt(index)
					return true
				}
			}
			return false
		})
	}
	return root
}
