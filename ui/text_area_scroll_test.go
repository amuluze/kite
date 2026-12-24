package ui

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func multiLineText(n int, prefix string) string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = fmt.Sprintf("%s-%02d content row", prefix, i)
	}
	return strings.Join(lines, "\n")
}

func assertTextAreaCaretInViewport(t *testing.T, eng *Engine, n *Node) {
	t.Helper()
	cr := n.contentRect()
	r, ok := eng.FocusedCaretRect()
	if !ok {
		t.Fatal("FocusedCaretRect returned false for focused TextArea")
	}
	if r.X < cr.X-1e-6 || r.X > cr.X+cr.W+1e-6 || r.Y < cr.Y-1e-6 || r.Y+r.H > cr.Y+cr.H+1e-6 {
		t.Fatalf("TextArea caret rect %+v outside viewport %+v (scrollX=%v scrollY=%v)", r, cr, n.scrollX, n.scrollY)
	}
}

func TestTextAreaManualWheelScrollDoesNotSnapBackAndBubbles(t *testing.T) {
	text := NewSignal(multiLineText(30, "row"))
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Scroll().Key("outer").Width(220).Height(120).Children(func() {
				TextArea(text).Key("area").Width(200).Height(60)
				Column().Height(200)
			})
		})
	}, 300, 200)
	area := tt.FindKey("area")
	outer := tt.FindKey("outer")
	cr := area.contentRect()
	eng := tt.Engine()
	tt.ClickKey("area")
	tt.PressWithMods("Up", ModCmd) // document start, reveals top
	tt.Scene()
	if area.ScrollOffset() != 0 || area.caret != 0 {
		t.Fatalf("setup expected top scroll & caret 0: scroll=%v caret=%d", area.ScrollOffset(), area.caret)
	}

	// Programmatic ScrollTo also persists without snapback to caret.
	area.ScrollTo(40)
	tt.Scene()
	if math.Abs(area.ScrollOffset()-40) > 1e-6 {
		t.Fatalf("ScrollTo(40) did not persist on TextArea: %v", area.ScrollOffset())
	}
	tt.Press("Down")
	tt.PressWithMods("Up", ModCmd)
	tt.Scene()

	// Manual wheel down scrolls viewport without moving caret or snapping back.
	eng.HandleScrollDelta(cr.X+10, cr.Y+10, 0, 80)
	tt.Scene()
	if math.Abs(area.ScrollOffset()-80) > 1e-6 {
		t.Fatalf("manual wheel scroll snapped/clamped unexpectedly: scrollY=%v, want 80", area.ScrollOffset())
	}
	if _, caret, _, _, _ := eng.FocusedTextState(); caret != 0 {
		t.Fatalf("manual wheel moved caret to %d, want unchanged 0", caret)
	}
	// Pressing a navigation key at the top boundary re-reveals offscreen caret.
	tt.Press("Up")
	if area.ScrollOffset() != 0 {
		t.Fatalf("Up at top boundary should reveal caret and reset scroll: %v", area.ScrollOffset())
	}
	// Scroll away manually once more before edge-bubbling setup below.
	eng.HandleScrollDelta(cr.X+10, cr.Y+10, 0, 40)
	tt.Scene()

	// At inner bottom further downward wheel bubbles to outer Scroll.
	eng.HandleScrollDelta(cr.X+10, cr.Y+10, 0, 10000)
	tt.Scene()
	maxScroll := area.scrollMax
	if maxScroll <= 0 || area.ScrollOffset() != maxScroll {
		t.Fatalf("scroll-to-end clamp = %v, max=%v", area.ScrollOffset(), maxScroll)
	}
	eng.HandleScrollDelta(cr.X+10, cr.Y+10, 0, 25)
	tt.Scene()
	if area.ScrollOffset() != maxScroll || outer.ScrollOffset() <= 0 {
		t.Fatalf("edge bubbling to outer Scroll failed: innerY=%v outerY=%v", area.ScrollOffset(), outer.ScrollOffset())
	}

	// Wheel up away from bottom moves inner again.
	eng.HandleScrollDelta(cr.X+10, cr.Y+10, 0, -30)
	tt.Scene()
	if area.ScrollOffset() >= maxScroll {
		t.Fatalf("wheel up should scroll inner up from bottom: innerY=%v", area.ScrollOffset())
	}
}

