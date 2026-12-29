package inputs

import "github.com/amuluze/kite/ui"

// ToggleOptions configures a Toggle button.
//
// ToggleOptions is part of the opt-in inputs component package
// and may change before it reaches the stable API baseline.
type ToggleOptions struct {
	// Disabled disables the toggle.
	Disabled bool
	// OnChange runs after the toggle changes the value.
	OnChange func(bool)
}

// Toggle returns a boolean toggle button bound to value. Unlike Switch, Toggle
// is a button-shaped control with a pressed appearance and a check indicator.
// Clicking, Enter and Space toggle it; focus is shown with a visible ring and
// the button exposes AXButton role, label and pressed value.
//
// Toggle composes public Kite controls for opt-in use and remains
// experimental until validated and promoted.
func Toggle(value *ui.Signal[bool], label string, opts ToggleOptions) *ui.Node {
	metrics := ui.DefaultTheme.Metrics
	if value == nil {
		value = ui.NewSignal(false)
	}
	if label == "" {
		label = "Toggle"
	}

	on := ui.Condition(func(n *ui.Node) bool { return value.Get() })
	onHover := ui.Condition(func(n *ui.Node) bool {
		return value.Get() && ui.Hovered()(n)
	})
	offHover := ui.Condition(func(n *ui.Node) bool {
		return !value.Get() && ui.Hovered()(n)
	})
	onPressed := ui.Condition(func(n *ui.Node) bool {
		return value.Get() && ui.Pressed()(n)
	})
	offPressed := ui.Condition(func(n *ui.Node) bool {
		return !value.Get() && ui.Pressed()(n)
	})

	root := ui.Row().
		Focusable().
		Align(ui.AlignCenter).
		Justify(ui.JustifyCenter).
		Gap(metrics.SpaceXS).
		MinHeight(metrics.ControlHeight).
		Role(ui.AXRoleButton).
		AccessibilityLabel(label).
		AccessibilityValue(func() string {
			if value.Get() {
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
			ui.StyleWhen(on, ui.Background(ui.ThemeAccent), ui.BorderColor(ui.ThemeAccent)),
			ui.StyleWhen(offHover, ui.Background(ui.ThemeHover)),
			ui.StyleWhen(onHover, ui.Background(ui.ThemeAccentHover)),
			ui.StyleWhen(offPressed, ui.Background(ui.ThemePressed)),
			ui.StyleWhen(onPressed, ui.Background(ui.ThemeAccentPressed)),
			ui.StyleWhen(ui.Focused(), ui.BorderColor(ui.ThemeFocus)),
		).
		Disabled(opts.Disabled)

	root.Children(func() {
		ui.Text(label).
			FontSize(metrics.FontSizeBody).
			BaseStyle(ui.Foreground(ui.ThemeText)).
			Style(ui.StyleWhen(on, ui.Foreground(ui.ThemeOnAccent)))
		ui.Text(func() string {
			if value.Get() {
				return "✓"
			}
			return ""
		}).
			FontSize(metrics.FontSizeBody).
			BaseStyle(ui.Foreground(ui.ThemeOnAccent))
	})

	toggle := func() {
		next := !value.Peek()
		value.Set(next)
		if opts.OnChange != nil {
			opts.OnChange(next)
		}
	}
	root.OnClick(toggle)
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Repeat {
			return false
		}
		if ev.Key == "Enter" || ev.Key == " " || (ev.Key == "" && ev.Text == " ") {
			toggle()
			return true
		}
		return false
	})
	return root
}
