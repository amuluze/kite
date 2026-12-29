package display

import "github.com/amuluze/kite/ui"

// ItemOptions configures Item.
type ItemOptions struct {
	// Key sets the node key on the item row.
	Key string
	// Description renders an optional muted secondary line.
	Description string
	// Leading renders an optional leading text glyph.
	Leading string
	// Trailing renders an optional trailing muted text glyph.
	Trailing string
	// Selected sets the initial selected state when SelectedSignal is nil.
	Selected bool
	// SelectedSignal binds and reacts to external selection state; activation writes true.
	SelectedSignal *ui.Signal[bool]
	// Disabled disables pointer, keyboard and AX activation.
	Disabled bool
	// OnClick is invoked after a pointer, keyboard or AX activation.
	OnClick func()
}

// Item renders a focusable, selectable list row with optional description, leading/trailing text and constructors.
func Item(title string, opts ...ItemOptions) *ui.Node {
	o := ItemOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	m := metrics()
	sel := o.SelectedSignal
	if sel == nil {
		sel = ui.NewSignal(o.Selected)
	}
	activate := func() {
		if o.Disabled {
			return
		}
		if !sel.Peek() {
			sel.Set(true)
		}
		if o.OnClick != nil {
			o.OnClick()
		}
	}
	selectedOn := ui.NewSignal(false)
	row := ui.Row().
		FillWidth().
		MinHeight(m.ControlHeight).
		Align(ui.AlignCenter).
		Gap(m.SpaceSM).
		PadXY(m.SpaceSM, m.SpaceXS).
		Background(ui.ThemeBackground).
		Border(1, ui.ThemeBorder).
		Radius(m.RadiusControl).
		Focusable().
		Role(ui.AXRoleButton).
		AccessibilityLabel(title).
		AccessibilityHint(o.Description).
		AccessibilityValue(func() string {
			if sel.Get() {
				return "selected"
			}
			return ""
		}).
		OnClick(activate).
		OnKey(func(ev ui.KeyEvent) bool {
			if o.Disabled {
				return true
			}
			if ev.Key == "Enter" || ev.Key == " " || (ev.Key == "" && ev.Text == " ") {
				activate()
				return true
			}
			return false
		}).
		Style(
			ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
			ui.StyleWhen(selectedOn,
				ui.Background(ui.ThemeSurfaceAlt),
				ui.BorderColor(ui.ThemeAccent)),
			ui.StyleWhen(ui.Focused(), ui.BorderColor(ui.ThemeFocus)),
		)
	ui.Bind(func() bool { return sel.Get() }, selectedOn.Set)
	if o.Key != "" {
		row.Key(o.Key)
	}
	row.Disabled(o.Disabled)
	if o.Disabled {
		row.Opacity(0.5)
	}
	row.Children(func() {
		ui.Show(func() bool { return sel.Get() }, func() {
			ui.Text("✓").
				Foreground(ui.ThemeAccent).
				FontSize(m.FontSizeBody).
				Style(ui.FontWeightOf(ui.WeightBold))
		})
		if o.Leading != "" {
			ui.Text(o.Leading).
				Foreground(ui.ThemeMuted).
				FontSize(m.FontSizeBody)
		}
		ui.Column().Grow(1).Gap(m.SpaceXS / 2).Children(func() {
			ui.Text(title).
				Foreground(ui.ThemeText).
				FontSize(m.FontSizeBody).
				Style(ui.FontWeightOf(ui.WeightMedium))
			if o.Description != "" {
				ui.Text(o.Description).
					Foreground(ui.ThemeMuted).
					FontSize(m.FontSizeCaption)
			}
		})
		if o.Trailing != "" {
			ui.Text(o.Trailing).
				Foreground(ui.ThemeMuted).
				FontSize(m.FontSizeCaption)
		}
	})
	return row
}
