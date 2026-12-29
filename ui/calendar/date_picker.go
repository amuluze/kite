package calendar

import (
	"time"

	"github.com/amuluze/kite/ui"
)

// DatePickerOptions configures DatePicker.
// this option type belongs to the opt-in calendar package and may change.
type DatePickerOptions struct {
	// Placeholder, Min, Max, Required and InvalidMessage are forwarded to the
	// inner DateInput. Non-empty Min/Max must be strict YYYY-MM-DD dates and
	// Min must not be after Max.
	Placeholder    string
	Min            string
	Max            string
	Required       bool
	InvalidMessage string
	// InitialMonth is forwarded to the calendar shown in the popover.
	InitialMonth string
	// Disabled disables both the date field and the calendar toggle.
	Disabled bool
	// Placement selects the preferred popover placement.
	Placement ui.PopoverPlacement
	// ToggleLabel is the accessibility label of the calendar toggle button
	// (default "Open calendar").
	ToggleLabel string
	// Label is the accessibility label of the calendar grid (default "Calendar").
	Label string
	// KeyPrefix prefixes test/automation keys (default "date-picker").
	KeyPrefix string
}

type datePickerConfig struct {
	placeholder    string
	min, max       string
	required       bool
	invalidMessage string
	initialMonth   string
	disabled       bool
	placement      ui.PopoverPlacement
	toggleLabel    string
	label          string
	prefix         string
}

func resolveDatePickerOptions(opts []DatePickerOptions) datePickerConfig {
	var o DatePickerOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	cfg := datePickerConfig{
		placeholder:    o.Placeholder,
		min:            o.Min,
		max:            o.Max,
		required:       o.Required,
		invalidMessage: o.InvalidMessage,
		initialMonth:   o.InitialMonth,
		disabled:       o.Disabled,
		placement:      o.Placement,
		toggleLabel:    o.ToggleLabel,
		label:          o.Label,
		prefix:         o.KeyPrefix,
	}
	var minT, maxT time.Time
	var hasMin, hasMax bool
	if o.Min != "" {
		d, ok := parseDate(o.Min)
		if !ok {
			panic("date-picker: Min must be a strict YYYY-MM-DD date: " + o.Min)
		}
		minT, hasMin = d, true
	}
	if o.Max != "" {
		d, ok := parseDate(o.Max)
		if !ok {
			panic("date-picker: Max must be a strict YYYY-MM-DD date: " + o.Max)
		}
		maxT, hasMax = d, true
	}
	if hasMin && hasMax && minT.After(maxT) {
		panic("date-picker: Min must not be after Max")
	}
	if o.InitialMonth != "" {
		if _, ok := parseMonth(o.InitialMonth); !ok {
			panic("date-picker: InitialMonth must be a strict YYYY-MM month: " + o.InitialMonth)
		}
	}
	if cfg.toggleLabel == "" {
		cfg.toggleLabel = "Open calendar"
	}
	if cfg.label == "" {
		cfg.label = "Calendar"
	}
	if cfg.prefix == "" {
		cfg.prefix = "date-picker"
	}
	return cfg
}

// DatePicker combines DateInput with a Calendar in a Popover anchored beside
// the field. Selecting a date in the calendar writes it to value and closes the
// popover; Escape or an outside press also closes it. Invalid text remains in
// DateInput with its inline validation error and never creates a calendar
// selection.
// this opt-in component style and API surface may change.
func DatePicker(value *ui.Signal[string], opts ...DatePickerOptions) *ui.Node {
	cfg := resolveDatePickerOptions(opts)
	sig := value
	if sig == nil {
		sig = ui.NewSignal("")
	}
	m := ui.DefaultTheme.Metrics
	open := ui.NewSignal(false)

	root := ui.Row().
		Key(cfg.prefix + "-root").
		Gap(m.SpaceXS).
		Align(ui.AlignCenter).
		Disabled(cfg.disabled)

	root.Children(func() {
		ui.DateInput(sig, ui.DateInputOptions{
			Placeholder:    cfg.placeholder,
			Min:            cfg.min,
			Max:            cfg.max,
			Required:       cfg.required,
			InvalidMessage: cfg.invalidMessage,
		}).Key(cfg.prefix + "-input").
			Width(m.ControlHeight * 8)

		toggleLabel := cfg.toggleLabel
		toggle := ui.ButtonBase().
			Key(cfg.prefix+"-toggle").
			Width(m.ControlHeight).
			Height(m.ControlHeight).
			Center().
			Background(ui.ThemeSurfaceAlt).
			Radius(m.RadiusControl).
			Role(ui.AXRoleButton).
			AccessibilityLabel(toggleLabel).
			AccessibilityHint("Opens the calendar to choose a date").
			Style(
				ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
				ui.StyleWhen(ui.Pressed(), ui.Background(ui.ThemePressed)),
				ui.StyleWhen(ui.Focused(), ui.Border(2, ui.ThemeFocus)),
				ui.Disabled(func() bool { return cfg.disabled }),
			).
			OnClick(func() { open.Set(!open.Peek()) })
		toggle.Children(func() {
			ui.Text("▾").
				Foreground(ui.ThemeText).
				FontSize(m.FontSizeBody).
				TextAlign(ui.TextCenter)
		})
	})

	root.Popover(open, ui.PopoverOptions{
		Placement: cfg.placement,
		Width:     7*m.ControlHeight + 6*m.SpaceXS + 2*m.SpaceSM + 4,
	}, func() {
		CalendarString(sig, CalendarOptions{
			Min:          cfg.min,
			Max:          cfg.max,
			InitialMonth: cfg.initialMonth,
			Disabled:     cfg.disabled,
			Label:        cfg.label,
			KeyPrefix:    cfg.prefix + "-calendar",
			OnSelect: func(string) {
				if open.Get() {
					open.Set(false)
				}
			},
		})
	})

	return root
}
