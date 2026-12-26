package ui

import (
	"testing"
)

const dateInputTestDefaultMessage = "Invalid date (YYYY-MM-DD)"

func dateInputTestFocused(tt *Tester, col *Node) bool {
	focused := tt.Engine().Focused()
	return focused != nil && focused.kind == kindTextInput && focused.parent == col
}

func TestDateInputValidationAndBounds(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		opts    DateInputOptions
		wantErr string
	}{
		{name: "empty allowed by default", value: ""},
		{name: "empty required", value: "", opts: DateInputOptions{Required: true}, wantErr: dateInputTestDefaultMessage},
		{name: "valid leap day", value: "2024-02-29"},
		{name: "invalid leap day", value: "2023-02-29", wantErr: dateInputTestDefaultMessage},
		{name: "unpadded date", value: "2026-1-2", wantErr: dateInputTestDefaultMessage},
		{name: "invalid calendar day", value: "2026-02-30", wantErr: dateInputTestDefaultMessage},
		{name: "month out of range", value: "2026-13-01", wantErr: dateInputTestDefaultMessage},
		{name: "trailing space", value: "2026-01-15 ", wantErr: dateInputTestDefaultMessage},
		{name: "at inclusive min", value: "2026-01-10", opts: DateInputOptions{Min: "2026-01-10"}},
		{name: "below min", value: "2026-01-09", opts: DateInputOptions{Min: "2026-01-10"}, wantErr: dateInputTestDefaultMessage},
		{name: "at inclusive max", value: "2026-01-20", opts: DateInputOptions{Max: "2026-01-20"}},
		{name: "above max", value: "2026-01-21", opts: DateInputOptions{Max: "2026-01-20"}, wantErr: dateInputTestDefaultMessage},
		{name: "min equal max", value: "2026-01-15", opts: DateInputOptions{Min: "2026-01-15", Max: "2026-01-15"}},
		{name: "within range", value: "2026-06-15", opts: DateInputOptions{Min: "2026-01-01", Max: "2026-12-31"}},
		{name: "between inclusive bounds", value: "2026-01-15", opts: DateInputOptions{Min: "2026-01-15", Max: "2026-02-15"}},
		{name: "required valid still valid", value: "2026-01-15", opts: DateInputOptions{Required: true}},
		{name: "custom invalid message", value: "not-a-date", opts: DateInputOptions{InvalidMessage: "Enter a valid date"}, wantErr: "Enter a valid date"},
		{name: "custom required message", value: "", opts: DateInputOptions{Required: true, InvalidMessage: "Date required"}, wantErr: "Date required"},
		{name: "custom message unused when valid", value: "2026-01-15", opts: DateInputOptions{InvalidMessage: "Enter a valid date"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sig := NewSignal(tc.value)
			tt := NewTester(func() {
				Column().Fill().Children(func() {
					DateInput(sig, tc.opts).Key("date").Width(320)
				})
			}, 360, 240)
			defer tt.Engine().Close()

			scene := tt.Scene()
			if tc.wantErr == "" {
				if tt.HasText(dateInputTestDefaultMessage) || tt.HasText("Enter a valid date") || tt.HasText("Date required") {
					t.Fatalf("unexpected error text: %v", tt.Texts())
				}
			} else if !sceneHasTextWithColor(scene, tc.wantErr, tt.Engine().theme.Error) {
				t.Fatalf("error %q missing or not error-colored: %v", tc.wantErr, tt.Texts())
			}
		})
	}
}

func TestDateInputInvalidBoundsPanic(t *testing.T) {
	cases := []struct {
		name string
		opts DateInputOptions
	}{
		{name: "malformed min", opts: DateInputOptions{Min: "2026-1-2"}},
		{name: "invalid calendar min", opts: DateInputOptions{Min: "2023-02-29"}},
		{name: "month out of range min", opts: DateInputOptions{Min: "2026-13-01"}},
		{name: "garbage max", opts: DateInputOptions{Max: "not-a-date"}},
		{name: "invalid calendar max", opts: DateInputOptions{Max: "2026-02-30"}},
		{name: "min after max", opts: DateInputOptions{Min: "2026-02-03", Max: "2026-02-02"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("DateInput(%+v) did not panic", tc.opts)
				}
			}()
			DateInput(NewSignal(""), tc.opts)
		})
	}
}

