//go:build darwin && !ios

package macos

import (
	"math"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/amuluze/kite/ui"
)

type nativeBitmap struct {
	ctx     uintptr
	w, h    int
	pixels  []byte
	release func()
}

func newNativeBitmap(t *testing.T, w, h int) *nativeBitmap {
	t.Helper()
	load()
	var colorSpaceCreate func() uintptr
	var bitmapCreate func(data uintptr, width, height, bitsPerComponent, bytesPerRow, space uintptr, bitmapInfo uint32) uintptr
	var contextRelease func(ctx uintptr)
	var contextFlush func(ctx uintptr)
	purego.RegisterLibFunc(&colorSpaceCreate, libCG, "CGColorSpaceCreateDeviceRGB")
	purego.RegisterLibFunc(&bitmapCreate, libCG, "CGBitmapContextCreate")
	purego.RegisterLibFunc(&contextRelease, libCG, "CGContextRelease")
	purego.RegisterLibFunc(&contextFlush, libCG, "CGContextFlush")

	space := colorSpaceCreate()
	if space == 0 {
		t.Fatal("CGColorSpaceCreateDeviceRGB failed")
	}
	pixels := make([]byte, w*h*4)
	const bitmapInfo = uint32(4<<12 | 1) // kCGBitmapByteOrder32Big | kCGImageAlphaPremultipliedLast
	ctx := bitmapCreate(uintptr(unsafe.Pointer(&pixels[0])), uintptr(w), uintptr(h), 8, uintptr(w*4), space, bitmapInfo)
	cfRelease(space)
	if ctx == 0 {
		t.Fatal("CGBitmapContextCreate failed")
	}
	return &nativeBitmap{
		ctx:    ctx,
		w:      w,
		h:      h,
		pixels: pixels,
		release: func() {
			contextFlush(ctx)
			contextRelease(ctx)
			runtimeKeepPixels(pixels)
		},
	}
}

func runtimeKeepPixels(p []byte) {
	if len(p) > 0 {
		_ = unsafe.Pointer(&p[0])
	}
}

// paint renders scene and flushes CG bitmap writes into pixels. The coordinate
// system of sampling is top-left UI points: sample(x, y) reads row h-1-y.
func (b *nativeBitmap) paint(scene ui.Scene) {
	var contextFlush func(ctx uintptr)
	purego.RegisterLibFunc(&contextFlush, libCG, "CGContextFlush")
	PaintScene(b.ctx, float64(b.w), float64(b.h), scene)
	contextFlush(b.ctx)
	runtimeKeepPixels(b.pixels)
}

// sample reads the pixel at top-left UI coordinate (x, y). For a default
// bottom-left-origin CGBitmapContext whose drawing Y is flipped by toCGRect,
// memory row 0 holds top-of-UI pixels (y_ui = memory row).
func (b *nativeBitmap) sample(x, y float64) (r, g, bl, a int) {
	ix := int(math.Round(x))
	iy := int(math.Round(y))
	if ix < 0 || ix >= b.w || iy < 0 || iy >= b.h {
		return -1, -1, -1, -1
	}
	off := iy*b.w*4 + ix*4
	return int(b.pixels[off]), int(b.pixels[off+1]), int(b.pixels[off+2]), int(b.pixels[off+3])
}

func whiteBG(w, h float64) ui.Op {
	return ui.Op{Kind: ui.OpRect, Rect: ui.Rect{X: 0, Y: 0, W: w, H: h}, Color: ui.ColorWhite}
}

