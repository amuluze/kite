//go:build darwin && !ios

package macos

import (
	"math"
	"runtime"
	"slices"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/amuluze/kite/ui"
)

// RetainedPainter keeps a persistent CPU bitmap per native window and repaints
// only the damaged regions when consecutive Scenes differ in a small set of leaf
// ops, presenting the bitmap in one blit. Non-leaf structure/table changes fall
// back to repainting the full backing bitmap (never leaving stale pixels).
type RetainedPainter struct {
	bmpCtx   uintptr
	pixels   []byte
	pinner   *runtime.Pinner
	physW    int
	physH    int
	logicalW float64
	logicalH float64
	scale    float64

	prevOps  []ui.Op
	prevSnap paintTablesSnap

	closed bool

	// Per-frame diagnostics (main-thread only).
	lastFullRedraw     bool
	lastDrawnOps       int
	partialFrames      int
	lastPartialDrawOps int
}

type pathKeyEntry struct {
	hash uint64
	n    int
}

type paintTablesSnap struct {
	pathKeys   []pathKeyEntry
	pathStyles []ui.PathStyle
	images     []ui.ImageOp
	shadows    []ui.Shadow
	gradients  []ui.LinearGradient
	transforms []ui.AffineTransform
}

func fillPathKeys(dst []pathKeyEntry, paths []ui.Path) []pathKeyEntry {
	if cap(dst) < len(paths) {
		dst = make([]pathKeyEntry, len(paths))
	} else {
		dst = dst[:len(paths)]
	}
	for i, p := range paths {
		dst[i] = pathKeyEntry{hash: p.Hash(), n: len(p.Commands())}
	}
	return dst
}

func equalPathKeys(keys []pathKeyEntry, paths []ui.Path) bool {
	if len(keys) != len(paths) {
		return false
	}
	for i, p := range paths {
		if keys[i].hash != p.Hash() || keys[i].n != len(p.Commands()) {
			return false
		}
	}
	return true
}

func snapshotTables(s paintTablesSnap, scene ui.Scene) paintTablesSnap {
	s.pathKeys = fillPathKeys(s.pathKeys, scene.Paths)
	s.pathStyles = append(s.pathStyles[:0], scene.PathStyles...)
	s.images = append(s.images[:0], scene.Images...)
	s.shadows = append(s.shadows[:0], scene.Shadows...)
	s.gradients = append(s.gradients[:0], scene.Gradients...)
	s.transforms = append(s.transforms[:0], scene.Transforms...)
	return s
}

func (s paintTablesSnap) equalTo(scene ui.Scene) bool {
	if !equalPathKeys(s.pathKeys, scene.Paths) ||
		!slices.Equal(s.images, scene.Images) ||
		!slices.Equal(s.shadows, scene.Shadows) ||
		!slices.Equal(s.transforms, scene.Transforms) ||
		len(s.pathStyles) != len(scene.PathStyles) ||
		len(s.gradients) != len(scene.Gradients) {
		return false
	}
	for i, ps := range scene.PathStyles {
		a := s.pathStyles[i]
		if a.FillColor != ps.FillColor || a.FillRule != ps.FillRule || a.StrokeColor != ps.StrokeColor ||
			a.StrokeWidth != ps.StrokeWidth || a.LineCap != ps.LineCap || a.LineJoin != ps.LineJoin ||
			a.DashPhase != ps.DashPhase || !slices.Equal(a.Dash, ps.Dash) {
			return false
		}
	}
	for i, g := range scene.Gradients {
		a := s.gradients[i]
		if a.StartX != g.StartX || a.StartY != g.StartY || a.EndX != g.EndX || a.EndY != g.EndY || !slices.Equal(a.Stops, g.Stops) {
			return false
		}
	}
	return true
}

var (
	retainOnce sync.Once

	cgCreateBitmapContext func(data uintptr, width, height, bitsPerComp, bytesPerRow, space uintptr, bitmapInfo uint32) uintptr
	cgReleaseContextAddr  uintptr
	cgBitmapImageAddr     uintptr
	cgClearRect           func(ctx uintptr, r NSRect)
	cgScaleCTM            func(ctx uintptr, sx, sy float64)
	cgTranslateCTM        func(ctx uintptr, tx, ty float64)
)

const bitmapByteOrder32BigPremulLast = uint32(4<<12 | 1) // kCGBitmapByteOrder32Big | kCGImageAlphaPremultipliedLast

func loadRetainedFuncs() {
	load()
	retainOnce.Do(func() {
		purego.RegisterLibFunc(&cgCreateBitmapContext, libCG, "CGBitmapContextCreate")
		cgReleaseContextAddr = mustSym(libCG, "CGContextRelease")
		cgBitmapImageAddr = mustSym(libCG, "CGBitmapContextCreateImage")
		purego.RegisterLibFunc(&cgClearRect, libCG, "CGContextClearRect")
		purego.RegisterLibFunc(&cgScaleCTM, libCG, "CGContextScaleCTM")
		purego.RegisterLibFunc(&cgTranslateCTM, libCG, "CGContextTranslateCTM")
	})
}

