//go:build darwin && !ios

package macos

import (
	"container/list"
	"math"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/amuluze/kite/ui"
)

const (
	maxCachedMetalTexts = 512
	maxCachedMetalPaths = 256
	maxCachedMetalImgs  = 64
	maxCachedMetalLUTs  = 128
)

type metalTextKey struct {
	text   string
	size   float64
	weight ui.FontWeight
	mono   bool
	ls     float64
	scaleQ int32
}

type metalTextMeta struct {
	wPx, hPx int
	offXpt   float64 // texture top-left relative to (baselineX, baselineY) in local points
	offYpt   float64
	isColor  bool
}

type metalTextEntry struct {
	key  metalTextKey
	tex  id
	meta metalTextMeta
}

// metalTextCache is a bounded LRU of rasterized CTLine textures. Textures are
// released via releaseMetalObj on eviction/reset (never GC-managed).
type metalTextCache struct {
	cap   int
	items map[metalTextKey]*list.Element
	order *list.List
}

func newMetalTextCache(cap int) *metalTextCache {
	return &metalTextCache{cap: cap, items: make(map[metalTextKey]*list.Element, cap), order: list.New()}
}

func (c *metalTextCache) get(key metalTextKey) (id, metalTextMeta, bool) {
	el, ok := c.items[key]
	if !ok {
		return 0, metalTextMeta{}, false
	}
	c.order.MoveToFront(el)
	ent := el.Value.(metalTextEntry)
	return ent.tex, ent.meta, true
}

func (c *metalTextCache) add(ent metalTextEntry) {
	if el, ok := c.items[ent.key]; ok {
		c.order.MoveToFront(el)
		old := el.Value.(metalTextEntry)
		releaseMetalObj(old.tex)
		el.Value = ent
		return
	}
	for len(c.items) >= c.cap {
		back := c.order.Back()
		if back == nil {
			break
		}
		old := back.Value.(metalTextEntry)
		delete(c.items, old.key)
		c.order.Remove(back)
		releaseMetalObj(old.tex)
	}
	c.items[ent.key] = c.order.PushFront(ent)
}

func (c *metalTextCache) reset() {
	if c == nil {
		return
	}
	for _, el := range c.items {
		releaseMetalObj(el.Value.(metalTextEntry).tex)
	}
	clear(c.items)
	c.order.Init()
}

func releaseMetalTextureHandle(h uintptr) {
	if h != 0 {
		releaseMetalObj(id(h))
	}
}

// textEntryFor returns the cached texture + placement metadata for op, rasterizing
// via CoreText on a miss only. Mono glyph coverage is stored in an R8 texture tinted
// by instance color so recoloring never re-rasterizes; multi-color glyphs (emoji)
// store premultiplied BGRA and draw un-tinted (only alpha modulation).
func (r *MetalRenderer) textEntryFor(op ui.Op, scale float64) (id, metalTextMeta, bool) {
	scaleQ := int32(math.Round(scale * 1000))
	key := metalTextKey{
		text: op.Text, size: op.FontSize, weight: op.FontWeight, mono: op.Kind == ui.OpTextMono,
		ls: op.LetterSpacing, scaleQ: scaleQ,
	}
	if math.IsNaN(key.ls) || math.IsInf(key.ls, 0) || math.IsNaN(key.size) || math.IsInf(key.size, 0) {
		return 0, metalTextMeta{}, false
	}
	if tex, meta, ok := r.textTex.get(key); ok {
		return tex, meta, true
	}
	r.rasterizations++
	meta, payload, wPx, hPx, ok := rasterizeCTLine(key, scaleQ)
	if !ok || wPx == 0 || hPx == 0 {
		return 0, metalTextMeta{}, false
	}
	var tex id
	if meta.isColor {
		tex = r.uploadTexture(mtlPixelFormatBGRA8Unorm, wPx, hPx, wPx*4, payload)
	} else {
		tex = r.uploadTexture(mtlPixelFormatR8Unorm, wPx, hPx, wPx, payload)
	}
	if tex == 0 {
		return 0, metalTextMeta{}, false
	}
	r.textTex.add(metalTextEntry{key: key, tex: tex, meta: meta})
	return tex, meta, true
}

