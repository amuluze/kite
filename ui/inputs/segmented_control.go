package inputs

import "github.com/amuluze/kite/ui"

// SegmentedControlOptions configures a SegmentedControl.
//
// SegmentedControlOptions is part of the opt-in inputs component
// package and may change before it reaches the stable API baseline.
type SegmentedControlOptions struct {
	// Disabled disables all segments.
	Disabled bool
	// Label is the accessible name for the segmented group.
	Label string
	// OnChange runs after a user action changes the selected segment.
	OnChange func(string)
}

// SegmentedControl returns a single-select segmented control bound to selected.
// Clicking a segment selects it; Left/Right arrows move selection and focus
// with wrapping, Home/End select the first/last segment, and Tab enters only
// the active segment. The group exposes AXRadioGroup/AXRadioButton roles.
//
// SegmentedControl composes public Kite controls for opt-in use
// and remains experimental until validated and promoted.
func SegmentedControl(options []string, selected *ui.Signal[string], opts SegmentedControlOptions) *ui.Node {
	metrics := ui.DefaultTheme.Metrics
	if selected == nil {
		selected = ui.NewSignal("")
	}
	labels := append([]string(nil), options...)

	root := ui.Row().
		Gap(0).
		Align(ui.AlignCenter).
		MinHeight(metrics.ControlHeight).
		Background(ui.ThemeSurfaceAlt).
		Radius(metrics.RadiusControl).
		Pad(metrics.SpaceXS).
		Role(ui.AXRoleRadioGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Segmented control")).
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
				Focusable(false).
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
					ui.Background(ui.ColorClear),
					ui.Radius(metrics.RadiusSmall),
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

	rovingIndex := func() int {
		if len(labels) == 0 {
			return -1
		}
		val := selected.Peek()
		for i, label := range labels {
			if label == val {
				return i
			}
		}
		return 0
	}
	setSelected := func(opt string, focus bool) {
		if selected.Peek() != opt {
			selected.Set(opt)
			if opts.OnChange != nil {
				opts.OnChange(opt)
			}
		}
		if focus {
			idx := rovingIndex()
			if idx >= 0 && idx < len(items) {
				items[idx].RequestFocus()
			}
		}
	}

	for i := range items {
		index := i
		item := items[index]
		item.OnClick(func() {
			setSelected(labels[index], false)
			item.RequestFocus()
		})
		item.OnKey(func(ev ui.KeyEvent) bool {
			count := len(items)
			if count == 0 {
				return false
			}
			switch ev.Key {
			case "Left":
				next := (rovingIndex() - 1 + count) % count
				setSelected(labels[next], true)
				return true
			case "Right":
				next := (rovingIndex() + 1) % count
				setSelected(labels[next], true)
				return true
			case "Home":
				setSelected(labels[0], true)
				return true
			case "End":
				setSelected(labels[count-1], true)
				return true
			case "Enter", " ":
				setSelected(labels[rovingIndex()], true)
				return true
			case "":
				if ev.Text == " " {
					setSelected(labels[rovingIndex()], true)
					return true
				}
			}
			return false
		})
	}

	// Only the active segment (or the first when the value is unmatched) is in
	// the Tab order, mirroring native segmented controls.
	ui.NewEffect(func() {
		val := selected.Get()
		active := 0
		for i, label := range labels {
			if label == val {
				active = i
				break
			}
		}
		for i, item := range items {
			item.Focusable(i == active)
		}
	})
	return root
}
