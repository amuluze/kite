package ui

import (
	"math"
	"strings"
	"testing"
)

func sceneTextOps(ops []Op) []Op {
	var out []Op
	for _, op := range ops {
		if op.Kind == OpText {
			out = append(out, op)
		}
	}
	return out
}

func TestWrapMaxLinesEllipsisAndReset(t *testing.T) {
	text := NewSignal("alpha beta gamma delta epsilon zeta eta theta")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Wrap(text).Key("w").Width(90).MaxLines(2)
		})
	}, 200, 160)
	w := tt.FindKey("w")
	cr := w.contentRect()
	m := tt.e.measureText("x", w.st.FontSize, w.st.FontWeight)
	lineH := math.Ceil(m.Ascent + m.Descent)

	ops := tt.Scene().Ops
	texts := sceneTextOps(ops)
	if len(texts) != 2 {
		t.Fatalf("MaxLines(2) painted %d text lines, want 2: %+v", len(texts), texts)
	}
	if !strings.HasSuffix(texts[1].Text, "…") {
		t.Fatalf("second visible line lacks ellipsis: %q", texts[1].Text)
	}
	if tw := tt.e.measureText(texts[1].Text, w.st.FontSize, w.st.FontWeight).Width; tw > cr.W+1e-6 {
		t.Fatalf("ellipsized line width %v exceeds content width %v", tw, cr.W)
	}
	if math.Abs(w.Bounds().H-2*lineH) > 1e-6 {
		t.Fatalf("MaxLines(2) natural height = %v, want %v", w.Bounds().H, 2*lineH)
	}
	clips, unclips := 0, 0
	for _, op := range ops {
		if op.Kind == OpClip {
			clips++
			if op.Rect != cr {
				t.Fatalf("Wrap clip rect = %+v, want %+v", op.Rect, cr)
			}
		} else if op.Kind == OpUnclip {
			unclips++
		}
	}
	if clips != 1 || unclips != 1 {
		t.Fatalf("MaxLines Wrap clips/unclips = %d/%d", clips, unclips)
	}

	// ellipsis=false truncates lines without appending the marker.
	w.MaxLines(2, false)
	texts = sceneTextOps(tt.Scene().Ops)
	if len(texts) != 2 || strings.HasSuffix(texts[1].Text, "…") {
		t.Fatalf("MaxLines(2, false) lines = %+v", texts)
	}

	// Zero removes the cap and restores natural multi-line height.
	limitedH := w.Bounds().H
	w.MaxLines(0)
	ops = tt.Scene().Ops
	texts = sceneTextOps(ops)
	wantLines := tt.e.wrapText(text.Peek(), w.st.FontSize, w.st.FontWeight, cr.W)
	if len(texts) != len(wantLines) || len(texts) <= 2 || w.Bounds().H <= limitedH {
		t.Fatalf("MaxLines(0) did not restore full wrap: ops=%d want=%d H=%v", len(texts), len(wantLines), w.Bounds().H)
	}

	// Content shorter than the limit never gets an unnecessary ellipsis.
	w.MaxLines(3)
	text.Set("hi")
	texts = sceneTextOps(tt.Scene().Ops)
	if len(texts) != 1 || texts[0].Text != "hi" {
		t.Fatalf("short text under line limit = %+v, want single 'hi'", texts)
	}
}

func TestTextMaxLinesSingleLineEllipsisClippingAndReactiveText(t *testing.T) {
	long := "A very long single line title that overflows its field"
	text := NewSignal(long)
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Text(text).Key("t").Width(80).TextAlign(TextEnd).MaxLines(5)
		})
	}, 200, 80)
	n := tt.FindKey("t")
	cr := n.contentRect()
	ops := tt.Scene().Ops
	texts := sceneTextOps(ops)
	if len(texts) != 1 || !strings.HasSuffix(texts[0].Text, "…") {
		t.Fatalf("Text MaxLines(1) output = %+v, want one ellipsized line", texts)
	}
	if texts[0].X < cr.X-1e-6 || texts[0].X+tt.e.measureText(texts[0].Text, n.st.FontSize, n.st.FontWeight).Width > cr.X+cr.W+1e-6 {
		t.Fatalf("TextEnd ellipsized op outside content rect: op=%+v cr=%+v", texts[0], cr)
	}
	if n.text != long {
		t.Fatal("ellipsis rendering mutated underlying text")
	}
	clips, unclips := 0, 0
	for _, op := range ops {
		if op.Kind == OpClip {
			clips++
		} else if op.Kind == OpUnclip {
			unclips++
		}
	}
	if clips != 1 || unclips != 1 {
		t.Fatalf("MaxLines Text clips/unclips = %d/%d", clips, unclips)
	}

	// Reactive change to short text removes ellipsis; false uses hard clip.
	text.Set("short")
	if got := sceneTextOps(tt.Scene().Ops); len(got) != 1 || got[0].Text != "short" {
		t.Fatalf("short reactive Text = %+v", got)
	}
	text.Set(long)
	n.MaxLines(1, false)
	if got := sceneTextOps(tt.Scene().Ops); len(got) != 1 || got[0].Text != long {
		t.Fatalf("ellipsis=false Text should draw hard-clipped original text, got %+v", got)
	}

	// Width narrower than "…" emits no overflow text and stays clip-balanced.
	n.MaxLines(1, true)
	n.Width(2).Pad(0)
	ops = tt.Scene().Ops
	if got := sceneTextOps(ops); len(got) != 0 {
		t.Fatalf("width smaller than ellipsis should not emit text, got %+v", got)
	}
	clips, unclips = 0, 0
	for _, op := range ops {
		if op.Kind == OpClip {
			clips++
		} else if op.Kind == OpUnclip {
			unclips++
		}
	}
	if clips != 1 || unclips != 1 {
		t.Fatalf("narrow Text clips/unclips = %d/%d", clips, unclips)
	}
}
