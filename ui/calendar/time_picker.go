package calendar

import (
	"fmt"

	"github.com/amuluze/kite/ui"
)

const timePickerLayoutHint = "HH:MM"

// TimePickerOptions configures TimePicker.
// this option type belongs to the opt-in calendar package and may change.
type TimePickerOptions struct {
	// Min and Max are optional inclusive HH:MM bounds. Malformed bounds or Min
	// after Max panic at construction.
	Min string
	Max string
	// Required marks the empty value as invalid.
	Required bool
	// MinuteStep is the amount added or subtracted by minute steppers and
	// arrow keys (default 1; must be between 1 and 59).
	MinuteStep int
	// Disabled disables the whole time picker.
	Disabled bool
	// InvalidMessage is the inline error message for invalid input (default
	// "Invalid time (HH:MM)").
	InvalidMessage string
	// Label is the accessibility label of the time picker group (default "Time").
	Label string
	// KeyPrefix prefixes test/automation keys (default "time-picker").
	KeyPrefix string
}

type timePickerConfig struct {
	hasMin, hasMax bool
	minTotal       int
	maxTotal       int
	required       bool
	minuteStep     int
	disabled       bool
	invalidMessage string
	label          string
	prefix         string
}

func resolveTimePickerOptions(opts []TimePickerOptions) timePickerConfig {
	var o TimePickerOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	cfg := timePickerConfig{
		required:       o.Required,
		minuteStep:     o.MinuteStep,
		disabled:       o.Disabled,
		invalidMessage: o.InvalidMessage,
		label:          o.Label,
		prefix:         o.KeyPrefix,
	}
	if cfg.minuteStep == 0 {
		cfg.minuteStep = 1
	}
	if cfg.minuteStep < 1 || cfg.minuteStep > 59 {
		panic("time-picker: MinuteStep must be between 1 and 59")
	}
	if o.Min != "" {
		h, m, ok := parseStrictTime(o.Min)
		if !ok {
			panic("time-picker: Min must be a strict HH:MM time: " + o.Min)
		}
		cfg.hasMin, cfg.minTotal = true, h*60+m
	}
	if o.Max != "" {
		h, m, ok := parseStrictTime(o.Max)
		if !ok {
			panic("time-picker: Max must be a strict HH:MM time: " + o.Max)
		}
		cfg.hasMax, cfg.maxTotal = true, h*60+m
	}
	if cfg.hasMin && cfg.hasMax && cfg.minTotal > cfg.maxTotal {
		panic("time-picker: Min must not be after Max")
	}
	if cfg.invalidMessage == "" {
		cfg.invalidMessage = "Invalid time (" + timePickerLayoutHint + ")"
	}
	if cfg.label == "" {
		cfg.label = "Time"
	}
	if cfg.prefix == "" {
		cfg.prefix = "time-picker"
	}
	return cfg
}

