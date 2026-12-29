package feedback

import "github.com/amuluze/kite/ui"

// ResultOptions configures a Result summary state.
type ResultOptions struct {
	// Kind selects the semantic tone and theme token (default KindInfo).
	Kind Kind
	// Title is the optional heading; an empty string omits it.
	Title string
	// Description is the optional supporting copy; an empty string omits it.
	Description string
	// ActionLabel is the optional action button label. The button renders only
	// when both ActionLabel and OnAction are provided.
	ActionLabel string
	// OnAction is invoked when the optional action button is activated.
	OnAction func()
	// Disabled disables the optional action button without hiding the result.
	Disabled bool
}

// Result renders a centered result summary with a semantic kind
// label, optional title, optional description and an optional action button.
// No action button is rendered unless both ActionLabel and OnAction are set.
func Result(opts ResultOptions) *ui.Node {
	kind := normalizeKind(opts.Kind)
	token := kindToken(kind)
	m := feedbackMetrics()

	n := ui.Column().
		FillWidth().
		Align(ui.AlignCenter).
		Justify(ui.JustifyStart).
		Pad(m.SpaceLG).
		Gap(m.SpaceSM).
		Style(ui.Disabled(opts.Disabled))

	n.Children(func() {
		ui.Text(kindLabel(kind)).
			Foreground(token).
			FontSize(m.FontSizeCaption).
			Style(ui.FontWeightOf(ui.WeightSemibold))
		if opts.Title != "" {
			ui.Wrap(opts.Title).
				FillWidth().
				TextAlign(ui.TextCenter).
				Foreground(ui.ThemeText).
				FontSize(m.FontSizeTitle).
				Style(ui.FontWeightOf(ui.WeightSemibold))
		}
		if opts.Description != "" {
			ui.Wrap(opts.Description).
				FillWidth().
				TextAlign(ui.TextCenter).
				Foreground(ui.ThemeMuted).
				FontSize(m.FontSizeCaption)
		}
		actionButton(opts.ActionLabel, opts.OnAction)
	})
	return n
}
