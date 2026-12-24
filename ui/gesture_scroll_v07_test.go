package ui

import "testing"

func TestCancelActiveGesturesClearsPressDragCaptureAndHoverWithoutClick(t *testing.T) {
	clicks := 0
	sv := NewSignal(20.0)
	var btn, sl, capBox *Node
	tt := NewTester(func() {
		Column().Pad(20).Gap(20).Children(func() {
			btn = Button("PressMe").Key("btn").Width(120).Height(36).OnClick(func() { clicks++ })
			sl = Slider(sv, 0, 100).Key("sl").Width(200).Height(30)
			capBox = Column().Key("cap").Width(100).Height(50).OnPointerDown(func(ev PointerEvent) bool { return true })
		})
	}, 500, 500)
	e := tt.Engine()
	_ = e.Scene(e.width, e.height, 1)

	// 1) Button press then blur/cancel must not fire click on mouse up.
	bb := btn.Bounds()
	bx, by := bb.X+bb.W/2, bb.Y+bb.H/2
	e.HandleMouseMove(bx, by)
	if e.hovered == nil {
		t.Fatal("expected button hovered after move")
	}
	e.HandleMouseDownWithMods(bx, by, 0, 1, 0)
	if e.pressed == nil || !e.pressed.pressed {
		t.Fatal("expected pressed state after mouse down")
	}
	e.CancelActiveGestures()
	if e.pressed != nil || btn.pressed {
		t.Fatalf("pressed state not cleared by CancelActiveGestures: pressed=%v flag=%v", e.pressed, btn.pressed)
	}
	if e.hovered != nil || len(e.hoverChain) != 0 {
		t.Fatalf("hover chain not cleared on gesture cancel: hovered=%v chain=%d", e.hovered, len(e.hoverChain))
	}
	e.HandleMouseUp(bx, by, 0)
	if clicks != 0 {
		t.Fatalf("click fired after gesture cancel, clicks=%d", clicks)
	}

	// 2) Slider drag and pointer capture are released and do not keep tracking mouse moves.
	slb := sl.Bounds()
	slx, sly := slb.X+slb.W*0.25, slb.Y+slb.H/2
	e.HandleMouseDownWithMods(slx, sly, 0, 1, 0)
	if e.dragSlider == nil {
		t.Fatal("expected dragSlider active during slider press")
	}
	cb := capBox.Bounds()
	e.HandleMouseDownWithMods(cb.X+5, cb.Y+5, 0, 1, 0) // replaces press; now capture via capBox
	if e.pointerCapture == nil {
		// Pressing directly on capBox: ensurePointerCapture happens in HandleMouseDown path for OnPointerDown true.
		e.HandleMouseDownWithMods(cb.X+6, cb.Y+6, 0, 1, 0)
	}
	e.CancelActiveGestures()
	if e.dragSlider != nil || e.pointerCapture != nil || e.pressed != nil || e.scrollDrag != nil {
		t.Fatalf("drag/capture fields not cleared: sliderDrag=%v capture=%v pressed=%v scrollDrag=%v",
			e.dragSlider, e.pointerCapture, e.pressed, e.scrollDrag)
	}

	// 3) Explicit pointer capture + hover + press together, then HandleFocusLoss must run the same cleanup.
	e.HandleMouseDownWithMods(cb.X+10, cb.Y+10, 0, 1, 0)
	if e.PointerCapture() == nil {
		t.Fatal("expected pointer capture held after OnPointerDown returned true")
	}
	e.HandleFocusLoss()
	if e.PointerCapture() != nil || e.pressed != nil || e.hovered != nil {
		t.Fatalf("HandleFocusLoss did not run full CancelActiveGestures cleanup: capture=%v pressed=%v hovered=%v",
			e.PointerCapture(), e.pressed, e.hovered)
	}
}

func TestMomentumScrollSuppressionAfterProgrammaticScrollTo(t *testing.T) {
	var sc, hsc *Node
	tt := NewTester(func() {
		Column().Pad(10).Gap(10).Children(func() {
			sc = Scroll().Width(200).Height(100).Children(func() {
				Column().Width(200).Height(800)
			})
			hsc = HorizontalScroll().Width(200).Height(80).Children(func() {
				Row().Width(1000).Height(80)
			})
		})
	}, 500, 500)
	e := tt.Engine()
	_ = e.Scene(e.width, e.height, 1)
	b := sc.Bounds()
	px, py := b.X+b.W/2, b.Y+b.H/2

	// Begin inertia: normal delta applies.
	e.HandleScrollDeltaPhase(px, py, 0, 40, ScrollPhaseBegan)
	if got := sc.ScrollOffset(); got != 40 {
		t.Fatalf("initial momentum delta gave scrollY=%v, want 40", got)
	}
	// Programmatic ScrollTo during active inertia sets target and suppresses trailing momentum.
	sc.ScrollTo(100)
	e.HandleScrollDeltaPhase(px, py, 0, 50, ScrollPhaseChanged)
	if got := sc.ScrollOffset(); got != 100 {
		t.Fatalf("trailing momentum overwrote programmatic ScrollTo: scrollY=%v, want 100", got)
	}
	// A fresh finger touch scroll (momentumPhase == ScrollPhaseNone) always takes effect immediately.
	e.HandleScrollDeltaPhase(px, py, 0, 15, ScrollPhaseNone)
	if got := sc.ScrollOffset(); got != 115 {
		t.Fatalf("finger scroll after programmatic ScrollTo was wrongly suppressed: scrollY=%v, want 115", got)
	}

	// Horizontal ScrollToX suppression during inertia, and release after Ended phase.
	hb := hsc.Bounds()
	hx, hy := hb.X+hb.W/2, hb.Y+hb.H/2
	e.HandleScrollDeltaPhase(hx, hy, 30, 0, ScrollPhaseBegan)
	hsc.ScrollToX(150)
	e.HandleScrollDeltaPhase(hx, hy, 60, 0, ScrollPhaseChanged)
	if got := hsc.scrollX; got != 150 {
		t.Fatalf("trailing horizontal momentum overwrote ScrollToX: scrollX=%v, want 150", got)
	}
	// Ended momentum phase clears suppression for future inertia sequences.
	e.HandleScrollDeltaPhase(hx, hy, 10, 0, ScrollPhaseEnded)
	e.HandleScrollDeltaPhase(hx, hy, 25, 0, ScrollPhaseBegan)
	if got := hsc.scrollX; got <= 150 {
		t.Fatalf("new inertia sequence after Ended did not apply delta: scrollX=%v", got)
	}
}
