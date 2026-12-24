//go:build darwin && !ios

package macos

import (
	"math"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/amuluze/kite/ui"
)

type CGSize = NSSize

var (
	cgConcatCTM                   func(ctx uintptr, t ui.AffineTransform)
	cgSetAlpha                    func(ctx uintptr, alpha float64)
	cgBeginTransparencyLayer      func(ctx uintptr, auxiliaryInfo uintptr)
	cgEndTransparencyLayer        func(ctx uintptr)
	cgClip                        func(ctx uintptr)
	cgSetInterpolationQuality     func(ctx uintptr, quality int32)
	cgSetCharacterSpacing         func(ctx uintptr, spacing float64)
	cgSetShadowWithColor          func(ctx uintptr, offset CGSize, blur float64, colorRef uintptr)
	cgSetLineJoin                 func(ctx uintptr, join int32)
	cgSetLineDash                 func(ctx uintptr, phase float64, lengths uintptr, count uintptr)
	cgContextDrawPath             func(ctx uintptr, mode int32)
	cgGradientCreateWithColors    func(space uintptr, components uintptr, locations uintptr, count uintptr) uintptr
	cgContextDrawLinearGradient   func(ctx, grad uintptr, start, end NSPoint, options uint32)
	cgColorSpaceCreateDeviceRGBFn func() uintptr
	cgColorCreate                 func(space uintptr, components uintptr) uintptr
	cgDataProviderCreateWithCF    func(data uintptr) uintptr
	cgImageCreate                 func(width, height, bitsPerComp, bitsPerPixel, bytesPerRow uintptr, space uintptr, bitmapInfo uint32, provider uintptr, decode uintptr, shouldInterpolate uint8, intent int32) uintptr
	cgContextDrawImage            func(ctx uintptr, rect NSRect, img uintptr)
	cgPathCreateMutable           func() uintptr
	cgPathMoveToPoint             func(path, m uintptr, x, y float64)
	cgPathAddLineToPoint          func(path, m uintptr, x, y float64)
	cgPathAddQuadCurveToPoint     func(path, m uintptr, cx, cy, x, y float64)
	cgPathAddCurveToPoint         func(path, m uintptr, c1x, c1y, c2x, c2y, x, y float64)
	cgPathCloseSubpath            func(path uintptr)
	cgSetTextDrawingMode          func(ctx uintptr, mode int32)

	ctForegroundFromContextAttr id
	cfBoolTrueVal               id

	// cgColorSpace is a process-lifetime DeviceRGB color space (never released).
	cgColorSpace uintptr
)

