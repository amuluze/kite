package calendar

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func timePickerTestView(t *testing.T, sig *ui.Signal[string], opts TimePickerOptions) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		ui.Column().Fill().Pad(ui.DefaultTheme.Metrics.SpaceMD).Children(func() {
			TimePicker(sig, opts)
		})
	}, 640, 360)
	t.Cleanup(func() { tt.Engine().Close() })
	return tt
}

func TestTimePickerRenderingSteppingAndSignalSync(t *testing.T) {
	sig := ui.NewSignal("09:30")
	tt := timePickerTestView(t, sig, TimePickerOptions{
		Label:     "Meeting time",
		KeyPrefix: "tp",
	})

	for _, want := range []string{"09", "30", ":"} {
		if !tt.HasText(want) {
			t.Fatalf("missing time picker text %q: %v", want, tt.Texts())
		}
	}
	groupAX := findAXAt(t, tt, ui.AXRoleGroup, "Meeting time")
	if groupAX.Value != "09:30" || !groupAX.Enabled {
		t.Fatalf("group AX mismatch: %+v", groupAX)
	}
	hourAX := findAXAt(t, tt, ui.AXRoleTextField, "Hour")
	if hourAX.Value != "09" || !hourAX.Enabled {
		t.Fatalf("hour field AX mismatch: %+v", hourAX)
	}
	minuteAX := findAXAt(t, tt, ui.AXRoleTextField, "Minute")
	if minuteAX.Value != "30" || !minuteAX.Enabled {
		t.Fatalf("minute field AX mismatch: %+v", minuteAX)
	}
	for _, label := range []string{"Decrease hour", "Increase hour", "Decrease minute", "Increase minute"} {
		a := findAXAt(t, tt, ui.AXRoleButton, label)
		if !a.Enabled {
			t.Fatalf("button %q should be enabled", label)
		}
	}

	tt.ClickKey("tp-hour-increase")
	if sig.Peek() != "10:30" {
		t.Fatalf("hour increase = %q", sig.Peek())
	}
	if !tt.HasText("10") {
		t.Fatalf("hour increase text not drawn: %v", tt.Texts())
	}
	tt.ClickKey("tp-hour-decrease")
	if sig.Peek() != "09:30" {
		t.Fatalf("hour decrease = %q", sig.Peek())
	}
	tt.ClickKey("tp-minute-increase")
	if sig.Peek() != "09:31" {
		t.Fatalf("minute increase = %q", sig.Peek())
	}
	tt.ClickKey("tp-minute-decrease")
	if sig.Peek() != "09:30" {
		t.Fatalf("minute decrease = %q", sig.Peek())
	}

	// External updates replace field text and AX value.
	sig.Set("23:45")
	tt.Scene()
	if got := findAXAt(t, tt, ui.AXRoleTextField, "Hour").Value; got != "23" {
		t.Fatalf("external hour field = %q", got)
	}
	if got := findAXAt(t, tt, ui.AXRoleTextField, "Minute").Value; got != "45" {
		t.Fatalf("external minute field = %q", got)
	}
	if got := findAXAt(t, tt, ui.AXRoleGroup, "Meeting time").Value; got != "23:45" {
		t.Fatalf("external group value = %q", got)
	}

	// Unbounded stepping wraps at 00:00 / 23:59.
	tt.ClickKey("tp-hour-increase")
	if sig.Peek() != "00:45" {
		t.Fatalf("hour wrap = %q", sig.Peek())
	}
	sig.Set("23:59")
	tt.Scene()
	tt.ClickKey("tp-minute-increase")
	if sig.Peek() != "00:00" {
		t.Fatalf("minute wrap forward = %q", sig.Peek())
	}
	tt.ClickKey("tp-minute-decrease")
	if sig.Peek() != "23:59" {
		t.Fatalf("minute wrap backward = %q", sig.Peek())
	}
	tt.ClickKey("tp-hour-decrease")
	if sig.Peek() != "22:59" {
		t.Fatalf("hour wrap backward = %q", sig.Peek())
	}

	// Operator clicks on AX buttons also step.
	if !tt.PressAX(ui.AXRoleButton, "Increase minute") {
		t.Fatal("AX button press failed")
	}
	if sig.Peek() != "23:00" {
		// 22:59 + 1 minute = 23:00
		t.Fatalf("AX increase minute = %q", sig.Peek())
	}
}