func TestBitmapSampleOrientationSelfCheck(t *testing.T) {
	b := newNativeBitmap(t, 100, 80)
	defer b.release()
	b.paint(ui.Scene{Width: 100, Height: 80, Ops: []ui.Op{
		whiteBG(100, 80),
		{Kind: ui.OpRect, Rect: ui.Rect{X: 10, Y: 10, W: 20, H: 20}, Color: ui.RGB(255, 0, 0)},
	}})
	if r, g, _, _ := b.sample(20, 20); r < 240 || g > 20 {
		t.Fatalf("expected red at UI (20,20), got (%d,%d)", r, g)
	}
	if r, _, bl, _ := b.sample(20, 55); r < 240 || bl < 240 {
		t.Fatalf("expected white at UI (20,55), got (%d,%d,%d)", r, 0, bl)
	}
}

func TestPaintSceneStackBalanceAssertions(t *testing.T) {
	b := newNativeBitmap(t, 120, 120)
	defer b.release()

	// Valid nested pushes and pops do not panic.
	valid := ui.Scene{Width: 120, Height: 120, Ops: []ui.Op{
		whiteBG(120, 120),
		{Kind: ui.OpPushLayer, Value: 0.6},
		{Kind: ui.OpPushTransform, Ref: 0},
		{Kind: ui.OpClip, Rect: ui.Rect{X: 10, Y: 10, W: 80, H: 80}},
		{Kind: ui.OpRect, Rect: ui.Rect{X: 20, Y: 20, W: 40, H: 40}, Color: ui.RGB(200, 0, 0)},
		{Kind: ui.OpUnclip},
		{Kind: ui.OpPopTransform},
		{Kind: ui.OpPopLayer},
	}}
	// Populate transform table.
	valid.Transforms = []ui.AffineTransform{ui.Translate(5, 5)}
	b.paint(valid)

	cases := []struct {
		name string
		ops  []ui.Op
	}{
		{"extra OpUnclip", []ui.Op{{Kind: ui.OpUnclip}}},
		{"extra OpPopLayer", []ui.Op{{Kind: ui.OpPopLayer}}},
		{"extra OpPopTransform", []ui.Op{{Kind: ui.OpPopTransform}}},
		{"unclosed OpClip", []ui.Op{{Kind: ui.OpClip, Rect: ui.Rect{X: 0, Y: 0, W: 50, H: 50}}}},
		{"unclosed OpPushLayer", []ui.Op{{Kind: ui.OpPushLayer, Value: 0.5}}},
		{"unclosed OpPushTransform", []ui.Op{{Kind: ui.OpPushTransform, Ref: 0}}},
		{"mismatched pop OpUnclip for transform", []ui.Op{{Kind: ui.OpPushTransform, Ref: 0}, {Kind: ui.OpUnclip}}},
		{"mismatched pop OpPopLayer for clip", []ui.Op{{Kind: ui.OpClip, Rect: ui.Rect{X: 0, Y: 0, W: 50, H: 50}}, {Kind: ui.OpPopLayer}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			func() {
				defer func() {
					if r := recover(); r == nil {
						t.Fatalf("PaintScene should panic on unbalanced ops: %v", tc.ops)
					}
				}()
				ops := append([]ui.Op{whiteBG(120, 120)}, tc.ops...)
				PaintScene(b.ctx, 120, 120, ui.Scene{Width: 120, Height: 120, Ops: ops, Transforms: []ui.AffineTransform{ui.IdentityTransform()}})
			}()
			// Context must remain usable and clean after recovery (no leftover clip/alpha).
			b.paint(ui.Scene{Width: 120, Height: 120, Ops: []ui.Op{
				whiteBG(120, 120),
				{Kind: ui.OpRect, Rect: ui.Rect{X: 10, Y: 10, W: 30, H: 30}, Color: ui.RGB(0, 200, 0)},
			}})
			if _, g, _, _ := b.sample(25, 25); g < 180 {
				t.Fatalf("context left dirty after unbalanced panic: green=%d", g)
			}
			if r, g, bl, _ := b.sample(105, 105); r < 240 || g < 240 || bl < 240 {
				t.Fatalf("context left clip after unbalanced panic: outside pixel=(%d,%d,%d)", r, g, bl)
			}
		})
	}
}

