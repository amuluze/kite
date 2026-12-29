package navigation

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestStepsStatesSelectionAndAX(t *testing.T) {
	current := ui.NewSignal(0)
	var changes []int
	tt := ui.NewTester(func() {
		Steps(StepsOptions{
			Key:     "steps",
			Current: current,
			OnChange: func(index int) {
				changes = append(changes, index)
			},
			Steps: []StepItem{
				{Title: "Cart", Description: "Review items"},
				{Title: "Pay", Description: "Confirm total"},
				{Title: "Ship", Description: "Dispatch order"},
			},
		})
	}, 640, 260)
	defer tt.Engine().Close()

	for _, want := range []string{"Cart", "Review items", "Pay", "Ship", "Current", "Pending"} {
		if !tt.HasText(want) {
			t.Fatalf("steps text %q missing: %v", want, tt.Texts())
		}
	}
	if !tt.HasText("●") {
		t.Fatal("current step glyph ● missing")
	}
	root := tt.FindKey("steps")
	if ax := axByTarget(t, tt, root); ax.Role != ui.AXRoleGroup || ax.Value != "Step 1 of 3: Cart" || ax.Label != "Steps" {
		t.Fatalf("root AX = %+v", ax)
	}
	if ax := axByTarget(t, tt, tt.FindKey("steps-step-0")); ax.Role != ui.AXRoleButton || ax.Value != "Current" || ax.Label != "Cart" {
		t.Fatalf("step 0 AX = %+v", ax)
	}
	if ax := axByTarget(t, tt, tt.FindKey("steps-step-1")); ax.Value != "Pending" {
		t.Fatalf("step 1 AX = %+v, want Pending", ax)
	}

	// Indicator colors use semantic tokens: current is Accent, pending SurfaceAlt.
	ind0 := tt.FindKey("steps-indicator-0")
	ind1 := tt.FindKey("steps-indicator-1")
	if !rectHasColor(tt, ind0, ui.DefaultTheme.Accent) {
		t.Fatalf("current indicator should use ThemeAccent %v", ui.DefaultTheme.Accent)
	}
	if !rectHasColor(tt, ind1, ui.DefaultTheme.SurfaceAlt) {
		t.Fatalf("pending indicator should use ThemeSurfaceAlt %v", ui.DefaultTheme.SurfaceAlt)
	}

	tt.ClickKey("steps-step-1")
	if current.Peek() != 1 || len(changes) != 1 || changes[0] != 1 {
		t.Fatalf("click step1: current=%d changes=%v", current.Peek(), changes)
	}
	if !tt.HasText("Done") || !tt.HasText("✓") || !tt.HasText("Current") {
		t.Fatalf("selections status texts missing: %v", tt.Texts())
	}
	if ax := axByTarget(t, tt, tt.FindKey("steps-step-0")); ax.Value != "Done" {
		t.Fatalf("step 0 after select = %+v", ax)
	}
	if ax := axByTarget(t, tt, tt.FindKey("steps-step-1")); ax.Value != "Current" {
		t.Fatalf("step 1 after select = %+v", ax)
	}
	if !rectHasColor(tt, tt.FindKey("steps-indicator-0"), ui.Hex("#1a7f37")) {
		t.Fatal("done indicator should use ThemeSuccess light color")
	}

	// Bound signal drives the whole state.
	current.Set(2)
	tt.Scene()
	if ax := axByTarget(t, tt, tt.FindKey("steps")); ax.Value != "Step 3 of 3: Ship" {
		t.Fatalf("root summary after external current = %+v", ax)
	}
	if ax := axByTarget(t, tt, tt.FindKey("steps-step-2")); ax.Value != "Current" {
		t.Fatalf("step 2 after external set = %+v", ax)
	}
	// Clicking the current step is a no-op (no duplicate callback).
	before := len(changes)
	tt.ClickKey("steps-step-2")
	if len(changes) != before {
		t.Fatalf("clicking current step fired callback: %v", changes)
	}
}

