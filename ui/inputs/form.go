package inputs

import "github.com/amuluze/kite/ui"

// FormOptions configures a Form container.
//
// FormOptions is part of the opt-in inputs component package and
// may change before it is promoted into the stable API baseline.
type FormOptions struct {
	// Gap is the vertical spacing between form items. Values <= 0 fall back to
	// the active theme's SpaceMD metric at build time.
	Gap float64
	// Padding adds inner padding around the form. Values <= 0 add no padding.
	Padding float64
	// SubmitLabel, when non-empty, renders a primary submit button at the end
	// of the form.
	SubmitLabel string
	// OnSubmit runs when the submit button is pressed or when a submit key
	// chord is handled. It is optional.
	OnSubmit func()
	// SubmitOnEnter makes a plain Enter key submit the form. Cmd/Ctrl+Enter
	// always submits when OnSubmit is set. Leave this false when the form may
	// contain multi-line text areas so Enter keeps inserting newlines.
	SubmitOnEnter bool
	// Disabled disables the form container and all of its descendants.
	Disabled bool
	// Label is the accessible name announced for the form group.
	Label string
}

// Form returns a vertical form container using Column and FormField spacing,
// optional padding, an optional submit button and submit semantics.
//
// Form composes public Kite controls for opt-in use and remains
// experimental until validated and promoted.
func Form(opts FormOptions, children func()) *ui.Node {
	metrics := ui.DefaultTheme.Metrics
	gap := opts.Gap
	if gap <= 0 {
		gap = metrics.SpaceMD
	}

	root := ui.Column().Gap(gap).Role(ui.AXRoleGroup).Disabled(opts.Disabled)
	if opts.Label != "" {
		root.AccessibilityLabel(opts.Label)
	}
	if opts.Padding > 0 {
		root.Pad(opts.Padding)
	}

	submit := func() {
		if opts.OnSubmit != nil {
			opts.OnSubmit()
		}
	}
	if opts.OnSubmit != nil {
		root.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key != "Enter" || ev.Repeat {
				return false
			}
			if ev.Mods&(ui.ModCmd|ui.ModCtrl) != 0 {
				submit()
				return true
			}
			if opts.SubmitOnEnter {
				submit()
				return true
			}
			return false
		})
	}

	root.Children(func() {
		if children != nil {
			children()
		}
		if opts.SubmitLabel != "" {
			ui.Row().Justify(ui.JustifyEnd).Children(func() {
				button := ui.PrimaryButton(opts.SubmitLabel)
				if opts.OnSubmit != nil {
					button.OnClick(submit)
				}
			})
		}
	})
	return root
}