func loadPrimitiveCGFuncs() {
	purego.RegisterLibFunc(&cgConcatCTM, libCG, "CGContextConcatCTM")
	purego.RegisterLibFunc(&cgSetAlpha, libCG, "CGContextSetAlpha")
	purego.RegisterLibFunc(&cgBeginTransparencyLayer, libCG, "CGContextBeginTransparencyLayer")
	purego.RegisterLibFunc(&cgEndTransparencyLayer, libCG, "CGContextEndTransparencyLayer")
	purego.RegisterLibFunc(&cgClip, libCG, "CGContextClip")
	purego.RegisterLibFunc(&cgSetInterpolationQuality, libCG, "CGContextSetInterpolationQuality")
	purego.RegisterLibFunc(&cgSetCharacterSpacing, libCG, "CGContextSetCharacterSpacing")
	purego.RegisterLibFunc(&cgSetShadowWithColor, libCG, "CGContextSetShadowWithColor")
	purego.RegisterLibFunc(&cgSetLineJoin, libCG, "CGContextSetLineJoin")
	purego.RegisterLibFunc(&cgSetLineDash, libCG, "CGContextSetLineDash")
	purego.RegisterLibFunc(&cgContextDrawPath, libCG, "CGContextDrawPath")
	purego.RegisterLibFunc(&cgGradientCreateWithColors, libCG, "CGGradientCreateWithColorComponents")
	purego.RegisterLibFunc(&cgContextDrawLinearGradient, libCG, "CGContextDrawLinearGradient")
	purego.RegisterLibFunc(&cgColorSpaceCreateDeviceRGBFn, libCG, "CGColorSpaceCreateDeviceRGB")
	purego.RegisterLibFunc(&cgColorCreate, libCG, "CGColorCreate")
	purego.RegisterLibFunc(&cgDataProviderCreateWithCF, libCG, "CGDataProviderCreateWithCFData")
	purego.RegisterLibFunc(&cgImageCreate, libCG, "CGImageCreate")
	purego.RegisterLibFunc(&cgContextDrawImage, libCG, "CGContextDrawImage")
	purego.RegisterLibFunc(&cgPathCreateMutable, libCG, "CGPathCreateMutable")
	purego.RegisterLibFunc(&cgPathMoveToPoint, libCG, "CGPathMoveToPoint")
	purego.RegisterLibFunc(&cgPathAddLineToPoint, libCG, "CGPathAddLineToPoint")
	purego.RegisterLibFunc(&cgPathAddQuadCurveToPoint, libCG, "CGPathAddQuadCurveToPoint")
	purego.RegisterLibFunc(&cgPathAddCurveToPoint, libCG, "CGPathAddCurveToPoint")
	purego.RegisterLibFunc(&cgPathCloseSubpath, libCG, "CGPathCloseSubpath")
	purego.RegisterLibFunc(&cgSetTextDrawingMode, libCG, "CGContextSetTextDrawingMode")
	cgColorSpace = cgColorSpaceCreateDeviceRGBFn()
	ctForegroundFromContextAttr = frameworkConst(libCT, "kCTForegroundColorFromContextAttributeName")
	cfBoolTrueVal = frameworkConst(libCF, "kCFBooleanTrue")
}

// CGPathDrawingMode constants from CoreGraphics CGContext.h:
// kCGPathFill=0, kCGPathEOFill=1, kCGPathStroke=2, kCGPathFillStroke=3, kCGPathEOFillStroke=4.
const (
	cgPathFill         int32 = 0
	cgPathEOFill       int32 = 1
	cgPathStroke       int32 = 2
	cgPathFillStroke   int32 = 3
	cgPathEOFillStroke int32 = 4
)

// CGInterpolationQuality constants from CGContext.h: Default=0, None=1, Low=2, High=3, Medium=4.
const (
	cgInterpDefault int32 = 0
	cgInterpNone    int32 = 1
	cgInterpHigh    int32 = 3
)

// cgCTMForUI converts a top-left-origin UI transform m into a CoreGraphics CTM
// adjustment in bottom-left user coordinates by conjugating with the vertical
// flip F: (x, y_ui) <-> (x, viewH - y_ui): C = F * m * F. Under F*M*F a pure UI
// translation (dx, dy) becomes CG translation (dx, viewH*0 - dy + viewH? ->
// computed by exact matrix multiplication, never hand algebra).
func cgCTMForUI(m ui.AffineTransform, viewH float64) ui.AffineTransform {
	f := ui.AffineTransform{A: 1, D: -1, Ty: viewH}
	return f.Mul(m).Mul(f)
}

// --- CGPath cache (bounded LRU, avoids per-frame CGPath rebuilds) ---

type cgPathCacheKey struct {
	hash   uint64
	length int
	viewH  float64
}

type cgPathCacheEntry struct {
	ref      uintptr
	lastUsed uint64
}

const maxCachedCGPaths = 512

var (
	cgPathCacheMu   sync.Mutex
	cgPathCache     = make(map[cgPathCacheKey]cgPathCacheEntry)
	cgPathCacheTick uint64
)