func newRetainedPainter() *RetainedPainter {
	loadRetainedFuncs()
	return &RetainedPainter{}
}

func (p *RetainedPainter) releaseBacking() {
	if p.bmpCtx != 0 {
		purego.SyscallN(cgReleaseContextAddr, p.bmpCtx)
		p.bmpCtx = 0
	}
	if p.pinner != nil {
		p.pinner.Unpin()
		p.pinner = nil
	}
	p.pixels = nil
}

// Close releases the retained backing context. It is idempotent; subsequent
// Paint calls fall back to direct full painting into the target context.
func (p *RetainedPainter) Close() {
	if p == nil || p.closed {
		return
	}
	p.closed = true
	p.releaseBacking()
	p.prevOps = nil
	p.prevSnap = paintTablesSnap{}
}

func (p *RetainedPainter) ensureBacking(viewW, viewH, scale float64) (ready bool, created bool) {
	pw := int(math.Ceil(viewW * scale))
	ph := int(math.Ceil(viewH * scale))
	if pw <= 0 || ph <= 0 {
		return false, false
	}
	if p.bmpCtx != 0 && p.physW == pw && p.physH == ph && math.Abs(p.scale-scale) < 1e-9 {
		return true, false
	}
	p.releaseBacking()
	pixels := make([]byte, pw*ph*4)
	pinner := &runtime.Pinner{}
	pinner.Pin(&pixels[0])
	ctx := cgCreateBitmapContext(uintptr(unsafe.Pointer(&pixels[0])), uintptr(pw), uintptr(ph), 8, uintptr(pw*4), cgColorSpace, bitmapByteOrder32BigPremulLast)
	if ctx == 0 {
		pinner.Unpin()
		return false, false
	}
	p.bmpCtx = ctx
	p.pixels = pixels
	p.pinner = pinner
	p.physW, p.physH = pw, ph
	p.logicalW, p.logicalH, p.scale = viewW, viewH, scale
	cgScaleCTM(p.bmpCtx, scale, scale)
	return true, true
}

// Paint presents scene to target ctx via the retained backing bitmap.
func (p *RetainedPainter) Paint(targetCtx uintptr, viewW, viewH, scale float64, scene ui.Scene) {
	if targetCtx == 0 {
		return
	}
	if p == nil || p.closed || viewW <= 0 || viewH <= 0 || math.IsNaN(scale) || scale <= 0 {
		PaintScene(targetCtx, viewW, viewH, scene)
		return
	}
	if p.bmpCtx != 0 && targetCtx == p.bmpCtx {
		PaintScene(targetCtx, viewW, viewH, scene)
		return
	}
	ready, freshBacking := p.ensureBacking(viewW, viewH, scale)
	if !ready || p.bmpCtx == 0 {
		PaintScene(targetCtx, viewW, viewH, scene)
		return
	}

	if freshBacking || p.prevOps == nil {
		p.fullRedrawBacking(viewW, viewH, scene)
	} else {
		damage, identical, full := computeSceneDamage(p.prevOps, scene.Ops, p.prevSnap, scene, viewW, viewH, scale)
		switch {
		case identical:
			p.lastFullRedraw = false
			p.lastDrawnOps = 0
		case full:
			p.fullRedrawBacking(viewW, viewH, scene)
		default:
			cgSaveGState(p.bmpCtx)
			cgRect := toCGRect(damage, viewH)
			cgClipToRect(p.bmpCtx, cgRect)
			cgClearRect(p.bmpCtx, cgRect)
			spans, ok := buildSceneSpanTable(scene, viewW, viewH)
			if !ok {
				cgRestoreGState(p.bmpCtx)
				p.fullRedrawBacking(viewW, viewH, scene)
			} else {
				p.lastDrawnOps = paintOps(p.bmpCtx, viewW, viewH, scene, spans, damage, true)
				p.lastPartialDrawOps = p.lastDrawnOps
				p.partialFrames++
				p.lastFullRedraw = false
				cgRestoreGState(p.bmpCtx)
				p.prevOps = append(p.prevOps[:0], scene.Ops...)
				p.prevSnap = snapshotTables(p.prevSnap, scene)
			}
		}
	}

	p.presentBacking(targetCtx, viewW, viewH)
}

func (p *RetainedPainter) fullRedrawBacking(viewW, viewH float64, scene ui.Scene) {
	cgSaveGState(p.bmpCtx)
	full := toCGRect(ui.Rect{W: viewW, H: viewH}, viewH)
	cgClearRect(p.bmpCtx, full)
	paintOps(p.bmpCtx, viewW, viewH, scene, nil, ui.Rect{}, false)
	cgRestoreGState(p.bmpCtx)
	p.prevOps = append(p.prevOps[:0], scene.Ops...)
	p.prevSnap = snapshotTables(p.prevSnap, scene)
	p.lastFullRedraw = true
	p.lastDrawnOps = len(scene.Ops)
}

