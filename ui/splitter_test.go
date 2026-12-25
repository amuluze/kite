package ui

import (
	"math"
	"testing"
)

func TestSplitterDirectionValidation(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Splitter(Overlay, ...) should panic")
		}
	}()
	Splitter(Overlay, nil, nil, nil)
}

func TestSplitterLayoutAndExternalRatio(t *testing.T) {
	ratio := NewSignal(0.25)
	var sp, a, b, div *Node
	tt := NewTester(func() {
		Column().Children(func() {
			a = Box().Key("a")
			b = Box().Key("b")
			sp = Splitter(Horizontal, a, b, ratio).Width(409).Height(100)
			div = sp.children[len(sp.children)-1]
		})
	}, 420, 200)
	defer tt.Engine().Close()

	if div.inter == nil || div.inter.axRole != AXRoleSplitter {
		t.Fatalf("divider AX role not set: %+v", div.inter)
	}
	if got := a.Bounds(); math.Abs(got.W-100) > 1e-6 || got.X != 0 || got.H != 100 {
		t.Fatalf("first pane initial bounds = %+v, want W=100 X=0 H=100", got)
	}
	if got := b.Bounds(); math.Abs(got.W-300) > 1e-6 || math.Abs(got.X-109) > 1e-6 {
		t.Fatalf("second pane initial bounds = %+v, want W=300 X=109", got)
	}
	if divRect := div.Bounds(); math.Abs(divRect.X-100) > 1e-6 || divRect.W != 9 {
		t.Fatalf("divider initial bounds = %+v, want X=100 W=9", divRect)
	}
	if a.Bounds().X+a.Bounds().W > div.Bounds().X || div.Bounds().X+div.Bounds().W > b.Bounds().X {
		t.Fatalf("panes overlap divider: a=%+v b=%+v div=%+v", a.Bounds(), b.Bounds(), div.Bounds())
	}

	ratio.Set(0.75)
	tt.Scene()
	if math.Abs(a.Bounds().W-300) > 1e-6 || math.Abs(b.Bounds().W-100) > 1e-6 {
		t.Fatalf("after ratio.Set(0.75): a=%+v b=%+v", a.Bounds(), b.Bounds())
	}

	// External out-of-range ratio clamps layout without rewriting the signal.
	ratio.Set(1.4)
	tt.Scene()
	if ratio.Peek() != 1.4 {
		t.Fatalf("external ratio signal rewritten to %v", ratio.Peek())
	}
	// Default MinPane is 48, so max aMain = 400-48 = 352.
	if math.Abs(a.Bounds().W-352) > 1e-6 || math.Abs(b.Bounds().W-48) > 1e-6 {
		t.Fatalf("clamped external ratio layout: a=%+v b=%+v", a.Bounds(), b.Bounds())
	}
}

func TestSplitterDragCursorAndMinPane(t *testing.T) {
	ratio := NewSignal(0.5)
	var sp, a, b, div *Node
	tt := NewTester(func() {
		sp = Splitter(Horizontal, Box(), Box(), ratio).Width(409).Height(200).MinPane(60, 80)
		div = sp.children[len(sp.children)-1]
		// Identify panes from Splitter children.
		a = sp.children[0]
		b = sp.children[1]
	}, 420, 220)
	defer tt.Engine().Close()

	if a.Bounds().W != 200 || b.Bounds().W != 200 {
		t.Fatalf("initial halves: a=%v b=%v", a.Bounds().W, b.Bounds().W)
	}

	cx := div.Bounds().X + 4
	cy := div.Bounds().Y + 20
	eng := tt.Engine()
	if got := eng.CursorKindAt(cx, cy); got != CursorResizeLeftRight {
		t.Fatalf("cursor on divider = %v, want CursorResizeLeftRight", got)
	}
	if got := eng.CursorKindAt(20, cy); got != CursorArrow {
		t.Fatalf("cursor on pane = %v, want CursorArrow", got)
	}

	// Press divider, move far left past minFirst, verify capture + cursor + clamp.
	eng.HandleMouseMove(cx, cy)
	eng.HandleMouseDown(cx, cy, 0)
	if eng.PointerCapture() != div || eng.Focused() != div {
		t.Fatalf("drag start: capture=%p div=%p focused=%p", eng.PointerCapture(), div, eng.Focused())
	}
	eng.HandleMouseMove(-50, cy)
	if got := eng.CursorKindAt(-50, cy); got != CursorResizeLeftRight {
		t.Fatalf("cursor during capture outside divider = %v, want resize", got)
	}
	tt.Scene()
	if math.Abs(a.Bounds().W-60) > 1e-6 {
		t.Fatalf("minFirst clamp failed: a.W=%v ratio=%v", a.Bounds().W, ratio.Peek())
	}
	// Drag far right to hit minSecond boundary: avail=400, minSecond=80 -> aMain=320.
	eng.HandleMouseMove(800, cy)
	tt.Scene()
	if math.Abs(a.Bounds().W-320) > 1e-6 || math.Abs(b.Bounds().W-80) > 1e-6 {
		t.Fatalf("minSecond clamp failed: a.W=%v b.W=%v", a.Bounds().W, b.Bounds().W)
	}
	eng.HandleMouseUp(800, cy, 0)
	if eng.PointerCapture() != nil {
		t.Fatal("pointer capture should be released on mouse up")
	}
	if ratio.Peek() >= 1 || ratio.Peek() <= 0 {
		t.Fatalf("unexpected ratio after drag: %v", ratio.Peek())
	}
}

