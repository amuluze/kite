package inputs

import (
	"fmt"

	"github.com/amuluze/kite/ui"
)

func subKey(base, suffix string) string {
	if base == "" {
		return ""
	}
	return base + suffix
}

// SingleSelectOptions configures a SingleSelect list.
//
// SingleSelectOptions is part of the opt-in inputs component
// package and may change before it reaches the stable API baseline.
type SingleSelectOptions struct {
	// Label is the accessible name of the list.
	Label string
	// Disabled disables selection and removes the list from the focus chain.
	Disabled bool
	// Key optionally assigns a stable lookup key to the list.
	Key string
	// OnChange runs after a user selection changes the bound string.
	OnChange func(string)
}

// SingleSelect renders a virtualized single-choice list bound to selected.
// Up/Down/Home/End/Enter and pointer clicks are inherited from the core List;
// external writes to selected update the active row without invoking OnChange.
//
// SingleSelect composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func SingleSelect(options []string, selected *ui.Signal[string], opts SingleSelectOptions) *ui.Node {
	m := ui.DefaultTheme.Metrics
	items := append([]string(nil), options...)
	sig := selected
	if sig == nil {
		sig = ui.NewSignal("")
	}
	indexOf := func(label string) int {
		for i, item := range items {
			if item == label {
				return i
			}
		}
		return -1
	}
	indexSig := ui.NewSignal(indexOf(sig.Peek()))

	list := ui.List(items,
		func(item string) string { return item },
		func(row ui.ListRow[string]) {
			ui.Text(func() string { return row.Item() }).
				FontSize(m.FontSizeBody).
				Foreground(ui.ThemeText).
				PadXY(m.SpaceSM, 0)
		},
	).
		Key(opts.Key).
		Role(ui.AXRoleList).
		AccessibilityLabel(defaultLabel(opts.Label, "Single select")).
		Disabled(opts.Disabled).
		Height(float64(max(1, min(len(items), 8))) * m.RowHeight).
		Selection(indexSig)

	ui.Watch(sig.Get, func(label, _ string) {
		idx := indexOf(label)
		if indexSig.Peek() != idx {
			indexSig.Set(idx)
		}
	})
	ui.Watch(indexSig.Get, func(idx, _ int) {
		if idx < 0 || idx >= len(items) {
			return
		}
		label := items[idx]
		if sig.Peek() != label {
			sig.Set(label)
			if opts.OnChange != nil {
				opts.OnChange(label)
			}
		}
	})
	return list
}

// MultiSelectOptions configures a MultiSelect list.
//
// MultiSelectOptions is part of the opt-in inputs component
// package and may change before it reaches the stable API baseline.
type MultiSelectOptions struct {
	// Label is the accessible name of the checkbox group.
	Label string
	// Disabled disables every row.
	Disabled bool
	// Key optionally assigns a stable key prefix to rows.
	Key string
	// OnChange runs after a user toggle changes the bound selection.
	OnChange func([]string)
}

// MultiSelect renders a vertical checkbox list bound to selected. Rows toggle
// on click and on Enter/Space, preserve option order in the selection slice,
// and expose checkbox roles/labels/values through the accessibility snapshot.
//
// MultiSelect composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func MultiSelect(options []string, selected *ui.Signal[[]string], opts MultiSelectOptions) *ui.Node {
	m := ui.DefaultTheme.Metrics
	sig := selected
	if sig == nil {
		sig = ui.NewSignalFunc([]string(nil), equalStringSlice)
	}
	root := ui.Column().
		Gap(m.SpaceXS / 2).
		Align(ui.AlignStretch).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Multiple select")).
		Disabled(opts.Disabled).
		Key(opts.Key)

	root.Children(func() {
		for i, option := range options {
			idx := i
			label := option
			checked := ui.Condition(func(*ui.Node) bool {
				return containsString(sig.Get(), label)
			})
			row := ui.ButtonBase().
				FillWidth().
				Key(subKey(opts.Key, fmt.Sprintf("-option-%d", idx))).
				Role(ui.AXRoleCheckBox).
				AccessibilityLabel(label).
				AccessibilityValue(func() string {
					if containsString(sig.Get(), label) {
						return "1"
					}
					return "0"
				}).
				BaseStyle(
					ui.Background(ui.ThemeSurface),
					ui.Radius(m.RadiusControl),
					ui.PaddingXY(m.SpaceSM, m.SpaceXS),
					ui.MinHeight(m.RowHeight),
					ui.BorderWidth(2),
					ui.BorderColor(ui.ColorClear),
				).
				Style(
					ui.StyleWhen(checked, ui.Background(ui.ThemeSurfaceAlt), ui.BorderColor(ui.ThemeAccent)),
					ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
					ui.StyleWhen(ui.Focused(), ui.BorderColor(ui.ThemeFocus)),
				)
			toggle := func() {
				if opts.Disabled {
					return
				}
				cur := sig.Peek()
				present := containsString(cur, label)
				next := make([]string, 0, len(options))
				for _, opt := range options {
					if opt == label {
						if !present {
							next = append(next, opt)
						}
						continue
					}
					if containsString(cur, opt) {
						next = append(next, opt)
					}
				}
				sig.Set(next)
				if opts.OnChange != nil {
					opts.OnChange(next)
				}
			}
			row.Children(func() {
				ui.Row().Align(ui.AlignCenter).Gap(m.SpaceXS).Children(func() {
					ui.Text(func() string {
						if containsString(sig.Get(), label) {
							return "☑"
						}
						return "☐"
					}).Foreground(ui.ThemeAccent).FontSize(m.FontSizeBody)
					ui.Text(label).Foreground(ui.ThemeText).FontSize(m.FontSizeBody)
				})
			})
			row.OnClick(toggle)
			row.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Repeat {
					return false
				}
				if ev.Key == "Enter" || ev.Key == " " || (ev.Key == "" && ev.Text == " ") {
					toggle()
					return true
				}
				return false
			})
		}
	})
	return root
}