func (r *MetalRenderer) uploadTexture(pixelFormat uint64, wPx, hPx, bytesPerRow int, pixels []byte) id {
	tex := newMetalTexture(r.dev, pixelFormat, wPx, hPx, mtlUsageShaderRead)
	if tex == 0 || hPx <= 0 || bytesPerRow <= 0 || len(pixels) < bytesPerRow*hPx {
		return tex
	}
	// Metal texture CPU upload rows must respect GPU row pitch alignment (up to
	// 256 bytes on macOS GPUs). Pad each source row into an aligned staging buffer
	// so Metal never reads tight unpadded rows (which truncates/shifts last rows).
	alignedBPR := (bytesPerRow + 255) &^ 255
	src := pixels
	rowPitch := bytesPerRow
	var padded []byte
	if alignedBPR != bytesPerRow {
		padded = make([]byte, alignedBPR*hPx)
		for y := 0; y < hPx; y++ {
			copy(padded[y*alignedBPR:y*alignedBPR+bytesPerRow], pixels[y*bytesPerRow:(y+1)*bytesPerRow])
		}
		src = padded
		rowPitch = alignedBPR
	}
	pinner := &runtime.Pinner{}
	pinner.Pin(&src[0])
	mtlFnReplaceRegion(uintptr(tex), uintptr(sel("replaceRegion:mipmapLevel:withBytes:bytesPerRow:")),
		mtlRegion{Origin: mtlPoint{0, 0, 0}, Size: mtlSize{uint64(wPx), uint64(hPx), 1}}, 0,
		unsafe.Pointer(&src[0]), uintptr(rowPitch))
	pinner.Unpin()
	return tex
}

