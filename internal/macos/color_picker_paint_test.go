//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestPaintSceneColorPickerRealCoreGraphicsPixels(t *testing.T) {
	sig := ui.NewSignal(ui.Hex("#007AFF"))
	tt := ui.NewTester(func() {
		ui.Column().Fill().Pad(14).Children(func() {
			ui.ColorPicker(sig).Key("cp").Alpha(true).Width(196).Swatches(
				ui.Hex("#FF0000"), ui.Hex("#00FF00"), ui.Hex("#0000FF"),
			)
		})
	}, 240, 340)
	eng := tt.Engine()
	defer eng.Close()
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)

	probe := newPixelProbe(t, 240, 340)
	probe.calibrate(t)
	probe.render(tt.Scene())

	// Bounds from layout; default ColorPicker inner padding is 10 pt on each side.
	b := tt.FindKey("cp").Bounds()
	if b.W <= 0 {
		t.Fatal("ColorPicker bounds empty")
	}
	svX := b.X + 10
	svY := b.Y + 10
	svW := b.W - 20
	svH := svW * 0.82

	// Top-left of SV for blue hue must be white (S→0, V→1), far from handles.
	topLeft := probe.px(int(svX+7), int(svY+7))
	if topLeft[0] < 230 || topLeft[1] < 230 || topLeft[2] < 230 {
		t.Fatalf("SV top-left expected near-white, got RGBA=%v", topLeft)
	}
	// Hue bar left region (low hue ~ red) and pure green at 1/3, blue at 2/3 (knob is at H≈211 ~58.6%).
	hueY := int(svY + svH + 8 + 7)
	redEnd := probe.px(int(svX+4), hueY)
	greenMid := probe.px(int(svX+svW/3), hueY)
	blueRight := probe.px(int(svX+0.667*svW), hueY)
	if redEnd[0] < 180 || redEnd[1] > 110 || redEnd[2] > 80 {
		t.Fatalf("hue bar left expected red-ish, got RGBA=%v", redEnd)
	}
	if greenMid[1] < 170 || greenMid[0] > 80 {
		t.Fatalf("hue bar 1/3 expected green-ish, got RGBA=%v", greenMid)
	}
	if blueRight[2] < 180 || blueRight[0] > 80 {
		t.Fatalf("hue bar 2/3 expected blue-ish, got RGBA=%v", blueRight)
	}

	// Preview chip is below alpha bar; check hex string and chip colors exist via scene ops count sanity.
	scene := tt.Scene()
	opCount := 0
	hasHex := false
	for _, op := range scene.Ops {
		if op.Kind == ui.OpRect || op.Kind == ui.OpStrokeRect {
			opCount++
		}
		if op.Kind == ui.OpText && len(op.Text) == 9 && op.Text[0] == '#' {
			hasHex = true
		}
	}
	if !hasHex || opCount < 700 {
		t.Fatalf("expected rich ColorPicker paint ops (got %d ops, hasHex=%v)", opCount, hasHex)
	}
}
