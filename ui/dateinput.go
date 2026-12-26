package ui

import "time"

const (
	dateInputLayoutFormat       = "2006-01-02"
	dateInputDefaultPlaceholder = "YYYY-MM-DD"
	dateInputDefaultMessage     = "Invalid date (YYYY-MM-DD)"
)

// Experimental: not covered by the 1.0 frozen API contract.
//
// DateInputOptions configures DateInput. Non-empty Min/Max must be strict
// YYYY-MM-DD dates; malformed bounds or Min > Max panic at construction.
type DateInputOptions struct {
	Placeholder    string // default "YYYY-MM-DD"
	Min            string // optional inclusive lower bound
	Max            string // optional inclusive upper bound
	Required       bool   // empty invalid when true (empty allowed by default)
	InvalidMessage string // optional inline message when invalid; default "Invalid date (YYYY-MM-DD)"
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// DateInput returns a single-line YYYY-MM-DD field bound to value. Non-empty
// text must parse as a real calendar date in strict zero-padded form and fit
// Min/Max; invalid input shows an inline error Text below the input without
// rejecting edits; empty is invalid only when Required. With focus in the input
// and a valid date in value, Up/Down step by one calendar day and write the new
// date to value (clamped to Min/Max; no write if unchanged).
//
// Only the first option is read when present. A nil value uses an internal
// empty signal so typing, validation and stepping still work.
func DateInput(value *Signal[string], opts ...DateInputOptions) *Node {
	var o DateInputOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	cfg := resolveDateInputOptions(o)

	sig := value
	if sig == nil {
		sig = NewSignal("")
	}

	// Establish the initial error before building Show so an invalid initial
	// value renders its error row on the first layout pass.
	errSig := NewSignal(cfg.errorFor(sig.Peek()))

	col := Column().Gap(4)
	var input *Node
	col.Children(func() {
		input = TextInput(sig).Placeholder(cfg.placeholder).FillWidth()
		input.OnKey(func(ev KeyEvent) bool {
			if ev.Key != "Up" && ev.Key != "Down" {
				return false
			}
			if !input.IsFocused() {
				return false
			}
			delta := 1
			if ev.Key == "Down" {
				delta = -1
			}
			next, valid, changed := cfg.stepDate(sig.Get(), delta)
			if !valid {
				return false
			}
			if changed {
				sig.Set(next)
			}
			return true
		})
		Show(func() bool { return errSig.Get() != "" }, func() {
			Text(func() string { return errSig.Get() }).Foreground(ThemeError)
		})
	})

	prevCtx := captureContext()
	currentOwner = col.owner
	curEngine = col.engine
	derivedEffect(func() {
		errSig.Set(cfg.errorFor(sig.Get()))
	})
	prevCtx.restore()

	return col
}

type dateInputConfig struct {
	placeholder    string
	invalidMessage string
	required       bool
	min, max       time.Time
	hasMin, hasMax bool
}

func resolveDateInputOptions(o DateInputOptions) dateInputConfig {
	cfg := dateInputConfig{
		placeholder:    o.Placeholder,
		invalidMessage: o.InvalidMessage,
		required:       o.Required,
	}
	if cfg.placeholder == "" {
		cfg.placeholder = dateInputDefaultPlaceholder
	}
	if cfg.invalidMessage == "" {
		cfg.invalidMessage = dateInputDefaultMessage
	}
	if o.Min != "" {
		d, ok := parseDateInputDate(o.Min)
		if !ok {
			panic("ui: DateInput Min must be a strict YYYY-MM-DD date: " + o.Min)
		}
		cfg.min, cfg.hasMin = d, true
	}
	if o.Max != "" {
		d, ok := parseDateInputDate(o.Max)
		if !ok {
			panic("ui: DateInput Max must be a strict YYYY-MM-DD date: " + o.Max)
		}
		cfg.max, cfg.hasMax = d, true
	}
	if cfg.hasMin && cfg.hasMax && cfg.min.After(cfg.max) {
		panic("ui: DateInput Min must not be after Max")
	}
	return cfg
}

// parseDateInputDate parses a strict zero-padded YYYY-MM-DD calendar date.
// The format round-trip rejects any input time.Parse normalizes or accepts
// loosely.
func parseDateInputDate(s string) (time.Time, bool) {
	t, err := time.Parse(dateInputLayoutFormat, s)
	if err != nil || t.Format(dateInputLayoutFormat) != s {
		return time.Time{}, false
	}
	return t, true
}

func (c dateInputConfig) validDate(s string) (time.Time, bool) {
	d, ok := parseDateInputDate(s)
	if !ok {
		return time.Time{}, false
	}
	if c.hasMin && d.Before(c.min) {
		return time.Time{}, false
	}
	if c.hasMax && d.After(c.max) {
		return time.Time{}, false
	}
	return d, true
}

func (c dateInputConfig) errorFor(s string) string {
	if s == "" {
		if c.required {
			return c.invalidMessage
		}
		return ""
	}
	if _, ok := c.validDate(s); !ok {
		return c.invalidMessage
	}
	return ""
}

// stepDate moves s by delta calendar days when s is a valid date in range.
// Out-of-range dates are invalid and are not stepped. The result is clamped to
// Min/Max; changed reports whether the formatted date differs from s.
func (c dateInputConfig) stepDate(s string, delta int) (next string, valid, changed bool) {
	d, ok := c.validDate(s)
	if !ok {
		return s, false, false
	}
	n := d.AddDate(0, 0, delta)
	if c.hasMin && n.Before(c.min) {
		n = c.min
	}
	if c.hasMax && n.After(c.max) {
		n = c.max
	}
	next = n.Format(dateInputLayoutFormat)
	return next, true, next != s
}