func TestSplitterVerticalAndKeyboard(t *testing.T) {
	ratio := NewSignal(0.5)
	var sp, div *Node
	tt := NewTester(func() {
		Column().Children(func() {
			sp = Splitter(Vertical, Box(), Box(), ratio).Width(200).Height(309).MinPane(40, 80)
			div = sp.children[len(sp.children)-1]
		})
	}, 240, 340)
	defer tt.Engine().Close()

	tt.Press("Tab")
	if tt.Engine().Focused() != div || !div.IsFocused() {
		t.Fatalf("Tab should focus divider, focused=%p div=%p", tt.Engine().Focused(), div)
	}
	tt.Press("Up")
	if math.Abs(ratio.Peek()-0.48) > 1e-9 {
		t.Fatalf("Up ratio = %v, want 0.48", ratio.Peek())
	}
	tt.Press("Down")
	if math.Abs(ratio.Peek()-0.5) > 1e-9 {
		t.Fatalf("Down ratio = %v, want 0.5", ratio.Peek())
	}
	tt.Press("Home")
	if math.Abs(ratio.Peek()-40.0/300) > 1e-9 {
		t.Fatalf("Home ratio = %v, want %v", ratio.Peek(), 40.0/300)
	}
	tt.Press("End")
	if math.Abs(ratio.Peek()-220.0/300) > 1e-9 {
		t.Fatalf("End ratio = %v, want %v", ratio.Peek(), 220.0/300)
	}
	// Horizontal-axis arrow on a vertical splitter is not consumed.
	before := ratio.Peek()
	tt.Press("Right")
	if ratio.Peek() != before || tt.Engine().Focused() != div {
		t.Fatalf("Right on vertical splitter changed ratio or focus: %v focus=%p", ratio.Peek(), tt.Engine().Focused())
	}
	// AX role and pane heights after End (aMain=220).
	snap := tt.Engine().AccessibilitySnapshot()
	found := false
	for _, ax := range snap {
		if ax.Role == AXRoleSplitter {
			found = true
		}
	}
	if !found {
		t.Fatal("AX snapshot missing AXSplitter")
	}
	if aH, bH := sp.children[0].Bounds().H, sp.children[1].Bounds().H; math.Abs(aH-220) > 1e-6 || math.Abs(bH-80) > 1e-6 {
		t.Fatalf("vertical panes after End: a.H=%v b.H=%v", aH, bH)
	}

}