func TestOpTextColorDecoupledFromCTLineCache(t *testing.T) {
	load()
	// Inspect lineCache and lineFor with color removed from key.
	cacheKey := lineKey{text: "ColorProbe", size: 28, weight: ui.WeightBold}

	drawText := func(col ui.Color) *nativeBitmap {
		b := newNativeBitmap(t, 240, 80)
		b.paint(ui.Scene{Width: 240, Height: 80, Ops: []ui.Op{
			whiteBG(240, 80),
			{Kind: ui.OpText, X: 20, Y: 52, Text: "ColorProbe", FontSize: 28, FontWeight: ui.WeightBold, Color: col},
		}})
		return b
	}
	redB := drawText(ui.RGB(255, 0, 0))
	defer redB.release()
	redPtr := lineFor("ColorProbe", 28, ui.WeightBold)
	afterFirst := lineCache.len()
	cachedAfterRed, okAfterRed := lineCache.get(cacheKey)

	blueB := drawText(ui.RGB(0, 0, 255))
	defer blueB.release()
	bluePtr := lineFor("ColorProbe", 28, ui.WeightBold)
	afterSecond := lineCache.len()

	if !okAfterRed || cachedAfterRed != redPtr || afterFirst < 1 {
		t.Fatalf("first colored draw did not store CTLine in cache: len=%d cached=%x ok=%v", afterFirst, cachedAfterRed, okAfterRed)
	}
	if afterSecond != afterFirst {
		t.Fatalf("changing text color grew CTLine cache from %d to %d (color still in cache key?)", afterFirst, afterSecond)
	}
	if redPtr == 0 || redPtr != bluePtr {
		t.Fatalf("lineFor returned different CTLine for two colors: %x vs %x", redPtr, bluePtr)
	}

	countMatch := func(b *nativeBitmap, wantRed bool) int {
		n := 0
		for y := 20; y < 60; y++ {
			for x := 20; x < 200; x++ {
				r, g, bl, _ := b.sample(float64(x), float64(y))
				if g > 120 || r > 230 && bl > 120 {
					continue
				}
				if wantRed && r > 170 && bl < 80 && g < 80 {
					n++
				}
				if !wantRed && bl > 170 && r < 80 && g < 80 {
					n++
				}
			}
		}
		return n
	}
	if n := countMatch(redB, true); n < 60 {
		minX, minY, maxX, maxY := 9999, 9999, -1, -1
		colors := map[[3]int]int{}
		for y := 0; y < redB.h; y++ {
			for x := 0; x < redB.w; x++ {
				r, g, bl, _ := redB.sample(float64(x), float64(y))
				if r < 240 || g < 240 || bl < 240 {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
					if y < minY {
						minY = y
					}
					if y > maxY {
						maxY = y
					}
					if len(colors) < 12 {
						colors[[3]int{r, g, bl}]++
					}
				}
			}
		}
		t.Fatalf("red text pixels count = %d, want >=60; non-white bbox=[%d..%d, %d..%d] sample colors=%v", n, minX, maxX, minY, maxY, colors)
	}
	if n := countMatch(blueB, false); n < 60 {
		t.Fatalf("blue text pixels count = %d, want >=60", n)
	}
}

