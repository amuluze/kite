package feedback

import "github.com/amuluze/kite/ui"

// AlertOptions configures an Alert banner.
type AlertOptions struct {
	// Kind selects the semantic tone and theme token (default KindInfo).
	Kind Kind
	// Title is the optional heading. An empty string omits the heading.
	Title string
	// Description is the optional body text. An empty string omits the body.
	Description string
}

// Alert renders a status banner with a semantic kind label,
// optional title and optional description. Its border and kind label use the
// ThemeAccent, ThemeSuccess, ThemeWarning or ThemeError token selected by Kind.
func Alert(opts AlertOptions) *ui.Node {
	kind := normalizeKind(opts.Kind)
	token := kindToken(kind)
	m := feedbackMetrics()

	n := ui.Column().
		FillWidth().
		Pad(m.SpaceMD).
		Gap(m.SpaceXS).
		Background(ui.ThemeSurface).
		Border(1, token).
		Radius(m.RadiusControl)

	n.Children(func() {
		ui.Text(kindLabel(kind)).
			Foreground(token).
			FontSize(m.FontSizeCaption).
			Style(ui.FontWeightOf(ui.WeightSemibold))
		if opts.Title != "" {
			ui.Wrap(opts.Title).
				FillWidth().
				Foreground(ui.ThemeText).
				FontSize(m.FontSizeBody).
				Style(ui.FontWeightOf(ui.WeightSemibold))
		}
		if opts.Description != "" {
			ui.Wrap(opts.Description).
				FillWidth().
				Foreground(ui.ThemeText).
				FontSize(m.FontSizeBody)
		}
	})
	return n
}
