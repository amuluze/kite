package ui

import (
	"math"
	"testing"
)

func assertSelectedTabVisible(t *testing.T, e *Engine, tabs *Node) {
	t.Helper()
	cr := tabs.contentRect()
	rects := e.tabItemRects(tabs)
	r := rects[tabs.selectedIndex]
	if r.X < cr.X-0.01 || r.X+r.W > cr.X+cr.W+0.01 {
		t.Fatalf("selected tab %d rect %+v outside viewport %+v (scrollX=%v)", tabs.selectedIndex, r, cr, tabs.scrollX)
	}
}

func TestTabsOverflowWheelScrollAndClippedHit(t *testing.T) {
	labels := []string{"Alpha", "Beta", "Gamma", "Delta", "Epsilon", "Zeta", "Eta", "Theta", "Iota"}
	sel := NewSignal("Alpha")
	tt := NewTester(func() {
		Tabs(labels, sel).Key("tabs").Width(220).Pad(0)
	}, 260, 80)
	tabs := tt.FindKey("tabs")
	tt.Scene()

	maxOff := tabs.scrollXMax
	if maxOff <= 0 {
		t.Fatalf("expected overflow scrollXMax > 0, got %v", maxOff)
	}
	cr := tabs.contentRect()

	if !tt.ScrollDeltaKey("tabs", 90, 0) {
		t.Fatal("horizontal wheel over overflowing Tabs was not handled")
	}
	if math.Abs(tabs.ScrollXOffset()-90) > 1e-6 {
		t.Fatalf("after wheel dx=90 scrollX = %v, want 90", tabs.ScrollXOffset())
	}

	// Click shifted position of a tab: compute its visible rect after scroll.
	rects := tt.Engine().tabItemRects(tabs)
	// Pick a visible tab fully inside cr.
	chosen := -1
	for i, r := range rects {
		if r.X >= cr.X+2 && r.X+r.W <= cr.X+cr.W-2 {
			chosen = i
			break
		}
	}
	if chosen < 0 {
		t.Fatal("expected a fully visible tab after small scroll")
	}
	rr := rects[chosen]
	tt.Click(rr.X+rr.W/2, rr.Y+rr.H/2)
	if sel.Peek() != labels[chosen] || tabs.selectedIndex != chosen {
		t.Fatalf("click at shifted tab %d selected %q (idx %d)", chosen, sel.Peek(), tabs.selectedIndex)
	}

	// Programmatic ScrollToX clamps to scroll range at layout.
	tabs.ScrollToX(maxOff + 500)
	tt.Scene()
	if math.Abs(tabs.ScrollXOffset()-maxOff) > 1e-6 {
		t.Fatalf("ScrollToX beyond max should clamp to %v, got %v", maxOff, tabs.ScrollXOffset())
	}
	// Further positive dx at max does not change inner offset.
	tt.ScrollDeltaKey("tabs", 50, 0)
	if math.Abs(tabs.ScrollXOffset()-maxOff) > 1e-6 {
		t.Fatalf("inner scroll offset changed at boundary: %v", tabs.ScrollXOffset())
	}

	// Non-overflowing Tabs ignores horizontal wheel.
	sel2 := NewSignal("A")
	tt2 := NewTester(func() {
		Tabs([]string{"A", "B"}, sel2).Key("t2").Width(400)
	}, 440, 60)
	t2 := tt2.FindKey("t2")
	tt2.Scene()
	tt2.ScrollDeltaKey("t2", 60, 0)
	if t2.ScrollXOffset() != 0 {
		t.Fatalf("non-overflowing Tabs moved scrollX: %v", t2.ScrollXOffset())
	}
}

func TestTabsKeyboardAndSignalSelectionRevealInViewport(t *testing.T) {
	labels := []string{"One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten"}
	sel := NewSignal("One")
	tt := NewTester(func() {
		Tabs(labels, sel).Key("tabs").Width(200).Pad(0)
	}, 240, 60)
	tabs := tt.FindKey("tabs")
	tt.Scene()

	sel.Set("One")
	tt.Scene()
	tt.Press("Tab")
	if tt.FocusedKey() != "tabs" {
		t.Fatalf("expected Tabs focused via Tab, got %q", tt.FocusedKey())
	}
	tt.Press("Home")
	tt.Scene()
	if tabs.ScrollXOffset() != 0 {
		t.Fatalf("Home should reveal first tab at scrollX=0, got %v", tabs.ScrollXOffset())
	}

	// Press Right 8 times to move to Nine (index 8) — past initial viewport.
	for i := 0; i < 8; i++ {
		tt.Press("Right")
		tt.Scene()
		assertSelectedTabVisible(t, tt.Engine(), tabs)
	}
	if tabs.ScrollXOffset() <= 0 {
		t.Fatal("expected keyboard navigation to scroll Tabs horizontally")
	}

	// External signal Set to far tab also reveals it on next layout.
	sel.Set("Ten")
	tt.Scene()
	assertSelectedTabVisible(t, tt.Engine(), tabs)
}

func TestTabsHorizontalWheelBubblesToOuterHorizontalScrollAtBoundary(t *testing.T) {
	labels := []string{"Tab A long", "Tab B long", "Tab C long", "Tab D long"}
	sel := NewSignal(labels[0])
	tt := NewTester(func() {
		HorizontalScroll().Key("outer").Width(300).Height(80).Children(func() {
			Row().Gap(20).Children(func() {
				Tabs(labels, sel).Key("inner").Width(180)
				Spacer().Width(300).Height(20)
			})
		})
	}, 360, 120)
	inner := tt.FindKey("inner")
	outer := tt.FindKey("outer")
	tt.Scene()

	// Inner already at max -> horizontal wheel must bubble to outer HorizontalScroll.
	inner.ScrollToX(100000)
	tt.Scene()
	if inner.scrollXMax <= 0 {
		t.Fatal("expected inner Tabs to have horizontal overflow")
	}
	ib := inner.Bounds()
	eng := tt.Engine()
	eng.HandleScrollDelta(ib.X+20, ib.Y+ib.H/2, 60, 0)
	tt.Scene()
	if outer.ScrollXOffset() <= 0 {
		t.Fatalf("expected outer HorizontalScroll to scroll after inner Tabs hit boundary, outer=%v", outer.ScrollXOffset())
	}
}