func TestTextAreaHorizontalWheelOffsetClickAndPreeditCoordinates(t *testing.T) {
	longLine := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	text := NewSignal(longLine)
	tt := NewTester(func() {
		Column().Fill().Pad(10).Children(func() {
			TextArea(text).Key("area").Width(90).Height(60).NoWrap()
		})
	}, 180, 120)
	area := tt.FindKey("area")
	eng := tt.Engine()
	cr := area.contentRect()
	tt.ClickKey("area")
	tt.Press("End")
	tt.Scene()
	if area.scrollXMax <= 0 || area.scrollX <= 0 {
		t.Fatalf("End on long line should horizontally reveal caret: scrollX=%v max=%v", area.scrollX, area.scrollXMax)
	}
	assertTextAreaCaretInViewport(t, eng, area)

	textOpsBefore := sceneTextOps(tt.Scene().Ops)
	beforeX, beforeCaret := area.scrollX, area.caret
	eng.HandleScrollDelta(cr.X+5, cr.Y+5, -50, 0)
	tt.Scene()
	afterX := area.scrollX
	if beforeX < 55 || math.Abs(afterX-(beforeX-50)) > 1e-6 {
		t.Fatalf("manual horizontal wheel = %v -> %v, want -50 delta", beforeX, afterX)
	}
	if area.caret != beforeCaret {
		t.Fatalf("horizontal wheel changed caret from %d to %d", beforeCaret, area.caret)
	}
	textOpsAfter := sceneTextOps(tt.Scene().Ops)
	if len(textOpsBefore) == 0 || len(textOpsAfter) == 0 || math.Abs((textOpsAfter[0].X-textOpsBefore[0].X)-50) > 1e-6 {
		t.Fatalf("line paint X did not follow manual horizontal scroll: before=%v after=%v", textOpsBefore, textOpsAfter)
	}

	// Programmatic ScrollToX clamps and does not move/reveal caret.
	wantX := math.Min(120, area.scrollXMax)
	area.ScrollToX(wantX)
	tt.Scene()
	if math.Abs(area.ScrollXOffset()-wantX) > 1e-6 || area.caret != beforeCaret {
		t.Fatalf("ScrollToX offset/caret = %v/%d, want %v/%d", area.ScrollXOffset(), area.caret, wantX, beforeCaret)
	}
	// Clicking near visible left maps with horizontal offset and reveals caret.
	tt.Click(cr.X+8, cr.Y+cr.H/2)
	if _, caret, _, _, _ := eng.FocusedTextState(); caret <= 5 {
		t.Fatalf("click in horizontally scrolled TextArea ignored scrollX: caret=%d scrollX=%v", caret, area.ScrollXOffset())
	}
	assertTextAreaCaretInViewport(t, eng, area)

	// Programmatic ScrollTo sets vertical offset without snapping back to caret.
	area.ScrollTo(20)
	tt.Scene()
	// Single long line has scrollMaxY=0, so vertical offset clamps to 0.
	if area.ScrollOffset() != 0 {
		t.Fatalf("single-line TextArea ScrollTo should clamp to maxY=0, got %v", area.ScrollOffset())
	}

	// IME preedit on a long line keeps composed caret and highlight in viewport.
	eng.SetMarkedText("中文预编辑")
	assertTextAreaCaretInViewport(t, eng, area)
	highlightColor := area.resolvedTheme().Accent.WithAlpha(0.25)
	foundHighlight := false
	for _, op := range tt.Scene().Ops {
		if op.Kind == OpRect && op.Color == highlightColor && op.Rect.X < cr.X+cr.W && op.Rect.X+op.Rect.W > cr.X {
			foundHighlight = true
		}
	}
	if !foundHighlight {
		t.Fatal("TextArea preedit highlight rect not visible inside viewport clip")
	}
}

type fractionalLineMeasurer struct{}

func (fractionalLineMeasurer) Measure(text string, size float64, weight FontWeight) TextMetrics {
	m := (heuristicMeasurer{}).Measure(text, size, weight)
	m.Ascent, m.Descent = 10.3, 3.1 // sum 13.4; painted line pitch ceils to 14
	return m
}

func TestTextAreaFocusedCaretRectMatchesPaintedLineBaselines(t *testing.T) {
	content := multiLineText(16, "line")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextArea(NewSignal(content)).Key("area").Width(180).Height(50)
		})
	}, 220, 90)
	eng := tt.Engine()
	eng.SetTextMeasurer(fractionalLineMeasurer{})

	tt.ClickKey("area")
	tt.PressWithMods("Up", ModCmd) // line 0, scroll top
	tt.Scene()
	r0, _ := eng.FocusedCaretRect()
	op0 := sceneTextOps(tt.Scene().Ops)[0]
	delta0 := r0.Y - op0.Y

	for range 6 {
		tt.Press("Down")
	}
	tt.Scene()
	r6, _ := eng.FocusedCaretRect()
	var op6 Op
	found := false
	for _, op := range sceneTextOps(tt.Scene().Ops) {
		if op.Text == "line-06 content row" {
			op6, found = op, true
			break
		}
	}
	if !found {
		t.Fatal("line 6 text op missing from scene")
	}
	// r.Y = rowTop + 2 and op.Y (baseline) = rowTop + ascent, so their
	// difference must stay identical across scrolled lines with ceil lineH.
	if math.Abs((r6.Y-op6.Y)-delta0) > 1e-6 {
		t.Fatalf("caret-to-baseline delta drifted across lines: line0=%v line6=%v", delta0, r6.Y-op6.Y)
	}
}
