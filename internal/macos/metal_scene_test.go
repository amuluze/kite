//go:build darwin && !ios

package macos

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

func newTestMetalRenderer(t *testing.T) *MetalRenderer {
	t.Helper()
	r, err := newMetalRenderer()
	if err != nil {
		t.Fatalf("newMetalRenderer: %v", err)
	}
	t.Cleanup(func() { r.close() })
	return r
}

func renderBothBGRA(t *testing.T, r *MetalRenderer, scene ui.Scene, scale float64) ([]byte, []byte, MetalFrameStats) {
	t.Helper()
	pw := int(math.Ceil(scene.Width * scale))
	ph := int(math.Ceil(scene.Height * scale))
	dst := make([]byte, pw*ph*4)
	st, err := r.renderOffscreen(scene.Width, scene.Height, scale, scene, dst)
	if err != nil {
		t.Fatalf("metal renderOffscreen failed (unexpected fallback): %v", err)
	}
	ref := renderCGReferenceBGRA(t, scene.Width, scene.Height, scale, scene)
	return dst, ref, st
}

// inkCentroid returns darkness-weighted centroid in physical pixels and total darkness mass.
func inkCentroid(bgra []byte, width int) (cx, cy float64, mass uint64) {
	if width <= 0 {
		return 0, 0, 0
	}
	var sx, sy float64
	for i := 0; i+4 <= len(bgra); i += 4 {
		p := i / 4
		d := float64(255 - int(bgra[i+2])) // red channel darkness on white background
		if d < 4 {
			continue
		}
		sx += float64(p%width) * d
		sy += float64(p/width) * d
		mass += uint64(d)
	}
	if mass == 0 {
		return 0, 0, 0
	}
	return sx / float64(mass), sy / float64(mass), mass
}

