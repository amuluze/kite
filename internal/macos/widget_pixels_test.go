//go:build darwin && !ios

package macos

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

type pixelProbe struct {
	canvas  *bitmapCanvas
	w, h    int
	flipped bool
}

func newPixelProbe(t *testing.T, w, h int) *pixelProbe {
	t.Helper()
	c := newBitmapCanvas(w, h)
	t.Cleanup(c.release)
	return &pixelProbe{canvas: c, w: w, h: h}
}

// px returns RGBA bytes at scene point (x, y) with a top-left origin.
func (p *pixelProbe) px(x, y int) [4]uint8 {
	if x < 0 || y < 0 || x >= p.w || y >= p.h {
		return [4]uint8{}
	}
	row := y
	if p.flipped {
		row = p.h - 1 - y
	}
	idx := (row*p.w + x) * 4
	return [4]uint8{p.canvas.pixels[idx], p.canvas.pixels[idx+1], p.canvas.pixels[idx+2], p.canvas.pixels[idx+3]}
}

func (p *pixelProbe) render(scene ui.Scene) {
	PaintScene(p.canvas.ctx, float64(p.w), float64(p.h), scene)
}

// calibrate determines whether row 0 of the bitmap buffer corresponds to the
// top or bottom of the CoreGraphics user space by drawing a red rect near Y=5.
func (p *pixelProbe) calibrate(t *testing.T) {
	t.Helper()
	p.render(ui.Scene{Ops: []ui.Op{{
		Kind:  ui.OpRect,
		Rect:  ui.Rect{X: 4, Y: 4, W: 12, H: 12},
		Color: ui.RGB(255, 0, 0),
	}}})
	countRow := func(y int) int {
		cnt := 0
		for x := 3; x < 17; x++ {
			c := p.px(x, y)
			if c[0] > 200 && c[1] < 40 && c[2] < 40 {
				cnt++
			}
		}
		return cnt
	}
	direct := countRow(10)
	flipped := countRow(p.h - 1 - 10)
	p.flipped = flipped > direct
	best := max(direct, flipped)
	if best < 8 {
		t.Fatalf("CoreGraphics bitmap calibration failed: red box not found in either orientation")
	}
}

func rgbaDist(c [4]uint8, wc ui.Color) float64 {
	dr := float64(c[0]) - wc.R*255
	dg := float64(c[1]) - wc.G*255
	db := float64(c[2]) - wc.B*255
	return math.Sqrt(dr*dr + dg*dg + db*db)
}

func closerTo(c [4]uint8, a, b ui.Color) bool {
	return rgbaDist(c, a) < rgbaDist(c, b)
}

func TestBitmapCalibrationProgressSwitchAndCheckboxPixels(t *testing.T) {
	load()
	probe := newPixelProbe(t, 480, 220)
	probe.calibrate(t)

	on := ui.NewSignal(true)
	off := ui.NewSignal(false)
	half := ui.NewSignal(50.0)
	indChecked := ui.NewSignal(false)
	chkChecked := ui.NewSignal(true)

	tt := ui.NewTester(func() {
		ui.Column().Pad(20).Gap(16).Children(func() {
			ui.Row().Gap(24).Children(func() {
				ui.Progress(half, 0, 100).Key("prog").Width(200).Pad(0)
			})
			ui.Row().Gap(24).Children(func() {
				ui.Switch(on, "").Key("swOn").Pad(0)
				ui.Switch(off, "").Key("swOff").Pad(0)
			})
			ui.Row().Gap(24).Children(func() {
				ui.Checkbox(indChecked, "").Key("cbInd").Pad(0).Indeterminate()
				ui.Checkbox(chkChecked, "").Key("cbChk").Pad(0)
			})
		})
	}, 480, 220)
	eng := tt.Engine()
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	scene := tt.Scene()
	probe.render(scene)

	th := ui.DefaultTheme

	// Progress 50%: left quarter Accent, right quarter Track.
	pcr := tt.FindKey("prog").Bounds()
	leftPx := probe.px(int(pcr.X+pcr.W*0.2), int(pcr.Y+pcr.H/2))
	rightPx := probe.px(int(pcr.X+pcr.W*0.8), int(pcr.Y+pcr.H/2))
	if !closerTo(leftPx, th.Accent, th.Track) {
		t.Fatalf("progress 50%% left pixel = %v, not closer to Accent than Track", leftPx)
	}
	if !closerTo(rightPx, th.Track, th.Accent) {
		t.Fatalf("progress 50%% right pixel = %v, not closer to Track than Accent", rightPx)
	}

	// Switch ON: left track area (clear of right thumb) Accent, thumb OnAccent.
	// Switch OFF: right track area (clear of left thumb) Field, thumb OnAccent.
	for _, tc := range []struct {
		key string
		on  bool
	}{
		{"swOn", true}, {"swOff", false},
	} {
		scr := tt.FindKey(tc.key).Bounds()
		ty := scr.Y + (scr.H-22)/2
		midY := int(ty + 11)
		if tc.on {
			leftTrack := probe.px(int(scr.X)+5, midY)
			if !closerTo(leftTrack, th.Accent, th.Field) {
				t.Fatalf("Switch on track pixel = %v, want Accent", leftTrack)
			}
		} else {
			rightTrack := probe.px(int(scr.X)+33, midY)
			if !closerTo(rightTrack, th.Field, th.Accent) {
				t.Fatalf("Switch off track pixel = %v, want Field", rightTrack)
			}
		}
		thumbCenterX := int(scr.X + 11)
		if tc.on {
			thumbCenterX = int(scr.X + 29)
		}
		thumbPx := probe.px(thumbCenterX, midY)
		if !closerTo(thumbPx, th.OnAccent, th.Accent) {
			t.Fatalf("Switch %s thumb center pixel = %v, want OnAccent", tc.key, thumbPx)
		}
	}

	// Indeterminate checkbox: dash (white CheckMark) in center, Accent fill at left edge of box.
	indBox := tt.FindKey("cbInd").Bounds()
	indX, indY := int(indBox.X), int(indBox.Y)
	fillPx := probe.px(indX+2, indY+9)
	dashPx := probe.px(indX+9, indY+9)
	if !closerTo(fillPx, th.Accent, th.CheckMark) {
		t.Fatalf("indeterminate box edge pixel = %v, want Accent fill", fillPx)
	}
	if !closerTo(dashPx, th.CheckMark, th.Accent) {
		t.Fatalf("indeterminate box center dash pixel = %v, want CheckMark dash", dashPx)
	}

	// Normal checked checkbox has Accent fill at (bx+2, by+2), different from indeterminate dash pattern.
	chkBox := tt.FindKey("cbChk").Bounds()
	chkCorner := probe.px(int(chkBox.X)+2, int(chkBox.Y)+2)
	if !closerTo(chkCorner, th.Accent, th.Field) {
		t.Fatalf("checked box fill pixel = %v, want Accent", chkCorner)
	}
}

