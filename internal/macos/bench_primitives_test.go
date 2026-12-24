//go:build darwin && !ios

package macos

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

// BenchmarkPaintSceneRich measures steady-state CoreGraphics PaintScene for a
// rich frame of 1,000 path ops and 100 image ops, reusing prebuilt Path/Image
// values and cached CGPath/CGImage objects. Also verifies that no CGImage is
// created per frame once warm.
func BenchmarkPaintSceneRich(b *testing.B) {
	canvas := newBitmapCanvas(1280, 800)
	defer canvas.release()

	// Build 256 distinct base geometries (rotated multi-point stars, arcs and
	// circles), replicated across 1000 Scene.Paths entries with parallel styles.
	base := make([]ui.Path, 256)
	for i := 0; i < 256; i++ {
		cx := float64(20 + (i%32)*38)
		cy := float64(20 + (i/32)*95)
		p := ui.Path{}.MoveTo(cx, cy)
		for k := 0; k < 6; k++ {
			ang := float64(i)*0.03 + float64(k)*math.Pi/3
			p = p.LineTo(cx+18*math.Cos(ang), cy+18*math.Sin(ang))
		}
		base[i] = p.Close()
	}
	paths := make([]ui.Path, 1000)
	styles := make([]ui.PathStyle, 1000)
	for i := range paths {
		paths[i] = base[i%len(base)]
		st := ui.PathStyle{
			FillColor: ui.RGB(uint8(60+i%160), uint8(80+(i*3)%120), uint8(100+(i*7)%120)),
			FillRule:  ui.FillRule(i % 2),
		}
		if i%3 == 0 {
			st.StrokeColor = ui.RGB(30, 30, 40)
			st.StrokeWidth = 1.5
			st.LineJoin = ui.JoinRound
		}
		styles[i] = st
	}

	imgPool := make([]*ui.Image, 16)
	images := make([]ui.ImageOp, 16)
	for i := range imgPool {
		pix := make([]byte, 32*32*4)
		for px := 0; px < 32; px++ {
			for py := 0; py < 32; py++ {
				o := (py*32 + px) * 4
				pix[o] = uint8((px*8 + i*11) % 255)
				pix[o+1] = uint8((py*8 + i*5) % 255)
				pix[o+2] = 180
				pix[o+3] = 255
			}
		}
		im, err := ui.NewImage(32, 32, pix)
		if err != nil {
			b.Fatal(err)
		}
		imgPool[i] = im
		images[i] = ui.ImageOp{Img: im, Fit: ui.FitCover, Smoothing: ui.SmoothLinear}
	}

	ops := make([]ui.Op, 0, 1102)
	ops = append(ops, ui.Op{Kind: ui.OpRect, Rect: ui.Rect{X: 0, Y: 0, W: 1280, H: 800}, Color: ui.ColorWhite})
	for i := 0; i < 1000; i++ {
		p := paths[i]
		ops = append(ops, ui.Op{Kind: ui.OpPath, Rect: p.Bounds(), Ref: i})
	}
	for j := 0; j < 100; j++ {
		ops = append(ops, ui.Op{
			Kind:   ui.OpImage,
			Rect:   ui.Rect{X: float64(20 + (j%20)*60), Y: float64(600 + (j/20)*38), W: 48, H: 32},
			Radius: 6,
			Ref:    j % len(images),
		})
	}
	scene := ui.Scene{
		Width:      1280,
		Height:     800,
		Ops:        ops,
		Paths:      paths,
		PathStyles: styles,
		Images:     images,
	}

	// Warm up caches so steady-state frame never rebuilds CGImage.
	for i := 0; i < 20; i++ {
		PaintScene(canvas.ctx, 1280, 800, scene)
	}
	_, _, createdBefore, _ := cgImageCacheStatsForTest()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		PaintScene(canvas.ctx, 1280, 800, scene)
	}
	b.StopTimer()

	_, _, createdAfter, _ := cgImageCacheStatsForTest()
	if createdAfter != createdBefore {
		b.Fatalf("CGImage cache rebuilt %d CGImages across benchmark frames (expected 0)", createdAfter-createdBefore)
	}
}