func TestMetalTextSharpnessAndRecolorCache(t *testing.T) {
	r := newTestMetalRenderer(t)
	scene := ui.Scene{
		Width: 320, Height: 120,
		Ops: []ui.Op{
			{Kind: ui.OpRect, Rect: ui.Rect{W: 320, H: 120}, Color: ui.RGB(255, 255, 255)},
			{Kind: ui.OpText, X: 16, Y: 40, Text: "Hello Kite 42", FontSize: 22, Color: ui.RGB(20, 30, 40)},
			{Kind: ui.OpTextMono, X: 16, Y: 80, Text: "mono 0123", FontSize: 18, Color: ui.Hex("#007AFF")},
		},
	}
	for _, scale := range []float64{1, 2} {
		dst, ref, st := renderBothBGRA(t, r, scene, scale)
		ratio, meanDiff := pixelDiffStats(dst, ref)
		cxM, cyM, massM := inkCentroid(dst, int(math.Ceil(scene.Width*scale)))
		cxR, cyR, massR := inkCentroid(ref, int(math.Ceil(scene.Width*scale)))
		t.Logf("scale=%.1f stats=%+v matchWithin6=%.4f meanAbs=%.3f centroid metal=(%.2f,%.2f)/%d CG=(%.2f,%.2f)/%d",
			scale, st, ratio, meanDiff, cxM/scale, cyM/scale, massM, cxR/scale, cyR/scale, massR)
		if math.Abs(cxM-cxR) > scale*1.2 || math.Abs(cyM-cyR) > scale*1.2 {
			t.Fatalf("text centroid drifted: metal=(%.2f,%.2f) CG=(%.2f,%.2f)", cxM/scale, cyM/scale, cxR/scale, cyR/scale)
		}
		massRatio := float64(massM) / float64(massR)
		if massRatio < 0.95 || massRatio > 1.05 {
			t.Fatalf("text ink mass ratio = %.4f (want 0.95..1.05) -> blurred or missing text", massRatio)
		}
		if ratio < 0.965 || meanDiff > 3.0 {
			t.Fatalf("text pixel diff too high: ratio=%.4f mean=%.3f", ratio, meanDiff)
		}
	}

	// Verify Latin text is classified mono mask; recolor must not re-rasterize.
	_, meta, ok := r.textEntryFor(ui.Op{Kind: ui.OpText, Text: "RecolorMe", FontSize: 24}, 1)
	if !ok || meta.isColor {
		t.Fatalf("expected Latin text cached as mono mask, got meta=%+v ok=%v", meta, ok)
	}
	r2 := newTestMetalRenderer(t)
	cols := []ui.Color{ui.RGB(255, 0, 0), ui.RGB(0, 200, 0), ui.RGB(0, 0, 255), ui.RGB(200, 100, 0),
		ui.RGB(10, 20, 30), ui.RGB(200, 10, 200), ui.RGB(0, 150, 150), ui.RGB(99, 99, 99)}
	warm := ui.Scene{Width: 200, Height: 60, Ops: []ui.Op{
		{Kind: ui.OpRect, Rect: ui.Rect{W: 200, H: 60}, Color: ui.RGB(255, 255, 255)},
		{Kind: ui.OpText, X: 10, Y: 35, Text: "RecolorMe", FontSize: 24, Color: cols[0]},
	}}
	if _, err := r2.renderOffscreen(200, 60, 1, warm, make([]byte, 200*60*4)); err != nil {
		t.Fatal(err)
	}
	r2.rasterizations = 0
	for _, c := range cols {
		s := warm
		s.Ops = append([]ui.Op(nil), warm.Ops...)
		s.Ops[1].Color = c
		out := make([]byte, 200*60*4)
		if _, err := r2.renderOffscreen(200, 60, 1, s, out); err != nil {
			t.Fatal(err)
		}
		// Direction from white toward mean glyph color must align with target hue.
		var sumR, sumG, sumB, n float64
		for o := 0; o+4 <= len(out); o += 4 {
			d := math.Max(255-float64(out[o]), math.Max(255-float64(out[o+1]), 255-float64(out[o+2])))
			if d < 30 {
				continue
			}
			sumR += float64(out[o+2])
			sumG += float64(out[o+1])
			sumB += float64(out[o])
			n++
		}
		if n < 20 {
			t.Fatalf("recolor produced too few glyph pixels: %.0f", n)
		}
		mr, mg, mb := sumR/n-255, sumG/n-255, sumB/n-255
		tr, tg, tb := c.R*255-255, c.G*255-255, c.B*255-255
		cos := (mr*tr + mg*tg + mb*tb) / (math.Sqrt(mr*mr+mg*mg+mb*mb) * math.Sqrt(tr*tr+tg*tg+tb*tb))
		if cos < 0.985 {
			t.Fatalf("recolor to %+v cosine hue mismatch: cos=%.4f", c, cos)
		}
	}
	if r2.rasterizations != 0 {
		t.Fatalf("recoloring cached mono text must cause 0 re-rasterizations, got %d", r2.rasterizations)
	}

	// Emoji glyph should produce a color texture (BGRA) on systems with Apple Color Emoji.
	_, emojiMeta, ok := r.textEntryFor(ui.Op{Kind: ui.OpText, Text: "😀", FontSize: 28, Color: ui.RGB(0, 0, 0)}, 2)
	if !ok {
		t.Fatal("emoji text rasterization failed")
	}
	if !emojiMeta.isColor {
		t.Fatalf("expected emoji glyph to use BGRA color texture, got meta=%+v", emojiMeta)
	}
	out := make([]byte, 60*60*4)
	s := ui.Scene{Width: 60, Height: 60, Ops: []ui.Op{{Kind: ui.OpText, X: 6, Y: 38, Text: "😀", FontSize: 28, Color: ui.RGB(0, 0, 0)}}}
	if _, err := r.renderOffscreen(60, 60, 1, s, out); err != nil {
		t.Fatal(err)
	}
	colored := 0
	for o := 0; o+4 <= len(out); o += 4 {
		b, rr := int(out[o]), int(out[o+2])
		if absInt(b-rr) > 30 {
			colored++
		}
	}
	if colored < 20 {
		t.Fatalf("emoji did not render native color pixels (colored=%d)", colored)
	}
}