func TestRichTextLinkUnderlineAndWrapClipPixelsWithCoreText(t *testing.T) {
	load()
	probe := newPixelProbe(t, 420, 260)
	probe.calibrate(t)

	tt := ui.NewTester(func() {
		ui.Column().Pad(20).Gap(24).Children(func() {
			ui.RichText(
				ui.Span{Text: "Details: "},
				ui.LinkSpan("open documentation", func() {}),
			).Key("rt").Width(300).Pad(0)
			ui.Wrap("一二三四五六七八九十 abcdefghijklmnopqrstuvwxyz 这是一段需要裁剪的超长文本内容 abcdefg").
				Key("w").Width(120).Height(22).MaxLines(3, true).Pad(0)
		})
	}, 420, 260)
	eng := tt.Engine()
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	scene := tt.Scene()
	probe.render(scene)
	th := ui.DefaultTheme

	// Link underline drawn by CoreGraphics near Accent color (AA-safe majority).
	var underline *ui.Op
	for i := range scene.Ops {
		op := &scene.Ops[i]
		if op.Kind == ui.OpLine && op.Color == th.Accent && op.X2-op.X > 20 {
			underline = op
			break
		}
	}
	if underline == nil {
		t.Fatal("RichText link underline OpLine not found in scene")
	}
	matches := 0
	samples := 0
	uy := int(math.Round(underline.Y))
	for x := int(underline.X) + 3; x < int(underline.X2)-3; x += 2 {
		for _, yy := range []int{uy, uy - 1} {
			samples++
			if closerTo(probe.px(x, yy), th.Accent, th.Background) {
				matches++
			}
		}
	}
	if samples == 0 || matches*2 < samples {
		t.Fatalf("underline Accent-colored pixel ratio too low: %d/%d", matches, samples)
	}

	// CoreText ellipsis line width fits inside Wrap content width.
	wcr := tt.FindKey("w").Bounds()
	var lastTextOp *ui.Op
	for i := range scene.Ops {
		op := &scene.Ops[i]
		if op.Kind == ui.OpText && op.Text != "" && op.Y >= wcr.Y-1 && op.Y <= wcr.Y+wcr.H+2 {
			lastTextOp = op
		}
	}
	if lastTextOp == nil {
		t.Fatal("expected at least one visible text op inside constrained Wrap")
	}
	mw := (TextMeasurer{}).Measure(lastTextOp.Text, lastTextOp.FontSize, lastTextOp.FontWeight).Width
	if mw > wcr.W+0.5 {
		t.Fatalf("CoreText measured visible line width %v exceeds content width %v: %q", mw, wcr.W, lastTextOp.Text)
	}

	// Clipping: below the 22 pt fixed content area there must be no overflow text pixels
	// (every sampled pixel matches Background, not dark/accent text ink).
	clippedOutsideHits := 0
	probeRows := 0
	for yy := int(wcr.Y+wcr.H) + 3; yy <= int(wcr.Y+wcr.H)+10; yy++ {
		for xx := int(wcr.X); xx < int(wcr.X+wcr.W); xx += 3 {
			probeRows++
			c := probe.px(xx, yy)
			if rgbaDist(c, th.Background) > 30 {
				clippedOutsideHits++
			}
		}
	}
	if probeRows == 0 || clippedOutsideHits > 0 {
		t.Fatalf("text overflowed OpClip bounds outside content rect: %d/%d non-background pixels below clip", clippedOutsideHits, probeRows)
	}

	// Theme switch changes link underline pixel color towards DarkTheme.Accent.
	eng.SetTheme(ui.DarkTheme)
	sceneDark := tt.Scene()
	probe.render(sceneDark)
	darkMatches := 0
	darkSamples := 0
	for x := int(underline.X) + 3; x < int(underline.X2)-3; x += 2 {
		for _, yy := range []int{uy, uy - 1} {
			darkSamples++
			c := probe.px(x, yy)
			if rgbaDist(c, ui.DarkTheme.Accent) < rgbaDist(c, th.Accent) {
				darkMatches++
			}
		}
	}
	if darkSamples == 0 || darkMatches == 0 {
		t.Fatalf("DarkTheme switch did not shift underline pixels toward DarkTheme.Accent: %d/%d", darkMatches, darkSamples)
	}
}
