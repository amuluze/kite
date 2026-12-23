//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestStaticSelectionHighlightAndScrollbarThumbPixels(t *testing.T) {
	load()
	probe := newPixelProbe(t, 320, 240)
	probe.calibrate(t)

	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Gap(12).Children(func() {
			ui.Text("alpha beta gamma").Key("t").Selectable().Width(260).Pad(0)
			ui.Scroll().Key("sc").Width(200).Height(80).Pad(0).Children(func() {
				ui.Column().Gap(4).Children(func() {
					ui.Text("row 1").FontSize(16)
					ui.Text("row 2").FontSize(16)
					ui.Text("row 3").FontSize(16)
					ui.Text("row 4").FontSize(16)
					ui.Text("row 5").FontSize(16)
					ui.Text("row 6").FontSize(16)
					ui.Text("row 7").FontSize(16)
				})
			})
		})
	}, 320, 240)
	eng := tt.Engine()
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	tt.Scene()

	// Double-click word inside selectable Text -> selection highlight rect drawn.
	tb := tt.FindKey("t").Bounds()
	eng.HandleMouseDownCount(tb.X+tb.W*0.3, tb.Y+tb.H/2, 0, 2)
	eng.HandleMouseUp(tb.X+tb.W*0.3, tb.Y+tb.H/2, 0)
	scene := tt.Scene()
	selCol := ui.DefaultTheme.Accent.WithAlpha(0.25)
	var selRect *ui.Rect
	for i := range scene.Ops {
		if scene.Ops[i].Kind == ui.OpRect && scene.Ops[i].Color == selCol {
			r := scene.Ops[i].Rect
			selRect = &r
			break
		}
	}
	if selRect == nil || selRect.W < 4 {
		t.Fatal("expected non-empty static selection highlight rect after double-click")
	}
	probe.render(scene)
	changed, sampled := 0, 0
	for x := int(selRect.X) + 1; x < int(selRect.X+selRect.W)-1; x++ {
		sampled++
		p := probe.px(x, int(selRect.Y)+1)
		if rgbaDist(p, ui.DefaultTheme.Background) > 5 {
			changed++
		}
	}
	if sampled == 0 || changed*2 < sampled {
		t.Fatalf("selection highlight overlay barely changed background pixels: %d/%d", changed, sampled)
	}

	// Overlay scrollbar thumb drawn at right of Scroll, moves after mouse drag.
	scr := tt.FindKey("sc").Bounds()
	thumbColor := ui.DefaultTheme.Muted.WithAlpha(0.36)
	thumbMinY := func(ops []ui.Op) int {
		best := -1
		for _, op := range ops {
			if op.Kind == ui.OpRect && op.Color == thumbColor && op.Rect.W < scr.W {
				y := int(op.Rect.Y)
				if best < 0 || y < best {
					best = y
				}
			}
		}
		return best
	}
	beforeMin := thumbMinY(scene.Ops)
	if beforeMin < 0 {
		t.Fatal("overlay scrollbar thumb not found in scene")
	}
	eng.HandleMouseDown(scr.X+scr.W-4, float64(beforeMin)+12, 0)
	eng.HandleMouseMove(scr.X+scr.W-4, float64(beforeMin)+50)
	eng.HandleMouseUp(scr.X+scr.W-4, float64(beforeMin)+50, 0)
	afterMin := thumbMinY(tt.Scene().Ops)
	if afterMin <= beforeMin {
		t.Fatalf("scrollbar thumb did not move down after drag: before=%d after=%d", beforeMin, afterMin)
	}
}