// rasterizeCTLine rasterizes a CoreText CTLine once per cache miss.
//
// CoreText adjusts anti-aliasing coverage for dark-on-light text differently from
// white-on-transparent fills. Pass 1 draws black text on opaque white to extract
// exact dark-on-light coverage (cov = 255 - R) for an R8 mask tinted at draw time;
// if colored non-gray glyph ink (emoji) is present, Pass 2 draws on transparent
// background to capture premultiplied original BGRA colors.
func rasterizeCTLine(key metalTextKey, scaleQ int32) (metalTextMeta, []byte, int, int, bool) {
	scale := float64(scaleQ) / 1000.0
	loadRetainedFuncs()
	loadPrimitiveCGFuncs()
	var meta metalTextMeta
	var out []byte
	var wPxOut, hPxOut int
	ok := false
	withPool(func() {
		line := lineForMode(key.text, key.size, key.weight, key.mono)
		if line == 0 {
			return
		}
		var ascent, descent, leading float64
		advance := ctLineBounds(line, &ascent, &descent, &leading)
		pad := math.Max(6, key.size*0.3)
		runeCount := float64(len([]rune(key.text)))
		bmpWpt := math.Ceil(advance + math.Abs(key.ls)*runeCount + pad*2)
		bmpHpt := math.Ceil(ascent + descent + pad*2)
		if bmpWpt <= 2 || bmpHpt <= 2 {
			return
		}
		wPx := int(math.Ceil(bmpWpt * scale))
		hPx := int(math.Ceil(bmpHpt * scale))
		originXPx := int(math.Ceil(pad * scale))
		baselineYPx := int(math.Ceil((ascent + pad) * scale))
		originXpt := float64(originXPx) / scale
		baselineYFromTopPt := float64(baselineYPx) / scale
		baselineCGY := bmpHpt - baselineYFromTopPt

		pix1, ok1 := drawCTLineBitmap(line, wPx, hPx, scale, bmpWpt, bmpHpt, originXpt, baselineCGY, key.ls, true)
		if !ok1 {
			return
		}
		minX, minY, maxX, maxY := wPx, hPx, 0, 0
		mono := true
		for y := 0; y < hPx; y++ {
			for x := 0; x < wPx; x++ {
				o := (y*wPx + x) * 4
				dark := 255 - int(pix1[o+2])
				if dark <= 0 {
					continue
				}
				if x < minX {
					minX = x
				}
				if x+1 > maxX {
					maxX = x + 1
				}
				if y < minY {
					minY = y
				}
				if y+1 > maxY {
					maxY = y + 1
				}
				if absInt(int(pix1[o])-int(pix1[o+1])) > 1 || absInt(int(pix1[o+1])-int(pix1[o+2])) > 1 {
					mono = false
				}
			}
		}
		if maxX <= minX || maxY <= minY {
			return
		}
		tw, th := maxX-minX, maxY-minY
		meta = metalTextMeta{
			wPx: tw, hPx: th,
			offXpt: float64(minX)/scale - originXpt,
			offYpt: float64(minY)/scale - baselineYFromTopPt,
		}
		if mono {
			alpha := make([]byte, tw*th)
			for y := 0; y < th; y++ {
				for x := 0; x < tw; x++ {
					o := ((minY+y)*wPx + (minX + x)) * 4
					alpha[y*tw+x] = byte(255 - int(pix1[o+2]))
				}
			}
			meta.isColor = false
			out, wPxOut, hPxOut, ok = alpha, tw, th, true
			return
		}

		// Color glyph path (emoji): transparent background, white fill context so
		// CoreText renders native glyph palette premultiplied against alpha.
		pix2, ok2 := drawCTLineBitmap(line, wPx, hPx, scale, bmpWpt, bmpHpt, originXpt, baselineCGY, key.ls, false)
		if !ok2 {
			return
		}
		mnX, mnY, mxX, mxY := wPx, hPx, 0, 0
		for y := 0; y < hPx; y++ {
			for x := 0; x < wPx; x++ {
				if pix2[(y*wPx+x)*4+3] == 0 {
					continue
				}
				if x < mnX {
					mnX = x
				}
				if x+1 > mxX {
					mxX = x + 1
				}
				if y < mnY {
					mnY = y
				}
				if y+1 > mxY {
					mxY = y + 1
				}
			}
		}
		if mxX <= mnX || mxY <= mnY {
			return
		}
		cw, ch := mxX-mnX, mxY-mnY
		bgra := make([]byte, cw*ch*4)
		for y := 0; y < ch; y++ {
			for x := 0; x < cw; x++ {
				so := ((mnY+y)*wPx + (mnX + x)) * 4
				do := (y*cw + x) * 4
				bgra[do+0] = pix2[so+2]
				bgra[do+1] = pix2[so+1]
				bgra[do+2] = pix2[so]
				bgra[do+3] = pix2[so+3]
			}
		}
		meta = metalTextMeta{
			wPx: cw, hPx: ch,
			offXpt:  float64(mnX)/scale - originXpt,
			offYpt:  float64(mnY)/scale - baselineYFromTopPt,
			isColor: true,
		}
		out, wPxOut, hPxOut, ok = bgra, cw, ch, true
	})
	return meta, out, wPxOut, hPxOut, ok
}