func TestSplitterHorizontalKeyboardBubbleAndDisabled(t *testing.T) {
	ratio := NewSignal(0.5)
	var sp, div *Node
	bubbledUp := false
	tt := NewTester(func() {
		Column().OnKey(func(ev KeyEvent) bool {
			if ev.Key == "Up" {
				bubbledUp = true
			}
			return false
		}).Children(func() {
			sp = Splitter(Horizontal, Box(), Box(), ratio).Width(409).Height(100).MinPane(40, 80)
			div = sp.children[len(sp.children)-1]
		})
	}, 420, 120)
	defer tt.Engine().Close()

	tt.Press("Tab")
	tt.Press("Left")
	if math.Abs(ratio.Peek()-0.48) > 1e-9 {
		t.Fatalf("Left ratio = %v", ratio.Peek())
	}
	tt.Press("Right")
	if math.Abs(ratio.Peek()-0.5) > 1e-9 {
		t.Fatalf("Right ratio = %v", ratio.Peek())
	}
	tt.Press("Home")
	if math.Abs(ratio.Peek()-0.1) > 1e-9 {
		t.Fatalf("Home ratio = %v, want 0.1", ratio.Peek())
	}
	tt.Press("End")
	if math.Abs(ratio.Peek()-0.8) > 1e-9 {
		t.Fatalf("End ratio = %v, want 0.8", ratio.Peek())
	}
	tt.Press("Up")
	if ratio.Peek() != 0.8 || !bubbledUp || tt.Engine().Focused() != div {
		t.Fatalf("Up should bubble unhandled: ratio=%v bubbled=%v focused=%p", ratio.Peek(), bubbledUp, tt.Engine().Focused())
	}

	// Disabled splitter ignores drag and keys.
	sp.Disabled(true)
	rBefore := ratio.Peek()
	tt.Drag(div.Bounds().X+4, div.Bounds().Y+10, 20, div.Bounds().Y+10)
	tt.Engine().HandleKey(KeyEvent{Key: "Left"})
	if ratio.Peek() != rBefore {
		t.Fatalf("disabled splitter changed ratio: %v -> %v", rBefore, ratio.Peek())
	}
	sp.Disabled(false)
}

func TestSplitterNilPanesNarrowMinPaneAndParentReparenting(t *testing.T) {
	var outer, sp, a *Node
	tt := NewTester(func() {
		outer = Column().Width(60).Height(200).Children(func() {
			a = Box().Key("outer-a")
			b := Box().Key("outer-b")
			sp = Splitter(Horizontal, a, b, nil).Width(5).Height(100).MinPane(-10, 50)
		})
	}, 100, 200)
	defer tt.Engine().Close()

	if a.parent != sp || sp.children[0] != a {
		t.Fatalf("pane not reparented uniquely to Splitter: parent=%p", a.parent)
	}
	for _, c := range outer.children {
		if c == a {
			t.Fatal("stale pane reference remains in outer children")
		}
	}
	// nil panes with nil ratio must lay out and drag without panicking.
	var spNil *Node
	tt2 := NewTester(func() {
		spNil = Splitter(Horizontal, nil, nil, nil).Width(200).Height(100)
	}, 220, 120)
	defer tt2.Engine().Close()
	for _, ch := range spNil.children {
		if ch.Bounds().W < 0 || ch.Bounds().H < 0 {
			t.Fatalf("negative bounds in narrow/nil Splitter: %+v", ch.Bounds())
		}
	}
	divNil := spNil.children[len(spNil.children)-1]
	bx := divNil.Bounds().X + 4
	tt2.Drag(bx, 20, 170, 20)
	if tt2.Engine().PointerCapture() != nil {
		t.Fatal("unexpected pointer capture leak")
	}
	// nil ratio internal default is 0.5 and draggable.
	var p1, p2 *Node
	tt3 := NewTester(func() {
		p1 = Box()
		p2 = Box()
		n := Splitter(Horizontal, p1, p2, nil).Width(209).Height(80)
		_ = n
	}, 220, 100)
	defer tt3.Engine().Close()
	if p1.Bounds().W != 100 || p2.Bounds().W != 100 {
		t.Fatalf("nil ratio default bounds: %v, %v", p1.Bounds().W, p2.Bounds().W)
	}

	// Non-Splitter MinPane is a no-op; nil receiver is safe.
	plain := Box().Width(123).Height(40)
	if plain.MinPane(5, 6) != plain || (*Node)(nil).MinPane(1, 2) != nil {
		t.Fatal("MinPane non-Splitter/nil contract broken")
	}
}

func TestSplitterAXRoleAndDividerLabel(t *testing.T) {
	var sp *Node
	tt := NewTester(func() {
		sp = Splitter(Horizontal, Box(), Box(), nil).Width(200).Height(100)
	}, 220, 120)
	defer tt.Engine().Close()
	snap := tt.Engine().AccessibilitySnapshot()
	for _, ax := range snap {
		if ax.Role == AXRoleSplitter && ax.Label == "Splitter" && ax.Target() == sp.children[len(sp.children)-1] {
			return
		}
	}
	t.Fatalf("expected labelled AXSplitter in snapshot: %+v", snap)
}