func TestLinearGradientEndpointColorsAndRadiusClip(t *testing.T) {
	b := newNativeBitmap(t, 220, 130)
	defer b.release()
	g := ui.LinearGradient{
		StartX: 0, StartY: 0, EndX: 1, EndY: 0,
		Stops: []ui.GradientStop{
			{Color: ui.RGB(255, 0, 0), Position: 0},
			{Color: ui.RGB(0, 0, 255), Position: 1},
		},
	}
	b.paint(ui.Scene{Width: 220, Height: 130, Gradients: []ui.LinearGradient{g}, Ops: []ui.Op{
		whiteBG(220, 130),
		{Kind: ui.OpLinearGradient, Rect: ui.Rect{X: 20, Y: 20, W: 160, H: 80}, Radius: 14, Ref: 0},
	}})
	if r, g, bl, _ := b.sample(23, 60); r < 220 || bl > 40 || g > 40 {
		t.Fatalf("left gradient endpoint = (%d,%d,%d), want ~red", r, g, bl)
	}
	if r, g, bl, _ := b.sample(177, 60); bl < 220 || r > 40 || g > 40 {
		t.Fatalf("right gradient endpoint = (%d,%d,%d), want ~blue", r, g, bl)
	}
	if r, _, bl, _ := b.sample(100, 60); math.Abs(float64(r)-float64(bl)) > 20 || r < 100 || r > 160 {
		t.Fatalf("mid gradient = (%d,%d,%d), want purple ~128", r, (r+bl)/2, bl)
	}
	if r, g, bl, _ := b.sample(21, 21); r < 240 || g < 240 || bl < 240 {
		t.Fatalf("rounded gradient corner (21,21) not clipped to radius 14: (%d,%d,%d)", r, g, bl)
	}
}

func TestShadowSpreadOffsetAndNoClippingOrLeak(t *testing.T) {
	b := newNativeBitmap(t, 220, 200)
	defer b.release()
	sh := ui.Shadow{Color: ui.RGBA(0, 0, 0, 200), Blur: 14, OffsetX: 10, OffsetY: 16}
	b.paint(ui.Scene{Width: 220, Height: 200, Shadows: []ui.Shadow{sh}, Ops: []ui.Op{
		whiteBG(220, 200),
		{Kind: ui.OpShadow, Rect: ui.Rect{X: 50, Y: 50, W: 60, H: 60}, Radius: 8, Ref: 0},
		{Kind: ui.OpRect, Rect: ui.Rect{X: 50, Y: 50, W: 60, H: 60}, Radius: 8, Color: ui.RGB(255, 0, 0)},
		{Kind: ui.OpRect, Rect: ui.Rect{X: 170, Y: 150, W: 30, H: 30}, Color: ui.RGB(0, 0, 255)},
	}})
	if r, _, _, _ := b.sample(80, 80); r < 230 {
		t.Fatalf("shape fill after shadow is not opaque red: r=%d", r)
	}
	// Below the shape bottom (Y=110) and shifted by shadow offset: outside shape rect -> grey blur.
	r, g, bl, a := b.sample(95, 136)
	if a != 255 || r >= 250 || r <= 5 || math.Abs(float64(r-g)) > 4 || math.Abs(float64(r-bl)) > 4 {
		t.Fatalf("expected grey shadow blur below shape at (95,136), got (%d,%d,%d,a=%d)", r, g, bl, a)
	}
	// Near offset shadow center (outside shape) darker than far corner.
	rCenter, _, _, _ := b.sample(90, 130)
	rFar, _, _, _ := b.sample(15, 15)
	if rCenter >= rFar || rFar < 250 {
		t.Fatalf("shadow intensity wrong: near-center r=%d far r=%d (want near < far ~255)", rCenter, rFar)
	}
	// Subsequent rect drawn later has pure blue with no lingering shadow on its neighbor.
	if r, g, bl, _ := b.sample(185, 165); bl < 230 || r > 20 || g > 20 {
		t.Fatalf("rect after shadow got shadowed: (%d,%d,%d)", r, g, bl)
	}
	if r, g, bl, _ := b.sample(185, 132); r < 240 || g < 240 || bl < 240 {
		t.Fatalf("shadow leaked above later rect: (%d,%d,%d)", r, g, bl)
	}
}

func makeHalfColorImage(t *testing.T, w, h int) *ui.Image {
	t.Helper()
	pix := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			if y < h/2 {
				pix[i], pix[i+3] = 255, 255 // top half red
			} else {
				pix[i+2], pix[i+3] = 255, 255 // bottom half blue
			}
		}
	}
	im, err := ui.NewImage(w, h, pix)
	if err != nil {
		t.Fatal(err)
	}
	return im
}