// SelectGroup is one titled group of options in SelectGroups.
//
// SelectGroup is part of the opt-in inputs component package and
// may change before it reaches the stable API baseline.
type SelectGroup struct {
	// Label is the non-selectable group heading.
	Label string
	// Options are the selectable values in this group.
	Options []string
}

// SelectGroupsOptions configures a grouped select popup.
//
// SelectGroupsOptions is part of the opt-in inputs component
// package and may change before it reaches the stable API baseline.
type SelectGroupsOptions struct {
	// Placeholder is shown on the trigger when no option is selected.
	Placeholder string
	// Label is the accessible name of the trigger.
	Label string
	// Disabled disables the trigger and prevents opening.
	Disabled bool
	// Width is the popup width in points (<= 0 defaults to 220).
	Width float64
	// Key optionally assigns keys to the trigger and options.
	Key string
	// OnChange runs after a user choice changes selected.
	OnChange func(string)
}

// SelectGroups renders a grouped dropdown bound to selected. The trigger opens
// a Popover panel listing group headings and selectable rows; Up/Down/Home/End
// move the active row and Enter chooses it while the trigger keeps focus.
//
// SelectGroups composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func SelectGroups(groups []SelectGroup, selected *ui.Signal[string], opts SelectGroupsOptions) *ui.Node {
	m := ui.DefaultTheme.Metrics
	sig := selected
	if sig == nil {
		sig = ui.NewSignal("")
	}
	type option struct {
		group string
		label string
	}
	var flat []option
	for _, group := range groups {
		for _, label := range group.Options {
			flat = append(flat, option{group: group.Label, label: label})
		}
	}
	indexOf := func(label string) int {
		for i, o := range flat {
			if o.label == label {
				return i
			}
		}
		return -1
	}
	active := ui.NewSignal(indexOf(sig.Peek()))
	open := ui.NewSignal(false)
	label := defaultLabel(opts.Label, "Select group")
	placeholder := opts.Placeholder
	if placeholder == "" {
		placeholder = "Select"
	}
	width := opts.Width
	if width <= 0 {
		width = 220
	}

	trigger := ui.ButtonBase().
		Key(opts.Key).
		Role(ui.AXRolePopUpButton).
		AccessibilityLabel(label).
		AccessibilityValue(func() string { return sig.Get() }).
		Disabled(opts.Disabled).
		BaseStyle(
			ui.MinHeight(m.ControlHeight),
			ui.Background(ui.ThemeField),
			ui.Foreground(ui.ThemeText),
			ui.Border(1, ui.ThemeBorder),
			ui.Radius(m.RadiusControl),
			ui.PaddingXY(m.SpaceSM, m.SpaceXS),
			ui.FontSize(m.FontSizeBody),
		).
		Style(
			ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
			ui.StyleWhen(ui.Focused(), ui.BorderWidth(2), ui.BorderColor(ui.ThemeFocus)),
		)
	trigger.Children(func() {
		ui.Text(func() string {
			if v := sig.Get(); v != "" {
				return v
			}
			return placeholder
		}).Foreground(ui.ThemeText).FontSize(m.FontSizeBody).Grow(1)
		ui.Text("▾").Foreground(ui.ThemeMuted).FontSize(m.FontSizeBody)
	})

	choose := func(idx int) {
		if opts.Disabled || idx < 0 || idx >= len(flat) {
			return
		}
		val := flat[idx].label
		if sig.Peek() != val {
			sig.Set(val)
			if opts.OnChange != nil {
				opts.OnChange(val)
			}
		}
		active.Set(idx)
		open.Set(false)
	}
	openMenu := func() {
		if opts.Disabled || len(flat) == 0 {
			return
		}
		idx := indexOf(sig.Peek())
		if idx < 0 {
			idx = 0
		}
		active.Set(idx)
		open.Set(true)
		trigger.RequestFocus()
	}
	trigger.OnClick(openMenu)
	trigger.OnKey(func(ev ui.KeyEvent) bool {
		if opts.Disabled {
			return false
		}
		if ev.Key == "Down" || ev.Key == "ArrowDown" || ev.Key == "Up" || ev.Key == "ArrowUp" {
			if !open.Peek() {
				openMenu()
				return true
			}
			next := active.Peek()
			if ev.Key == "Down" || ev.Key == "ArrowDown" {
				next++
			} else {
				next--
			}
			if next < 0 {
				next = 0
			}
			if next >= len(flat) {
				next = len(flat) - 1
			}
			active.Set(next)
			return true
		}
		if !open.Peek() {
			if ev.Key == "Enter" || ev.Key == " " || (ev.Key == "" && ev.Text == " ") {
				openMenu()
				return true
			}
			return false
		}
		switch ev.Key {
		case "Home":
			active.Set(0)
			return true
		case "End":
			if len(flat) > 0 {
				active.Set(len(flat) - 1)
			}
			return true
		case "Enter", " ":
			choose(active.Peek())
			return true
		case "Escape":
			open.Set(false)
			return true
		}
		return false
	})

	trigger.Popover(open, ui.PopoverOptions{Width: width, Placement: ui.PopoverBottom}, func() {
		panel := ui.Column().
			FillWidth().
			Align(ui.AlignStretch).
			Gap(m.SpaceXS / 2).
			Key(subKey(opts.Key, "-panel"))
		panel.Children(func() {
			flatIdx := 0
			for gi, group := range groups {
				if group.Label != "" {
					ui.Text(group.Label).
						Foreground(ui.ThemeMuted).
						FontSize(m.FontSizeCaption).
						AccessibilityLabel(group.Label).
						Key(subKey(opts.Key, fmt.Sprintf("-group-%d", gi)))
				}
				for oi, optionLabel := range group.Options {
					idx := flatIdx
					label := optionLabel
					flatIdx++
					activeCond := ui.Condition(func(*ui.Node) bool { return active.Get() == idx })
					row := ui.ButtonBase().
						FillWidth().
						Key(subKey(opts.Key, fmt.Sprintf("-option-%d-%d", gi, oi))).
						AccessibilityLabel(label).
						AccessibilityValue(func() string {
							if sig.Get() == label {
								return "1"
							}
							return "0"
						}).
						BaseStyle(
							ui.Background(ui.ColorClear),
							ui.Radius(m.RadiusControl),
							ui.PaddingXY(m.SpaceSM, m.SpaceXS),
							ui.FontSize(m.FontSizeBody),
						).
						Style(
							ui.StyleWhen(activeCond, ui.Background(ui.ThemeHover)),
							ui.StyleWhen(ui.Focused(), ui.BorderColor(ui.ThemeFocus), ui.BorderWidth(1)),
						)
					row.Children(func() {
						ui.Row().FillWidth().Align(ui.AlignCenter).Gap(m.SpaceXS).Children(func() {
							ui.Text(label).Foreground(ui.ThemeText).FontSize(m.FontSizeBody).Grow(1)
							ui.Text(func() string {
								if sig.Get() == label {
									return "✓"
								}
								return ""
							}).Foreground(ui.ThemeAccent).FontSize(m.FontSizeBody)
						})
					})
					row.OnClick(func() { choose(idx) })
					row.OnKey(func(ev ui.KeyEvent) bool {
						if ev.Key == "Enter" || ev.Key == " " || (ev.Key == "" && ev.Text == " ") {
							choose(idx)
							return true
						}
						return false
					})
				}
			}
		})
	})

	ui.Watch(sig.Get, func(val, _ string) {
		idx := indexOf(val)
		if idx >= 0 && active.Peek() != idx {
			active.Set(idx)
		}
	})
	return trigger
}