func getOrCreateCGPath(p ui.Path, viewH float64) uintptr {
	key := cgPathCacheKey{hash: p.Hash(), length: len(p.Commands()), viewH: viewH}
	cgPathCacheMu.Lock()
	cgPathCacheTick++
	tick := cgPathCacheTick
	if e, ok := cgPathCache[key]; ok {
		e.lastUsed = tick
		cgPathCache[key] = e
		ref := e.ref
		cgPathCacheMu.Unlock()
		return ref
	}
	cgPathCacheMu.Unlock()

	ref := buildCGPath(p, viewH)
	if ref == 0 {
		return 0
	}

	cgPathCacheMu.Lock()
	defer cgPathCacheMu.Unlock()
	if old, ok := cgPathCache[key]; ok {
		cgPathRelease(ref)
		old.lastUsed = tick
		cgPathCache[key] = old
		return old.ref
	}
	for len(cgPathCache) >= maxCachedCGPaths {
		var oldestKey cgPathCacheKey
		var oldestTick uint64 = math.MaxUint64
		for k, e := range cgPathCache {
			if e.lastUsed < oldestTick {
				oldestTick = e.lastUsed
				oldestKey = k
			}
		}
		if old, ok := cgPathCache[oldestKey]; ok {
			cgPathRelease(old.ref)
			delete(cgPathCache, oldestKey)
		} else {
			break
		}
	}
	cgPathCache[key] = cgPathCacheEntry{ref: ref, lastUsed: tick}
	return ref
}

func buildCGPath(p ui.Path, viewH float64) uintptr {
	path := cgPathCreateMutable()
	if path == 0 {
		return 0
	}
	for _, c := range p.Commands() {
		switch c.Kind {
		case ui.PathCmdMove:
			cgPathMoveToPoint(path, 0, c.X0, viewH-c.Y0)
		case ui.PathCmdLine:
			cgPathAddLineToPoint(path, 0, c.X0, viewH-c.Y0)
		case ui.PathCmdQuad:
			cgPathAddQuadCurveToPoint(path, 0, c.X0, viewH-c.Y0, c.X1, viewH-c.Y1)
		case ui.PathCmdCubic:
			cgPathAddCurveToPoint(path, 0, c.X0, viewH-c.Y0, c.X1, viewH-c.Y1, c.X2, viewH-c.Y2)
		case ui.PathCmdClose:
			cgPathCloseSubpath(path)
		}
	}
	return path
}

func drawPathOp(ctx uintptr, viewH float64, op ui.Op, scene ui.Scene) {
	if op.Ref < 0 || op.Ref >= len(scene.Paths) || op.Ref >= len(scene.PathStyles) {
		return
	}
	p := scene.Paths[op.Ref]
	st := scene.PathStyles[op.Ref]
	fillOn := st.FillColor.A > 0
	strokeOn := st.StrokeWidth > 0 && st.StrokeColor.A > 0
	if p.Empty() || (!fillOn && !strokeOn) {
		return
	}
	cgPath := getOrCreateCGPath(p, viewH)
	if cgPath == 0 {
		return
	}
	cgSaveGState(ctx)
	defer cgRestoreGState(ctx)

	if fillOn {
		cgSetRGBFillColor(ctx, st.FillColor.R, st.FillColor.G, st.FillColor.B, st.FillColor.A)
	}
	if strokeOn {
		cgSetRGBStrokeColor(ctx, st.StrokeColor.R, st.StrokeColor.G, st.StrokeColor.B, st.StrokeColor.A)
		cgSetLineWidth(ctx, st.StrokeWidth)
		cgSetLineCap(ctx, int32(min(2, int(st.LineCap))))
		cgSetLineJoin(ctx, int32(min(2, int(st.LineJoin))))
	}

	if strokeOn && len(st.Dash) > 0 {
		validDash := true
		for _, d := range st.Dash {
			if d < 0 || math.IsNaN(d) || math.IsInf(d, 0) {
				validDash = false
				break
			}
		}
		if validDash {
			var pinner runtime.Pinner
			pinner.Pin(&st.Dash[0])
			cgSetLineDash(ctx, st.DashPhase, uintptr(unsafe.Pointer(&st.Dash[0])), uintptr(len(st.Dash)))
			pinner.Unpin()
		}
	}

	cgAddPath(ctx, cgPath)
	var mode int32
	switch {
	case fillOn && strokeOn:
		if st.FillRule == ui.FillEvenOdd {
			mode = cgPathEOFillStroke
		} else {
			mode = cgPathFillStroke
		}
	case fillOn:
		if st.FillRule == ui.FillEvenOdd {
			mode = cgPathEOFill
		} else {
			mode = cgPathFill
		}
	default:
		mode = cgPathStroke
	}
	cgContextDrawPath(ctx, mode)
	runtime.KeepAlive(st.Dash)
}

