//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestBitmapCustomButtonStyleWinsOverGenericHover(t *testing.T) {
	load()
	probe := newPixelProbe(t, 260, 140)
	probe.calibrate(t)

	bgC := ui.Hex("#1f5f3a") // deep green explicit background
	hoverC := ui.Hex("#2c789f")
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Gap(10).Children(func() {
			ui.Button("ExplicitBG").Key("b1").Width(180).Height(34).Background(bgC)
			ui.Button("WhenHover").Key("b2").Width(180).Height(34).Style(ui.StyleWhen(ui.Hovered(), ui.Background(hoverC)))
		})
	}, 260, 140)
	eng := tt.Engine()
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	// Hover b1 (explicit background) -> interior fill must stay bgC, not Theme.Hover.
	b1 := tt.FindKey("b1").Bounds()
	eng.HandleMouseMove(b1.X+20, b1.Y+b1.H/2)
	scene1 := eng.Scene(260, 140, 1)
	probe.render(scene1)
	c1 := probe.px(int(b1.X)+6, int(b1.Y)+int(b1.H)/2)
	want1 := [3]int{int(bgC.R*255 + 0.5), int(bgC.G*255 + 0.5), int(bgC.B*255 + 0.5)}
	for i := 0; i < 3; i++ {
		diff := int(c1[i]) - want1[i]
		if diff < -12 || diff > 12 {
			t.Fatalf("explicit background hover pixel channel %d = %d, want ~%d (bgC=%v px=%v)", i, c1[i], want1[i], want1, c1)
		}
	}

	// Hover b2 (StyleWhen(Hovered(), Background(hoverC))) -> interior fill must be hoverC.
	b2 := tt.FindKey("b2").Bounds()
	eng.HandleMouseMove(b2.X+20, b2.Y+b2.H/2)
	scene2 := eng.Scene(260, 140, 1)
	probe.render(scene2)
	c2 := probe.px(int(b2.X)+6, int(b2.Y)+int(b2.H)/2)
	want2 := [3]int{int(hoverC.R*255 + 0.5), int(hoverC.G*255 + 0.5), int(hoverC.B*255 + 0.5)}
	for i := 0; i < 3; i++ {
		diff := int(c2[i]) - want2[i]
		if diff < -12 || diff > 12 {
			t.Fatalf("StyleWhen(Hovered()) hover pixel channel %d = %d, want ~%d (got px=%v)", i, c2[i], want2[i], c2)
		}
	}

}