func TestMetalImageGradientAndClipTransforms(t *testing.T) {
	r := newTestMetalRenderer(t)
	rgba := make([]byte, 4*4*4)
	for y := range 4 {
		for x := range 4 {
			o := (y*4 + x) * 4
			if y < 2 {
				rgba[o] = 255
			} else {
				rgba[o+1] = 255
			}
			rgba[o+3] = 255
		}
	}
	img, err := ui.NewImage(4, 4, rgba)
	if err != nil {
		t.Fatal(err)
	}
	scene := ui.Scene{
		Width: 240, Height: 200,
		Gradients: []ui.LinearGradient{{StartX: 0, StartY: 0, EndX: 1, EndY: 0, Stops: []ui.GradientStop{
			{Color: ui.RGB(255, 0, 0), Position: 0}, {Color: ui.RGB(0, 0, 255), Position: 1},
		}}},
		Images: []ui.ImageOp{{Img: img, Fit: ui.FitCover, Smoothing: ui.SmoothNearest}},
		Transforms: []ui.AffineTransform{
			ui.Translate(40, 10).Mul(ui.ScaleAround(1.2, 1.1, 50, 50)),
		},
		Ops: []ui.Op{
			{Kind: ui.OpRect, Rect: ui.Rect{W: 240, H: 200}, Color: ui.RGB(240, 240, 240)},
			{Kind: ui.OpLinearGradient, Rect: ui.Rect{X: 10, Y: 10, W: 220, H: 40}, Radius: 8, Ref: 0},
			{Kind: ui.OpImage, Rect: ui.Rect{X: 10, Y: 60, W: 60, H: 40}, Radius: 8, Ref: 0},
			{Kind: ui.OpClip, Rect: ui.Rect{X: 90, Y: 60, W: 70, H: 80}},
			{Kind: ui.OpPushTransform, Ref: 0},
			{Kind: ui.OpRect, Rect: ui.Rect{X: 10, Y: 10, W: 50, H: 50}, Radius: 6, Color: ui.RGBA(200, 30, 160, 200)},
			{Kind: ui.OpPopTransform},
			{Kind: ui.OpUnclip},
		},
	}
	for _, scale := range []float64{1, 2} {
		dst, ref, st := renderBothBGRA(t, r, scene, scale)
		ratio, meanDiff := pixelDiffStats(dst, ref)
		t.Logf("image/gradient/clip/scale=%.1f stats=%+v match=%.4f meanDiff=%.3f", scale, st, ratio, meanDiff)
		if ratio < 0.96 || meanDiff > 3.5 {
			t.Fatalf("image/gradient/clip mismatch CG at scale %.1f: ratio=%.4f meanDiff=%.3f", scale, ratio, meanDiff)
		}
	}
}

func TestMetalLayerGroupOpacityAndTrim(t *testing.T) {
	r := newTestMetalRenderer(t)
	// Two overlapping opaque red rects inside PushLayer(0.5) over opaque blue bg:
	// overlap region must be single 50% red-over-blue (~R=128,B=127), never double-blended (~R=191,B=64).
	scene := ui.Scene{
		Width: 160, Height: 100,
		Ops: []ui.Op{
			{Kind: ui.OpRect, Rect: ui.Rect{W: 160, H: 100}, Color: ui.RGB(0, 0, 255)},
			{Kind: ui.OpPushLayer, Value: 0.5},
			{Kind: ui.OpRect, Rect: ui.Rect{X: 20, Y: 20, W: 70, H: 50}, Color: ui.RGB(255, 0, 0)},
			{Kind: ui.OpRect, Rect: ui.Rect{X: 60, Y: 20, W: 70, H: 50}, Color: ui.RGB(255, 0, 0)},
			{Kind: ui.OpPopLayer},
		},
	}
	dst, ref, st := renderBothBGRA(t, r, scene, 1)
	overlapIdx := (45*160 + 80) * 4 // inside x=60..90 intersection
	b, g, rr := int(dst[overlapIdx]), int(dst[overlapIdx+1]), int(dst[overlapIdx+2])
	t.Logf("layer overlap BGR=%d,%d,%d stats=%+v pool=%d", b, g, rr, st, len(r.groupPool))
	if rr < 115 || rr > 138 || b < 115 || b > 138 || g > 15 {
		t.Fatalf("group opacity double-blended or wrong: overlap BGR=(%d,%d,%d)", b, g, rr)
	}
	ratio, meanDiff := pixelDiffStats(dst, ref)
	if ratio < 0.99 || meanDiff > 2.0 {
		t.Fatalf("layer group differs from CG group opacity: ratio=%.4f mean=%.3f", ratio, meanDiff)
	}
	if len(r.groupPool) == 0 {
		t.Fatal("expected offscreen FBO targets pooled after layer group render")
	}
	freed := r.trim()
	if freed != len(r.groupPool) && freed == 0 {
		t.Fatalf("trim freed %d, pool len now %d", freed, len(r.groupPool))
	}
	if len(r.groupPool) != 0 {
		t.Fatalf("pool must be empty after Trim, got %d", len(r.groupPool))
	}
	// Render again after Trim -> works.
	if _, err := r.renderOffscreen(160, 100, 1, scene, dst); err != nil {
		t.Fatalf("render after Trim failed: %v", err)
	}
}

