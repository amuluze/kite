//go:build darwin && !ios

package macos

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

func clearTestBitmap(t *testing.T, ctx uintptr, w, h int) {
	t.Helper()
	load()
	var clearRect func(ctx uintptr, r NSRect)
	purego.RegisterLibFunc(&clearRect, libCG, "CGContextClearRect")
	clearRect(ctx, NSRect{Size: NSSize{Width: float64(w), Height: float64(h)}})
}

func countBitmapDiff(a, b []byte) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	diffs := 0
	for i := 0; i+3 < n; i += 4 {
		if a[i] != b[i] || a[i+1] != b[i+1] || a[i+2] != b[i+2] || a[i+3] != b[i+3] {
			diffs++
		}
	}
	return diffs
}

func TestDamageSpanTableBalanced(t *testing.T) {
	scene := ui.Scene{
		Ops: []ui.Op{
			{Kind: ui.OpRect, Rect: ui.Rect{X: 0, Y: 0, W: 300, H: 200}, Color: ui.Color{A: 1}},
			{Kind: ui.OpClip, Rect: ui.Rect{X: 10, Y: 10, W: 60, H: 50}},
			{Kind: ui.OpRect, Rect: ui.Rect{X: 12, Y: 12, W: 20, H: 20}, Color: ui.Color{R: 1, A: 1}},
			{Kind: ui.OpUnclip},
			{Kind: ui.OpPushLayer, Value: 0.5},
			{Kind: ui.OpRect, Rect: ui.Rect{X: 200, Y: 100, W: 30, H: 30}, Color: ui.Color{G: 1, A: 1}},
			{Kind: ui.OpPopLayer},
		},
	}
	tbl, ok := buildSceneSpanTable(scene, 300, 200)
	if !ok {
		t.Fatal("expected balanced scene")
	}
	// Clip block starts at 1 and must end at pop index 3; layer block 4..6.
	if tbl.end[1] != 3 || !tbl.skipOK[1] {
		t.Fatalf("clip block span mismatch: end=%d skipOK=%v", tbl.end[1], tbl.skipOK[1])
	}
	if tbl.end[4] != 6 || !tbl.skipOK[4] {
		t.Fatalf("layer block span mismatch: end=%d skipOK=%v", tbl.end[4], tbl.skipOK[4])
	}
	// Pop ops must never be skipped in place.
	if tbl.skipOK[3] || tbl.skipOK[6] {
		t.Fatal("pop ops must have skipOK=false")
	}
	// Bounds of layer block must cover child rect (200..230, 100..130).
	if !paintRectsIntersect(tbl.bounds[4], ui.Rect{X: 205, Y: 105, W: 10, H: 10}) {
		t.Fatalf("layer bounds %v do not contain child rect", tbl.bounds[4])
	}
}

func TestRetainedPainterGroupOpacityDiff(t *testing.T) {
	loadRetainedFuncs()
	dst := newNativeBitmap(t, 200, 120)
	defer dst.release()
	ref := newNativeBitmap(t, 200, 120)
	defer ref.release()
	rp := newRetainedPainter()
	defer rp.Close()

	vals := []float64{1, 0.5, 0.8, 0.2}
	for step, v := range vals {
		scene := ui.Scene{
			Ops: []ui.Op{
				{Kind: ui.OpRect, Rect: ui.Rect{X: 0, Y: 0, W: 200, H: 120}, Color: ui.Hex("#182030")},
				{Kind: ui.OpPushLayer, Value: v},
				{Kind: ui.OpRect, Rect: ui.Rect{X: 30, Y: 20, W: 80, H: 50}, Radius: 6, Color: ui.Hex("#4060C0")},
				{Kind: ui.OpPopLayer},
				{Kind: ui.OpRect, Rect: ui.Rect{X: 130, Y: 30, W: 40, H: 40}, Color: ui.Hex("#D04040")},
			},
		}
		rp.Paint(dst.ctx, 200, 120, 1, scene)
		clearTestBitmap(t, ref.ctx, 200, 120)
		PaintScene(ref.ctx, 200, 120, scene)
		if d := countBitmapDiff(dst.pixels, ref.pixels); d != 0 {
			t.Fatalf("group opacity step %d: %d differing pixels", step, d)
		}
	}
}