func TestTimePickerKeyboardSteppingAndBounds(t *testing.T) {
	sig := ui.NewSignal("09:30")
	tt := timePickerTestView(t, sig, TimePickerOptions{KeyPrefix: "tp"})

	tt.ClickKey("tp-hour")
	if tt.FocusedKey() != "tp-hour" {
		t.Fatalf("hour focus key = %q", tt.FocusedKey())
	}
	tt.Press("Up")
	if sig.Peek() != "10:30" {
		t.Fatalf("Up hour = %q", sig.Peek())
	}
	tt.Press("Down")
	if sig.Peek() != "09:30" {
		t.Fatalf("Down hour = %q", sig.Peek())
	}
	tt.Press("Home")
	if sig.Peek() != "00:30" {
		t.Fatalf("Home hour = %q", sig.Peek())
	}
	tt.Press("End")
	if sig.Peek() != "23:30" {
		t.Fatalf("End hour = %q", sig.Peek())
	}
	tt.Press("PageUp")
	if sig.Peek() != "00:30" {
		t.Fatalf("PageUp hour wrap = %q", sig.Peek())
	}
	tt.Press("PageDown")
	if sig.Peek() != "23:30" {
		t.Fatalf("PageDown hour wrap = %q", sig.Peek())
	}

	tt.ClickKey("tp-minute")
	if tt.FocusedKey() != "tp-minute" {
		t.Fatalf("minute focus key = %q", tt.FocusedKey())
	}
	tt.Press("Home")
	if sig.Peek() != "23:00" {
		t.Fatalf("Home minute = %q", sig.Peek())
	}
	tt.Press("End")
	if sig.Peek() != "23:59" {
		t.Fatalf("End minute = %q", sig.Peek())
	}
	tt.Press("Up")
	if sig.Peek() != "00:00" {
		t.Fatalf("minute Up wrap = %q", sig.Peek())
	}
	tt.Press("Down")
	if sig.Peek() != "23:59" {
		t.Fatalf("minute Down wrap = %q", sig.Peek())
	}

	t.Run("bounded clamps and disables buttons", func(t *testing.T) {
		sig := ui.NewSignal("09:00")
		tt := timePickerTestView(t, sig, TimePickerOptions{
			Min:       "09:00",
			Max:       "10:00",
			KeyPrefix: "tp",
		})
		if findAXAt(t, tt, ui.AXRoleButton, "Decrease hour").Enabled {
			t.Fatal("decrease hour should be disabled at Min")
		}
		if findAXAt(t, tt, ui.AXRoleButton, "Decrease minute").Enabled {
			t.Fatal("decrease minute should be disabled at Min")
		}
		tt.ClickKey("tp-hour-decrease")
		if sig.Peek() != "09:00" {
			t.Fatalf("clicked disabled decrease = %q", sig.Peek())
		}
		tt.ClickKey("tp-hour-increase")
		if sig.Peek() != "10:00" {
			t.Fatalf("increase hour clamped = %q", sig.Peek())
		}
		if findAXAt(t, tt, ui.AXRoleButton, "Increase hour").Enabled {
			t.Fatal("increase hour should be disabled at Max")
		}
		if findAXAt(t, tt, ui.AXRoleButton, "Increase minute").Enabled {
			t.Fatal("increase minute should be disabled at Max")
		}
		tt.ClickKey("tp-minute-decrease")
		if sig.Peek() != "09:59" {
			t.Fatalf("decrease minute from max = %q", sig.Peek())
		}
		tt.ClickKey("tp-minute-increase")
		if sig.Peek() != "10:00" {
			t.Fatalf("increase minute clamped = %q", sig.Peek())
		}

		tt.ClickKey("tp-hour")
		tt.Press("Up")
		if sig.Peek() != "10:00" {
			t.Fatalf("keyboard clamped at max = %q", sig.Peek())
		}
		tt.Press("Down")
		if sig.Peek() != "09:00" {
			t.Fatalf("keyboard down = %q", sig.Peek())
		}
		tt.Press("PageDown")
		if sig.Peek() != "09:00" {
			t.Fatalf("keyboard clamped at min = %q", sig.Peek())
		}
	})

	t.Run("minute step option", func(t *testing.T) {
		sig := ui.NewSignal("09:00")
		tt := timePickerTestView(t, sig, TimePickerOptions{
			MinuteStep: 5,
			KeyPrefix:  "tp",
		})
		tt.ClickKey("tp-minute-increase")
		if sig.Peek() != "09:05" {
			t.Fatalf("step +5 = %q", sig.Peek())
		}
		tt.ClickKey("tp-minute")
		tt.Press("Down")
		if sig.Peek() != "09:00" {
			t.Fatalf("step -5 = %q", sig.Peek())
		}
	})
}