// --- CGImage cache (bounded LRU by entry count and pixel byte budget) ---

const (
	maxCachedImages     = 64
	maxCachedImageBytes = 32 << 20 // 32 MiB
)

type cgImageCacheEntry struct {
	ref      uintptr
	bytes    int
	lastUsed uint64
}

type cgImageCacheType struct {
	mu       sync.Mutex
	entries  map[*ui.Image]*cgImageCacheEntry
	bytes    int
	tick     uint64
	created  int
	released int
}

var cgImageCache = cgImageCacheType{entries: make(map[*ui.Image]*cgImageCacheEntry)}

func (c *cgImageCacheType) touchAndGet(im *ui.Image) (uintptr, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tick++
	if e, ok := c.entries[im]; ok {
		e.lastUsed = c.tick
		return e.ref, true
	}
	return 0, false
}

func (c *cgImageCacheType) evictLocked(protect *ui.Image) {
	for {
		overCount := len(c.entries) > maxCachedImages
		overBytes := c.bytes > maxCachedImageBytes
		if !overCount && !overBytes {
			return
		}
		var victimKey *ui.Image
		var victim *cgImageCacheEntry
		for k, e := range c.entries {
			if k == protect {
				continue
			}
			if victim == nil || e.lastUsed < victim.lastUsed {
				victimKey, victim = k, e
			}
		}
		if victim == nil {
			return // only the protected entry remains even if over budget
		}
		cfRelease(victim.ref)
		c.released++
		c.bytes -= victim.bytes
		delete(c.entries, victimKey)
	}
}

func cgImageForImage(im *ui.Image) uintptr {
	if im == nil || im.Width() <= 0 || im.Height() <= 0 {
		return 0
	}
	if ref, ok := cgImageCache.touchAndGet(im); ok {
		return ref
	}

	ref := makeCGImageRef(im)
	if ref == 0 {
		return 0
	}
	bytes := im.Width() * im.Height() * 4

	cgImageCache.mu.Lock()
	cgImageCache.tick++
	if old, ok := cgImageCache.entries[im]; ok {
		// Another thread created it between our lookup and insert: use old and
		// release the duplicate without skewing admitted-create/release counts.
		old.lastUsed = cgImageCache.tick
		cgImageCache.mu.Unlock()
		cfRelease(ref)
		return old.ref
	}
	cgImageCache.created++
	cgImageCache.entries[im] = &cgImageCacheEntry{ref: ref, bytes: bytes, lastUsed: cgImageCache.tick}
	cgImageCache.bytes += bytes
	cgImageCache.evictLocked(im)
	cgImageCache.mu.Unlock()
	return ref
}

