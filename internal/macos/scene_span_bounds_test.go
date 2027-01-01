//go:build darwin && !ios

package macos

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

func resetTextSpanBoundsCache() {
	textSpanBoundsCache.mu.Lock()
	clear(textSpanBoundsCache.m)
	textSpanBoundsCache.mu.Unlock()
}

// Paint-bounds cache entries must be position independent: the same glyph
// sequence occurs many times in a window at different absolute positions.
func TestLeafTextPaintBoundsTrackPosition(t *testing.T) {
	load()
	resetTextSpanBoundsCache()
	a := ui.Op{Kind: ui.OpText, X: 10, Y: 20, Text: "bash", FontSize: 12}
	b := ui.Op{Kind: ui.OpText, X: 210, Y: 120, Text: "bash", FontSize: 12}
	ba, ok := leafOpPaintBounds(a, ui.Scene{})
	if !ok {
		t.Fatal("text bounds missing for first op")
	}
	bb, ok := leafOpPaintBounds(b, ui.Scene{})
	if !ok {
		t.Fatal("text bounds missing for second op")
	}
	if math.Abs((bb.X-ba.X)-200) > 0.01 || math.Abs((bb.Y-ba.Y)-100) > 0.01 {
		t.Fatalf("same text at different positions shared bounds: a=%+v b=%+v", ba, bb)
	}
}

// A partial repaint whose old/new strings also appear elsewhere must still
// include the changed op's own rectangle in the damage rect; otherwise the
// changed text is clipped out or stale pixels survive after text replacement.
func TestRetainedPainterDuplicateTextPartialDamagePixelExact(t *testing.T) {
	loadRetainedFuncs()
	resetTextSpanBoundsCache()
	const w, h = 320.0, 240.0
	dst := newNativeBitmap(t, int(w), int(h))
	defer dst.release()
	ref := newNativeBitmap(t, int(w), int(h))
	defer ref.release()
	rp := newRetainedPainter()
	defer rp.Close()

	bg := ui.Color{R: 0.1, G: 0.1, B: 0.12, A: 1}
	fg := ui.Color{R: 1, G: 1, B: 1, A: 1}
	scene0 := ui.Scene{Ops: []ui.Op{
		{Kind: ui.OpRect, Rect: ui.Rect{X: 0, Y: 0, W: w, H: h}, Color: bg},
		{Kind: ui.OpText, X: 20, Y: 40, Text: "Same", FontSize: 14, Color: fg},
		{Kind: ui.OpText, X: 120, Y: 190, Text: "Same", FontSize: 14, Color: fg},
		{Kind: ui.OpText, X: 230, Y: 40, Text: "Other", FontSize: 14, Color: fg},
	}}
	// Earlier partial frames populate the bounds cache for the repeated texts.
	for _, idx := range []int{1, 3} {
		if _, ok := leafOpPaintBounds(scene0.Ops[idx], scene0); !ok {
			t.Fatalf("bounds missing for op %d", idx)
		}
	}

	rp.Paint(dst.ctx, w, h, 1, scene0)
	if !rp.lastFullRedraw {
		t.Fatal("first frame must be full redraw")
	}
	scene1 := scene0
	scene1.Ops = append([]ui.Op(nil), scene0.Ops...)
	scene1.Ops[2].Text = "Other"
	rp.Paint(dst.ctx, w, h, 1, scene1)
	if rp.lastFullRedraw {
		t.Fatal("expected partial redraw for single in-place text replacement")
	}

	clearTestBitmap(t, ref.ctx, int(w), int(h))
	PaintScene(ref.ctx, w, h, scene1)
	if d := countBitmapDiff(dst.pixels, ref.pixels); d != 0 {
		t.Fatalf("partial repaint differs from full redraw at %d pixels", d)
	}
}