// TimePicker edits an HH:MM time bound to a string signal using hour and
// minute fields, stepper buttons, and keyboard stepping. External valid values
// update the fields; invalid values keep the inline error and are not
// overwritten until the user edits a field. Empty values are allowed unless
// Required is set.
// this opt-in component style and API surface may change.
func TimePicker(value *ui.Signal[string], opts ...TimePickerOptions) *ui.Node {
	cfg := resolveTimePickerOptions(opts)
	sig := value
	if sig == nil {
		sig = ui.NewSignal("")
	}
	initH, initM, initErr := initialTimeDisplay(sig.Peek(), cfg)
	hourSig := ui.NewSignal(initH)
	minSig := ui.NewSignal(initM)
	errSig := ui.NewSignal(initErr)
	activeUnit := ui.NewSignal("hour")
	m := ui.DefaultTheme.Metrics

	var root *ui.Node
	var hourInput, minInput *ui.Node

	currentParts := func() (int, int, bool) {
		h, okH := parseLooseTimeField(hourSig.Get(), 23)
		mm, okM := parseLooseTimeField(minSig.Get(), 59)
		if okH && okM {
			return h, mm, true
		}
		if hh, mmm, ok := parseStrictTime(sig.Get()); ok {
			return hh, mmm, true
		}
		return 0, 0, false
	}

	applyTotal := func(total int) {
		if total < 0 {
			total = 0
		}
		if total > 1439 {
			total = 1439
		}
		h, mm := total/60, total%60
		hourSig.Set(formatTwo(h))
		minSig.Set(formatTwo(mm))
	}

	stepUnit := func(unit string, dir int) {
		if cfg.disabled {
			return
		}
		h, mm, ok := currentParts()
		if !ok {
			h, mm = 0, 0
		}
		total := h*60 + mm
		if cfg.hasMin || cfg.hasMax {
			total = clampTimeTotal(total, cfg)
		}
		delta := dir * cfg.minuteStep
		if unit == "hour" {
			delta = dir * 60
		}
		next := total + delta
		if cfg.hasMin || cfg.hasMax {
			next = clampTimeTotal(next, cfg)
		} else {
			next = ((next % 1440) + 1440) % 1440
		}
		applyTotal(next)
	}

	setUnitBound := func(unit string, upper bool) {
		if cfg.disabled {
			return
		}
		h, mm, ok := currentParts()
		if !ok {
			h, mm = 0, 0
		}
		if unit == "hour" {
			if upper {
				h = 23
			} else {
				h = 0
			}
		} else {
			if upper {
				mm = 59
			} else {
				mm = 0
			}
		}
		total := h*60 + mm
		if cfg.hasMin || cfg.hasMax {
			total = clampTimeTotal(total, cfg)
		}
		applyTotal(total)
	}

	atMinBound := func() bool {
		if cfg.disabled {
			return true
		}
		if !cfg.hasMin {
			return false
		}
		h, mm, _ := currentParts()
		return h*60+mm <= cfg.minTotal
	}
	atMaxBound := func() bool {
		if cfg.disabled {
			return true
		}
		if !cfg.hasMax {
			return false
		}
		h, mm, _ := currentParts()
		return h*60+mm >= cfg.maxTotal
	}

	root = ui.Column().
		Key(cfg.prefix + "-root").
		Gap(m.SpaceXS).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(cfg.label).
		AccessibilityValue(func() string {
			h, okH := parseLooseTimeField(hourSig.Get(), 23)
			mm, okM := parseLooseTimeField(minSig.Get(), 59)
			if okH && okM {
				return formatTime(h, mm)
			}
			return sig.Get()
		}).
		AccessibilityHint("Up and Down step the focused time part; Home and End set its bound").
		Disabled(cfg.disabled)

	root.OnKey(func(ev ui.KeyEvent) bool {
		if cfg.disabled {
			return false
		}
		unit := activeUnit.Get()
		if hourInput != nil && hourInput.IsFocused() {
			unit = "hour"
		} else if minInput != nil && minInput.IsFocused() {
			unit = "minute"
		}
		switch ev.Key {
		case "Up":
			stepUnit(unit, 1)
			return true
		case "Down":
			stepUnit(unit, -1)
			return true
		case "PageUp":
			stepUnit("hour", 1)
			return true
		case "PageDown":
			stepUnit("hour", -1)
			return true
		case "Home":
			setUnitBound(unit, false)
			return true
		case "End":
			setUnitBound(unit, true)
			return true
		}
		return false
	})

	root.Children(func() {
		row := ui.Row().Gap(m.SpaceXS).Align(ui.AlignCenter)
		row.Children(func() {
			stepButton(
				cfg.prefix+"-hour-decrease", "Decrease hour", "▼",
				atMinBound,
				func() {
					activeUnit.Set("hour")
					stepUnit("hour", -1)
				},
			)
			hourInput = ui.TextInput(hourSig).
				Key(cfg.prefix + "-hour").
				Width(m.ControlHeight * 1.5).
				TextAlign(ui.TextCenter).
				AccessibilityLabel("Hour").
				AccessibilityHint("Enter hour from 00 to 23").
				Style(ui.StyleWhen(ui.Focused(), ui.Border(2, ui.ThemeFocus)))
			stepButton(
				cfg.prefix+"-hour-increase", "Increase hour", "▲",
				atMaxBound,
				func() {
					activeUnit.Set("hour")
					stepUnit("hour", 1)
				},
			)
			ui.Text(":").
				Foreground(ui.ThemeMuted).
				FontSize(m.FontSizeBody)
			stepButton(
				cfg.prefix+"-minute-decrease", "Decrease minute", "▼",
				atMinBound,
				func() {
					activeUnit.Set("minute")
					stepUnit("minute", -1)
				},
			)
			minInput = ui.TextInput(minSig).
				Key(cfg.prefix + "-minute").
				Width(m.ControlHeight * 1.5).
				TextAlign(ui.TextCenter).
				AccessibilityLabel("Minute").
				AccessibilityHint("Enter minute from 00 to 59").
				Style(ui.StyleWhen(ui.Focused(), ui.Border(2, ui.ThemeFocus)))
			stepButton(
				cfg.prefix+"-minute-increase", "Increase minute", "▲",
				atMaxBound,
				func() {
					activeUnit.Set("minute")
					stepUnit("minute", 1)
				},
			)
		})

		ui.Show(func() bool { return errSig.Get() != "" }, func() {
			ui.Text(errSig).
				Key(cfg.prefix + "-error").
				Foreground(ui.ThemeError).
				FontSize(m.FontSizeCaption)
		})

		suppressFields := false
		writingValue := false
		fieldSyncFromValue := false
		setFieldsProgrammatic := func(h, mm string) {
			changed := hourSig.Peek() != h || minSig.Peek() != mm
			suppressFields = true
			if changed {
				fieldSyncFromValue = true
			}
			hourSig.Set(h)
			minSig.Set(mm)
			suppressFields = false
		}
		applyFields := func() {
			hs, ms := hourSig.Peek(), minSig.Peek()
			if hs == "" && ms == "" {
				if cfg.required {
					errSig.Set(cfg.invalidMessage)
					return
				}
				errSig.Set("")
				if sig.Get() != "" {
					writingValue = true
					sig.Set("")
					writingValue = false
				}
				return
			}
			h, okH := parseLooseTimeField(hs, 23)
			mm, okM := parseLooseTimeField(ms, 59)
			if !okH || !okM {
				errSig.Set(cfg.invalidMessage)
				return
			}
			total := h*60 + mm
			if !timeInRangeTotal(total, cfg) {
				errSig.Set(cfg.invalidMessage)
				return
			}
			errSig.Set("")
			canonical := formatTime(h, mm)
			if sig.Get() != canonical {
				writingValue = true
				sig.Set(canonical)
				writingValue = false
			}
		}

		ui.Watch(func() string {
			return hourSig.Get() + "|" + minSig.Get()
		}, func(_, _ string) {
			if suppressFields {
				return
			}
			if fieldSyncFromValue {
				fieldSyncFromValue = false
				return
			}
			applyFields()
		})

		ui.Watch(sig.Get, func(s, _ string) {
			if writingValue {
				return
			}
			if s == "" {
				if cfg.required {
					errSig.Set(cfg.invalidMessage)
				} else {
					errSig.Set("")
				}
				setFieldsProgrammatic("00", "00")
				return
			}
			h, mm, ok := parseStrictTime(s)
			if !ok {
				errSig.Set(cfg.invalidMessage)
				return
			}
			if !timeInRangeTotal(h*60+mm, cfg) {
				errSig.Set(cfg.invalidMessage)
			} else {
				errSig.Set("")
			}
			setFieldsProgrammatic(formatTwo(h), formatTwo(mm))
		})
	})

	return root
}

