//go:build darwin && !ios

package macos

import (
	"errors"
	"math"

	"github.com/amuluze/kite/ui"
)

const maxMetalGroupPool = 32

type metalGroupItem struct {
	isGroup   bool
	child     *metalGroupNode
	instStart int
	instCount int
	pipe      int
	tex       id
	nearest   bool
	scissor   mtlScissorRect
}

type metalGroupNode struct {
	alpha float32
	items []metalGroupItem
}

type metalStateEntry struct {
	kind  uint8
	mat   ui.AffineTransform
	clip  mtlScissorRect
	group *metalGroupNode
}

func (r *MetalRenderer) acquireGroupTarget(wPx, hPx int) (id, error) {
	for i := range r.groupPool {
		p := &r.groupPool[i]
		if !p.busy && p.wPx == wPx && p.hPx == hPx {
			p.busy = true
			return p.tex, nil
		}
	}
	if len(r.groupPool) < maxMetalGroupPool {
		tex := newMetalTexture(r.dev, mtlPixelFormatBGRA8Unorm, wPx, hPx, mtlUsageRenderTarget|mtlUsageShaderRead)
		if tex == 0 {
			return 0, errors.New("metal: layer target texture allocation failed")
		}
		r.groupPool = append(r.groupPool, metalPoolTarget{wPx: wPx, hPx: hPx, tex: tex, busy: true})
		return tex, nil
	}
	// Pool saturated (deeply nested >32 groups): use an unpooled temporary.
	tex := newMetalTexture(r.dev, mtlPixelFormatBGRA8Unorm, wPx, hPx, mtlUsageRenderTarget|mtlUsageShaderRead)
	if tex == 0 {
		return 0, errors.New("metal: temporary layer target allocation failed")
	}
	r.tempGroupTex = append(r.tempGroupTex, tex)
	return tex, nil
}

func (r *MetalRenderer) recycleGroupTargets() {
	for i := range r.groupPool {
		r.groupPool[i].busy = false
	}
	for _, t := range r.tempGroupTex {
		releaseMetalObj(t)
	}
	r.tempGroupTex = nil
}

// trim releases pooled offscreen layer render target textures and returns count freed.
func (r *MetalRenderer) trim() int {
	if r == nil {
		return 0
	}
	kept := r.groupPool[:0]
	freed := 0
	for _, p := range r.groupPool {
		if !p.busy {
			releaseMetalObj(p.tex)
			freed++
		} else {
			kept = append(kept, p)
		}
	}
	r.groupPool = kept
	return freed
}

func rectClipScissor(r ui.Rect, m ui.AffineTransform, scale float64, wPx, hPx int) mtlScissorRect {
	x0, y0 := m.Apply(r.X, r.Y)
	x1, y1 := m.Apply(r.X+r.W, r.Y+r.H)
	x0, x1 = math.Min(x0, x1), math.Max(x0, x1)
	y0, y1 = math.Min(y0, y1), math.Max(y0, y1)
	ix0 := max(0, min(int(math.Floor(x0*scale)), wPx))
	iy0 := max(0, min(int(math.Floor(y0*scale)), hPx))
	ix1 := max(0, min(int(math.Ceil(x1*scale)), wPx))
	iy1 := max(0, min(int(math.Ceil(y1*scale)), hPx))
	return mtlScissorRect{uint64(ix0), uint64(iy0), uint64(max(0, ix1-ix0)), uint64(max(0, iy1-iy0))}
}

func (r *MetalRenderer) emitGroupItem(g *metalGroupNode, inst gpuInstance, pipe int, tex id, nearest bool, scissor mtlScissorRect) {
	start := len(r.instBuf)
	r.instBuf = append(r.instBuf, inst)
	g.items = append(g.items, metalGroupItem{
		instStart: start, instCount: 1, pipe: pipe, tex: tex, nearest: nearest, scissor: scissor,
	})
}