func drawCTLineBitmap(line uintptr, wPx, hPx int, scale, bmpWpt, bmpHpt, originXpt, baselineCGY, ls float64, whiteBg bool) ([]byte, bool) {
	pixels := make([]byte, wPx*hPx*4)
	pinner := &runtime.Pinner{}
	pinner.Pin(&pixels[0])
	ctx := cgCreateBitmapContext(uintptr(unsafe.Pointer(&pixels[0])), uintptr(wPx), uintptr(hPx), 8, uintptr(wPx*4), cgColorSpace, bitmapByteOrder32BigPremulLast)
	if ctx == 0 {
		pinner.Unpin()
		return nil, false
	}
	cgScaleCTM(ctx, scale, scale)
	if whiteBg {
		cgSetRGBFillColor(ctx, 1, 1, 1, 1)
		cgFillRect(ctx, NSRect{Origin: NSPoint{X: 0, Y: 0}, Size: NSSize{Width: bmpWpt, Height: bmpHpt}})
		cgSetRGBFillColor(ctx, 0, 0, 0, 1)
	} else {
		cgSetRGBFillColor(ctx, 1, 1, 1, 1)
	}
	if ls != 0 {
		cgSetCharacterSpacing(ctx, ls)
	}
	cgSetTextPosition(ctx, originXpt, baselineCGY)
	ctLineDraw(line, ctx)
	puregoReleaseCGContext(ctx)
	pinner.Unpin()
	return pixels, true
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func puregoReleaseCGContext(ctx uintptr) {
	if ctx != 0 {
		purego.SyscallN(cgReleaseContextAddr, ctx)
	}
}

type metalPathKey struct {
	hash      uint64
	fill      uint64
	stroke    uint64
	stylePack uint64
	scaleQ    int32
	x0, y0    int64
	rw, rh    int64
}

func packColorBits(c ui.Color) uint64 {
	// Quantize to 8-bit per channel for compact comparable key stability.
	r := uint64(math.Round(min(max(c.R, 0), 1) * 255))
	g := uint64(math.Round(min(max(c.G, 0), 1) * 255))
	b := uint64(math.Round(min(max(c.B, 0), 1) * 255))
	a := uint64(math.Round(min(max(c.A, 0), 1) * 255))
	return r | (g << 8) | (b << 16) | (a << 24)
}

func pathRasterBounds(p ui.Path, st ui.PathStyle, scale float64) (x0, y0, wPx, hPx int) {
	b := p.Bounds()
	margin := math.Max(4, st.StrokeWidth*1.5+4)
	if len(st.Dash) > 0 {
		margin += 2
	}
	x0 = int(math.Floor((b.X - margin) * scale))
	y0 = int(math.Floor((b.Y - margin) * scale))
	x1 := int(math.Ceil((b.X + b.W + margin) * scale))
	y1 := int(math.Ceil((b.Y + b.H + margin) * scale))
	return x0, y0, max(1, x1-x0), max(1, y1-y0)
}

func (r *MetalRenderer) pathTextureFor(p ui.Path, st ui.PathStyle, op ui.Op, scene ui.Scene, scale float64) (texObj id, x0, y0, wPx, hPx int) {
	x0i, y0i, rw, rh := pathRasterBounds(p, st, scale)
	x0, y0 = x0i, y0i
	wPx, hPx = rw, rh
	dashHash := uint64(14695981039346656037)
	for _, d := range st.Dash {
		dashHash ^= math.Float64bits(d)
		dashHash *= 1099511628211
	}
	stylePack := uint64(st.LineCap) | uint64(st.LineJoin)<<8 | uint64(st.FillRule)<<16 | uint64(dashHash)<<32
	key := metalPathKey{
		hash: p.Hash(), fill: packColorBits(st.FillColor), stroke: packColorBits(st.StrokeColor),
		stylePack: stylePack ^ math.Float64bits(st.StrokeWidth*997), scaleQ: int32(math.Round(scale * 1000)),
		x0: int64(x0), y0: int64(y0), rw: int64(rw), rh: int64(rh),
	}
	if h, ok := r.pathTexCache.get(key); ok {
		return id(h), x0, y0, rw, rh
	}
	loadRetainedFuncs()
	loadPrimitiveCGFuncs()
	var tex id
	withPool(func() {
		pixels := make([]byte, rw*rh*4)
		pinner := &runtime.Pinner{}
		pinner.Pin(&pixels[0])
		ctx := cgCreateBitmapContext(uintptr(unsafe.Pointer(&pixels[0])), uintptr(rw), uintptr(rh), 8, uintptr(rw*4), cgColorSpace, bitmapByteOrder32BigPremulLast)
		if ctx == 0 {
			pinner.Unpin()
			return
		}
		cgScaleCTM(ctx, scale, scale)
		bmpHpt := float64(rh) / scale
		// Mapping derived for drawPathOp(viewH=bmpHpt) + user-space translate(tx,ty):
		// col_px = (pathX + tx)*scale, row_px = (pathY - ty)*scale.
		tx := -float64(x0) / scale
		ty := float64(y0) / scale
		cgTranslateCTM(ctx, tx, ty)
		ps := &paintState{}
		ps.save(ctx)
		drawPathOp(ps, ctx, bmpHpt, op, scene)
		ps.restore(ctx)
		puregoReleaseCGContext(ctx)
		pinner.Unpin()

		bgra := make([]byte, rw*rh*4)
		for i := 0; i < rw*rh; i++ {
			o := i * 4
			bgra[o+0] = pixels[o+2]
			bgra[o+1] = pixels[o+1]
			bgra[o+2] = pixels[o]
			bgra[o+3] = pixels[o+3]
		}
		tex = r.uploadTexture(mtlPixelFormatBGRA8Unorm, rw, rh, rw*4, bgra)
	})
	if tex == 0 {
		return 0, 0, 0, 0, 0
	}
	h := r.pathTexCache.getOrAdd(key, func() uintptr { return uintptr(tex) }, releaseMetalTextureHandle)
	if h != uintptr(tex) {
		releaseMetalObj(tex) // duplicate builder lost race (defensive)
	}
	return id(h), x0, y0, rw, rh
}

func (r *MetalRenderer) imageTextureFor(im *ui.Image) id {
	if im == nil || im.Width() <= 0 || im.Height() <= 0 {
		return 0
	}
	if h, ok := r.imgTexCache.get(im); ok {
		return id(h)
	}
	pix := im.PremultipliedRGBA() // RGBA premul
	w, h := im.Width(), im.Height()
	bgra := make([]byte, len(pix))
	for i := 0; i < w*h; i++ {
		o := i * 4
		bgra[o+0] = pix[o+2]
		bgra[o+1] = pix[o+1]
		bgra[o+2] = pix[o]
		bgra[o+3] = pix[o+3]
	}
	tex := r.uploadTexture(mtlPixelFormatBGRA8Unorm, w, h, w*4, bgra)
	if tex == 0 {
		return 0
	}
	got := r.imgTexCache.getOrAdd(im, func() uintptr { return uintptr(tex) }, releaseMetalTextureHandle)
	if got != uintptr(tex) {
		releaseMetalObj(tex)
	}
	return id(got)
}

func (r *MetalRenderer) lutTextureFor(g ui.LinearGradient) id {
	hash, count := gradientCacheKey(g.Stops)
	key := paintGradientKey{hash: hash, count: count}
	if h, ok := r.lutTexCache.get(key); ok {
		return id(h)
	}
	stops := g.EffectiveStops()
	lut := make([]byte, 256*4)
	for i := range 256 {
		t := float64(i) / 255.0
		var c ui.Color
		if len(stops) == 1 || t <= stops[0].Position {
			c = stops[0].Color
		} else if t >= stops[len(stops)-1].Position {
			c = stops[len(stops)-1].Color
		} else {
			for j := 0; j < len(stops)-1; j++ {
				s0, s1 := stops[j], stops[j+1]
				if t >= s0.Position && t <= s1.Position {
					span := s1.Position - s0.Position
					u := 0.0
					if span > 1e-9 {
						u = (t - s0.Position) / span
					}
					// Interpolate premultiplied channels (CGGradient premultiplied model).
					a0, a1 := s0.Color.A, s1.Color.A
					a := a0 + (a1-a0)*u
					r0, r1 := s0.Color.R*a0, s1.Color.R*a1
					g0, g1 := s0.Color.G*a0, s1.Color.G*a1
					b0, b1 := s0.Color.B*a0, s1.Color.B*a1
					rp, gp, bp := r0+(r1-r0)*u, g0+(g1-g0)*u, b0+(b1-b0)*u
					c = ui.Color{R: rp, G: gp, B: bp, A: a}
					break
				}
			}
		}
		o := i * 4
		lut[o+0] = byte(min(255, max(0, math.Round(c.B*255))))
		lut[o+1] = byte(min(255, max(0, math.Round(c.G*255))))
		lut[o+2] = byte(min(255, max(0, math.Round(c.R*255))))
		lut[o+3] = byte(min(255, max(0, math.Round(c.A*255))))
	}
	tex := r.uploadTexture(mtlPixelFormatBGRA8Unorm, 256, 1, 256*4, lut)
	if tex == 0 {
		return 0
	}
	got := r.lutTexCache.getOrAdd(key, func() uintptr { return uintptr(tex) }, releaseMetalTextureHandle)
	if got != uintptr(tex) {
		releaseMetalObj(tex)
	}
	return id(got)
}