func TestDateInputTypingValidationAndConsumption(t *testing.T) {
	sig := NewSignal("")
	var col *Node
	var outerKeys []string
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			col = DateInput(sig).Key("date").Width(320)
			col.OnKey(func(ev KeyEvent) bool {
				if ev.Key == "Up" || ev.Key == "Down" {
					outerKeys = append(outerKeys, ev.Key)
				}
				return false
			})
		})
	}, 360, 240)
	defer tt.Engine().Close()

	if !tt.HasText("YYYY-MM-DD") || tt.HasText(dateInputTestDefaultMessage) {
		t.Fatalf("initial empty field state wrong: %v", tt.Texts())
	}
	if col.Bounds().W != 320 {
		t.Fatalf("column width = %v, want 320", col.Bounds().W)
	}
	if tt.Press("Up"); sig.Peek() != "" || len(outerKeys) != 0 {
		t.Fatalf("unfocused Up changed value or bubbled: value=%q outerKeys=%v", sig.Peek(), outerKeys)
	}
	if !tt.ClickKey("date") {
		t.Fatal("ClickKey did not find DateInput")
	}
	if !dateInputTestFocused(tt, col) {
		fatalfFocused := tt.Engine().Focused()
		t.Fatalf("ClickKey focused %+v, want inner TextInput", fatalfFocused)
	}

	tt.Type("2026-01-15")
	if sig.Peek() != "2026-01-15" {
		t.Fatalf("typed value = %q", sig.Peek())
	}
	if tt.HasText(dateInputTestDefaultMessage) || tt.HasText("YYYY-MM-DD") {
		t.Fatalf("valid typing left error or placeholder: %v", tt.Texts())
	}
	if !tt.HasText("2026-01-15") {
		t.Fatalf("valid value not displayed: %v", tt.Texts())
	}

	// Clear with Backspace: default allows empty and hides placeholder/errors.
	for range len("2026-01-15") {
		tt.Press("Backspace")
	}
	if sig.Peek() != "" || tt.HasText(dateInputTestDefaultMessage) || !tt.HasText("YYYY-MM-DD") {
		t.Fatalf("cleared default field mismatch: value=%q texts=%v", sig.Peek(), tt.Texts())
	}

	// Invalid edits are not rejected; error appears and Up/Down bubble unhandled.
	tt.Type("2026-02-30")
	if sig.Peek() != "2026-02-30" {
		t.Fatalf("invalid edit was rejected: value=%q", sig.Peek())
	}
	if !tt.HasText(dateInputTestDefaultMessage) {
		t.Fatalf("invalid date error missing: %v", tt.Texts())
	}
	tt.Press("Up")
	tt.Press("Down")
	if sig.Peek() != "2026-02-30" || len(outerKeys) != 2 || outerKeys[0] != "Up" || outerKeys[1] != "Down" {
		t.Fatalf("invalid stepping mishandled: value=%q outerKeys=%v", sig.Peek(), outerKeys)
	}

	// Empty input likewise leaves Up/Down unhandled.
	for range len("2026-02-30") {
		tt.Press("Backspace")
	}
	if sig.Peek() != "" || tt.HasText(dateInputTestDefaultMessage) {
		t.Fatalf("cleared invalid field mismatch: value=%q texts=%v", sig.Peek(), tt.Texts())
	}
	tt.Press("Up")
	if sig.Peek() != "" || len(outerKeys) != 3 || outerKeys[2] != "Up" {
		t.Fatalf("empty Up mishandled: value=%q outerKeys=%v", sig.Peek(), outerKeys)
	}

	// A valid date consumes Up/Down without bubbling.
	tt.Type("2026-01-15")
	outerKeys = nil
	tt.Press("Up")
	if sig.Peek() != "2026-01-16" || len(outerKeys) != 0 {
		t.Fatalf("valid Up mismatch: value=%q outerKeys=%v", sig.Peek(), outerKeys)
	}
	tt.Press("Down")
	if sig.Peek() != "2026-01-15" || len(outerKeys) != 0 {
		t.Fatalf("valid Down mismatch: value=%q outerKeys=%v", sig.Peek(), outerKeys)
	}
}

