//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestBitmapMarginMinMaxButtonKeepsTextInsideButton(t *testing.T) {
	load()
	probe := newPixelProbe(t, 240, 120)
	probe.calibrate(t)

	tt := ui.NewTester(func() {
		ui.Row().Key("row").Width(220).Height(90).Pad(8).Gap(8).Children(func() {
			ui.Button("Wide Action").Key("btn").Style(
				ui.Margin(6),
				ui.MinWidth(ui.Px(90)),
				ui.MaxWidth(ui.Percent(60)),
				ui.Shrink(1),
			)
			ui.Button("Next").Key("b2").Style(ui.Margin(4), ui.NoShrink())
		})
	}, 240, 120)
	eng := tt.Engine()
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	scene := tt.Scene()
	probe.render(scene)

	row := tt.FindKey("row").Bounds()
	btn := tt.FindKey("btn").Bounds()
	b2 := tt.FindKey("b2").Bounds()
	if row.W != 220 || btn.W < 90 || btn.W > 0.6*(220-16)+1e-6 {
		t.Fatalf("Margin/MinMax geometry outside bounds: row=%+v btn=%+v maxAllowed=%v", row, btn, 0.6*(220-16))
	}
	if b2.X < btn.X+btn.W {
		t.Fatalf("button bounds overlapped despite margins: btn=%+v b2=%+v", btn, b2)
	}
	// Row PaddingLeft 8 + MarginLeft 6 -> button outer frame starts at row.X + 14.
	if btn.X < row.X+8+6-1e-6 {
		t.Fatalf("button frame encroached on its own margin/row padding: btn.X=%v row=%+v", btn.X, row)
	}

	// Count dark text-ink pixels and assert ink stays well inside button outer frame.
	darkInBox := 0
	darkInEdge := 0
	for y := int(btn.Y) + 1; y < int(btn.Y+btn.H)-1; y++ {
		for x := int(btn.X) + 1; x < int(btn.X+btn.W)-1; x++ {
			c := probe.px(x, y)
			if c[0] > 110 || c[1] > 110 || c[2] > 110 {
				continue
			}
			darkInBox++
			if float64(x) < btn.X+6 || float64(x) > btn.X+btn.W-6 {
				darkInEdge++
			}
		}
	}
	if darkInBox < 20 {
		t.Fatalf("button label ink not found (%d dark pixels); btn=%+v", darkInBox, btn)
	}
	if darkInEdge > 0 {
		t.Fatalf("button text bled into outer 6pt frame edge (%d px) for btn=%+v", darkInEdge, btn)
	}
}
