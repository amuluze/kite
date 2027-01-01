package calendar

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func datePickerTestView(t *testing.T, sig *ui.Signal[string], opts DatePickerOptions) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		ui.Column().Fill().Pad(ui.DefaultTheme.Metrics.SpaceMD).Children(func() {
			DatePicker(sig, opts)
		})
	}, 700, 620)
	t.Cleanup(func() { tt.Engine().Close() })
	return tt
}

func TestDatePickerOpenSelectCloseAndReuseDateInput(t *testing.T) {
	sig := ui.NewSignal("2026-12-15")
	tt := datePickerTestView(t, sig, DatePickerOptions{KeyPrefix: "dp"})

	if !tt.HasText("2026-12-15") {
		t.Fatalf("date field text missing: %v", tt.Texts())
	}
	if tt.FindKey("dp-calendar-root") != nil {
		t.Fatal("popover should start closed")
	}

	if !tt.ClickKey("dp-toggle") {
		t.Fatal("toggle click failed")
	}
	tt.Scene()
	calRoot := tt.FindKey("dp-calendar-root")
	if calRoot == nil {
		t.Fatal("calendar popover did not open")
	}
	if !tt.HasText("December 2026") {
		t.Fatalf("popover calendar heading missing: %v", tt.Texts())
	}
	calAX := findAXAt(t, tt, ui.AXRoleGroup, "Calendar")
	if calAX.Value != "2026-12-15" || calAX.Target() != calRoot {
		t.Fatalf("popover calendar AX mismatch: %+v", calAX)
	}

	if !tt.ClickKey("dp-calendar-day-2026-12-20") {
		t.Fatal("calendar day click failed")
	}
	tt.Scene()
	if sig.Peek() != "2026-12-20" {
		t.Fatalf("selected we value = %q", sig.Peek())
	}
	if tt.FindKey("dp-calendar-root") != nil {
		t.Fatal("popover should close after selection")
	}
	if !tt.HasText("2026-12-20") {
		t.Fatalf("date field did not sync selected value: %v", tt.Texts())
	}

	// Reopen and close with toggle.
	tt.ClickKey("dp-toggle")
	tt.Scene()
	if tt.FindKey("dp-calendar-root") == nil {
		t.Fatal("popover did not reopen")
	}
	tt.ClickKey("dp-toggle")
	tt.Scene()
	if tt.FindKey("dp-calendar-root") != nil {
		t.Fatal("toggle should close reopen popover")
	}

	// Reopen and close with Escape.
	tt.ClickKey("dp-toggle")
	tt.Scene()
	if tt.FindKey("dp-calendar-root") == nil {
		t.Fatal("popover did not reopen for Escape")
	}
	tt.Press("Escape")
	tt.Scene()
	if tt.FindKey("dp-calendar-root") != nil {
		t.Fatal("Escape did not close popover")
	}
	if sig.Peek() != "2026-12-20" {
		t.Fatalf("Escape changed signal to %q", sig.Peek())
	}

	// Underlying DateInput remains interactive and steps with arrows.
	tt.ClickKey("dp-input")
	tt.Press("Down")
	if sig.Peek() != "2026-12-19" {
		t.Fatalf("DateInput Down step = %q", sig.Peek())
	}
	tt.Press("Up")
	if sig.Peek() != "2026-12-20" {
		t.Fatalf("DateInput Up step = %q", sig.Peek())
	}
}

