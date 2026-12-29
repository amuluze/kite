package overlay

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestTourStepNavigationBoundsAndDone(t *testing.T) {
	open := ui.NewSignal(false)
	steps := []TourStep{
		{Title: "Step One", Description: "First step", Content: func() { ui.Text("step-one-body").Key("step-one-body") }},
		{Title: "Step Two", Description: "Second step", Content: func() { ui.Text("step-two-body").Key("step-two-body") }},
		{Title: "Step Three", Description: "Final step"},
	}
	var changes []int
	var done, skipped int
	var reasons []ui.DialogCloseReason
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			Tour(open, TourOptions{
				Steps:        steps,
				OnStepChange: func(i int) { changes = append(changes, i) },
				OnDone:       func() { done++ },
				OnSkip:       func() { skipped++ },
				OnClose:      func(r ui.DialogCloseReason) { reasons = append(reasons, r) },
			})
		})
	}, 700, 500)
	defer tt.Engine().Close()

	if tt.FindKey(tourNextKey) != nil || tt.HasText("Step One") {
		t.Fatal("closed Tour must not render")
	}

	open.Set(true)
	tt.Pump()
	if !tt.HasText("Step One") || !tt.HasText("First step") || !tt.HasText("1 of 3") {
		t.Fatalf("step one missing: %v", tt.Texts())
	}
	if tt.FindKey("step-one-body") == nil || tt.FindKey("step-two-body") != nil {
		t.Fatal("only active step content should be built")
	}
	// Disabled Back cannot take focus or move backward.
	back := tt.FindKey(tourBackKey)
	if back == nil {
		t.Fatal("missing back button")
	}
	back.RequestFocus()
	if tt.FocusedKey() == tourBackKey {
		t.Fatal("disabled back button must not accept focus")
	}
	tt.ClickKey(tourBackKey)
	tt.Pump()
	if !tt.HasText("Step One") {
		t.Fatal("clicking disabled back changed step")
	}
	if ax := tt.FindAX(ui.AXRoleButton, "Back"); len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("back AX should be disabled: %+v", ax)
	}

	// Advance via focused keyboard activation.
	tt.FindKey(tourNextKey).RequestFocus()
	if got := tt.FocusedKey(); got != tourNextKey {
		t.Fatalf("next focus = %q", got)
	}
	tt.Press("Enter")
	tt.Pump()
	if !tt.HasText("Step Two") || !tt.HasText("2 of 3") || tt.FindKey("step-two-body") == nil || tt.FindKey("step-one-body") != nil {
		t.Fatalf("after next: texts=%v", tt.Texts())
	}
	if len(changes) != 1 || changes[0] != 1 {
		t.Fatalf("OnStepChange = %v", changes)
	}

	tt.ClickKey(tourBackKey)
	tt.Pump()
	if !tt.HasText("Step One") || !tt.HasText("1 of 3") {
		t.Fatalf("after back: texts=%v", tt.Texts())
	}
	if len(changes) != 2 || changes[1] != 0 {
		t.Fatalf("OnStepChange after back = %v", changes)
	}

	// Move to final step and confirm Done.
	tt.ClickKey(tourNextKey)
	tt.Pump()
	tt.ClickKey(tourNextKey)
	tt.Pump()
	if !tt.HasText("Step Three") || !tt.HasText("3 of 3") {
		t.Fatalf("final step missing: %v", tt.Texts())
	}
	if !tt.HasText("Done") {
		t.Fatalf("final step should show Done label: %v", tt.Texts())
	}
	if done != 0 || skipped != 0 {
		t.Fatalf("callbacks before done: done=%d skipped=%d", done, skipped)
	}
	if !tt.PressAX(ui.AXRoleButton, "Done") {
		t.Fatal("AX press on Done failed")
	}
	tt.Pump()
	if done != 1 || skipped != 0 || open.Peek() {
		t.Fatalf("done: done=%d skipped=%d open=%v", done, skipped, open.Peek())
	}
	if tt.FindKey(tourNextKey) != nil || tt.HasText("Step Three") {
		t.Fatal("Tour overlay leaked after Done")
	}
	if len(reasons) != 1 || reasons[0] != ui.DialogClosedProgrammatic {
		t.Fatalf("done close reason = %v", reasons)
	}

	// Reopening resets to the first step.
	open.Set(true)
	tt.Pump()
	if !tt.HasText("Step One") || !tt.HasText("1 of 3") {
		t.Fatalf("reopen did not reset step: %v", tt.Texts())
	}
}