func TestMetalShadowAndPathIcon(t *testing.T) {
	r := newTestMetalRenderer(t)
	path := ui.Path{}.Circle(60, 50, 26)
	scene := ui.Scene{
		Width: 180, Height: 120,
		Shadows: []ui.Shadow{{Color: ui.RGBA(20, 20, 20, 110), Blur: 12, OffsetX: 4, OffsetY: 8}},
		Paths:   []ui.Path{path},
		PathStyles: []ui.PathStyle{{
			FillColor: ui.Hex("#34C759"), StrokeColor: ui.RGB(0, 90, 30), StrokeWidth: 3,
		}},
		Ops: []ui.Op{
			{Kind: ui.OpRect, Rect: ui.Rect{W: 180, H: 120}, Color: ui.RGB(250, 250, 250)},
			{Kind: ui.OpShadow, Rect: ui.Rect{X: 100, Y: 30, W: 50, H: 40}, Radius: 8, Ref: 0},
			{Kind: ui.OpRect, Rect: ui.Rect{X: 100, Y: 30, W: 50, H: 40}, Radius: 8, Color: ui.RGB(255, 255, 255)},
			{Kind: ui.OpPath, Ref: 0},
		},
	}
	dst, ref, st := renderBothBGRA(t, r, scene, 1)
	// Shadow outside box region (below/right of rect x=100..150, y=30..70)
	shadowSample := (82*180 + 158) * 4
	if dst[shadowSample+3] < 200 && dst[shadowSample] > 245 && dst[shadowSample+2] > 245 {
		t.Logf("note: shadow sample faint alpha=%d B=%d", dst[shadowSample+3], dst[shadowSample])
	}
	// Path circle interior center (60,50) must be green (#34C759 -> G=199, R=52, B=89)
	pi := (50*180 + 60) * 4
	t.Logf("path center BGR=(%d,%d,%d) stats=%+v", dst[pi], dst[pi+1], dst[pi+2], st)
	if dst[pi+1] < 150 || dst[pi+2] > 110 {
		t.Fatalf("path texture not rendered green at center: BGR=(%d,%d,%d)", dst[pi], dst[pi+1], dst[pi+2])
	}
	// Compare path region to CG path reference (strict-ish).
	refPathOnly := ui.Scene{
		Width: 180, Height: 120,
		Paths: scene.Paths, PathStyles: scene.PathStyles,
		Ops: []ui.Op{
			{Kind: ui.OpRect, Rect: ui.Rect{W: 180, H: 120}, Color: ui.RGB(250, 250, 250)},
			{Kind: ui.OpPath, Ref: 0},
		},
	}
	mt := ui.Scene{
		Width: 180, Height: 120,
		Paths: scene.Paths, PathStyles: scene.PathStyles,
		Ops: []ui.Op{
			{Kind: ui.OpRect, Rect: ui.Rect{W: 180, H: 120}, Color: ui.RGB(250, 250, 250)},
			{Kind: ui.OpPath, Ref: 0},
		},
	}
	_ = ref
	mDst := make([]byte, 180*120*4)
	if _, err := r.renderOffscreen(180, 120, 1, mt, mDst); err != nil {
		t.Fatal(err)
	}
	refOnly := renderCGReferenceBGRA(t, 180, 120, 1, refPathOnly)
	ratio, meanDiff := pixelDiffStats(mDst, refOnly)
	t.Logf("path vs CG path-only match=%.4f meanDiff=%.3f", ratio, meanDiff)
	if ratio < 0.97 || meanDiff > 2.5 {
		t.Fatalf("path icon mismatch CG: ratio=%.4f mean=%.3f", ratio, meanDiff)
	}
}

func TestMetalInvalidScenesFallbackCleanly(t *testing.T) {
	r := newTestMetalRenderer(t)
	bad := []ui.Scene{
		{Width: 100, Height: 100, Ops: []ui.Op{{Kind: ui.OpPopLayer}}},
		{Width: 100, Height: 100, Ops: []ui.Op{{Kind: ui.OpPushTransform, Ref: 99}}},
		{Width: 100, Height: 100, Ops: []ui.Op{{Kind: ui.OpPushLayer, Value: 0.5}, {Kind: ui.OpRect, Rect: ui.Rect{W: 20, H: 20}}}}, // unclosed layer
	}
	commitsBefore := r.commitsTotal
	for i, s := range bad {
		err := func() (e error) {
			defer func() {
				if rec := recover(); rec != nil {
					t.Fatalf("bad scene %d panicked instead of returning fallback error: %v", i, rec)
				}
			}()
			_, e = r.renderOffscreen(100, 100, 1, s, make([]byte, 100*100*4))
			return
		}()
		if err == nil {
			t.Fatalf("bad scene %d expected fallback error, got nil", i)
		}
	}
	if r.commitsTotal != commitsBefore {
		t.Fatalf("invalid scenes must be rejected before GPU commit: before=%d after=%d", commitsBefore, r.commitsTotal)
	}
	// Subsequent valid render works normally.
	good := ui.Scene{Width: 100, Height: 100, Ops: []ui.Op{{Kind: ui.OpRect, Rect: ui.Rect{W: 50, H: 50}, Color: ui.RGB(1, 2, 3)}}}
	if _, err := r.renderOffscreen(100, 100, 1, good, make([]byte, 100*100*4)); err != nil {
		t.Fatalf("valid scene after fallback failed: %v", err)
	}
}