func TestImageRoundedClipOrientationAndCoverOverflow(t *testing.T) {
	b := newNativeBitmap(t, 240, 160)
	defer b.release()
	sqIm := makeHalfColorImage(t, 32, 32)
	// Wide 128x32 solid green image for Cover overflow clipping test.
	widePix := make([]byte, 128*32*4)
	for i := 0; i < len(widePix); i += 4 {
		widePix[i+1] = 255
		widePix[i+3] = 255
	}
	wideIm, err := ui.NewImage(128, 32, widePix)
	if err != nil {
		t.Fatal(err)
	}

	b.paint(ui.Scene{Width: 240, Height: 160, Images: []ui.ImageOp{
		{Img: sqIm, Fit: ui.FitCover, Smoothing: ui.SmoothLinear},
		{Img: wideIm, Fit: ui.FitCover},
	}, Ops: []ui.Op{
		whiteBG(240, 160),
		{Kind: ui.OpImage, Rect: ui.Rect{X: 30, Y: 30, W: 64, H: 64}, Radius: 18, Ref: 0},
		{Kind: ui.OpImage, Rect: ui.Rect{X: 150, Y: 40, W: 40, H: 40}, Radius: 0, Ref: 1},
	}})

	// Top half of drawn image is red, bottom half is blue (proves upright orientation).
	if r, g, bl, _ := b.sample(62, 40); r < 230 || g > 30 || bl > 30 {
		t.Fatalf("image top should be red, got (%d,%d,%d)", r, g, bl)
	}
	if r, g, bl, _ := b.sample(62, 84); bl < 230 || r > 30 || g > 30 {
		t.Fatalf("image bottom should be blue, got (%d,%d,%d)", r, g, bl)
	}
	// Four destination corners clipped by Radius 18 -> remain white background.
	for _, pt := range [][2]float64{{32, 32}, {90, 32}, {32, 92}, {90, 92}} {
		if r, g, bl, _ := b.sample(pt[0], pt[1]); r < 240 || g < 240 || bl < 240 {
			t.Fatalf("rounded image corner (%v,%v) not clipped: (%d,%d,%d)", pt[0], pt[1], r, g, bl)
		}
	}
	// FitCover wide image scaled 40x40 to cover 40x40 (cover scale max(40/128, 40/32) = 1.25 -> draw w=160 overflow horizontally).
	// Outside destination box x in [150,190] must stay white: x=140 and x=200 are outside dst.
	if r, g, bl, _ := b.sample(140, 60); r < 240 || g < 240 || bl < 240 {
		t.Fatalf("FitCover overflow left of dst leaked: (%d,%d,%d)", r, g, bl)
	}
	if r, g, bl, _ := b.sample(200, 60); r < 240 || g < 240 || bl < 240 {
		t.Fatalf("FitCover overflow right of dst leaked: (%d,%d,%d)", r, g, bl)
	}
	if r, g, _, _ := b.sample(170, 60); g < 230 || r > 20 {
		t.Fatalf("FitCover interior green expected, got (%d,%d)", r, g)
	}
}

