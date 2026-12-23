//go:build darwin && !ios

package macos

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/amuluze/kite/ui"
)

func TestPaintSceneBitmap(t *testing.T) {
	load()
	var colorSpaceCreate func() uintptr
	var bitmapCreate func(data uintptr, width, height, bitsPerComponent, bytesPerRow, space uintptr, bitmapInfo uint32) uintptr
	var contextRelease func(ctx uintptr)
	purego.RegisterLibFunc(&colorSpaceCreate, libCG, "CGColorSpaceCreateDeviceRGB")
	purego.RegisterLibFunc(&bitmapCreate, libCG, "CGBitmapContextCreate")
	purego.RegisterLibFunc(&contextRelease, libCG, "CGContextRelease")

	space := colorSpaceCreate()
	if space == 0 {
		t.Fatal("CGColorSpaceCreateDeviceRGB returned nil")
	}
	defer cfRelease(space)

	const w, h = 120, 80
	const bitmapInfo = uint32(4<<12 | 1) // kCGBitmapByteOrder32Big | kCGImageAlphaPremultipliedLast
	pixels := make([]byte, w*h*4)
	ctx := bitmapCreate(uintptr(unsafe.Pointer(&pixels[0])), w, h, 8, w*4, space, bitmapInfo)
	if ctx == 0 {
		t.Fatal("CGBitmapContextCreate returned nil")
	}
	scene := ui.Scene{Width: w, Height: h, Ops: []ui.Op{
		{Kind: ui.OpRect, Rect: ui.Rect{X: 0, Y: 0, W: w, H: h}, Color: ui.ColorWhite},
		{Kind: ui.OpRect, Rect: ui.Rect{X: 10, Y: 10, W: 30, H: 20}, Radius: 4, Color: ui.RGB(255, 0, 0)},
		{Kind: ui.OpStrokeRect, Rect: ui.Rect{X: 60, Y: 10, W: 30, H: 20}, Radius: 3, Width: 2, Color: ui.RGB(0, 255, 0)},
		{Kind: ui.OpLine, X: 10, Y: 45, X2: 100, Y2: 45, Width: 2, Color: ui.RGB(0, 0, 255)},
		{Kind: ui.OpClip, Rect: ui.Rect{X: 10, Y: 25, W: 20, H: 15}},
		{Kind: ui.OpRect, Rect: ui.Rect{X: 10, Y: 25, W: 70, H: 15}, Color: ui.RGB(255, 255, 0)},
		{Kind: ui.OpUnclip},
		{Kind: ui.OpText, X: 70, Y: 65, Text: "Kite", FontSize: 14, FontWeight: ui.WeightRegular, Color: ui.ColorBlack},
	}}
	PaintScene(ctx, w, h, scene)
	runtime.KeepAlive(pixels)
	contextRelease(ctx)

	var red, green, blue, yellow, black int
	for i := 0; i+3 < len(pixels); i += 4 {
		r, g, b, a := int(pixels[i]), int(pixels[i+1]), int(pixels[i+2]), int(pixels[i+3])
		if a < 200 {
			continue
		}
		switch {
		case r > 200 && g < 60 && b < 60:
			red++
		case g > r+40 && g > b+40:
			green++
		case b > r+40 && b > g+40:
			blue++
		case r > 200 && g > 200 && b < 80:
			yellow++
		case r < 80 && g < 80 && b < 80:
			black++
		}
	}
	if red < 100 {
		t.Fatalf("rounded rect pixels = %d, want > 100", red)
	}
	if green == 0 {
		t.Fatal("stroked rounded rect painted no green pixels")
	}
	if blue == 0 {
		t.Fatal("line painted no blue pixels")
	}
	if yellow < 150 || yellow > 450 {
		t.Fatalf("clipped yellow pixels = %d, want about 300", yellow)
	}
	if black < 10 {
		t.Fatalf("text painted %d black pixels, want > 10", black)
	}
	PaintScene(0, w, h, scene)
}