func TestRetainedPainterMatchesFullRedrawAndSkips(t *testing.T) {
	loadRetainedFuncs()
	const w, h, scale = 320.0, 200.0, 2.0
	pw, ph := int(w*scale), int(h*scale)
	dst := newNativeBitmap(t, pw, ph)
	defer dst.release()
	ref := newNativeBitmap(t, pw, ph)
	defer ref.release()
	// Match NSView drawRect CGContext: user space is logical points, CTM scaled by backing scale.
	cgScaleCTM(dst.ctx, scale, scale)
	cgScaleCTM(ref.ctx, scale, scale)

	bg := ui.NewSignal(ui.Color{R: 0.12, G: 0.12, B: 0.16, A: 1})
	label := ui.NewSignal("Alpha")
	showExtra := ui.NewSignal(false)
	cardColor := ui.NewSignal(ui.Color{R: 0.2, G: 0.3, B: 0.5, A: 1})
	eng := ui.NewEngine(func() {
		ui.Column().Fill().Background(bg).Pad(20).Gap(14).Children(func() {
			ui.Text(label).FontSize(20).Key("label")
			ui.Row().Gap(12).Children(func() {
				ui.PrimaryButton("Increment").Width(120).Height(36).Key("btn")
				ui.Button("Cancel").Width(90).Height(36)
			})
			ui.Column().Width(140).Height(50).Background(cardColor).Radius(10)
			ui.Show(showExtra, func() {
				ui.Column().Width(200).Height(30).Background(ui.ThemeAccent)
			})
		})
	}, w, h)
	eng.SetTextMeasurer(TextMeasurer{})
	defer eng.Close()

	rp := newRetainedPainter()
	defer rp.Close()

	assertMatch := func(step int) {
		t.Helper()
		clearTestBitmap(t, ref.ctx, pw, ph)
		PaintScene(ref.ctx, w, h, eng.Scene(w, h, scale))
		diffs := countBitmapDiff(dst.pixels, ref.pixels)
		if diffs != 0 {
			t.Fatalf("step %d: retained output differs from full redraw at %d pixels", step, diffs)
		}
	}

	// Frame 0: initial full paint into fresh retained target bitmap.
	rp.Paint(dst.ctx, w, h, scale, eng.Scene(w, h, scale))
	assertMatch(0)
	if !rp.lastFullRedraw {
		t.Fatal("first frame must be full redraw")
	}

	// Unchanged repeat frame (exposure): zero replayed ops into backing.
	repScene := eng.Scene(w, h, scale)
	rp.Paint(dst.ctx, w, h, scale, repScene)
	if rp.lastDrawnOps != 0 {
		t.Fatalf("expected 0 replayed ops on unchanged frame, got %d", rp.lastDrawnOps)
	}
	assertMatch(1)

	// Single label text change in upper-left region -> partial draw, pixel exact.
	label.Set("Beta")
	rp.Paint(dst.ctx, w, h, scale, eng.Scene(w, h, scale))
	if rp.lastFullRedraw {
		t.Fatal("expected partial redraw for single leaf text change")
	}
	if rp.lastDrawnOps >= len(eng.Scene(w, h, scale).Ops)/2 {
		t.Fatalf("expected fewer than half ops replayed for single label change, got %d of %d", rp.lastDrawnOps, len(eng.Scene(w, h, scale).Ops))
	}
	assertMatch(2)

	// Mid-card color change -> partial draw, pixel exact.
	cardColor.Set(ui.Color{R: 0.7, G: 0.2, B: 0.3, A: 1})
	rp.Paint(dst.ctx, w, h, scale, eng.Scene(w, h, scale))
	if rp.lastFullRedraw {
		t.Fatal("expected partial redraw for card color change")
	}
	assertMatch(3)

	// Random structural & style mutations including Show toggles, colors, alpha overlays.
	rng := rand.New(rand.NewPCG(1, 42))
	for step := 4; step < 60; step++ {
		switch rng.IntN(4) {
		case 0:
			label.Set([]string{"Alpha", "Gamma-Long-Text", "短いラベル", "🚀 Emoji"}[rng.IntN(4)])
		case 1:
			cardColor.Set(ui.Color{R: rng.Float64(), G: rng.Float64(), B: rng.Float64(), A: 1})
		case 2:
			showExtra.Set(!showExtra.Peek())
		case 3:
			bg.Set(ui.Color{R: 0.08 + rng.Float64()*0.2, G: 0.08 + rng.Float64()*0.2, B: 0.15, A: 1})
		}
		rp.Paint(dst.ctx, w, h, scale, eng.Scene(w, h, scale))
		assertMatch(step)
	}

	// Resize triggers fresh full paint into resized backing.
	w2, h2 := 280.0, 160.0
	dst2 := newNativeBitmap(t, int(w2*scale), int(h2*scale))
	defer dst2.release()
	ref2 := newNativeBitmap(t, int(w2*scale), int(h2*scale))
	defer ref2.release()
	cgScaleCTM(dst2.ctx, scale, scale)
	cgScaleCTM(ref2.ctx, scale, scale)
	rp.Paint(dst2.ctx, w2, h2, scale, eng.Scene(w2, h2, scale))
	clearTestBitmap(t, ref2.ctx, int(w2*scale), int(h2*scale))
	PaintScene(ref2.ctx, w2, h2, eng.Scene(w2, h2, scale))
	if d := countBitmapDiff(dst2.pixels, ref2.pixels); d != 0 {
		t.Fatalf("after resize pixel mismatch: %d pixels", d)
	}

	// Idempotent Close and post-Close fallback safety.
	rp.Close()
	rp.Close()
	if rp.bmpCtx != 0 {
		t.Fatal("Close did not clear backing context")
	}
	clearTestBitmap(t, dst.ctx, pw, ph)
	rp.Paint(dst.ctx, w, h, scale, eng.Scene(w, h, scale))
	clearTestBitmap(t, ref.ctx, pw, ph)
	PaintScene(ref.ctx, w, h, eng.Scene(w, h, scale))
	if d := countBitmapDiff(dst.pixels, ref.pixels); d != 0 {
		t.Fatalf("post-Close fallback paint differs: %d pixels", d)
	}
}