func initialTimeDisplay(s string, cfg timePickerConfig) (hour, minute, errMsg string) {
	if s == "" {
		if cfg.required {
			return "00", "00", cfg.invalidMessage
		}
		return "00", "00", ""
	}
	h, mm, ok := parseStrictTime(s)
	if !ok {
		return "00", "00", cfg.invalidMessage
	}
	if !timeInRangeTotal(h*60+mm, cfg) {
		return formatTwo(h), formatTwo(mm), cfg.invalidMessage
	}
	return formatTwo(h), formatTwo(mm), ""
}

func stepButton(key, label, glyph string, disabled func() bool, onClick func()) *ui.Node {
	m := ui.DefaultTheme.Metrics
	btn := ui.ButtonBase().
		Key(key).
		Width(m.ControlHeight).
		Height(m.ControlHeight).
		Center().
		Background(ui.ThemeSurfaceAlt).
		Radius(m.RadiusControl).
		Role(ui.AXRoleButton).
		AccessibilityLabel(label).
		Style(
			ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
			ui.StyleWhen(ui.Pressed(), ui.Background(ui.ThemePressed)),
			ui.StyleWhen(ui.Focused(), ui.Border(2, ui.ThemeFocus)),
			ui.Disabled(disabled),
		).
		OnClick(onClick)
	btn.Children(func() {
		ui.Text(glyph).
			Foreground(ui.ThemeText).
			FontSize(m.FontSizeCaption).
			TextAlign(ui.TextCenter)
	})
	return btn
}

func parseStrictTime(s string) (h, m int, ok bool) {
	if len(s) != 5 || s[2] != ':' {
		return 0, 0, false
	}
	h, okH := parseLooseTimeField(s[0:2], 23)
	m, okM := parseLooseTimeField(s[3:5], 59)
	if !okH || !okM || formatTime(h, m) != s {
		return 0, 0, false
	}
	return h, m, true
}

func parseLooseTimeField(s string, maxVal int) (int, bool) {
	if len(s) < 1 || len(s) > 2 {
		return 0, false
	}
	v := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		v = v*10 + int(c-'0')
	}
	if v < 0 || v > maxVal {
		return 0, false
	}
	return v, true
}

func formatTwo(v int) string {
	return fmt.Sprintf("%02d", v)
}

func formatTime(h, m int) string {
	return fmt.Sprintf("%02d:%02d", h, m)
}

func clampTimeTotal(total int, cfg timePickerConfig) int {
	if cfg.hasMin && total < cfg.minTotal {
		total = cfg.minTotal
	}
	if cfg.hasMax && total > cfg.maxTotal {
		total = cfg.maxTotal
	}
	return total
}

func timeInRangeTotal(total int, cfg timePickerConfig) bool {
	if total < 0 || total > 1439 {
		return false
	}
	if cfg.hasMin && total < cfg.minTotal {
		return false
	}
	if cfg.hasMax && total > cfg.maxTotal {
		return false
	}
	return true
}