func TestDateInputRequiredAndCustomMessageInteraction(t *testing.T) {
	sig := NewSignal("")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			DateInput(sig, DateInputOptions{Required: true, InvalidMessage: "Date required"}).Key("date").Width(320)
		})
	}, 360, 240)
	defer tt.Engine().Close()

	if !tt.HasText("Date required") || tt.HasText(dateInputTestDefaultMessage) {
		t.Fatalf("required empty error mismatch: %v", tt.Texts())
	}
	if !tt.ClickKey("date") {
		t.Fatal("ClickKey failed on initially invalid DateInput")
	}
	tt.Type("2026-01-15")
	if sig.Peek() != "2026-01-15" || tt.HasText("Date required") {
		t.Fatalf("valid input did not clear required error: value=%q texts=%v", sig.Peek(), tt.Texts())
	}
	for range len("2026-01-15") {
		tt.Press("Backspace")
	}
	if sig.Peek() != "" || !tt.HasText("Date required") {
		t.Fatalf("clearing required input did not restore error: value=%q texts=%v", sig.Peek(), tt.Texts())
	}
}

func TestDateInputExternalValueSync(t *testing.T) {
	sig := NewSignal("2026-01-15")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			DateInput(sig).Key("date").Width(320)
		})
	}, 360, 240)
	defer tt.Engine().Close()

	if !tt.HasText("2026-01-15") || tt.HasText(dateInputTestDefaultMessage) {
		t.Fatalf("initial external value mismatch: %v", tt.Texts())
	}
	sig.Set("2026-02-30")
	tt.Scene()
	if !tt.HasText("2026-02-30") || !tt.HasText(dateInputTestDefaultMessage) {
		t.Fatalf("external invalid value not shown/validated: %v", tt.Texts())
	}
	sig.Set("")
	tt.Scene()
	if tt.HasText("2026-02-30") || tt.HasText(dateInputTestDefaultMessage) || !tt.HasText("YYYY-MM-DD") {
		t.Fatalf("external empty value sync mismatch: %v", tt.Texts())
	}
	sig.Set("2026-03-01")
	tt.Scene()
	if !tt.HasText("2026-03-01") || tt.HasText(dateInputTestDefaultMessage) {
		t.Fatalf("external valid value sync mismatch: %v", tt.Texts())
	}
}