func TestRetainedPainterOnNativeWindow(t *testing.T) {
	runMainThreadUnitChild(t, "retained-window-paint")
}

// checkRetainedWindowPaint runs on the initial main OS thread under TestMain.
func checkRetainedWindowPaint(a *App) error {
	loadRetainedFuncs()
	label := ui.NewSignal("Row 3")
	eng := ui.NewEngine(func() {
		ui.Column().Fill().Background(ui.Hex("#1C1E26")).Pad(14).Gap(4).Children(func() {
			for r := range 100 {
				txt := label
				if r != 3 {
					txt = ui.NewSignal(fmt.Sprintf("Static row %d with label text", r))
				}
				ui.Row().Height(16).Children(func() { ui.Text(txt).FontSize(12) })
			}
		})
	}, 420, 360)
	eng.SetTextMeasurer(TextMeasurer{})
	defer eng.Close()

	w, err := a.NewWindow(WindowOptions{Title: "Kite Retained Painter Smoke", Width: 420, Height: 360}, Callbacks{})
	if err != nil {
		return fmt.Errorf("NewWindow: %w", err)
	}
	defer func() {
		if !w.Closed() {
			w.Close()
		}
	}()

	var dateSinceFn func(cls id, s objc.SEL, interval float64) id
	purego.RegisterFunc(&dateSinceFn, msgSendAddr)
	mainLoop := send(class("NSRunLoop"), "mainRunLoop")
	pump := func(seconds float64) {
		d := dateSinceFn(class("NSDate"), sel("dateWithTimeIntervalSinceNow:"), seconds)
		send(mainLoop, "runUntilDate:", uintptr(d))
	}

	st := lookupView(w.view)
	st.callbacks.OnPaint = func(ctx uintptr, cw, ch, scale float64) {
		w.PaintScene(ctx, cw, ch, scale, eng.Scene(cw, ch, scale))
	}
	eng.SetInvalidator(w.Invalidate)
	w.Show()
	pump(0.15)

	totalOps := len(eng.Scene(420, 360, 2).Ops)
	if totalOps < minOpsForRetainedWindow {
		return fmt.Errorf("expected scene to exceed retained threshold, ops=%d", totalOps)
	}

	label.Set("Row 3 updated dynamically")
	send(w.view, "setNeedsDisplay:", 1)
	send(w.view, "display")
	pump(0.05)
	if w.painter == nil {
		return fmt.Errorf("native window painter was not created")
	}
	if w.painter.partialFrames < 1 || w.painter.lastPartialDrawOps <= 0 || w.painter.lastPartialDrawOps >= totalOps/2 {
		return fmt.Errorf("native window did not run partial redraw as expected: partialFrames=%d lastPartialDrawOps=%d totalOps=%d",
			w.painter.partialFrames, w.painter.lastPartialDrawOps, totalOps)
	}
	// Close must release painter backing and be idempotent.
	p := w.painter
	w.Close()
	pump(0.05)
	p.Close()
	if p.bmpCtx != 0 {
		return fmt.Errorf("painter backing context leaked after Close")
	}
	return nil
}
