package inputs

import "github.com/amuluze/kite/ui"

// SplitButtonAction describes one dropdown item in a SplitButton menu.
//
// SplitButtonAction is part of the opt-in inputs component
// package and may change before it reaches the stable API baseline.
type SplitButtonAction struct {
	// Label is the menu item text.
	Label string
	// Disabled disables this menu item.
	Disabled bool
	// Separator renders a divider instead of a clickable item.
	Separator bool
	// OnClick runs when the item is activated.
	OnClick func()
}

// SplitButtonOptions configures a SplitButton.
//
// SplitButtonOptions is part of the opt-in inputs component
// package and may change before it reaches the stable API baseline.
type SplitButtonOptions struct {
	// Disabled disables the main action and the menu trigger.
	Disabled bool
	// MenuLabel is the accessible name of the dropdown trigger. Empty defaults
	// to "More actions".
	MenuLabel string
	// MenuWidth is the popover panel width. Values <= 0 derive a width from the
	// theme body font metric.
	MenuWidth float64
	// Placement selects the preferred popover side (default PopoverBottom).
	Placement ui.PopoverPlacement
	// Open is an optional externally owned open signal for the popover.
	Open *ui.Signal[bool]
}

// SplitButton returns a primary action button joined to a dropdown trigger. The
// menu is rendered with the public Popover contract; activating an enabled item
// closes the menu and runs its callback. The trigger opens the menu on click,
// Enter/Space or Down arrow, and Escape/outside presses close it.
//
// SplitButton composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func SplitButton(label string, onAction func(), actions []SplitButtonAction, opts SplitButtonOptions) *ui.Node {
	metrics := ui.DefaultTheme.Metrics
	open := opts.Open
	if open == nil {
		open = ui.NewSignal(false)
	}
	items := append([]SplitButtonAction(nil), actions...)
	menuWidth := opts.MenuWidth
	if menuWidth <= 0 {
		menuWidth = metrics.FontSizeBody * 14
	}

	root := ui.Row().
		Gap(0).
		Align(ui.AlignCenter).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(label, "Split button")).
		Disabled(opts.Disabled)

	var mainButton, trigger *ui.Node
	root.Children(func() {
		mainButton = ui.PrimaryButton(label)
		trigger = ui.Button("▾").
			AccessibilityLabel(defaultLabel(opts.MenuLabel, "More actions"))
		if len(items) == 0 {
			trigger.Disabled(true)
		}
	})

	if onAction != nil {
		mainButton.OnClick(onAction)
	}

	var firstMenu *ui.Node
	selectAction := func(act SplitButtonAction) {
		if act.Disabled {
			return
		}
		open.Set(false)
		if act.OnClick != nil {
			act.OnClick()
		}
	}
	openMenu := func() {
		if opts.Disabled || len(items) == 0 {
			return
		}
		open.Set(true)
		if firstMenu != nil {
			firstMenu.RequestFocus()
		}
	}

	trigger.OnClick(func() {
		if open.Peek() {
			open.Set(false)
			return
		}
		openMenu()
	})
	trigger.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key == "Down" || ev.Key == "ArrowDown" {
			if !open.Peek() {
				openMenu()
			}
			return true
		}
		return false
	})

	trigger.Popover(open, ui.PopoverOptions{
		Placement: opts.Placement,
		Width:     menuWidth,
		Offset:    metrics.SpaceXS,
	}, func() {
		firstMenu = nil
		for _, action := range items {
			act := action
			if act.Separator {
				ui.Divider()
				continue
			}
			item := ui.Row().
				Focusable(!act.Disabled).
				Align(ui.AlignCenter).
				MinHeight(metrics.RowHeight).
				Radius(metrics.RadiusSmall).
				PadXY(metrics.SpaceSM, metrics.SpaceXS).
				Role(ui.AXRoleButton).
				AccessibilityLabel(act.Label).
				Disabled(act.Disabled).
				BaseStyle(
					ui.Background(ui.ColorClear),
					ui.BorderWidth(2),
					ui.BorderColor(ui.ColorClear),
				).
				Style(
					ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
					ui.StyleWhen(ui.Pressed(), ui.Background(ui.ThemePressed)),
					ui.StyleWhen(ui.Focused(), ui.BorderColor(ui.ThemeFocus)),
				)
			item.Children(func() {
				ui.Text(act.Label).
					FontSize(metrics.FontSizeBody).
					Foreground(ui.ThemeText)
			})
			item.OnClick(func() { selectAction(act) })
			item.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Repeat {
					return false
				}
				if ev.Key == "Enter" || ev.Key == " " || (ev.Key == "" && ev.Text == " ") {
					selectAction(act)
					return true
				}
				return false
			})
			if firstMenu == nil && !act.Disabled {
				firstMenu = item
			}
		}
	})
	return root
}
