package kite

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestRestoreFramePlanOnScreenOffScreenAndClamp(t *testing.T) {
	// Primary visible screen in Cocoa bottom-left coordinates: (0,0)-(1440,900).
	vis := []frameRect{{X: 0, Y: 0, W: 1440, H: 900}}

	// 1) Normal on-screen frame: preserved and clamped to minimum size.
	in := frameRect{X: 100, Y: 100, W: 400, H: 300}
	got := restoreFramePlan(in, vis, 350, 250)
	if got != (frameRect{X: 100, Y: 100, W: 400, H: 300}) {
		t.Fatalf("normal on-screen frame altered: %+v", got)
	}
	gotMin := restoreFramePlan(frameRect{X: 50, Y: 50, W: 100, H: 100}, vis, 350, 250)
	if gotMin.W != 350 || gotMin.H != 250 {
		t.Fatalf("minimum size clamp failed: %+v", gotMin)
	}

	// 2) Disconnected display frame far outside every visibleFrame -> centered on primary screen with size clamped to screen.
	far := frameRect{X: 12000, Y: 9000, W: 800, H: 600}
	off := restoreFramePlan(far, vis, 200, 200)
	if off.W != 800 || off.H != 600 {
		t.Fatalf("off-screen size should be preserved within screen bounds: %+v", off)
	}
	wantX := (1440.0 - 800) / 2
	wantY := (900.0 - 600) / 2
	if math.Abs(off.X-wantX) > 0.01 || math.Abs(off.Y-wantY) > 0.01 {
		t.Fatalf("off-screen frame not centered on visible screen: got (%v,%v) want (%v,%v)", off.X, off.Y, wantX, wantY)
	}

	// Oversized off-screen frame gets clamped to screen size and stays inside visibleFrame.
	huge := restoreFramePlan(frameRect{X: -5000, Y: 0, W: 3000, H: 2000}, vis, 100, 100)
	if huge.W != 1440 || huge.H != 900 || huge.X != 0 || huge.Y != 0 {
		t.Fatalf("oversized off-screen frame not clamped to visibleFrame: %+v", huge)
	}

	// 3) Partially outside visible screen (origin negative bottom-left) -> nudged fully inside visibleFrame.
	edge := restoreFramePlan(frameRect{X: -100, Y: 820, W: 400, H: 300}, vis, 100, 100)
	if edge.X < 0 || edge.Y+edge.H > 900+0.01 {
		t.Fatalf("partially offscreen frame not nudged inside visibleFrame: %+v", edge)
	}

	// 4) Degenerate / NaN size or position -> safe finite fallback inside visibleFrame, never NaN.
	nanRect := restoreFramePlan(frameRect{X: math.NaN(), Y: math.Inf(1), W: 0, H: -10}, vis, 300, 200)
	if math.IsNaN(nanRect.X) || math.IsNaN(nanRect.W) || nanRect.W < 300 || nanRect.H < 200 {
		t.Fatalf("NaN/degenerate frame produced invalid result: %+v", nanRect)
	}

	// 5) Empty screen list still returns finite frame without panic.
	emptyOut := restoreFramePlan(in, nil, 100, 100)
	if emptyOut.W <= 0 || math.IsNaN(emptyOut.X) {
		t.Fatalf("empty screens produced bad fallback: %+v", emptyOut)
	}
}

func TestTopLeftCocoaPositionRoundTrip(t *testing.T) {
	primaryH := 1080.0
	got := topLeftToCocoa(framePt{X: 120, Y: 200}, 600, primaryH)
	if got.X != 120 || got.Y != 1080-200-600 {
		t.Fatalf("topLeftToCocoa = %+v", got)
	}
	back := cocoaToTopLeft(got, 600, primaryH)
	if back.X != 120 || back.Y != 200 {
		t.Fatalf("round trip gave %+v, want (120,200)", back)
	}
}

func TestFormModalViewEscapeEnterAndButtons(t *testing.T) {
	var got []bool
	closeFn := func(ok bool) { got = append(got, ok) }
	tr := ui.NewTester(formModalView(FormModalOptions{
		Title: "Confirm",
		View: func() {
			ui.Text("Modal body").Key("body")
		},
	}, closeFn), 400, 300)

	// Escape cancels.
	tr.Press("Escape")
	if len(got) != 1 || got[0] != false {
		t.Fatalf("Escape should close modal with confirmed=false, got %v", got)
	}
	// Enter confirms default button.
	tr.Press("Enter")
	if len(got) != 2 || got[1] != true {
		t.Fatalf("Enter should close modal with confirmed=true, got %v", got)
	}
	// Shift+Enter does NOT trigger default (reserved for multiline newline).
	tr.PressWithMods("Enter", ui.ModShift)
	if len(got) != 2 {
		t.Fatalf("Shift+Enter should not confirm default, got %v", got)
	}
	// Click Cancel and OK buttons.
	if !tr.ClickText("Cancel") {
		t.Fatal("Cancel button not found")
	}
	if !tr.ClickText("OK") {
		t.Fatal("OK button not found")
	}
	if len(got) != 4 || got[2] != false || got[3] != true {
		t.Fatalf("button clicks produced wrong confirmations: %v", got)
	}
	// Custom labels respected and View body rendered.
	got = nil
	tr2 := ui.NewTester(formModalView(FormModalOptions{
		ConfirmLabel: "Save",
		CancelLabel:  "Dismiss",
	}, closeFn), 400, 300)
	tr2.Press("Enter")
	if len(got) != 1 || !got[0] {
		t.Fatal("custom form Enter did not trigger default close(true)")
	}
	if !tr2.ClickText("Dismiss") || len(got) != 2 || got[1] {
		t.Fatal("custom Cancel label button did not close with false")
	}
}
