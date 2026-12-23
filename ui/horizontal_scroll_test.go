package ui

import "testing"

func TestHorizontalScrollWheelOffsetClipAndProgrammatic(t *testing.T) {
	clicksA, clicksB, clicksC := 0, 0, 0
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			HorizontalScroll().Key("h").Width(200).Height(80).Gap(10).Children(func() {
				Column().Key("a").Width(120).Height(40).OnClick(func() { clicksA++ })
				Column().Key("b").Width(120).Height(40).OnClick(func() { clicksB++ })
				Column().Key("c").Width(120).Height(40).OnClick(func() { clicksC++ })
			})
		})
	}, 300, 120)
	h := tt.FindKey("h")
	a, b := tt.FindKey("a"), tt.FindKey("b")
	if h.ScrollXOffset() != 0 || a.Bounds().X != 0 || b.Bounds().X != 130 {
		t.Fatalf("initial horizontal positions = scroll %v, A.X %v, B.X %v", h.ScrollXOffset(), a.Bounds().X, b.Bounds().X)
	}

	// Vertical wheel does not move a horizontal-only scroll container.
	tt.ScrollKey("h", 30)
	if h.ScrollXOffset() != 0 || h.ScrollOffset() != 0 {
		t.Fatalf("vertical wheel moved horizontal scroll: X=%v Y=%v", h.ScrollXOffset(), h.ScrollOffset())
	}
	if !tt.ScrollDeltaKey("h", 70, 0) {
		t.Fatal("ScrollDeltaKey returned false")
	}
	if h.ScrollXOffset() != 70 || a.Bounds().X != -70 || b.Bounds().X != 60 {
		t.Fatalf("after dx=70 scroll=%v positions A=%v B=%v", h.ScrollXOffset(), a.Bounds().X, b.Bounds().X)
	}

	scene := tt.Scene()
	cr := h.contentRect()
	clips, unclips := 0, 0
	for _, op := range scene.Ops {
		if op.Kind == OpClip {
			clips++
			if op.Rect != cr {
				t.Fatalf("horizontal scroll clip = %+v, want %+v", op.Rect, cr)
			}
		} else if op.Kind == OpUnclip {
			unclips++
		}
	}
	if clips != 1 || unclips != 1 {
		t.Fatalf("horizontal scroll clips/unclips = %d/%d", clips, unclips)
	}

	// Clipped-away part of item A does not receive clicks, while visible B does.
	tt.Click(a.Bounds().X+5, a.Bounds().Y+10)
	if clicksA != 0 {
		t.Fatalf("clipped-away item received %d clicks", clicksA)
	}
	tt.Click(b.Bounds().X+10, b.Bounds().Y+10)
	if clicksB != 1 {
		t.Fatalf("visible item B received %d clicks, want 1", clicksB)
	}

	h.ScrollToX(999)
	tt.Scene()
	if h.ScrollXOffset() != 180 || a.Bounds().X != -180 {
		t.Fatalf("ScrollToX overflow clamp = %v, A.X=%v (want 180, -180)", h.ScrollXOffset(), a.Bounds().X)
	}
	h.ScrollToX(-20)
	tt.Scene()
	if h.ScrollXOffset() != 0 || a.Bounds().X != 0 {
		t.Fatalf("ScrollToX negative clamp = %v, A.X=%v", h.ScrollXOffset(), a.Bounds().X)
	}

	// Widening the viewport shrinks the scroll range and clamps the offset down.
	h.ScrollToX(180)
	tt.Scene()
	h.Width(260)
	tt.Scene()
	if h.ScrollXOffset() != 120 {
		t.Fatalf("viewport growth clamp = %v, want 120", h.ScrollXOffset())
	}
	// Clicking B at its clamped position verifies hit testing uses new bounds.
	bNow := tt.FindKey("b")
	tt.Click(bNow.Bounds().X+10, bNow.Bounds().Y+10)
	if clicksB != 2 || clicksC != 0 {
		t.Fatalf("clicks after viewport growth = B:%d C:%d, want 2/0", clicksB, clicksC)
	}
}

func TestHorizontalScrollNestedAxisRoutingAndBoundaryBubbling(t *testing.T) {
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			HorizontalScroll().Key("outerH").Width(220).Height(120).Children(func() {
				Scroll().Key("innerV").Width(140).Height(80).Align(AlignStretch).Children(func() {
					Column().Height(60)
					Column().Height(60)
					Column().Height(60)
				})
				Column().Width(300).Height(40)
			})
		})
	}, 300, 160)
	outerH := tt.FindKey("outerH")
	innerV := tt.FindKey("innerV")
	icr := innerV.contentRect()
	px, py := icr.X+10, icr.Y+10

	tt.Engine().HandleScrollDelta(px, py, 0, 25)
	tt.Scene()
	if innerV.ScrollOffset() != 25 || outerH.ScrollXOffset() != 0 {
		t.Fatalf("vertical delta routed wrong: innerY=%v outerX=%v", innerV.ScrollOffset(), outerH.ScrollXOffset())
	}
	tt.Engine().HandleScrollDelta(px, py, 40, 0)
	tt.Scene()
	if outerH.ScrollXOffset() != 40 || innerV.ScrollOffset() != 25 {
		t.Fatalf("horizontal delta did not skip vertical inner scroll: outerX=%v innerY=%v", outerH.ScrollXOffset(), innerV.ScrollOffset())
	}

	// Nested vertical scroll at its bottom boundary lets an outer vertical
	// scroll consume further downward wheel deltas.
	tt2 := NewTester(func() {
		Column().Fill().Children(func() {
			Scroll().Key("outerV").Width(160).Height(100).Align(AlignStretch).Children(func() {
				Scroll().Key("innerAtEdge").Width(140).Height(50).Align(AlignStretch).Children(func() {
					Column().Height(40)
					Column().Height(40)
					Column().Height(40)
				})
				Column().Height(200)
			})
		})
	}, 240, 160)
	outerV := tt2.FindKey("outerV")
	innerEdge := tt2.FindKey("innerAtEdge")
	innerEdge.ScrollTo(70)
	tt2.Scene()
	if innerEdge.ScrollOffset() != 70 {
		t.Fatalf("inner setup offset = %v, want 70", innerEdge.ScrollOffset())
	}
	innerCR := innerEdge.contentRect()
	tt2.Engine().HandleScrollDelta(innerCR.X+5, innerCR.Y+5, 0, 20)
	tt2.Scene()
	if innerEdge.ScrollOffset() != 70 || outerV.ScrollOffset() != 20 {
		t.Fatalf("edge bubbling failed: innerY=%v outerY=%v, want 70/20", innerEdge.ScrollOffset(), outerV.ScrollOffset())
	}
}