// buildSceneCommands compiles all supported ui.Scene ops into group pass tasks and
// shared instances. Validation happens up front before any GPU submission so an
// unsupported or malformed scene cleanly falls back to CoreGraphics.
func (r *MetalRenderer) buildSceneCommands(viewW, viewH, scale float64, scene ui.Scene, mainTarget id) error {
	wPx := int(math.Ceil(viewW * scale))
	hPx := int(math.Ceil(viewH * scale))
	if wPx <= 0 || hPx <= 0 {
		return errors.New("metal: empty target dimensions")
	}
	r.instBuf = r.instBuf[:0]
	r.batches = r.batches[:0]
	r.tasks = r.tasks[:0]

	root := &metalGroupNode{alpha: 1}
	curGroup := root
	curMat := ui.IdentityTransform()
	fullScissor := mtlScissorRect{0, 0, uint64(wPx), uint64(hPx)}
	curScissor := fullScissor
	stack := make([]metalStateEntry, 0, 32)

	for i := range scene.Ops {
		op := scene.Ops[i]
		switch op.Kind {
		case ui.OpRect:
			if op.Color.A <= 0 || op.Rect.W <= 0 || op.Rect.H <= 0 || math.IsNaN(op.Radius) {
				continue
			}
			a, b, c, d, tx, ty := affineInstanceFields(curMat, scale)
			rad := math.Max(0, math.Min(op.Radius, math.Min(op.Rect.W, op.Rect.H)/2))
			inst := gpuInstance{
				X: float32(op.Rect.X), Y: float32(op.Rect.Y), W: float32(op.Rect.W), H: float32(op.Rect.H),
				A: a, B: b, C: c, D: d, TX: tx, TY: ty, Rad: float32(rad),
				R: float32(op.Color.R), G: float32(op.Color.G), Bl: float32(op.Color.B), Alpha: float32(op.Color.A), Mode: 0,
			}
			r.emitGroupItem(curGroup, inst, mtlPipeSolid, 0, false, curScissor)
		case ui.OpStrokeRect:
			if op.Width <= 0 || op.Color.A <= 0 || op.Rect.W <= 0 || op.Rect.H <= 0 || math.IsNaN(op.Radius) {
				continue
			}
			a, b, c, d, tx, ty := affineInstanceFields(curMat, scale)
			rad := math.Max(0, math.Min(op.Radius, math.Min(op.Rect.W, op.Rect.H)/2))
			inst := gpuInstance{
				X: float32(op.Rect.X), Y: float32(op.Rect.Y), W: float32(op.Rect.W), H: float32(op.Rect.H),
				A: a, B: b, C: c, D: d, TX: tx, TY: ty, Rad: float32(rad), BW: float32(op.Width),
				R: float32(op.Color.R), G: float32(op.Color.G), Bl: float32(op.Color.B), Alpha: float32(op.Color.A), Mode: 0,
			}
			r.emitGroupItem(curGroup, inst, mtlPipeSolid, 0, false, curScissor)
		case ui.OpLine:
			if op.Width <= 0 || op.Color.A <= 0 {
				continue
			}
			x1, y1 := curMat.Apply(op.X, op.Y)
			x2, y2 := curMat.Apply(op.X2, op.Y2)
			x1 *= scale
			y1 *= scale
			x2 *= scale
			y2 *= scale
			pad := op.Width*scale*0.5 + 2
			qx := math.Min(x1, x2) - pad
			qy := math.Min(y1, y2) - pad
			qw := math.Abs(x2-x1) + pad*2
			qh := math.Abs(y2-y1) + pad*2
			inst := gpuInstance{
				X: float32(qx), Y: float32(qy), W: float32(qw), H: float32(qh), A: 1, D: 1,
				BW: float32(op.Width * scale), P0: float32(x1), P1: float32(y1), P2: float32(x2), P3: float32(y2),
				R: float32(op.Color.R), G: float32(op.Color.G), Bl: float32(op.Color.B), Alpha: float32(op.Color.A), Mode: 1,
			}
			r.emitGroupItem(curGroup, inst, mtlPipeSolid, 0, false, curScissor)
		case ui.OpText, ui.OpTextMono:
			if op.Text == "" || op.Color.A <= 0 {
				continue
			}
			tex, meta, ok := r.textEntryFor(op, scale)
			if !ok || tex == 0 || meta.wPx == 0 {
				continue
			}
			qx := op.X + meta.offXpt
			qy := op.Y + meta.offYpt
			qw := float64(meta.wPx) / scale
			qh := float64(meta.hPx) / scale
			a, b, c, d, tx, ty := affineInstanceFields(curMat, scale)
			mode := float32(2) // R8 mask tinted by color
			if meta.isColor {
				mode = 3 // premultiplied BGRA original color
			}
			inst := gpuInstance{
				X: float32(qx), Y: float32(qy), W: float32(qw), H: float32(qh),
				A: a, B: b, C: c, D: d, TX: tx, TY: ty, U0: 0, V0: 0, U1: 1, V1: 1,
				R: float32(op.Color.R), G: float32(op.Color.G), Bl: float32(op.Color.B), Alpha: float32(op.Color.A), Mode: mode,
			}
			r.emitGroupItem(curGroup, inst, mtlPipeTex, tex, false, curScissor)
		case ui.OpClip:
			if math.Abs(curMat.B) > 1e-6 || math.Abs(curMat.C) > 1e-6 {
				return errMetalUnsupported
			}
			clip := rectClipScissor(op.Rect, curMat, scale, wPx, hPx)
			nextClip := intersectScissor(curScissor, clip)
			stack = append(stack, metalStateEntry{kind: stackKindClip, mat: curMat, clip: curScissor, group: curGroup})
			curScissor = nextClip
		case ui.OpUnclip:
			if len(stack) == 0 || stack[len(stack)-1].kind != stackKindClip {
				return errors.New("metal: unbalanced OpUnclip")
			}
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			curMat, curScissor, curGroup = top.mat, top.clip, top.group
		case ui.OpPushTransform:
			if op.Ref < 0 || op.Ref >= len(scene.Transforms) {
				return errors.New("metal: OpPushTransform Ref out of range")
			}
			m := scene.Transforms[op.Ref]
			if !finiteTransform(m) {
				return errMetalUnsupported
			}
			stack = append(stack, metalStateEntry{kind: stackKindTransform, mat: curMat, clip: curScissor, group: curGroup})
			curMat = curMat.Mul(m)
		case ui.OpPopTransform:
			if len(stack) == 0 || stack[len(stack)-1].kind != stackKindTransform {
				return errors.New("metal: unbalanced OpPopTransform")
			}
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			curMat, curScissor, curGroup = top.mat, top.clip, top.group
		case ui.OpImage:
			if op.Ref < 0 || op.Ref >= len(scene.Images) || op.Rect.W <= 0 || op.Rect.H <= 0 {
				continue
			}
			io := scene.Images[op.Ref]
			if io.Img == nil {
				continue
			}
			tex := r.imageTextureFor(io.Img)
			if tex == 0 {
				continue
			}
			dr := io.Img.DrawRect(op.Rect, io.Fit)
			if dr.W <= 0 || dr.H <= 0 {
				continue
			}
			a, b, c, d, tx, ty := affineInstanceFields(curMat, scale)
			rad := math.Max(0, math.Min(op.Radius, math.Min(op.Rect.W, op.Rect.H)/2))
			nearest := io.Smoothing == ui.SmoothNearest
			inst := gpuInstance{
				X: float32(dr.X), Y: float32(dr.Y), W: float32(dr.W), H: float32(dr.H),
				A: a, B: b, C: c, D: d, TX: tx, TY: ty, U0: 0, V0: 0, U1: 1, V1: 1, Rad: float32(rad),
				R: 1, G: 1, Bl: 1, Alpha: 1, Mode: 3,
			}
			imgScissor := intersectScissor(curScissor, rectClipScissor(op.Rect, curMat, scale, wPx, hPx))
			r.emitGroupItem(curGroup, inst, mtlPipeTex, tex, nearest, imgScissor)
		case ui.OpLinearGradient:
			if op.Ref < 0 || op.Ref >= len(scene.Gradients) || op.Rect.W <= 0 || op.Rect.H <= 0 {
				continue
			}
			g := scene.Gradients[op.Ref]
			tex := r.lutTextureFor(g)
			if tex == 0 {
				continue
			}
			a, b, c, d, tx, ty := affineInstanceFields(curMat, scale)
			rad := math.Max(0, math.Min(op.Radius, math.Min(op.Rect.W, op.Rect.H)/2))
			inst := gpuInstance{
				X: float32(op.Rect.X), Y: float32(op.Rect.Y), W: float32(op.Rect.W), H: float32(op.Rect.H),
				A: a, B: b, C: c, D: d, TX: tx, TY: ty, U0: 0, V0: 0, U1: 1, V1: 1, Rad: float32(rad),
				P0: float32((g.StartX - 0.5) * op.Rect.W), P1: float32((g.StartY - 0.5) * op.Rect.H),
				P2: float32((g.EndX - g.StartX) * op.Rect.W), P3: float32((g.EndY - g.StartY) * op.Rect.H),
				Alpha: 1, Mode: 4,
			}
			r.emitGroupItem(curGroup, inst, mtlPipeTex, tex, false, curScissor)
		case ui.OpShadow:
			if op.Ref < 0 || op.Ref >= len(scene.Shadows) || op.Rect.W <= 0 || op.Rect.H <= 0 {
				continue
			}
			sh := scene.Shadows[op.Ref]
			if sh.Color.A <= 0 || math.IsNaN(sh.Blur) || math.IsNaN(sh.Spread) {
				continue
			}
			src := op.Rect.Inset(-sh.Spread)
			if src.W <= 0 || src.H <= 0 {
				continue
			}
			blur := math.Max(0, sh.Blur)
			margin := math.Max(2, blur*1.5)
			qx0 := math.Min(src.X, src.X+sh.OffsetX) - margin
			qy0 := math.Min(src.Y, src.Y+sh.OffsetY) - margin
			qx1 := math.Max(src.X+src.W, src.X+src.W+sh.OffsetX) + margin
			qy1 := math.Max(src.Y+src.H, src.Y+src.H+sh.OffsetY) + margin
			a, b, c, d, tx, ty := affineInstanceFields(curMat, scale)
			rad := math.Max(0, math.Min(op.Radius+sh.Spread, math.Min(src.W, src.H)/2))
			inst := gpuInstance{
				X: float32(qx0), Y: float32(qy0), W: float32(qx1 - qx0), H: float32(qy1 - qy0),
				A: a, B: b, C: c, D: d, TX: tx, TY: ty,
				U0: float32(src.X + src.W*0.5), V0: float32(src.Y + src.H*0.5),
				U1: float32(src.W * 0.5), V1: float32(src.H * 0.5), Rad: float32(rad),
				P0: float32(sh.OffsetX), P1: float32(sh.OffsetY), P2: float32(blur),
				R: float32(sh.Color.R), G: float32(sh.Color.G), Bl: float32(sh.Color.B), Alpha: float32(sh.Color.A), Mode: 5,
			}
			r.emitGroupItem(curGroup, inst, mtlPipeShadow, 0, false, curScissor)
		case ui.OpPushLayer:
			alpha := op.Value
			if math.IsNaN(alpha) || alpha < 0 {
				alpha = 0
			} else if alpha > 1 {
				alpha = 1
			}
			child := &metalGroupNode{alpha: float32(alpha)}
			curGroup.items = append(curGroup.items, metalGroupItem{isGroup: true, child: child})
			stack = append(stack, metalStateEntry{kind: stackKindLayer, mat: curMat, clip: curScissor, group: curGroup})
			curGroup = child
		case ui.OpPopLayer:
			if len(stack) == 0 || stack[len(stack)-1].kind != stackKindLayer {
				return errors.New("metal: unbalanced OpPopLayer")
			}
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			curMat, curScissor, curGroup = top.mat, top.clip, top.group
		case ui.OpPath:
			if op.Ref < 0 || op.Ref >= len(scene.Paths) || op.Ref >= len(scene.PathStyles) {
				return errors.New("metal: OpPath Ref out of range")
			}
			p := scene.Paths[op.Ref]
			st := scene.PathStyles[op.Ref]
			if p.Empty() || (st.FillColor.A <= 0 && !(st.StrokeWidth > 0 && st.StrokeColor.A > 0)) {
				continue
			}
			tex, x0, y0, rw, rh := r.pathTextureFor(p, st, op, scene, scale)
			if tex == 0 {
				continue
			}
			qx := float64(x0) / scale
			qy := float64(y0) / scale
			qw := float64(rw) / scale
			qh := float64(rh) / scale
			a, b, c, d, tx, ty := affineInstanceFields(curMat, scale)
			inst := gpuInstance{
				X: float32(qx), Y: float32(qy), W: float32(qw), H: float32(qh),
				A: a, B: b, C: c, D: d, TX: tx, TY: ty, U0: 0, V0: 0, U1: 1, V1: 1,
				R: 1, G: 1, Bl: 1, Alpha: 1, Mode: 3,
			}
			r.emitGroupItem(curGroup, inst, mtlPipeTex, tex, false, curScissor)
		default:
			// Unknown / future OpKind -> let CoreGraphics handle this scene.
			return errMetalUnsupported
		}
	}
	if len(stack) != 0 || curGroup != root {
		return errors.New("metal: unclosed state stack pushes")
	}

	r.flattenGroup(root, mainTarget, wPx, hPx, true)
	return nil
}