func TestStepsKeyboardDisabledAndBounds(t *testing.T) {
	current := ui.NewSignal(0)
	var changes []int
	tt := ui.NewTester(func() {
		ui.Column().Gap(8).Children(func() {
			Steps(StepsOptions{
				Key:     "kbd",
				Current: current,
				OnChange: func(index int) {
					changes = append(changes, index)
				},
				Steps: []StepItem{
					{Title: "A", Description: "First"},
					{Title: "B", Description: "Disabled", Disabled: true},
					{Title: "C", Description: "Third"},
				},
			})
			Steps(StepsOptions{
				Key:            "clamp",
				DefaultCurrent: 88,
				Vertical:       true,
				Steps:          []StepItem{{Title: "X"}, {Title: "Y"}},
			})
			Steps(StepsOptions{Key: "empty"})
			Steps(StepsOptions{
				Key:      "off",
				Disabled: true,
				Steps:    []StepItem{{Title: "P"}, {Title: "Q"}},
			})
		})
	}, 420, 520)
	defer tt.Engine().Close()

	tt.FindKey("kbd-step-0").RequestFocus()
	tt.Press("Right")
	if tt.FocusedKey() != "kbd-step-2" || current.Peek() != 2 || len(changes) != 1 || changes[0] != 2 {
		t.Fatalf("Right skipping disabled: focus=%q current=%d changes=%v", tt.FocusedKey(), current.Peek(), changes)
	}
	tt.Press("Left")
	if tt.FocusedKey() != "kbd-step-0" || current.Peek() != 0 || len(changes) != 2 || changes[1] != 0 {
		t.Fatalf("Left: focus=%q current=%d changes=%v", tt.FocusedKey(), current.Peek(), changes)
	}
	tt.Press("End")
	if tt.FocusedKey() != "kbd-step-2" || current.Peek() != 2 {
		t.Fatalf("End: focus=%q current=%d", tt.FocusedKey(), current.Peek())
	}
	tt.Press("Home")
	if tt.FocusedKey() != "kbd-step-0" || current.Peek() != 0 {
		t.Fatalf("Home: focus=%q current=%d", tt.FocusedKey(), current.Peek())
	}
	// Space activates focused step; direct focus on C then Enter selects C.
	tt.FindKey("kbd-step-2").RequestFocus()
	tt.Press("Enter")
	if current.Peek() != 2 || len(changes) != 5 {
		t.Fatalf("Enter on C: current=%d changes=%v", current.Peek(), changes)
	}
	tt.FindKey("kbd-step-0").RequestFocus()
	tt.Press(" ")
	if current.Peek() != 0 || len(changes) != 6 {
		t.Fatalf("Space on A: current=%d changes=%v", current.Peek(), changes)
	}

	// Disabled step is not focusable and ignores click/AX press.
	disabledStep := tt.FindKey("kbd-step-1")
	if ax := axByTarget(t, tt, disabledStep); ax.Enabled || ax.Value != "Pending" {
		t.Fatalf("disabled step AX = %+v", ax)
	}
	tt.ClickKey("kbd-step-1")
	tt.Engine().AccessibilityNodeAction(disabledStep, "press")
	if current.Peek() != 0 || len(changes) != 6 {
		t.Fatalf("disabled step reacted: current=%d changes=%v", current.Peek(), changes)
	}

	if ax := axByTarget(t, tt, tt.FindKey("clamp-step-1")); ax.Value != "Current" {
		t.Fatalf("clamped DefaultCurrent should select last step: %+v", ax)
	}
	if !tt.HasText("No steps") {
		t.Fatal("empty steps should render No steps")
	}
	if ax := axByTarget(t, tt, tt.FindKey("empty")); ax.Value != "0 of 0 steps" {
		t.Fatalf("empty steps root AX = %+v", ax)
	}
	if ax := axByTarget(t, tt, tt.FindKey("off")); ax.Enabled {
		t.Fatalf("disabled steps root AX should be disabled: %+v", ax)
	}
	offStep := tt.FindKey("off-step-0")
	if ax := axByTarget(t, tt, offStep); ax.Enabled {
		t.Fatalf("disabled steps item AX should be disabled: %+v", ax)
	}
	tt.ClickKey("off-step-1")
	tt.Engine().AccessibilityNodeAction(offStep, "press")
}
