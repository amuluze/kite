//go:build darwin && !ios

package macos

import (
	"runtime"
	"sync"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/amuluze/kite/ui"
)

var (
	bitmapOnce              sync.Once
	cgColorSpaceCreateRGB   func() uintptr
	cgBitmapContextCreateFn func(data uintptr, width, height, bpc, bytesPerRow, space uintptr, info uint32) uintptr
	cgContextReleaseFn      func(ctx uintptr)
)

type bitmapCanvas struct {
	ctx    uintptr
	space  uintptr
	pixels []byte
}

func newBitmapCanvas(width, height int) *bitmapCanvas {
	load()
	bitmapOnce.Do(func() {
		purego.RegisterLibFunc(&cgColorSpaceCreateRGB, libCG, "CGColorSpaceCreateDeviceRGB")
		purego.RegisterLibFunc(&cgBitmapContextCreateFn, libCG, "CGBitmapContextCreate")
		purego.RegisterLibFunc(&cgContextReleaseFn, libCG, "CGContextRelease")
	})
	pixels := make([]byte, width*height*4)
	space := cgColorSpaceCreateRGB()
	const bitmapInfo = uint32(4<<12 | 1) // kCGBitmapByteOrder32Big | kCGImageAlphaPremultipliedLast
	ctx := cgBitmapContextCreateFn(uintptr(unsafe.Pointer(&pixels[0])), uintptr(width), uintptr(height), 8, uintptr(width*4), space, bitmapInfo)
	if ctx == 0 {
		panic("CGBitmapContextCreate returned nil")
	}
	return &bitmapCanvas{ctx: ctx, space: space, pixels: pixels}
}

func (c *bitmapCanvas) release() {
	if c == nil || c.ctx == 0 {
		return
	}
	cgContextReleaseFn(c.ctx)
	cfRelease(c.space)
	c.ctx = 0
}

func nativeBenchEngine() (*ui.Engine, *ui.Signal[string], func()) {
	load()
	label := ui.NewSignal("short")
	view := func() {
		ui.Column().Fill().Pad(16).Gap(4).Children(func() {
			ui.Text(label).Key("label")
			for i := 0; i < 40; i++ {
				ui.Textf("Row %02d", i).FontSize(14)
			}
		})
	}
	e := ui.NewEngine(view, 480, 320)
	e.SetTextMeasurer(TextMeasurer{})
	e.Build()
	e.Scene(480, 320, 1)
	return e, label, e.Close
}

func BenchmarkCoreTextLayoutUpdate(b *testing.B) {
	e, label, closeEngine := nativeBenchEngine()
	defer closeEngine()
	values := []string{"short", "a much longer label"}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		label.Set(values[i&1])
		i++
		e.Scene(480, 320, 1)
	}
}

func BenchmarkCoreTextPaintCached(b *testing.B) {
	canvas := newBitmapCanvas(480, 320)
	defer canvas.release()
	e, _, closeEngine := nativeBenchEngine()
	defer closeEngine()
	scene := e.Scene(480, 320, 1)
	b.ReportAllocs()
	for b.Loop() {
		PaintScene(canvas.ctx, 480, 320, scene)
	}
	runtime.KeepAlive(canvas)
}

func BenchmarkCoreTextLayoutAndPaint(b *testing.B) {
	canvas := newBitmapCanvas(480, 320)
	defer canvas.release()
	e, label, closeEngine := nativeBenchEngine()
	defer closeEngine()
	values := []string{"short", "a much longer label"}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		label.Set(values[i&1])
		i++
		scene := e.Scene(480, 320, 1)
		PaintScene(canvas.ctx, 480, 320, scene)
	}
	runtime.KeepAlive(canvas)
}