func TestDateInputUpDownStepping(t *testing.T) {
	cases := []struct {
		name         string
		initial      string
		opts         DateInputOptions
		key          string
		want         string
		wantWrites   int
		wantConsumed bool
	}{
		{name: "up one day", initial: "2026-01-15", key: "Up", want: "2026-01-16", wantWrites: 1, wantConsumed: true},
		{name: "down one day", initial: "2026-01-15", key: "Down", want: "2026-01-14", wantWrites: 1, wantConsumed: true},
		{name: "cross month up", initial: "2026-01-31", key: "Up", want: "2026-02-01", wantWrites: 1, wantConsumed: true},
		{name: "cross month down", initial: "2026-03-01", key: "Down", want: "2026-02-28", wantWrites: 1, wantConsumed: true},
		{name: "leap day up", initial: "2024-02-28", key: "Up", want: "2024-02-29", wantWrites: 1, wantConsumed: true},
		{name: "cross year up", initial: "2025-12-31", key: "Up", want: "2026-01-01", wantWrites: 1, wantConsumed: true},
		{name: "cross year down", initial: "2026-01-01", key: "Down", want: "2025-12-31", wantWrites: 1, wantConsumed: true},
		{name: "clamp at min down", initial: "2026-01-10", opts: DateInputOptions{Min: "2026-01-10"}, key: "Down", want: "2026-01-10", wantConsumed: true},
		{name: "step from min up", initial: "2026-01-10", opts: DateInputOptions{Min: "2026-01-10"}, key: "Up", want: "2026-01-11", wantWrites: 1, wantConsumed: true},
		{name: "clamp at max up", initial: "2026-01-20", opts: DateInputOptions{Max: "2026-01-20"}, key: "Up", want: "2026-01-20", wantConsumed: true},
		{name: "step from max down", initial: "2026-01-20", opts: DateInputOptions{Max: "2026-01-20"}, key: "Down", want: "2026-01-19", wantWrites: 1, wantConsumed: true},
		{name: "below min not stepped", initial: "2026-01-09", opts: DateInputOptions{Min: "2026-01-10"}, key: "Up", want: "2026-01-09", wantConsumed: false},
		{name: "above max not stepped", initial: "2026-01-11", opts: DateInputOptions{Max: "2026-01-10"}, key: "Down", want: "2026-01-11", wantConsumed: false},
		{name: "empty not stepped", initial: "", key: "Up", want: "", wantConsumed: false},
		{name: "invalid not stepped", initial: "2026-02-30", key: "Up", want: "2026-02-30", wantConsumed: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			writes := 0
			sig := NewSignalFunc(tc.initial, func(a, b string) bool {
				writes++
				return a == b
			})
			outerKeys := 0
			var col *Node
			tt := NewTester(func() {
				Column().Fill().Children(func() {
					col = DateInput(sig, tc.opts).Key("date").Width(320)
					col.OnKey(func(ev KeyEvent) bool {
						if ev.Key == "Up" || ev.Key == "Down" {
							outerKeys++
						}
						return false
					})
				})
			}, 360, 240)
			defer tt.Engine().Close()

			// Unfocused Up/Down must not change the value or write.
			tt.Press(tc.key)
			if sig.Peek() != tc.initial || writes != 0 || outerKeys != 0 {
				t.Fatalf("unfocused %s changed state: value=%q writes=%d outerKeys=%d", tc.key, sig.Peek(), writes, outerKeys)
			}
			if !tt.ClickKey("date") || !dateInputTestFocused(tt, col) {
				t.Fatalf("ClickKey did not focus inner input")
			}
			tt.Press(tc.key)
			if sig.Peek() != tc.want {
				t.Fatalf("after %s value = %q, want %q", tc.key, sig.Peek(), tc.want)
			}
			if writes != tc.wantWrites {
				t.Fatalf("after %s writes = %d, want %d (unchanged must not write)", tc.key, writes, tc.wantWrites)
			}
			if tc.wantConsumed && outerKeys != 0 {
				t.Fatalf("valid %s bubbled to ancestor %d times", tc.key, outerKeys)
			}
			if !tc.wantConsumed && outerKeys != 1 {
				t.Fatalf("unhandled %s did not bubble (outerKeys=%d)", tc.key, outerKeys)
			}
		})
	}
}

func TestDateInputNilValue(t *testing.T) {
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			DateInput(nil).Key("date").Width(320)
		})
	}, 360, 240)
	defer tt.Engine().Close()

	if !tt.HasText("YYYY-MM-DD") || tt.HasText(dateInputTestDefaultMessage) {
		t.Fatalf("nil value initial state mismatch: %v", tt.Texts())
	}
	if !tt.ClickKey("date") {
		t.Fatal("ClickKey failed for nil-value DateInput")
	}
	tt.Type("2026-02-30")
	if !tt.HasText("2026-02-30") || !tt.HasText(dateInputTestDefaultMessage) {
		t.Fatalf("nil value invalid typing mismatch: %v", tt.Texts())
	}
	for range len("2026-02-30") {
		tt.Press("Backspace")
	}
	tt.Type("2026-01-15")
	if !tt.HasText("2026-01-15") || tt.HasText(dateInputTestDefaultMessage) {
		t.Fatalf("nil value valid typing mismatch: %v", tt.Texts())
	}
	tt.Press("Up")
	if !tt.HasText("2026-01-16") {
		t.Fatalf("nil value Up did not step: %v", tt.Texts())
	}
	if u, w, s := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(); len(u) != 0 || len(w) != 0 || len(s) != 0 {
		t.Fatalf("nil value tester diagnostics non-empty: Untracked=%v OwnedWrites=%v StaticEffects=%v", u, w, s)
	}
}

