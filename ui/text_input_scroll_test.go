package ui

import (
	"math"
	"strings"
	"testing"
)

func findClipRange(ops []Op, cr Rect) (int, int) {
	clipIdx := -1
	for i, op := range ops {
		if op.Kind == OpClip && op.Rect == cr {
			clipIdx = i
			break
		}
	}
	if clipIdx < 0 {
		return -1, -1
	}
	depth := 0
	for i := clipIdx; i < len(ops); i++ {
		switch ops[i].Kind {
		case OpClip:
			depth++
		case OpUnclip:
			depth--
			if depth == 0 {
				return clipIdx, i
			}
		}
	}
	return clipIdx, -1
}

func assertCaretInViewport(t *testing.T, eng *Engine, n *Node) {
	t.Helper()
	cr := n.contentRect()
	r, ok := eng.FocusedCaretRect()
	if !ok {
		t.Fatal("FocusedCaretRect returned false for focused input")
	}
	if math.Abs(r.Y-cr.Y) > 1e-6 || math.Abs(r.H-cr.H) > 1e-6 {
		t.Fatalf("caret Y/H = %v/%v, want content %v/%v", r.Y, r.H, cr.Y, cr.H)
	}
	if r.X < cr.X-1e-6 || r.X > cr.X+cr.W+1e-6 {
		t.Fatalf("caret X = %v outside viewport [%v, %v] (scrollX=%v)", r.X, cr.X, cr.X+cr.W, n.scrollX)
	}
}

func TestTextInputHorizontalScrollAndClipping(t *testing.T) {
	longText := "0123456789abcdefghijklmnopqrstuvwxyz"
	text := NewSignal(longText)
	tt := NewTester(func() {
		Column().Fill().Pad(10).Children(func() {
			TextInput(text).Key("in").Width(120).Height(36)
		})
	}, 200, 80)
	eng := tt.Engine()
	in := tt.FindKey("in")
	if !tt.ClickKey("in") {
		t.Fatal("ClickKey failed")
	}
	tt.Press("End")
	tt.Scene()
	cr := in.contentRect()
	if in.scrollX <= 0 {
		t.Fatalf("long text at End did not scroll horizontally: scrollX=%v", in.scrollX)
	}
	assertCaretInViewport(t, eng, in)

	ops := tt.Scene().Ops
	lo, hi := findClipRange(ops, cr)
	if lo < 0 || hi < 0 {
		t.Fatalf("missing balanced OpClip/OpUnclip for input rect %+v", cr)
	}
	shiftedText, caretInClip := false, false
	for _, op := range ops[lo+1 : hi] {
		if op.Kind == OpText && op.Text == longText && op.X < cr.X {
			shiftedText = true
		}
		if op.Kind == OpLine && op.X == op.X2 && op.X >= cr.X-1e-6 && op.X <= cr.X+cr.W+1e-6 {
			caretInClip = true
		}
	}
	if !shiftedText || !caretInClip {
		t.Fatalf("expected shifted text and visible clipped caret (text=%v caret=%v)", shiftedText, caretInClip)
	}

	tt.Press("Home")
	if in.scrollX != 0 {
		t.Fatalf("Home did not reset horizontal scroll: %v", in.scrollX)
	}
	assertCaretInViewport(t, eng, in)

	tt.Press("End")
	tt.Scene()
	if in.scrollX <= 0 {
		t.Fatal("End did not restore horizontal scroll")
	}
	// A click near the left of the scrolled viewport maps with the offset and
	// does not jump back to the beginning of the text.
	tt.Click(cr.X+12, cr.Y+cr.H/2)
	if in.caret <= 3 || in.scrollX <= 0 {
		t.Fatalf("click in scrolled viewport jumped toward start: caret=%d scrollX=%v", in.caret, in.scrollX)
	}
	assertCaretInViewport(t, eng, in)

	// Losing focus resets to the start, keeping the full text clipped cleanly.
	tt.Press("Escape")
	if in.scrollX != 0 {
		t.Fatalf("blur scrollX = %v, want 0", in.scrollX)
	}
	unfocusedOps := tt.Scene().Ops
	uLo, uHi := findClipRange(unfocusedOps, cr)
	if uLo < 0 || uHi < 0 {
		t.Fatal("unfocused TextInput is not clipped")
	}
	foundTextAtStart := false
	for _, op := range unfocusedOps[uLo+1 : uHi] {
		if op.Kind == OpText && op.Text == longText && math.Abs(op.X-cr.X) < 1e-6 {
			foundTextAtStart = true
		}
	}
	if !foundTextAtStart {
		t.Fatal("unfocused TextInput text was not drawn from content start")
	}
}

func TestTextInputResizeShortenAndIMEPreeditScroll(t *testing.T) {
	longText := strings.Repeat("abcdefgh", 16)
	text := NewSignal(longText)
	tt := NewTester(func() {
		Column().Fill().Pad(8).Children(func() {
			TextInput(text).Key("in").FillWidth().Height(36)
		})
	}, 320, 80)
	eng := tt.Engine()
	in := tt.FindKey("in")
	tt.ClickKey("in")
	tt.Press("End")
	tt.Scene()
	initialScroll := in.scrollX
	if initialScroll <= 0 {
		t.Fatalf("expected initial overflow scroll, got %v", initialScroll)
	}
	tt.Resize(180, 80)
	if in.scrollX <= initialScroll {
		t.Fatalf("narrower viewport did not increase scroll: before=%v after=%v", initialScroll, in.scrollX)
	}
	assertCaretInViewport(t, eng, in)
	beforeIME := in.scrollX
	eng.SetMarkedText("中文输入法预编辑")
	assertCaretInViewport(t, eng, in)
	if in.scrollX <= beforeIME {
		t.Fatalf("IME preedit did not extend scroll: before=%v after=%v", beforeIME, in.scrollX)
	}
	// Preedit underline is painted inside the same clip as the text.
	ops := tt.Scene().Ops
	icr := in.contentRect()
	lo, hi := findClipRange(ops, icr)
	if lo < 0 || hi < 0 {
		t.Fatal("IME scene missing TextInput clip")
	}
	underline := false
	for _, op := range ops[lo+1 : hi] {
		if op.Kind == OpLine && op.X2 > op.X && op.X < icr.X+icr.W && op.X2 > icr.X {
			underline = true
		}
	}
	if !underline {
		t.Fatal("IME preedit underline missing inside TextInput clip")
	}

	eng.UnmarkText()
	if text.Peek() != longText || in.marked != "" {
		t.Fatalf("UnmarkText changed value/preedit: %q / %q", text.Peek(), in.marked)
	}
	assertCaretInViewport(t, eng, in)

	text.Set("short")
	tt.Scene()
	if in.scrollX != 0 {
		t.Fatalf("short external value did not clamp scroll to zero: %v", in.scrollX)
	}
	assertCaretInViewport(t, eng, in)
}
