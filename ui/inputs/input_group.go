package inputs

import "github.com/amuluze/kite/ui"

// InputGroupOptions configures an InputGroup.
//
// InputGroupOptions is part of the opt-in inputs component
// package and may change before it reaches the stable API baseline.
type InputGroupOptions struct {
	// Prefix is optional muted text rendered before the control.
	Prefix string
	// Suffix is optional muted text rendered after the control and addons.
	Suffix string
	// Disabled disables the group and its descendants.
	Disabled bool
	// Label is the accessible name for the input group container.
	Label string
}

// InputGroup frames an input control with optional prefix/suffix text and
// trailing addon controls (typically buttons). control builds the main input
// inside the group builder so it participates in normal focus and editing.
// Clicking the prefix or suffix text returns focus to the control without
// disturbing its value or caret.
//
// InputGroup composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func InputGroup(opts InputGroupOptions, control func() *ui.Node, addons ...func()) *ui.Node {
	metrics := ui.DefaultTheme.Metrics

	root := ui.Row().
		Align(ui.AlignCenter).
		Gap(0).
		MinHeight(metrics.ControlHeight).
		Background(ui.ThemeField).
		Border(1, ui.ThemeBorder).
		Radius(metrics.RadiusControl).
		Role(ui.AXRoleGroup).
		Disabled(opts.Disabled)
	if opts.Label != "" {
		root.AccessibilityLabel(opts.Label)
	}

	var ctrl *ui.Node
	refocus := func(ev ui.PointerEvent) bool {
		if ctrl == nil {
			return false
		}
		ctrl.RequestFocus()
		return true
	}

	root.Children(func() {
		if opts.Prefix != "" {
			prefix := ui.Text(opts.Prefix)
			prefix.Style(
				ui.Foreground(ui.ThemeMuted),
				ui.FontSize(metrics.FontSizeBody),
				ui.PaddingLTRB(metrics.SpaceSM, 0, metrics.SpaceXS, 0),
			)
			prefix.OnPointerDown(refocus)
		}
		if control != nil {
			ctrl = control()
		}
		for _, addon := range addons {
			if addon != nil {
				addon()
			}
		}
		if opts.Suffix != "" {
			suffix := ui.Text(opts.Suffix)
			suffix.Style(
				ui.Foreground(ui.ThemeMuted),
				ui.FontSize(metrics.FontSizeBody),
				ui.PaddingLTRB(metrics.SpaceXS, 0, metrics.SpaceSM, 0),
			)
			suffix.OnPointerDown(refocus)
		}
	})

	if ctrl != nil {
		root.Style(ui.StyleWhen(ctrl.FocusedSig(), ui.BorderColor(ui.ThemeFocus)))
	}
	return root
}
