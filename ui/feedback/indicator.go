package feedback

import (
	"strconv"

	"github.com/amuluze/kite/ui"
)

// IndicatorOptions configures an Indicator overlay badge.
type IndicatorOptions struct {
	// Count is the notification count. Values <= 0 omit the count badge.
	Count int
	// Max caps the displayed count; counts above Max render as "<Max>+".
	// Values <= 0 default to 99.
	Max int
	// Dot renders a status dot when Count <= 0. A non-zero Count takes
	// precedence over Dot.
	Dot bool
	// Kind selects the status dot color token (default KindInfo).
	Kind Kind
	// Label is the accessible label for the status dot. Empty defaults to
	// "Status".
	Label string
}

// Indicator overlays a count badge or status dot on top of its
// child without creating a hit target: clicks over the badge pass through to
// the child underneath.
func Indicator(opts IndicatorOptions, child func()) *ui.Node {
	m := feedbackMetrics()
	countText, showCount := indicatorCount(opts.Count, opts.Max)
	showDot := opts.Dot && !showCount
	dotToken := kindToken(opts.Kind)
	dotLabel := opts.Label
	if dotLabel == "" {
		dotLabel = "Status"
	}
	dotSize := m.SpaceSM

	root := ui.Stack().
		AlignSelf(ui.AlignStart).
		Align(ui.AlignStart).
		Justify(ui.JustifyStart)
	root.Children(func() {
		if child != nil {
			child()
		}
		if showCount {
			ui.Row().FillWidth().Justify(ui.JustifyEnd).Children(func() {
				ui.Text(countText).
					Background(ui.ThemeAccent).
					Foreground(ui.ThemeOnAccent).
					FontSize(m.FontSizeCaption).
					Style(ui.FontWeightOf(ui.WeightSemibold)).
					PadXY(m.SpaceXS, 1).
					Radius(m.RadiusLarge)
			})
		} else if showDot {
			ui.Row().FillWidth().Justify(ui.JustifyEnd).Children(func() {
				ui.Column().
					Width(dotSize).
					Height(dotSize).
					Background(dotToken).
					Radius(dotSize / 2).
					Role(ui.AXRoleGroup).
					AccessibilityLabel(dotLabel)
			})
		}
	})
	return root
}

func indicatorCount(count, max int) (string, bool) {
	if count <= 0 {
		return "", false
	}
	if max <= 0 {
		max = 99
	}
	if count > max {
		return strconv.Itoa(max) + "+", true
	}
	return strconv.Itoa(count), true
}
