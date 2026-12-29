package display

import (
	"math"

	"github.com/amuluze/kite/ui"
)

// ColorSwatchOptions configures ColorSwatch.
type ColorSwatchOptions struct {
	// Key sets the node key on the swatch.
	Key string
	// Size is the square swatch size in points; <= 0 uses Theme.Metrics.SpaceLG.
	Size float64
	// Label is the accessible name; empty uses the hex color string.
	Label string
	// Disabled disables pointer, keyboard and AX selection.
	Disabled bool
}

// ColorSwatch renders a selectable color tile bound to a *ui.Signal[ui.Color] with keyboard activation and a selected ring.
func ColorSwatch(color ui.Color, value *ui.Signal[ui.Color], opts ...ColorSwatchOptions) *ui.Node {
	o := ColorSwatchOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	m := metrics()
	size := o.Size
	if size <= 0 || size != size || math.IsInf(size, 0) {
		size = m.SpaceLG
	}
	if value == nil {
		value = ui.NewSignal(ui.ColorClear)
	}
	label := o.Label
	if label == "" {
		label = colorHex(color)
	}
	activate := func() {
		if o.Disabled {
			return
		}
		value.Set(color)
	}
	selectedOn := ui.NewSignal(false)
	swatch := ui.Stack().
		Width(size).
		Height(size).
		Background(color).
		Border(1, ui.ThemeBorder).
		Radius(m.RadiusSmall).
		Focusable().
		Role(ui.AXRoleColorWell).
		AccessibilityLabel(label).
		AccessibilityValue(colorHex(color)).
		OnClick(activate).
		OnKey(func(ev ui.KeyEvent) bool {
			if o.Disabled {
				return true
			}
			if ev.Key == "Enter" || ev.Key == " " || (ev.Key == "" && ev.Text == " ") {
				activate()
				return true
			}
			return false
		}).
		Style(
			ui.StyleWhen(selectedOn, ui.Border(2, ui.ThemeAccent)),
			ui.StyleWhen(ui.Focused(), ui.Border(2, ui.ThemeFocus)),
		)
	ui.Bind(func() bool { return colorEqual(value.Get(), color) }, selectedOn.Set)
	if o.Key != "" {
		swatch.Key(o.Key)
	}
	swatch.Disabled(o.Disabled)
	swatch.Children(func() {
		ui.Show(func() bool { return colorEqual(value.Get(), color) }, func() {
			ui.Center().Fill().Children(func() {
				ui.Text("✓").
					Foreground(ui.ThemeText).
					Background(ui.ThemeSurface).
					Radius(m.RadiusSmall).
					FontSize(m.FontSizeCaption).
					Style(ui.FontWeightOf(ui.WeightBold))
			})
		}).Fill()
	})
	return swatch
}