func TestPathContainsMatchesDrawnPixelsAndDash(t *testing.T) {
	b := newNativeBitmap(t, 240, 200)
	defer b.release()
	// Concave star (5-point star) centered at (80, 80), outer r=50, inner r=22.
	star := starPath(80, 80, 50, 22, 5)
	// Even-odd ring path: two nested squares.
	ring := ui.Path{}.Rect(ui.Rect{X: 160, Y: 40, W: 50, H: 50}).Rect(ui.Rect{X: 172, Y: 52, W: 26, H: 26})
	styles := []ui.PathStyle{
		{FillColor: ui.RGB(0, 180, 60), FillRule: ui.FillNonZero},
		{FillColor: ui.RGB(30, 60, 220), FillRule: ui.FillEvenOdd},
		{
			StrokeColor: ui.RGB(200, 0, 160), StrokeWidth: 6,
			LineCap: ui.CapButt, LineJoin: ui.JoinRound, Dash: []float64{12, 8},
		},
	}
	dashLine := ui.Path{}.MoveTo(20, 175).LineTo(220, 175)
	paths := []ui.Path{star, ring, dashLine}
	b.paint(ui.Scene{Width: 240, Height: 200, Paths: paths, PathStyles: styles, Ops: []ui.Op{
		whiteBG(240, 200),
		{Kind: ui.OpPath, Ref: 0},
		{Kind: ui.OpPath, Ref: 1},
		{Kind: ui.OpPath, Ref: 2},
	}})

	// Sample interior points of star where path away from edges: compare Contains vs drawn pixel.
	mismatches := 0
	checkedInside, checkedOutside := 0, 0
	for y := 35.0; y <= 125; y += 3 {
		for x := 35.0; x <= 125; x += 3 {
			// Skip points within 2.5pt of the boundary approximation via coarse neighbor test.
			inside := star.Contains(x, y)
			neighborFlip := false
			for _, d := range [][2]float64{{-2.5, 0}, {2.5, 0}, {0, -2.5}, {0, 2.5}} {
				if star.Contains(x+d[0], y+d[1]) != inside {
					neighborFlip = true
					break
				}
			}
			if neighborFlip {
				continue
			}
			r, g, bl, _ := b.sample(x, y)
			isGreen := g > 140 && r < 80 && bl < 120
			if inside != isGreen {
				mismatches++
			}
			if inside {
				checkedInside++
			} else {
				checkedOutside++
			}
		}
	}
	if mismatches != 0 || checkedInside < 20 || checkedOutside < 20 {
		t.Fatalf("star Contains vs drawn pixels mismatches=%d (inside samples=%d outside=%d)", mismatches, checkedInside, checkedOutside)
	}

	// EvenOdd hole center must be white, band around it blue.
	if r, g, bl, _ := b.sample(185, 65); r < 240 || g < 240 || bl < 240 {
		t.Fatalf("EvenOdd ring hole not empty: (%d,%d,%d)", r, g, bl)
	}
	if r, _, bl, _ := b.sample(165, 65); bl < 180 || r > 80 {
		t.Fatalf("EvenOdd ring band not filled blue: r=%d bl=%d", r, bl)
	}

	// Dash line has alternating colored and gap segments along Y=175.
	dashHits, gapHits := 0, 0
	for x := 20.0; x < 100; x += 1 {
		r, g, bl, _ := b.sample(x, 175)
		if r > 140 && g < 90 && bl > 110 {
			dashHits++
		} else if r > 240 && g > 240 && bl > 240 {
			gapHits++
		}
	}
	if dashHits < 15 || gapHits < 10 {
		t.Fatalf("dashed stroke not alternating: dashHits=%d gapHits=%d", dashHits, gapHits)
	}

	// Out-of-range Ref indices on new ops must be safely skipped without panic or stack imbalance.
	b.paint(ui.Scene{Width: 240, Height: 200, Ops: []ui.Op{
		whiteBG(240, 200),
		{Kind: ui.OpPath, Ref: 99},
		{Kind: ui.OpImage, Ref: 99},
		{Kind: ui.OpShadow, Ref: 99},
		{Kind: ui.OpLinearGradient, Ref: 99},
		{Kind: ui.OpPushTransform, Ref: 99},
		{Kind: ui.OpRect, Rect: ui.Rect{X: 10, Y: 10, W: 20, H: 20}, Color: ui.RGB(255, 0, 0)},
	}})
	if r, _, _, _ := b.sample(20, 20); r < 240 {
		t.Fatalf("invalid Ref handling disturbed context state: r=%d", r)
	}
}