// presentBacking blits the backing bitmap upright into target ctx's logical
// coordinate space (bottom-left origin user space).
func (p *RetainedPainter) presentBacking(targetCtx uintptr, viewW, viewH float64) {
	img, _, _ := purego.SyscallN(cgBitmapImageAddr, p.bmpCtx)
	if img == 0 {
		return
	}
	// CGBitmapContextCreateImage shares the context's bottom-left coordinate
	// convention, so CGContextDrawImage into the logical window rect needs no flip.
	cgContextDrawImage(targetCtx, NSRect{Size: NSSize{Width: viewW, Height: viewH}}, img)
	cfRelease(img)
}

// computeSceneDamage returns (rect, identical, fullRedraw). It only computes a
// partial damage rect when Op count, span scopes and all non-Op tables are
// unchanged so leaf-level replacements cannot leak stale pixels outside damage.
func computeSceneDamage(prevOps, curOps []ui.Op, snap paintTablesSnap, scene ui.Scene, viewW, viewH, scale float64) (ui.Rect, bool, bool) {
	full := ui.Rect{W: viewW, H: viewH}
	if prevOps == nil || len(prevOps) != len(curOps) || !snap.equalTo(scene) {
		return full, false, true
	}
	n := len(prevOps)
	first := 0
	for first < n && prevOps[first] == curOps[first] {
		first++
	}
	if first == n {
		return ui.Rect{}, true, false
	}
	last := n - 1
	for last >= first && prevOps[last] == curOps[last] {
		last--
	}
	var damage ui.Rect
	for i := first; i <= last; i++ {
		for _, op := range [2]ui.Op{prevOps[i], curOps[i]} {
			if isSpanPushKind(op.Kind) || isSpanPopKind(op.Kind) {
				return full, false, true
			}
			b, ok := leafOpPaintBounds(op, scene)
			if !ok {
				return full, false, true
			}
			damage = paintUnionRect(damage, b)
		}
	}
	damage = paintExpandRect(damage, 6)
	damage = intersectRectClamp(damage, full)
	if scale > 0 && damage.W > 0 && damage.H > 0 {
		// Snap outward to integer physical pixels so the clip/clear boundary has
		// no fractional-pixel alpha coverage seam.
		x0 := math.Floor(damage.X*scale) / scale
		y0 := math.Floor(damage.Y*scale) / scale
		x1 := math.Ceil((damage.X+damage.W)*scale) / scale
		y1 := math.Ceil((damage.Y+damage.H)*scale) / scale
		damage = intersectRectClamp(ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}, full)
	}
	if damage.W <= 0 || damage.H <= 0 {
		return full, false, true
	}
	if damage.W*damage.H > 0.55*viewW*viewH {
		return full, false, true
	}
	return damage, false, false
}

func intersectRectClamp(r, bounds ui.Rect) ui.Rect {
	x0 := math.Max(r.X, bounds.X)
	y0 := math.Max(r.Y, bounds.Y)
	x1 := math.Min(r.X+r.W, bounds.X+bounds.W)
	y1 := math.Min(r.Y+r.H, bounds.Y+bounds.H)
	if x1 <= x0 || y1 <= y0 {
		return ui.Rect{}
	}
	return ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// PaintScene renders scene into ctx using this window's retained painter.
// It lives on internal/macos.Window (not part of G8); public macos.PaintScene
// keeps its original full-draw contract.
// minOpsForRetainedWindow is the crossover above which retained partial repaint
// beats direct full CoreGraphics painting (measured crossover ~50-80 ops on M1
// Pro: 38 ops direct full ~0.42ms vs retained ~0.45ms; 362 ops direct full
// ~2.45ms vs retained ~0.74ms).
const minOpsForRetainedWindow = 80

func (p *RetainedPainter) resetHistory() {
	p.prevOps = nil
}

// RetainedPartialFrames returns cumulative partial-damage repaints completed by
// this window's retained painter (0 until the painter activates).
func (w *Window) RetainedPartialFrames() int {
	if w == nil || w.painter == nil {
		return 0
	}
	return w.painter.partialFrames
}

func (w *Window) PaintScene(ctx uintptr, viewW, viewH, scale float64, scene ui.Scene) {
	if w == nil || w.closed.Load() || ctx == 0 {
		PaintScene(ctx, viewW, viewH, scene)
		return
	}
	if len(scene.Ops) < minOpsForRetainedWindow {
		if w.painter != nil {
			w.painter.resetHistory()
		}
		PaintScene(ctx, viewW, viewH, scene)
		return
	}
	if w.painter == nil {
		w.painter = newRetainedPainter()
	}
	w.painter.Paint(ctx, viewW, viewH, scale, scene)
}
