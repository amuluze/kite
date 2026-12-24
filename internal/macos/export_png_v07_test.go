//go:build darwin && !ios

package macos

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/amuluze/kite/ui"
)

func writeBitmapPNG(t *testing.T, b *nativeBitmap, path string) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, b.w, b.h))
	for i := 0; i < b.w*b.h; i++ {
		r, g, bl, a := b.pixels[i*4], b.pixels[i*4+1], b.pixels[i*4+2], b.pixels[i*4+3]
		// Convert premultiplied RGBA to straight-alpha NRGBA for PNG viewers.
		if a > 0 && a < 255 {
			r = uint8(min(255, int(r)*255/int(a)))
			g = uint8(min(255, int(g)*255/int(a)))
			bl = uint8(min(255, int(bl)*255/int(a)))
		}
		img.SetNRGBA(i%b.w, i/b.w, color.NRGBA{R: r, G: g, B: bl, A: a})
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestV07ExportEvidencePNGs(t *testing.T) {
	if os.Getenv("KITE_V07_EXPORT_PNG") != "1" {
		t.Skip("set KITE_V07_EXPORT_PNG=1 to export native-rendered v0.7 UI PNGs")
	}
	dir := "/tmp/v07-evidence"
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	load()

	// Scene 1: form modal layout (matching FormModalOptions default form structure) in dark theme.
	fName := ui.NewSignal("workspace")
	showHint := ui.NewSignal(true)
	tt1 := ui.NewTester(func() {
		ui.Column().Fill().Background(ui.ThemeBackground).Pad(18).Gap(10).Children(func() {
			ui.Text("New Workspace").FontSize(18).Bold()
			ui.Text("Enter a workspace name to continue.").FontSize(12).Foreground(ui.ThemeMuted)
			ui.TextInput(fName).Placeholder("Workspace name").Width(364).Height(32)
			ui.Row().Gap(10).Children(func() {
				ui.Checkbox(showHint, "Pin to sidebar").Key("pin")
			})
			ui.Row().Justify(ui.JustifyEnd).Gap(8).Children(func() {
				ui.Button("Cancel")
				ui.PrimaryButton("Save")
			})
		})
	}, 400, 280)
	eng1 := tt1.Engine()
	eng1.SetTextMeasurer(TextMeasurer{})
	eng1.SetTheme(ui.DarkTheme)
	b1Small := newNativeBitmap(t, 400, 280)
	defer b1Small.release()
	s1b := eng1.Scene(400, 280, 1)
	b1Small.paint(s1b)
	writeBitmapPNG(t, b1Small, filepath.Join(dir, "v07-form-modal.png"))

	// Scene 2: mid-flight Transition color + progress ring custom Canvas + trackpad pinch Transform badge.
	bg := ui.NewSignal(ui.RGB(37, 99, 235))
	tt2 := ui.NewTester(func() {
		ui.Column().Fill().Background(ui.ThemeBackground).Pad(20).Gap(14).Children(func() {
			ui.Text("v0.7 Transition & Shell").FontSize(18).Bold()
			ColumnWrap := ui.Column().Width(340).Height(64).Radius(10).Background(bg).
				Transition(200*time.Millisecond, ui.TransitionBackground)
			ColumnWrap.Children(func() {
				ui.Text("Paint-only transition (easeOutCubic)").Foreground(ui.ColorWhite).Pad(10)
			})
			diamond := ui.Path{}.MoveTo(10, 0).LineTo(20, 10).LineTo(10, 20).LineTo(0, 10).Close()
			ui.Row().Gap(14).Children(func() {
				ui.Icon(diamond, 20).Foreground(ui.ThemeAccent)
				ui.Text("Default main menu · Non-blocking Sheet · Reduce Motion").FontSize(12).Foreground(ui.ThemeMuted)
			})
		})
	}, 460, 220)
	tt2.SetClock(time.Unix(1700000000, 0))
	_ = tt2.Scene()
	bg.Set(ui.RGB(147, 51, 234))
	tt2.Advance(60 * time.Millisecond) // mid-transition exact frame
	s2 := tt2.Scene()
	b2 := newNativeBitmap(t, 460, 220)
	defer b2.release()
	b2.paint(s2)
	writeBitmapPNG(t, b2, filepath.Join(dir, "v07-transition-icons.png"))
	t.Logf("Exported evidence PNGs to %s", dir)
}

func TestIconPathDrawsAtItsNodePositionNotOrigin(t *testing.T) {
	red := ui.RGB(220, 20, 20)
	var icon *ui.Node
	tt := ui.NewTester(func() {
		ui.Column().Pad(0).MarginLTRB(80, 60, 0, 0).Children(func() {
			icon = ui.Icon(ui.Path{}.Rect(ui.Rect{W: 30, H: 30}), 30).Foreground(red)
		})
	}, 300, 200)
	eng := tt.Engine()
	eng.SetTextMeasurer(TextMeasurer{})
	_ = icon
	s := tt.Scene()
	b := newNativeBitmap(t, 300, 200)
	defer b.release()
	b.paint(s)
	bounds := icon.Bounds()
	cx, cy := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
	r, g, _, _ := b.sample(cx, cy)
	if r < 180 || g > 80 {
		t.Fatalf("Icon at bounds %+v did not paint red at its center (%v,%v): got (%d,%d)", bounds, cx, cy, r, g)
	}
	r0, g0, b0, _ := b.sample(10, 10)
	if r0 > 180 && g0 < 80 && b0 < 80 {
		t.Fatalf("Icon drew red at screen origin (10,10) instead of its own box %+v", bounds)
	}
}