func TestDateInputTesterDiagnosticsAndNoViewRebuild(t *testing.T) {
	sig := NewSignal("")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			DateInput(sig, DateInputOptions{Required: true}).Key("date").Width(320)
		})
	}, 360, 240)
	defer tt.Engine().Close()

	check := func(stage string) {
		t.Helper()
		if tt.ViewRuns() != 1 {
			t.Fatalf("stage %s: ViewRuns() = %d, want 1", stage, tt.ViewRuns())
		}
		if u, w, s := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(); len(u) != 0 || len(w) != 0 || len(s) != 0 {
			t.Fatalf("stage %s: diagnostics non-empty: Untracked=%v OwnedWrites=%v StaticEffects=%v", stage, u, w, s)
		}
	}
	check("initial")
	tt.Scene()
	check("initial scene")
	if !tt.ClickKey("date") {
		t.Fatal("ClickKey failed")
	}
	tt.Type("2026-01-15")
	check("typed valid")
	tt.Press("Up")
	check("stepped")
	if sig.Peek() != "2026-01-16" || !tt.HasText("2026-01-16") || tt.HasText(dateInputTestDefaultMessage) {
		t.Fatalf("stepped valid state mismatch: value=%q texts=%v", sig.Peek(), tt.Texts())
	}
	tt.Type("x")
	if sig.Peek() != "2026-01-16x" || !tt.HasText(dateInputTestDefaultMessage) {
		t.Fatalf("invalid state mismatch: value=%q texts=%v", sig.Peek(), tt.Texts())
	}
	check("typed invalid")
	tt.Press("Down")
	check("invalid step")
	sig.Set("")
	tt.Scene()
	check("external clear")
	sig.Set("2026-02-30")
	tt.Scene()
	check("external invalid")
	if !tt.HasText(dateInputTestDefaultMessage) {
		t.Fatalf("external invalid error missing: %v", tt.Texts())
	}
	sig.Set("2026-01-15")
	tt.Scene()
	check("external valid")
	if tt.HasText(dateInputTestDefaultMessage) {
		t.Fatalf("external valid left error: %v", tt.Texts())
	}
}

func TestDateInputShowRemovesOwnersWithoutLeaks(t *testing.T) {
	show := NewSignal(false)
	val := NewSignal("2026-01-15")
	var eng *Engine
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Show(show, func() {
				DateInput(val, DateInputOptions{Min: "2026-01-01", Max: "2026-12-31"}).Key("date").Width(240)
			})
		})
	}, 320, 200)
	defer tt.Engine().Close()
	eng = tt.Engine()

	show.Set(true)
	tt.Scene()
	show.Set(false)
	tt.Scene()
	base := eng.Diagnostics()
	for i := range 10 {
		val.Set("2026-01-15")
		show.Set(true)
		tt.Scene()
		if !tt.HasText("2026-01-15") {
			t.Fatalf("cycle %d: DateInput not shown on mount: %v", i, tt.Texts())
		}
		if !tt.ClickKey("date") {
			t.Fatalf("cycle %d: ClickKey failed", i)
		}
		tt.Press("Up")
		tt.Scene()
		show.Set(false)
		tt.Scene()
	}
	after := eng.Diagnostics()
	if after.Owners != base.Owners || after.Computations != base.Computations ||
		after.Cleanups != base.Cleanups || after.MountedNodes != base.MountedNodes {
		t.Fatalf("DateInput inside Show leaked resources: base=%+v after=%+v", base, after)
	}
	if u, w, s := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(); len(u) != 0 || len(w) != 0 || len(s) != 0 {
		t.Fatalf("show cycle tester diagnostics non-empty: Untracked=%v OwnedWrites=%v StaticEffects=%v", u, w, s)
	}
}
