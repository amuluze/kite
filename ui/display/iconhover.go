package display

import "github.com/amuluze/kite/ui"

// IconHoverOptions configures IconHover.
type IconHoverOptions struct {
	// Key sets the node key on the focusable icon trigger.
	Key string
	// Label is the trigger accessible name; empty uses "Details".
	Label string
	// Disabled disables hover, focus and click activation.
	Disabled bool
}

// IconHover renders a focusable icon trigger that reveals content while hovered or focused, with click/AX pinning.
func IconHover(icon string, content func(), opts ...IconHoverOptions) *ui.Node {
	o := IconHoverOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	m := metrics()
	label := o.Label
	if label == "" {
		label = "Details"
	}
	disabled := o.Disabled
	hovered := ui.NewSignal(false)
	pinned := ui.NewSignal(false)
	toggle := func() {
		if disabled {
			return
		}
		pinned.Set(!pinned.Peek())
	}
	root := ui.Column().
		Gap(m.SpaceXS).
		OnHover(func(in bool) {
			if disabled {
				hovered.Set(false)
				return
			}
			hovered.Set(in)
		})
	root.Disabled(disabled)
	root.Children(func() {
		trigger := ui.Column().
			Focusable().
			Role(ui.AXRoleButton).
			AccessibilityLabel(label).
			AccessibilityHint("Hover or focus to show details; press to pin").
			Background(ui.ThemeSurface).
			Border(1, ui.ThemeBorder).
			Radius(m.RadiusSmall).
			Pad(m.SpaceXS).
			OnClick(toggle).
			OnKey(func(ev ui.KeyEvent) bool {
				if disabled {
					return true
				}
				if ev.Key == "Enter" || ev.Key == " " || (ev.Key == "" && ev.Text == " ") {
					toggle()
					return true
				}
				return false
			}).
			Style(
				ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
				ui.StyleWhen(ui.Focused(), ui.Border(1, ui.ThemeFocus)),
			).
			Children(func() {
				ui.Text(icon).
					Foreground(ui.ThemeText).
					FontSize(m.FontSizeBody)
			})
		if o.Key != "" {
			trigger.Key(o.Key)
		}
		ui.Show(func() bool {
			if disabled {
				return false
			}
			return hovered.Get() || pinned.Get() || trigger.FocusedSig().Get()
		}, func() {
			ui.Column().
				Background(ui.ThemeSurface).
				Border(1, ui.ThemeBorder).
				Radius(m.RadiusControl).
				Pad(m.SpaceSM).
				Children(func() {
					if content != nil {
						content()
					}
				})
		})
	})
	return root
}
