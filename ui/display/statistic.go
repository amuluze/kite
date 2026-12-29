package display

import "github.com/amuluze/kite/ui"

// TrendDirection selects the arrow glyph and semantic color of a Statistic trend.
type TrendDirection uint8

const (
	// TrendNone renders a neutral dash when a trend string is present.
	TrendNone TrendDirection = iota
	// TrendUp renders an upward triangle in the success color.
	TrendUp
	// TrendDown renders a downward triangle in the error color.
	TrendDown
	// TrendNeutral renders a neutral dash in the muted color.
	TrendNeutral
)

// StatisticOptions configures Statistic.
type StatisticOptions struct {
	// Title renders an optional muted metric name above the value.
	Title string
	// Prefix renders an optional muted unit prefix before the value.
	Prefix string
	// Suffix renders an optional muted unit suffix after the value.
	Suffix string
	// Trend renders an optional trend change string; empty hides the trend row.
	Trend string
	// TrendDirection selects the trend glyph and semantic color.
	TrendDirection TrendDirection
	// Key sets the node key on the statistic container.
	Key string
}

// Statistic renders a prominent numeric value with optional title, units and trend indicator.
func Statistic(value string, opts ...StatisticOptions) *ui.Node {
	o := StatisticOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	m := metrics()
	label := o.Title
	if label == "" {
		label = "Statistic"
	}
	root := ui.Column().
		Gap(m.SpaceXS).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(label).
		AccessibilityValue(o.Prefix + value + o.Suffix)
	if o.Key != "" {
		root.Key(o.Key)
	}
	root.Children(func() {
		if o.Title != "" {
			ui.Text(o.Title).
				Foreground(ui.ThemeMuted).
				FontSize(m.FontSizeCaption)
		}
		ui.Row().Align(ui.AlignEnd).Gap(m.SpaceXS).Children(func() {
			if o.Prefix != "" {
				ui.Text(o.Prefix).
					Foreground(ui.ThemeMuted).
					FontSize(m.FontSizeBody)
			}
			ui.Text(value).
				Foreground(ui.ThemeText).
				FontSize(m.FontSizeTitle).
				Style(ui.FontWeightOf(ui.WeightBold))
			if o.Suffix != "" {
				ui.Text(o.Suffix).
					Foreground(ui.ThemeMuted).
					FontSize(m.FontSizeBody)
			}
		})
		if o.Trend != "" {
			arrow, fg := trendGlyph(o.TrendDirection)
			ui.Row().Align(ui.AlignCenter).Gap(m.SpaceXS / 2).Children(func() {
				ui.Text(arrow).
					Foreground(fg).
					FontSize(m.FontSizeCaption)
				ui.Text(o.Trend).
					Foreground(fg).
					FontSize(m.FontSizeCaption).
					Style(ui.FontWeightOf(ui.WeightMedium))
			})
		}
	})
	return root
}

func trendGlyph(dir TrendDirection) (string, ui.ThemeColor) {
	switch dir {
	case TrendUp:
		return "▲", ui.ThemeSuccess
	case TrendDown:
		return "▼", ui.ThemeError
	default:
		return "–", ui.ThemeMuted
	}
}