func makeCGImageRef(im *ui.Image) uintptr {
	pix := im.PremultipliedRGBA()
	if len(pix) == 0 {
		return 0
	}
	// NSData copies bytes synchronously into Foundation-owned memory, so C never
	// retains a Go slice pointer beyond this call. Pinner protects the Go slice
	// during the synchronous copy call itself.
	var pinner runtime.Pinner
	pinner.Pin(&pix[0])
	nsData := send(send(class("NSData"), "alloc"), "initWithBytes:length:", uintptr(unsafe.Pointer(&pix[0])), uintptr(len(pix)))
	pinner.Unpin()
	if nsData == 0 {
		return 0
	}
	provider := cgDataProviderCreateWithCF(uintptr(nsData))
	release(nsData)
	if provider == 0 {
		return 0
	}
	// kCGBitmapByteOrder32Big (4<<12) | kCGImageAlphaPremultipliedLast (1),
	// matching internal premultiplied RGBA byte order.
	const bitmapInfo = uint32(4<<12 | 1)
	imgRef := cgImageCreate(
		uintptr(im.Width()), uintptr(im.Height()),
		8, 32, uintptr(im.Width()*4),
		cgColorSpace, bitmapInfo, provider,
		0, 1, 0,
	)
	cfRelease(provider)
	return imgRef
}

func resetCGImageCacheForTest() {
	cgImageCache.mu.Lock()
	defer cgImageCache.mu.Unlock()
	for k, e := range cgImageCache.entries {
		cfRelease(e.ref)
		delete(cgImageCache.entries, k)
	}
	cgImageCache.bytes = 0
	cgImageCache.created = 0
	cgImageCache.released = 0
}

func cgImageCacheStatsForTest() (entries, byteTotal, created, released int) {
	cgImageCache.mu.Lock()
	defer cgImageCache.mu.Unlock()
	return len(cgImageCache.entries), cgImageCache.bytes, cgImageCache.created, cgImageCache.released
}

func drawImageOp(ctx uintptr, viewH float64, op ui.Op, scene ui.Scene) {
	if op.Ref < 0 || op.Ref >= len(scene.Images) {
		return
	}
	io := scene.Images[op.Ref]
	if io.Img == nil || op.Rect.W <= 0 || op.Rect.H <= 0 {
		return
	}
	imgRef := cgImageForImage(io.Img)
	if imgRef == 0 {
		return
	}
	drawRect := io.Img.DrawRect(op.Rect, io.Fit)
	if drawRect.W <= 0 || drawRect.H <= 0 {
		return
	}

	cgSaveGState(ctx)
	defer cgRestoreGState(ctx)

	// Clip to destination rounded (or sharp) rectangle — FitCover/FitOriginal
	// overflow never spills outside Op.Rect and corners clip to Op.Radius.
	rad := math.Max(0, math.Min(op.Radius, math.Min(op.Rect.W, op.Rect.H)/2))
	cgRect := toCGRect(op.Rect, viewH)
	if rad > 0 {
		p := cgPathCreateRounded(cgRect, rad, rad, nil)
		if p != 0 {
			cgAddPath(ctx, p)
			cgClip(ctx)
			cgPathRelease(p)
		} else {
			cgClipToRect(ctx, cgRect)
		}
	} else {
		cgClipToRect(ctx, cgRect)
	}

	quality := cgInterpDefault
	switch io.Smoothing {
	case ui.SmoothLinear:
		quality = cgInterpHigh
	case ui.SmoothNearest:
		quality = cgInterpNone
	}
	cgSetInterpolationQuality(ctx, quality)

	// CGContextDrawImage draws CGImage upright into a bottom-left user rect.
	cgContextDrawImage(ctx, toCGRect(drawRect, viewH), imgRef)
}

