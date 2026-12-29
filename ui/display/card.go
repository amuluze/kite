package display

import "github.com/amuluze/kite/ui"

// CardOptions configures Card.
type CardOptions struct {
	// Title renders an optional header title.
	Title string
	// Subtitle renders an optional muted header subtitle.
	Subtitle string
	// Padding is the inner padding in points; values <= 0 use Theme.Metrics.SpaceMD.
	Padding float64
	// Radius is the corner radius in points; values <= 0 use Theme.Metrics.RadiusLarge.
	Radius float64
	// Disabled disables the card subtree and exposes it as disabled in AX.
	Disabled bool
	// Key sets the node key on the card container.
	Key string
}

// Card renders a themed surface container with optional header text and arbitrary content.
func Card(content func(), opts ...CardOptions) *ui.Node {
	o := CardOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	m := metrics()
	pad := o.Padding
	if pad <= 0 || pad != pad {
		pad = m.SpaceMD
	}
	radius := o.Radius
	if radius <= 0 || radius != radius {
		radius = m.RadiusLarge
	}
	card := ui.Column().
		FillWidth().
		Gap(m.SpaceSM).
		Background(ui.ThemeSurface).
		Border(1, ui.ThemeBorder).
		Radius(radius).
		Pad(pad).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(o.Title).
		Disabled(o.Disabled)
	if o.Key != "" {
		card.Key(o.Key)
	}
	card.Children(func() {
		if o.Title != "" || o.Subtitle != "" {
			ui.Column().Gap(m.SpaceXS).Children(func() {
				if o.Title != "" {
					ui.Text(o.Title).
						Foreground(ui.ThemeText).
						FontSize(m.FontSizeBody).
						Style(ui.FontWeightOf(ui.WeightSemibold))
				}
				if o.Subtitle != "" {
					ui.Text(o.Subtitle).
						Foreground(ui.ThemeMuted).
						FontSize(m.FontSizeCaption)
				}
			})
		}
		if content != nil {
			content()
		}
	})
	return card
}

// MetricCardOptions configures MetricCard.
type MetricCardOptions struct {
	// Key sets the node key on the outer card.
	Key string
	// Title is the metric name.
	Title string
	// Value is the formatted primary metric value.
	Value string
	// Prefix is an optional unit prefix rendered before Value.
	Prefix string
	// Suffix is an optional unit suffix rendered after Value.
	Suffix string
	// Subtitle is an optional muted explanation below the value.
	Subtitle string
	// Trend is an optional formatted change string; empty hides the trend row.
	Trend string
	// TrendDirection selects the trend glyph and semantic color.
	TrendDirection TrendDirection
	// Footer is an optional muted footer shown below a divider.
	Footer string
	// Padding overrides the card inner padding; <= 0 uses the card default.
	Padding float64
	// Radius overrides the card corner radius; <= 0 uses the card default.
	Radius float64
	// Disabled disables the card subtree and exposes it as disabled in AX.
	Disabled bool
}

// MetricCard renders a card that combines a statistic, optional subtitle, trend and footer.
func MetricCard(opts MetricCardOptions) *ui.Node {
	m := metrics()
	card := Card(func() {
		Statistic(opts.Value, StatisticOptions{
			Title:          opts.Title,
			Prefix:         opts.Prefix,
			Suffix:         opts.Suffix,
			Trend:          opts.Trend,
			TrendDirection: opts.TrendDirection,
		})
		if opts.Subtitle != "" {
			ui.Text(opts.Subtitle).
				Foreground(ui.ThemeMuted).
				FontSize(m.FontSizeCaption)
		}
		if opts.Footer != "" {
			ui.Divider()
			ui.Text(opts.Footer).
				Foreground(ui.ThemeMuted).
				FontSize(m.FontSizeCaption)
		}
	}, CardOptions{
		Key:      opts.Key,
		Padding:  opts.Padding,
		Radius:   opts.Radius,
		Disabled: opts.Disabled,
	})
	if opts.Title != "" {
		card.AccessibilityLabel(opts.Title)
	}
	return card
}