func TestDatePickerBoundsInvalidValueAndDisabled(t *testing.T) {
	t.Run("bounds disable out of range days", func(t *testing.T) {
		sig := ui.NewSignal("2026-01-15")
		tt := datePickerTestView(t, sig, DatePickerOptions{
			Min:       "2026-01-10",
			Max:       "2026-02-20",
			KeyPrefix: "dp",
		})
		tt.ClickKey("dp-toggle")
		tt.Scene()
		day9 := findAXAt(t, tt, ui.AXRoleButton, "2026-01-09")
		if day9.Enabled {
			t.Fatal("below-min day should be disabled")
		}
		tt.ClickKey("dp-calendar-day-2026-01-09")
		if sig.Peek() != "2026-01-15" {
			t.Fatalf("disabled day changed value to %q", sig.Peek())
		}
		if tt.FindKey("dp-calendar-root") == nil {
			t.Fatal("clicking disabled day should not close popover")
		}
		nextMonth := findAXAt(t, tt, ui.AXRoleButton, "Next month")
		if !nextMonth.Enabled {
			t.Fatal("next month should be enabled inside range")
		}
		tt.ClickKey("dp-calendar-next-month")
		tt.Scene()
		if !tt.HasText("February 2026") {
			t.Fatalf("next month heading missing: %v", tt.Texts())
		}
		if findAXAt(t, tt, ui.AXRoleButton, "Next month").Enabled {
			t.Fatal("next month should be disabled at Max month")
		}
		tt.ClickKey("dp-calendar-day-2026-02-20")
		if sig.Peek() != "2026-02-20" {
			t.Fatalf("max bound selection = %q", sig.Peek())
		}
		if tt.FindKey("dp-calendar-root") != nil {
			t.Fatal("popover should close after selection")
		}
	})

	t.Run("invalid initial value shows error and recovers on selection", func(t *testing.T) {
		sig := ui.NewSignal("2026-02-30")
		tt := datePickerTestView(t, sig, DatePickerOptions{
			InitialMonth:   "2026-03",
			Required:       true,
			InvalidMessage: "Choose a real date",
			KeyPrefix:      "dp",
		})
		if !tt.HasText("Choose a real date") {
			t.Fatalf("inline validation error missing: %v", tt.Texts())
		}
		tt.ClickKey("dp-toggle")
		tt.Scene()
		if !tt.HasText("March 2026") {
			t.Fatalf("InitialMonth heading missing: %v", tt.Texts())
		}
		calAX := findAXAt(t, tt, ui.AXRoleGroup, "Calendar")
		if calAX.Value != "2026-03-01" {
			t.Fatalf("invalid value should not select a day, active=%q", calAX.Value)
		}
		tt.ClickKey("dp-calendar-day-2026-03-15")
		if sig.Peek() != "2026-03-15" {
			t.Fatalf("recovered selection = %q", sig.Peek())
		}
		tt.Scene()
		if tt.HasText("Choose a real date") {
			t.Fatalf("error should clear after valid selection: %v", tt.Texts())
		}
	})

	t.Run("external invalid value updates validation without clobbering selection", func(t *testing.T) {
		sig := ui.NewSignal("2026-12-15")
		tt := datePickerTestView(t, sig, DatePickerOptions{KeyPrefix: "dp"})
		tt.ClickKey("dp-toggle")
		tt.Scene()
		sig.Set("bad")
		tt.Scene()
		if !tt.HasText("Invalid date (YYYY-MM-DD)") {
			t.Fatalf("invalid external value error missing: %v", tt.Texts())
		}
		if tt.FindKey("dp-calendar-root") == nil {
			t.Fatal("external invalid edit should not force-close popover")
		}
		if sig.Peek() != "bad" {
			t.Fatalf("invalid external value overwritten: %q", sig.Peek())
		}
		tt.ClickKey("dp-calendar-day-2026-12-18")
		if sig.Peek() != "2026-12-18" {
			t.Fatalf("selection after invalid external = %q", sig.Peek())
		}
	})

	t.Run("disabled blocks toggle input and AX", func(t *testing.T) {
		sig := ui.NewSignal("2026-12-15")
		tt := datePickerTestView(t, sig, DatePickerOptions{
			Disabled:  true,
			KeyPrefix: "dp",
		})
		if tt.ClickKey("dp-toggle") {
			// Clicking a disabled node is swallowed; no popover should open.
		}
		tt.Scene()
		if tt.FindKey("dp-calendar-root") != nil {
			t.Fatal("disabled picker opened popover")
		}
		toggleAX := findAXAt(t, tt, ui.AXRoleButton, "Open calendar")
		if toggleAX.Enabled {
			t.Fatal("disabled toggle AX should be disabled")
		}
		if tt.PressAX(ui.AXRoleButton, "Open calendar") {
			t.Fatal("AX press on disabled toggle should fail")
		}
		tt.ClickKey("dp-input")
		tt.Type("1999-01-01")
		if sig.Peek() != "2026-12-15" {
			t.Fatalf("disabled input changed value to %q", sig.Peek())
		}
	})
}

func TestDatePickerOptionValidationPanics(t *testing.T) {
	panics := []struct {
		name string
		opts DatePickerOptions
	}{
		{"malformed min", DatePickerOptions{Min: "2026-1-2"}},
		{"invalid max calendar", DatePickerOptions{Max: "2026-02-30"}},
		{"min after max", DatePickerOptions{Min: "2026-02-03", Max: "2026-02-02"}},
		{"malformed initial month", DatePickerOptions{InitialMonth: "2026-13"}},
	}
	for _, tc := range panics {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("DatePicker(%+v) did not panic", tc.opts)
				}
			}()
			DatePicker(ui.NewSignal("2026-01-01"), tc.opts)
		})
	}
}

func TestDatePickerNilSignalTolerated(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Fill().Pad(ui.DefaultTheme.Metrics.SpaceMD).Children(func() {
			DatePicker(nil, DatePickerOptions{KeyPrefix: "dp", InitialMonth: "2026-12"})
		})
	}, 700, 620)
	defer tt.Engine().Close()
	tt.ClickKey("dp-toggle")
	tt.Scene()
	if tt.FindKey("dp-calendar-root") == nil {
		t.Fatal("nil-signal picker did not open calendar")
	}
	tt.ClickKey("dp-calendar-day-2026-12-20")
	tt.Scene()
	if tt.FindKey("dp-calendar-root") != nil {
		t.Fatal("selection did not close nil-signal popover")
	}
}