func drawShadowOp(ctx uintptr, viewH float64, op ui.Op, scene ui.Scene) {
	if op.Ref < 0 || op.Ref >= len(scene.Shadows) {
		return
	}
	sh := scene.Shadows[op.Ref]
	if sh.Color.A <= 0 || op.Rect.W <= 0 || op.Rect.H <= 0 {
		return
	}
	// Build CGColorRef from sRGB components and release it after the context retains it.
	comps := []float64{sh.Color.R, sh.Color.G, sh.Color.B, sh.Color.A}
	var pinner runtime.Pinner
	pinner.Pin(&comps[0])
	colorRef := cgColorCreate(cgColorSpace, uintptr(unsafe.Pointer(&comps[0])))
	pinner.Unpin()
	if colorRef == 0 {
		return
	}
	defer cfRelease(colorRef)

	cgSaveGState(ctx)
	defer cgRestoreGState(ctx)

	// Shadow offset is specified in bottom-left CG space: positive UI OffsetY
	// (downward on screen) becomes negative Y in bottom-left space.
	offset := CGSize{Width: sh.OffsetX, Height: -sh.OffsetY}
	cgSetShadowWithColor(ctx, offset, math.Max(0, sh.Blur), colorRef)

	// Expand source silhouette by Spread, draw with opaque fill to cast shadow.
	// The shape's own fill is painted after OpShadow by callers (Canvas.DrawShadow
	// draws the shadow only; caller's shape fill covers the silhouette).
	src := op.Rect.Inset(-sh.Spread)
	rad := math.Max(0, math.Min(op.Radius+sh.Spread, math.Min(src.W, src.H)/2))
	cgSetRGBFillColor(ctx, 0, 0, 0, 1)
	cgRect := toCGRect(src, viewH)
	if rad > 0 {
		p := cgPathCreateRounded(cgRect, rad, rad, nil)
		if p != 0 {
			cgAddPath(ctx, p)
			cgFillPath(ctx)
			cgPathRelease(p)
			return
		}
	}
	cgFillRect(ctx, cgRect)
}

func drawLinearGradientOp(ctx uintptr, viewH float64, op ui.Op, scene ui.Scene) {
	if op.Ref < 0 || op.Ref >= len(scene.Gradients) {
		return
	}
	g := scene.Gradients[op.Ref]
	if op.Rect.W <= 0 || op.Rect.H <= 0 {
		return
	}
	stops := g.EffectiveStops()
	if len(stops) == 0 {
		return
	}
	// RGBA components (4 per stop) and stop locations (1 per stop).
	comps := make([]float64, len(stops)*4)
	locs := make([]float64, len(stops))
	for i, s := range stops {
		comps[i*4] = s.Color.R
		comps[i*4+1] = s.Color.G
		comps[i*4+2] = s.Color.B
		comps[i*4+3] = s.Color.A
		locs[i] = s.Position
	}
	var pinner runtime.Pinner
	pinner.Pin(&comps[0])
	pinner.Pin(&locs[0])
	grad := cgGradientCreateWithColors(cgColorSpace, uintptr(unsafe.Pointer(&comps[0])), uintptr(unsafe.Pointer(&locs[0])), uintptr(len(stops)))
	pinner.Unpin()
	if grad == 0 {
		return
	}
	defer cfRelease(grad)

	cgSaveGState(ctx)
	defer cgRestoreGState(ctx)

	// Always clip to Op.Rect (rounded when Op.Radius > 0): gradient draws-before/
	// after options extend fills infinitely perpendicular to the gradient axis
	// and must never spill outside Op.Rect.
	rad := math.Max(0, math.Min(op.Radius, math.Min(op.Rect.W, op.Rect.H)/2))
	cgRect := toCGRect(op.Rect, viewH)
	if rad > 0 {
		p := cgPathCreateRounded(cgRect, rad, rad, nil)
		if p != 0 {
			cgAddPath(ctx, p)
			cgClip(ctx)
			cgPathRelease(p)
		} else {
			cgClipToRect(ctx, cgRect)
		}
	} else {
		cgClipToRect(ctx, cgRect)
	}

	sx := op.Rect.X + g.StartX*op.Rect.W
	sy := op.Rect.Y + g.StartY*op.Rect.H
	ex := op.Rect.X + g.EndX*op.Rect.W
	ey := op.Rect.Y + g.EndY*op.Rect.H
	start := NSPoint{X: sx, Y: viewH - sy}
	end := NSPoint{X: ex, Y: viewH - ey}
	// kCGGradientDrawsBeforeStartLocation (1) | kCGGradientDrawsAfterEndLocation (2) = 3
	cgContextDrawLinearGradient(ctx, grad, start, end, 3)
}
