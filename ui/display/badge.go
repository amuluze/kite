package display

import "github.com/amuluze/kite/ui"

// Label renders a themed single-line label bound to text.
func Label[V ui.StringValue](text V) *ui.Node {
	m := metrics()
	return ui.Text(text).
		Foreground(ui.ThemeText).
		FontSize(m.FontSizeBody).
		Style(ui.FontWeightOf(ui.WeightMedium))
}

// BadgeTone selects the semantic color pair for a badge, tag or marker.
type BadgeTone uint8

const (
	// BadgeNeutral uses neutral surface colors.
	BadgeNeutral BadgeTone = iota
	// BadgeAccent uses the theme accent color.
	BadgeAccent
	// BadgeSuccess uses the theme success color.
	BadgeSuccess
	// BadgeWarning uses the theme warning color.
	BadgeWarning
	// BadgeError uses the theme error color.
	BadgeError
)

// BadgeOptions configures Badge.
type BadgeOptions struct {
	// Tone selects the semantic color pair; the zero value is BadgeNeutral.
	Tone BadgeTone
	// Key sets the node key on the badge container.
	Key string
}

// Badge renders a compact semantic pill label for statuses and counts.
func Badge(label string, opts ...BadgeOptions) *ui.Node {
	o := BadgeOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	m := metrics()
	bg, fg := toneColors(o.Tone)
	pill := ui.Row().
		Align(ui.AlignCenter).
		Background(bg).
		Radius(m.RadiusLarge).
		PadXY(m.SpaceSM, m.SpaceXS/2).
		Role(ui.AXRoleStaticText).
		AccessibilityLabel(label)
	if o.Key != "" {
		pill.Key(o.Key)
	}
	pill.Children(func() {
		ui.Text(label).
			Foreground(fg).
			FontSize(m.FontSizeCaption).
			Style(ui.FontWeightOf(ui.WeightMedium))
	})
	return pill
}
