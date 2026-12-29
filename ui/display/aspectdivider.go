package display

import (
	"math"

	"github.com/amuluze/kite/ui"
)

// AspectRatio renders a themed box with a fixed width and a height derived from width/ratio.
func AspectRatio(width, ratio float64, content func()) *ui.Node {
	m := metrics()
	if ratio <= 0 || ratio != ratio || math.IsInf(ratio, 0) {
		ratio = 16.0 / 9.0
	}
	if width <= 0 || width != width || math.IsInf(width, 0) {
		width = m.ControlHeight * 6
	}
	height := width / ratio
	box := ui.Column().
		Width(width).
		Height(height).
		Background(ui.ThemeSurfaceAlt).
		Border(1, ui.ThemeBorder).
		Radius(m.RadiusSmall)
	box.Children(func() {
		if content != nil {
			content()
		}
	})
	return box
}

// LabeledDividerPosition selects where the label sits relative to the rule lines.
type LabeledDividerPosition uint8

const (
	// LabeledDividerCenter places the label centered between two rule lines.
	LabeledDividerCenter LabeledDividerPosition = iota
	// LabeledDividerStart places the label at the start before one rule line.
	LabeledDividerStart
	// LabeledDividerEnd places the label at the end after one rule line.
	LabeledDividerEnd
)

// LabeledDividerOptions configures LabeledDivider.
type LabeledDividerOptions struct {
	// Position selects the label placement; the zero value is LabeledDividerCenter.
	Position LabeledDividerPosition
	// Key sets the node key on the divider row.
	Key string
}

// LabeledDivider renders a horizontal rule interrupted by a muted label.
func LabeledDivider(label string, opts ...LabeledDividerOptions) *ui.Node {
	o := LabeledDividerOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	m := metrics()
	row := ui.Row().
		FillWidth().
		Align(ui.AlignCenter).
		Gap(m.SpaceSM)
	if o.Key != "" {
		row.Key(o.Key)
	}
	row.Children(func() {
		if label == "" {
			ui.Divider()
			return
		}
		line := func() {
			ui.Divider()
		}
		text := func() {
			ui.Text(label).
				Foreground(ui.ThemeMuted).
				FontSize(m.FontSizeCaption).
				NoShrink()
		}
		switch o.Position {
		case LabeledDividerStart:
			text()
			line()
		case LabeledDividerEnd:
			line()
			text()
		default:
			line()
			text()
			line()
		}
	})
	return row
}