func TestTourSkipEscapeScrimAndStartStep(t *testing.T) {
	t.Run("skip closes and reports skip", func(t *testing.T) {
		open := ui.NewSignal(true)
		skipped, done := 0, 0
		tt := ui.NewTester(func() {
			Tour(open, TourOptions{
				Steps:  []TourStep{{Title: "One"}, {Title: "Two"}},
				OnSkip: func() { skipped++ },
				OnDone: func() { done++ },
			})
		}, 700, 500)
		defer tt.Engine().Close()

		if !tt.ClickKey(tourSkipKey) {
			t.Fatal("failed to click skip")
		}
		tt.Pump()
		if skipped != 1 || done != 0 || open.Peek() || tt.FindKey(tourNextKey) != nil {
			t.Fatalf("skip: skipped=%d done=%d open=%v overlay=%v", skipped, done, open.Peek(), tt.FindKey(tourNextKey) != nil)
		}
	})

	t.Run("escape closes without skip", func(t *testing.T) {
		open := ui.NewSignal(true)
		skipped := 0
		var reasons []ui.DialogCloseReason
		tt := ui.NewTester(func() {
			Tour(open, TourOptions{
				Steps:   []TourStep{{Title: "One"}, {Title: "Two"}},
				OnSkip:  func() { skipped++ },
				OnClose: func(r ui.DialogCloseReason) { reasons = append(reasons, r) },
			})
		}, 700, 500)
		defer tt.Engine().Close()

		tt.Press("Escape")
		tt.Pump()
		if open.Peek() || skipped != 0 || len(reasons) != 1 || reasons[0] != ui.DialogClosedEscape {
			t.Fatalf("escape: open=%v skipped=%d reasons=%v", open.Peek(), skipped, reasons)
		}
		if tt.FindKey(tourNextKey) != nil {
			t.Fatal("Tour overlay leaked after Escape")
		}
	})

	t.Run("disable escape and scrim policy", func(t *testing.T) {
		open := ui.NewSignal(true)
		bgClicks := 0
		var reasons []ui.DialogCloseReason
		tt := ui.NewTester(func() {
			ui.Column().Children(func() {
				ui.Button("Background").Key("tour-bg").OnClick(func() { bgClicks++ })
				Tour(open, TourOptions{
					Steps:         []TourStep{{Title: "One"}, {Title: "Two"}},
					DisableEscape: true,
					CloseOnScrim:  false,
					OnClose:       func(r ui.DialogCloseReason) { reasons = append(reasons, r) },
				})
			})
		}, 700, 500)
		defer tt.Engine().Close()

		tt.Press("Escape")
		tt.Pump()
		if !open.Peek() || tt.FindKey(tourNextKey) == nil {
			t.Fatal("DisableEscape must keep Tour open")
		}
		tt.Click(5, 5)
		tt.Pump()
		if !open.Peek() || bgClicks != 0 || len(reasons) != 0 {
			t.Fatalf("scrim must be modal and stay open: open=%v bg=%d reasons=%v", open.Peek(), bgClicks, reasons)
		}
		open.Set(false)
		tt.Pump()
		if tt.FindKey(tourNextKey) != nil || len(reasons) != 1 || reasons[0] != ui.DialogClosedProgrammatic {
			t.Fatalf("programmatic close: reasons=%v overlay=%v", reasons, tt.FindKey(tourNextKey) != nil)
		}
	})

	t.Run("start step clamps and scrim close", func(t *testing.T) {
		open := ui.NewSignal(true)
		var reasons []ui.DialogCloseReason
		tt := ui.NewTester(func() {
			Tour(open, TourOptions{
				Steps:        []TourStep{{Title: "One"}, {Title: "Two"}, {Title: "Three"}},
				StartStep:    99,
				CloseOnScrim: true,
				HideSkip:     true,
				OnClose:      func(r ui.DialogCloseReason) { reasons = append(reasons, r) },
			})
		}, 700, 500)
		defer tt.Engine().Close()

		if !tt.HasText("Three") || !tt.HasText("3 of 3") || !tt.HasText("Done") {
			t.Fatalf("StartStep clamp failed: %v", tt.Texts())
		}
		if tt.FindKey(tourSkipKey) != nil {
			t.Fatal("HideSkip must omit skip button")
		}
		tt.Click(5, 5)
		tt.Pump()
		if open.Peek() || len(reasons) != 1 || reasons[0] != ui.DialogClosedScrim || tt.FindKey(tourNextKey) != nil {
			t.Fatalf("scrim close: open=%v reasons=%v", open.Peek(), reasons)
		}
	})

	t.Run("empty steps and nil open are inert", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ui.Column().Children(func() {
				Tour(open, TourOptions{Steps: nil})
				if Tour(nil, TourOptions{Steps: []TourStep{{Title: "One"}}}) == nil {
					t.Fatal("Tour(nil open) returned nil host")
				}
			})
		}, 700, 500)
		defer tt.Engine().Close()

		open.Set(true)
		tt.Pump()
		if tt.FindKey(tourNextKey) != nil || tt.HasText("One") {
			t.Fatal("empty Steps Tour must not mount an overlay")
		}
	})

	t.Run("single step shows done and back disabled", func(t *testing.T) {
		open := ui.NewSignal(true)
		done := 0
		tt := ui.NewTester(func() {
			Tour(open, TourOptions{
				Steps:  []TourStep{{Title: "Only", Description: "Only step"}},
				OnDone: func() { done++ },
			})
		}, 700, 500)
		defer tt.Engine().Close()

		if !tt.HasText("Only") || !tt.HasText("1 of 1") || !tt.HasText("Done") {
			t.Fatalf("single-step texts: %v", tt.Texts())
		}
		if !tt.ClickKey(tourBackKey) {
			// click still dispatches; disabled button ignores it
		}
		tt.Pump()
		if !tt.HasText("Only") {
			t.Fatal("disabled back changed single-step tour")
		}
		if !tt.ClickKey(tourNextKey) {
			t.Fatal("failed to click done")
		}
		tt.Pump()
		if done != 1 || open.Peek() || tt.FindKey(tourNextKey) != nil {
			t.Fatalf("single-step done: done=%d open=%v overlay=%v", done, open.Peek(), tt.FindKey(tourNextKey) != nil)
		}
	})
}
