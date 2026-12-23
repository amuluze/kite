package ui

import (
	"math"
	"testing"
)

func TestSliderStepKeyboardSnapAndPage(t *testing.T) {
	v := NewSignal(2.3)
	tt := NewTester(func() {
		Column().Children(func() {
			Slider(v, 0, 10).Step(0.5).Key("s").Width(200)
		})
	}, 260, 60)

	tt.Press("Tab")
	if tt.FocusedKey() != "s" {
		t.Fatalf("Tab did not focus Slider, got %q", tt.FocusedKey())
	}
	// External value 2.3 stays 2.3 until a user step action.
	if v.Peek() != 2.3 {
		t.Fatalf("external signal rewritten before interaction: %v", v.Peek())
	}
	tt.Press("Right")
	if math.Abs(v.Peek()-2.5) > 1e-9 {
		t.Fatalf("Right with step 0.5 = %v, want 2.5", v.Peek())
	}
	tt.Press("Left")
	if math.Abs(v.Peek()-2.0) > 1e-9 {
		t.Fatalf("Left with step 0.5 = %v, want 2.0", v.Peek())
	}
	tt.Press("PageUp")
	if math.Abs(v.Peek()-7.0) > 1e-9 {
		t.Fatalf("PageUp with step 0.5 (10x) = %v, want 7.0", v.Peek())
	}
	tt.Press("PageDown")
	if math.Abs(v.Peek()-2.0) > 1e-9 {
		t.Fatalf("PageDown with step 0.5 = %v, want 2.0", v.Peek())
	}

	// Clamping at min and max on arrow steps.
	for i := 0; i < 10; i++ {
		tt.Press("Left")
	}
	if v.Peek() != 0 {
		t.Fatalf("Left at min = %v, want 0", v.Peek())
	}
	for i := 0; i < 25; i++ {
		tt.Press("Right")
	}
	if v.Peek() != 10 {
		t.Fatalf("Right at max = %v, want 10", v.Peek())
	}
}

func TestSliderStepTrackDragAndGridAnchor(t *testing.T) {
	v := NewSignal(0.0)
	tt := NewTester(func() {
		Slider(v, 1.0, 2.0).Step(0.1).Key("s").Width(180).Pad(0)
	}, 220, 60)

	n := tt.FindKey("s")
	b := n.Bounds()
	// Track spans [cr.X + 8, cr.X + cr.W - 8]; click near the far end -> max (1.0),
	// click at 25% of track -> 1.0 + 0.25*(2.0-1.0) = 1.25 -> snapped to 1.3 or 1.2 (round half up).
	trackStart := b.X + 8 // trackX = cr.X + thumb/2 (Pad(0))
	trackW := b.W - 16
	// Click at ~13% from left: 1 + 0.13 = 1.13 -> snaps to 1.1
	tt.Click(trackStart+trackW*0.13, b.Y+b.H/2)
	if math.Abs(v.Peek()-1.1) > 1e-9 {
		t.Fatalf("click at 13%% = %v, want 1.1", v.Peek())
	}
	// Drag near far right -> max bound 2.0.
	tt.Drag(trackStart, b.Y+b.H/2, trackStart+trackW+40, b.Y+b.H/2)
	if math.Abs(v.Peek()-2.0) > 1e-9 {
		t.Fatalf("drag to far right = %v, want 2.0", v.Peek())
	}
	// Home/End go to exact min/max even when max is off the 0.3 grid; next arrow snaps to grid.
	off := NewSignal(0.5)
	tt2 := NewTester(func() {
		Slider(off, 0, 1.0).Step(0.3).Key("o").Width(200)
	}, 260, 60)
	tt2.Press("Tab")
	tt2.Press("End")
	if off.Peek() != 1.0 {
		t.Fatalf("End should set exact max 1.0, got %v", off.Peek())
	}
	tt2.Press("Right")
	// From 1.0 + 0.3 = 1.3 clamped to 1.0 (already at max).
	if off.Peek() != 1.0 {
		t.Fatalf("Right from max should stay 1.0, got %v", off.Peek())
	}
	tt2.Press("Left")
	// Largest grid point strictly below off-grid 1.0 on [0,0.3,0.6,0.9] is 0.9.
	if math.Abs(off.Peek()-0.9) > 1e-9 {
		t.Fatalf("Left from off-grid 1.0 = %v, want snapped 0.9", off.Peek())
	}
}

func TestSliderStepFloatPrecisionClearAndSwappedBounds(t *testing.T) {
	v := NewSignal(0.0)
	tt := NewTester(func() {
		Slider(v, 0, 1).Step(0.1).Key("s")
	}, 200, 40)
	tt.Press("Tab")
	for i := 0; i < 3; i++ {
		tt.Press("Right")
	}
	// Exactly 0.3 with no 0.30000000000000004 drift (cleaned via FormatFloat).
	if v.Peek() != 0.3 {
		t.Fatalf("0.1 step x3 = %v (%x), want exact 0.3", v.Peek(), math.Float64bits(v.Peek()))
	}

	// Step <= 0, NaN, and Inf clear the step.
	tt.FindKey("s").Step(0).Step(math.NaN()).Step(math.Inf(1)).Step(-0.5)
	if tt.FindKey("s").sliderStep != 0 {
		t.Fatalf("non-positive/NaN/Inf Step did not clear step: %v", tt.FindKey("s").sliderStep)
	}

	// Swapped bounds min > max normalize to [0, 10] and initial value clamps to range.
	rev := NewSignal(5.0)
	tt2 := NewTester(func() {
		Slider(rev, 10, 0).Step(2).Key("r")
	}, 200, 40)
	tt2.Press("Tab")
	tt2.Press("Left")
	if math.Abs(rev.Peek()-4) > 1e-9 {
		t.Fatalf("Left with step 2 from 5 on [0,10] = %v, want snapped 4 (grid 0,2,4...)", rev.Peek())
	}

	// Non-Slider nodes ignore Step.
	lbl := Text("label").Step(1)
	if lbl.sliderStep != 0 {
		t.Fatal("Text node should ignore Step")
	}
}