func TestTimePickerTextValidationInvalidValuesAndRequired(t *testing.T) {
	sig := ui.NewSignal("09:30")
	tt := timePickerTestView(t, sig, TimePickerOptions{KeyPrefix: "tp"})
	eng := tt.Engine()
	hourNode := tt.FindKey("tp-hour")
	minuteNode := tt.FindKey("tp-minute")
	if hourNode == nil || minuteNode == nil {
		t.Fatal("time fields missing")
	}

	if !eng.AccessibilityNodeAction(hourNode, "setValue", "99") {
		t.Fatal("AX setValue on hour failed")
	}
	tt.Scene()
	if !tt.HasText("Invalid time (HH:MM)") {
		t.Fatalf("invalid hour error missing: %v", tt.Texts())
	}
	if sig.Peek() != "09:30" {
		t.Fatalf("invalid hour wrote value %q", sig.Peek())
	}
	if !eng.AccessibilityNodeAction(hourNode, "setValue", "12") {
		t.Fatal("AX setValue hour recovery failed")
	}
	tt.Scene()
	if sig.Peek() != "12:30" {
		t.Fatalf("hour recovery = %q", sig.Peek())
	}
	if tt.HasText("Invalid time (HH:MM)") {
		t.Fatal("error should clear after valid hour")
	}
	if !eng.AccessibilityNodeAction(minuteNode, "setValue", "75") {
		t.Fatal("AX setValue minute failed")
	}
	tt.Scene()
	if !tt.HasText("Invalid time (HH:MM)") || sig.Peek() != "12:30" {
		t.Fatalf("invalid minute handling: texts=%v sig=%q", tt.Texts(), sig.Peek())
	}
	if !eng.AccessibilityNodeAction(minuteNode, "setValue", "05") {
		t.Fatal("AX setValue minute recovery failed")
	}
	tt.Scene()
	if sig.Peek() != "12:05" {
		t.Fatalf("minute recovery = %q", sig.Peek())
	}

	// Clearing both fields empties the value when not required.
	eng.AccessibilityNodeAction(hourNode, "setValue", "")
	eng.AccessibilityNodeAction(minuteNode, "setValue", "")
	tt.Scene()
	if sig.Peek() != "" {
		t.Fatalf("cleared fields value = %q", sig.Peek())
	}
	if tt.HasText("Invalid time (HH:MM)") {
		t.Fatal("empty non-required value should not show an error")
	}

	// External invalid value keeps the error and does not clobber the signal.
	sig.Set("not-a-time")
	tt.Scene()
	if !tt.HasText("Invalid time (HH:MM)") || sig.Peek() != "not-a-time" {
		t.Fatalf("external invalid: texts=%v sig=%q", tt.Texts(), sig.Peek())
	}
	sig.Set("07:05")
	tt.Scene()
	if tt.HasText("Invalid time (HH:MM)") {
		t.Fatal("external valid value did not clear error")
	}
	if got := findAXAt(t, tt, ui.AXRoleTextField, "Hour").Value; got != "07" {
		t.Fatalf("external valid hour = %q", got)
	}
	if got := findAXAt(t, tt, ui.AXRoleTextField, "Minute").Value; got != "05" {
		t.Fatalf("external valid minute = %q", got)
	}
	sig.Set("")
	tt.Scene()
	if got := findAXAt(t, tt, ui.AXRoleTextField, "Hour").Value; got != "00" {
		t.Fatalf("external empty hour = %q", got)
	}
	if got := findAXAt(t, tt, ui.AXRoleTextField, "Minute").Value; got != "00" {
		t.Fatalf("external empty minute = %q", got)
	}
	if tt.HasText("Invalid time (HH:MM)") {
		t.Fatal("external empty non-required should not error")
	}

	t.Run("invalid initial value", func(t *testing.T) {
		sig := ui.NewSignal("25:00")
		tt := timePickerTestView(t, sig, TimePickerOptions{KeyPrefix: "tp"})
		if !tt.HasText("Invalid time (HH:MM)") {
			t.Fatalf("invalid initial value error missing: %v", tt.Texts())
		}
		if sig.Peek() != "25:00" {
			t.Fatalf("invalid initial value overwritten: %q", sig.Peek())
		}
		tt.ClickKey("tp-hour-increase")
		if sig.Peek() != "01:00" {
			t.Fatalf("edit from invalid initial = %q", sig.Peek())
		}
		if tt.HasText("Invalid time (HH:MM)") {
			t.Fatal("error should clear after edit")
		}
	})

	t.Run("required and out of range initial", func(t *testing.T) {
		sig := ui.NewSignal("")
		tt := timePickerTestView(t, sig, TimePickerOptions{
			Required:  true,
			Min:       "09:00",
			Max:       "17:30",
			KeyPrefix: "tp",
		})
		if !tt.HasText("Invalid time (HH:MM)") {
			t.Fatalf("required empty error missing: %v", tt.Texts())
		}
		tt.ClickKey("tp-hour")
		tt.Press("End")
		if sig.Peek() != "17:30" {
			t.Fatalf("End from empty clamps to Max = %q", sig.Peek())
		}
	})
}