func starPath(cx, cy, outerR, innerR float64, points int) ui.Path {
	p := ui.Path{}
	for i := 0; i < points*2; i++ {
		r := outerR
		if i%2 == 1 {
			r = innerR
		}
		ang := -math.Pi/2 + float64(i)*math.Pi/float64(points)
		x, y := cx+r*math.Cos(ang), cy+r*math.Sin(ang)
		if i == 0 {
			p = p.MoveTo(x, y)
		} else {
			p = p.LineTo(x, y)
		}
	}
	return p.Close()
}

func TestLayerGroupOpacityBlending(t *testing.T) {
	b := newNativeBitmap(t, 160, 100)
	defer b.release()
	b.paint(ui.Scene{Width: 160, Height: 100, Ops: []ui.Op{
		whiteBG(160, 100),
		{Kind: ui.OpPushLayer, Value: 0.5},
		{Kind: ui.OpRect, Rect: ui.Rect{X: 20, Y: 20, W: 40, H: 40}, Color: ui.RGB(255, 0, 0)},
		{Kind: ui.OpRect, Rect: ui.Rect{X: 40, Y: 20, W: 40, H: 40}, Color: ui.RGB(255, 0, 0)},
		{Kind: ui.OpPopLayer},
		{Kind: ui.OpRect, Rect: ui.Rect{X: 100, Y: 20, W: 30, H: 30}, Color: ui.RGB(255, 0, 0)},
	}})
	// Single rect inside group at (30,40) vs overlap inside group at (50,40).
	_, gSingle, _, _ := b.sample(30, 40)
	_, gOverlap, _, _ := b.sample(50, 40)
	// Normal (non-layer) opaque red rect outside group for comparison.
	rOutside, gOutside, _, _ := b.sample(115, 35)
	if gSingle < 110 || gSingle > 145 {
		t.Fatalf("group single alpha expected ~127 on white, got green=%d", gSingle)
	}
	if math.Abs(float64(gSingle-gOverlap)) > 4 {
		t.Fatalf("group overlap alpha compounded (%d vs %d): transparency group not applied to whole layer", gSingle, gOverlap)
	}
	if rOutside < 245 || gOutside > 15 {
		t.Fatalf("layer alpha leaked to subsequent op: outside red=(%d,%d)", rOutside, gOutside)
	}
}

func TestTransformNativePixelAndHitMatch(t *testing.T) {
	clicks := 0
	var btnRef *ui.Node
	m := ui.Translate(120, 60).Mul(ui.ScaleAround(1.5, 1.5, 150, 110))
	tr := ui.NewTester(func() {
		boxN := ui.Column().Width(200).Height(200).MarginLTRB(50, 40, 0, 0).Transform(m)
		boxN.Children(func() {
			btnRef = ui.Button("Go").Width(70).Height(32).MarginLTRB(15, 20, 0, 0).Background(ui.RGB(220, 20, 20)).OnClick(func() { clicks++ })
		})
		ui.Column().Width(40).Height(40).MarginLTRB(300, 20, 0, 0)
	}, 420, 300)

	scene := tr.Scene()
	b := newNativeBitmap(t, 420, 300)
	defer b.release()
	b.paint(scene)

	bb := btnRef.Bounds()
	wantRect := m.ApplyRect(bb)
	// Sample pure background interior away from centered button label glyphs.
	wx, wy := wantRect.X+wantRect.W*0.15, wantRect.Y+wantRect.H*0.22
	if r, g, bl, _ := b.sample(wx, wy); r < 200 || g > 50 || bl > 50 {
		minX, minY, maxX, maxY := 9999, 9999, -1, -1
		for y := 0; y < b.h; y++ {
			for x := 0; x < b.w; x++ {
				rr, gg, _, _ := b.sample(float64(x), float64(y))
				if rr > 140 && gg < 60 {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
					if y < minY {
						minY = y
					}
					if y > maxY {
						maxY = y
					}
				}
			}
		}
		t.Fatalf("drawn button at transformed center (%v,%v) expected red, got (%d,%d,%d); wantRect=%+v redBBox=[%d..%d, %d..%d]", wx, wy, r, g, bl, wantRect, minX, maxX, minY, maxY)
	}
	origX, origY := bb.X+bb.W/2, bb.Y+bb.H/2
	if math.Hypot(origX-wx, origY-wy) > 20 {
		// Original center lies outside transformed button footprint? Check with Contains.
		if !wantRect.Contains(origX, origY) {
			if r, g, _, _ := b.sample(origX, origY); r > 180 && g < 80 {
				t.Fatalf("original untransformed button spot (%v,%v) still painted red (r=%d g=%d)", origX, origY, r, g)
			}
		}
	}

	// Click at painted transformed center fires onClick; original location does not.
	tr.Click(wx, wy)
	if clicks != 1 {
		t.Fatalf("click at painted transformed position (%v,%v) did not fire onClick, clicks=%d", wx, wy, clicks)
	}
	if !wantRect.Contains(origX, origY) {
		tr.Click(origX, origY)
		if clicks != 1 {
			t.Fatalf("click at stale original location (%v,%v) wrongly fired onClick", origX, origY)
		}
	}
}