// flattenGroup appends tasks & batches for group rendering on target. All batch
// indices in tasks are contiguous ranges in r.batches.
func (r *MetalRenderer) flattenGroup(g *metalGroupNode, target id, wPx, hPx int, firstClear bool) {
	batchFrom := len(r.batches)
	usedTarget := false
	curTarget := target
	_ = curTarget

	flushRun := func() {
		if batchFrom < len(r.batches) {
			r.tasks = append(r.tasks, metalTask{
				target: target, clear: !usedTarget, batchFrom: batchFrom, batchTo: len(r.batches),
			})
			usedTarget = true
			batchFrom = len(r.batches)
		}
	}
	_ = firstClear

	appendRunItem := func(it metalGroupItem) {
		n := it.instStart + it.instCount
		_ = n
		if len(r.batches) > batchFrom {
			last := &r.batches[len(r.batches)-1]
			if last.pipe == it.pipe && last.texture == it.tex && last.nearest == it.nearest &&
				last.scissor == it.scissor && last.startInst+last.instCount == it.instStart {
				last.instCount += it.instCount
				return
			}
		}
		r.batches = append(r.batches, metalBatch{
			pipe: it.pipe, texture: it.tex, nearest: it.nearest, scissor: it.scissor,
			startInst: it.instStart, instCount: it.instCount,
		})
	}

	for _, it := range g.items {
		if !it.isGroup {
			appendRunItem(it)
			continue
		}
		flushRun()
		layerTex, err := r.acquireGroupTarget(wPx, hPx)
		if err != nil {
			// Fall back to rendering child inline without group isolation (still valid pixels except overlap alpha).
			for _, sub := range it.child.items {
				if !sub.isGroup {
					appendRunItem(sub)
				}
			}
			continue
		}
		r.flattenGroup(it.child, layerTex, wPx, hPx, true)

		// Composite full layer texture back onto this group's target with alpha.
		compInst := gpuInstance{
			X: 0, Y: 0, W: float32(wPx), H: float32(hPx),
			A: 1, D: 1, TX: 0, TY: 0, U0: 0, V0: 0, U1: 1, V1: 1,
			R: 1, G: 1, Bl: 1, Alpha: it.child.alpha, Mode: 6,
		}
		fullSc := mtlScissorRect{0, 0, uint64(wPx), uint64(hPx)}
		r.instBuf = append(r.instBuf, compInst)
		compStart := len(r.instBuf) - 1
		r.batches = append(r.batches, metalBatch{
			pipe: mtlPipeTex, texture: layerTex, nearest: false, scissor: fullSc,
			startInst: compStart, instCount: 1,
		})
		// Force this composite into its own task on target (Load), so group isolation is preserved.
		r.tasks = append(r.tasks, metalTask{
			target: target, clear: false, batchFrom: len(r.batches) - 1, batchTo: len(r.batches),
		})
		usedTarget = true
		batchFrom = len(r.batches)
	}
	flushRun()
}