func TestTimePickerDisabledAndValidationPanics(t *testing.T) {
	sig := ui.NewSignal("09:30")
	tt := timePickerTestView(t, sig, TimePickerOptions{
		Disabled:  true,
		KeyPrefix: "tp",
	})
	if findAXAt(t, tt, ui.AXRoleGroup, "Time").Enabled {
		t.Fatal("disabled group AX enabled")
	}
	if findAXAt(t, tt, ui.AXRoleTextField, "Hour").Enabled {
		t.Fatal("disabled hour field AX enabled")
	}
	if findAXAt(t, tt, ui.AXRoleButton, "Increase hour").Enabled {
		t.Fatal("disabled increase button AX enabled")
	}
	tt.ClickKey("tp-hour-increase")
	if sig.Peek() != "09:30" {
		t.Fatalf("disabled click changed value: %q", sig.Peek())
	}
	tt.ClickKey("tp-hour")
	if tt.FocusedKey() != "" {
		t.Fatalf("disabled field gained focus: %q", tt.FocusedKey())
	}
	tt.Type("1")
	if sig.Peek() != "09:30" {
		t.Fatalf("disabled typing changed value: %q", sig.Peek())
	}
	hourNode := tt.FindKey("tp-hour")
	if hourNode == nil {
		t.Fatal("disabled hour node missing")
	}
	if tt.Engine().AccessibilityNodeAction(hourNode, "setValue", "12") {
		t.Fatal("disabled AX setValue should fail")
	}
	if sig.Peek() != "09:30" {
		t.Fatalf("disabled AX setValue changed value: %q", sig.Peek())
	}

	ttNil := ui.NewTester(func() {
		TimePicker(nil)
	}, 400, 200)
	defer ttNil.Engine().Close()
	if !ttNil.HasText("00") {
		t.Fatalf("nil-signal time picker did not render: %v", ttNil.Texts())
	}

	panics := []struct {
		name string
		opts TimePickerOptions
	}{
		{"malformed min", TimePickerOptions{Min: "9:00"}},
		{"out of range min", TimePickerOptions{Min: "24:00"}},
		{"malformed max", TimePickerOptions{Max: "garbage"}},
		{"min after max", TimePickerOptions{Min: "10:00", Max: "09:00"}},
		{"negative step", TimePickerOptions{MinuteStep: -1}},
		{"too large step", TimePickerOptions{MinuteStep: 60}},
	}
	for _, tc := range panics {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("TimePicker(%+v) did not panic", tc.opts)
				}
			}()
			TimePicker(ui.NewSignal("09:00"), tc.opts)
		})
	}
}