func TestCGImageCacheBoundsReuseAndRelease(t *testing.T) {
	resetCGImageCacheForTest()
	b := newNativeBitmap(t, 80, 80)
	defer b.release()
	im, err := ui.NewImage(8, 8, make([]byte, 8*8*4))
	if err != nil {
		t.Fatal(err)
	}
	// Paint the same image 5 times: CGImage must be created once and reused across frames.
	for i := 0; i < 5; i++ {
		b.paint(ui.Scene{Width: 80, Height: 80, Images: []ui.ImageOp{{Img: im}}, Ops: []ui.Op{
			{Kind: ui.OpImage, Rect: ui.Rect{X: 0, Y: 0, W: 20, H: 20}, Ref: 0},
		}})
	}
	entries, _, created, released := cgImageCacheStatsForTest()
	if entries != 1 || created != 1 || released != 0 {
		t.Fatalf("repeated frames rebuilt CGImage or miscounted: entries=%d created=%d released=%d", entries, created, released)
	}

	// Push far more distinct images than max entries to force LRU eviction and releases.
	for i := 0; i < maxCachedImages+40; i++ {
		img, err := ui.NewImage(16, 16, make([]byte, 16*16*4))
		if err != nil {
			t.Fatal(err)
		}
		b.paint(ui.Scene{Width: 80, Height: 80, Images: []ui.ImageOp{{Img: img}}, Ops: []ui.Op{
			{Kind: ui.OpImage, Rect: ui.Rect{X: 30, Y: 30, W: 20, H: 20}, Ref: 0},
		}})
	}
	entries, _, created, released = cgImageCacheStatsForTest()
	if entries > maxCachedImages {
		t.Fatalf("cache entries %d exceeded max %d", entries, maxCachedImages)
	}
	if created-released != entries {
		t.Fatalf("CGImage leak detected: created=%d released=%d live entries=%d (created-released=%d)", created, released, entries, created-released)
	}
	// Re-drawing original evicted image recreates cleanly after eviction.
	b.paint(ui.Scene{Width: 80, Height: 80, Images: []ui.ImageOp{{Img: im}}, Ops: []ui.Op{
		{Kind: ui.OpImage, Rect: ui.Rect{X: 0, Y: 0, W: 20, H: 20}, Ref: 0},
	}})
	entries, _, created, released = cgImageCacheStatsForTest()
	if created-released != entries {
		t.Fatalf("after re-admission leak mismatch: created=%d released=%d entries=%d", created, released, entries)
	}
}
