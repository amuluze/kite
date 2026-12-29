package inputs

import (
	"math"
	"strconv"
	"strings"

	"github.com/amuluze/kite/ui"
)

// InputNumberOptions configures an InputNumber.
//
// InputNumberOptions is part of the opt-in inputs component
// package and may change before it reaches the stable API baseline.
type InputNumberOptions struct {
	// Min and Max bound user edits when Max > Min; edits outside the range are
	// clamped. When Max <= Min no bounds are applied.
	Min float64
	Max float64
	// Step is the amount added or subtracted by the stepper buttons and the
	// Up/Down keys. Values <= 0 or non-finite use 1.
	Step float64
	// Placeholder is the hint drawn while the field is empty.
	Placeholder string
	// Disabled disables the field and its stepper buttons.
	Disabled bool
	// Label is the accessible name for the numeric field.
	Label string
	// OnInvalid runs when the typed text cannot be parsed as a finite number.
	OnInvalid func(value string)
}

// InputNumber returns a numeric input bound to value with validation, stepper
// buttons and Up/Down key handling. Valid edits are written to value after
// clamping to [Min, Max]; invalid text leaves value untouched, marks the field
// with the error border, reports OnInvalid, and reverts on Enter or Escape.
//
// InputNumber composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func InputNumber(value *ui.Signal[float64], opts InputNumberOptions) *ui.Node {
	metrics := ui.DefaultTheme.Metrics
	if value == nil {
		value = ui.NewSignal(0.0)
	}
	step := opts.Step
	if step <= 0 || math.IsNaN(step) || math.IsInf(step, 0) {
		step = 1
	}
	bounded := opts.Max > opts.Min
	clampValue := func(v float64) float64 {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return opts.Min
		}
		if !bounded {
			return v
		}
		if v < opts.Min {
			return opts.Min
		}
		if v > opts.Max {
			return opts.Max
		}
		return v
	}

	text := ui.NewSignal(formatInputNumber(clampValue(value.Peek())))
	invalid := ui.NewSignal(false)

	root := ui.Row().
		Align(ui.AlignCenter).
		MinHeight(metrics.ControlHeight).
		Background(ui.ThemeField).
		Border(1, ui.ThemeBorder).
		Radius(metrics.RadiusControl).
		Gap(metrics.SpaceXS).
		Disabled(opts.Disabled)

	var input *ui.Node
	var dec, inc *ui.Node
	root.Children(func() {
		input = ui.TextFieldBase(text).
			FillWidth().
			MinHeight(metrics.ControlHeight).
			Placeholder(opts.Placeholder)
		label := opts.Label
		if label == "" {
			label = "Number input"
		}
		input.AccessibilityLabel(label).FontSize(metrics.FontSizeBody)

		dec = ui.Button("-").
			AccessibilityLabel("Decrease").
			MinHeight(metrics.ControlHeight).
			PadXY(metrics.SpaceSM, metrics.SpaceXS)
		inc = ui.Button("+").
			AccessibilityLabel("Increase").
			MinHeight(metrics.ControlHeight).
			PadXY(metrics.SpaceSM, metrics.SpaceXS)
	})

	var lastReportedInvalid string
	reportInvalid := func(s string) {
		if opts.OnInvalid != nil && s != lastReportedInvalid {
			lastReportedInvalid = s
			opts.OnInvalid(s)
		}
	}

	commit := func() {
		s := text.Peek()
		parsed, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
			invalid.Set(true)
			reportInvalid(s)
			text.Set(formatInputNumber(clampValue(value.Peek())))
			return
		}
		invalid.Set(false)
		lastReportedInvalid = ""
		clamped := clampValue(parsed)
		value.Update(func(float64) float64 { return clamped })
		text.Set(formatInputNumber(clamped))
	}

	stepBy := func(direction float64) {
		base := clampValue(value.Peek())
		next := clampValue(cleanStepValue(base+direction*step, step))
		value.Update(func(float64) float64 { return next })
		text.Set(formatInputNumber(next))
		invalid.Set(false)
		lastReportedInvalid = ""
	}

	dec.OnClick(func() { stepBy(-1) })
	inc.OnClick(func() { stepBy(1) })
	if bounded {
		atMin := ui.NewMemo(func() bool { return clampValue(value.Get()) <= opts.Min })
		atMax := ui.NewMemo(func() bool { return clampValue(value.Get()) >= opts.Max })
		dec.Style(ui.Disabled(atMin))
		inc.Style(ui.Disabled(atMax))
	}

	input.OnKey(func(ev ui.KeyEvent) bool {
		switch ev.Key {
		case "Up", "ArrowUp":
			stepBy(1)
			return true
		case "Down", "ArrowDown":
			stepBy(-1)
			return true
		case "Enter":
			commit()
			return true
		case "Escape":
			if invalid.Peek() {
				text.Set(formatInputNumber(clampValue(value.Peek())))
				invalid.Set(false)
				lastReportedInvalid = ""
				return true
			}
		}
		return false
	})

	// Keep the visible text in sync with external writes to the bound signal.
	ui.Bind(value.Get, func(v float64) {
		formatted := formatInputNumber(clampValue(v))
		if text.Peek() != formatted {
			text.Set(formatted)
		}
		if invalid.Peek() {
			invalid.Set(false)
		}
	})
	// Turn typed text into the bound value (or the invalid state) live.
	ui.Bind(text.Get, func(s string) {
		parsed, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
			if !invalid.Peek() {
				invalid.Set(true)
			}
			reportInvalid(s)
			return
		}
		if invalid.Peek() {
			invalid.Set(false)
		}
		lastReportedInvalid = ""
		clamped := clampValue(parsed)
		if value.Peek() != clamped {
			value.Update(func(float64) float64 { return clamped })
		}
	})

	root.Style(
		ui.StyleWhen(input.FocusedSig(), ui.BorderColor(ui.ThemeFocus)),
		ui.StyleWhen(invalid, ui.BorderColor(ui.ThemeError)),
	)
	return root
}

func formatInputNumber(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		v = 0
	}
	if v == 0 {
		v = 0 // normalize negative zero
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func cleanStepValue(v, step float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return v
	}
	decimals := decimalPlaces(step)
	if decimals > 12 {
		decimals = 12
	}
	scale := math.Pow10(decimals)
	return math.Round(v*scale) / scale
}

func decimalPlaces(v float64) int {
	s := strconv.FormatFloat(math.Abs(v), 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return len(s) - i - 1
	}
	return 0
}
