package feedback

import "github.com/amuluze/kite/ui"

// EmptyOptions configures an Empty placeholder state.
type EmptyOptions struct {
	// Title is the optional heading; an empty string omits it.
	Title string
	// Description is the optional supporting copy; an empty string omits it.
	Description string
	// ActionLabel is the optional action button label. The button renders only
	// when both ActionLabel and OnAction are provided.
	ActionLabel string
	// OnAction is invoked when the optional action button is activated.
	OnAction func()
	// Disabled disables the optional action button without hiding the copy.
	Disabled bool
}

// Empty renders a centered empty-state panel with an optional
// action button. No action button is rendered unless both ActionLabel and
// OnAction are provided.
func Empty(opts EmptyOptions) *ui.Node {
	m := feedbackMetrics()

	n := ui.Column().
		FillWidth().
		Align(ui.AlignCenter).
		Justify(ui.JustifyStart).
		Pad(m.SpaceLG).
		Gap(m.SpaceSM).
		Style(ui.Disabled(opts.Disabled))

	n.Children(func() {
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
