//go:build darwin && !ios

package macos

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/amuluze/kite/ui"
)

const (
	mtlPixelFormatBGRA8Unorm = 80
	mtlPixelFormatR8Unorm    = 10

	mtlStorageModeShared  = 0
	mtlStorageModeManaged = 1

	mtlUsageShaderRead   = 1
	mtlUsageRenderTarget = 4

	mtlLoadActionLoad   = 1
	mtlLoadActionClear  = 2
	mtlStoreActionStore = 1

	mtlPrimitiveTypeTriangle  = 3
	mtlCommandBufferCompleted = 4

	mtlFilterNearest      = 1
	mtlFilterLinear       = 2
	mtlAddressClampToEdge = 2

	mtlBlendFactorOne                 = 1
	mtlBlendFactorOneMinusSourceAlpha = 5
	mtlBlendOperationAdd              = 0

	mtlPipeSolid  = 0
	mtlPipeShadow = 1
	mtlPipeTex    = 2

	defaultMetalRingCap = 8192
)

var errMetalUnsupported = errors.New("metal: scene requires CoreGraphics fallback")

type mtlPoint struct{ X, Y, Z uint64 }
type mtlSize struct{ Width, Height, Depth uint64 }
type mtlRegion struct {
	Origin mtlPoint
	Size   mtlSize
}
type mtlScissorRect struct{ X, Y, Width, Height uint64 }
type mtlClearColor struct{ R, G, B, A float64 }

var (
	mtlLoadOnce      sync.Once
	mtlLoadErr       error
	mtlCreateDevAddr uintptr

	mtlFnSetClearColor  func(attachment, sel uintptr, c mtlClearColor)
	mtlFnReplaceRegion  func(tex, sel uintptr, region mtlRegion, level uintptr, bytes unsafe.Pointer, bpr uintptr)
	mtlFnBlitCopyTexBuf func(enc, sel, srcTex uintptr, srcSlice, srcLevel uintptr, origin mtlOrigin, size mtlSize, dstBuf uintptr, dstOffset, dstBPR, dstBPI uintptr)
	mtlFnSetScissorRect func(enc, sel uintptr, rect mtlScissorRect)
	mtlFnSetBytes       func(enc, sel uintptr, bytes unsafe.Pointer, length uintptr, index uintptr)
	mtlFnSetDrawableSz  func(layer, sel uintptr, sz mtlDrawableSize)
	mtlFnObjPtr         func(obj id, sel uintptr) unsafe.Pointer
)

type mtlDrawableSize struct{ W, H float64 }
type mtlOrigin struct{ X, Y, Z uint64 }

func loadMetalFunctions() error {
	load()
	mtlLoadOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/Metal.framework/Metal", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			mtlLoadErr = err
			return
		}
		p, err := purego.Dlsym(lib, "MTLCreateSystemDefaultDevice")
		if err != nil || p == 0 {
			mtlLoadErr = errors.New("MTLCreateSystemDefaultDevice symbol missing")
			return
		}
		mtlCreateDevAddr = p
		purego.RegisterFunc(&mtlFnSetClearColor, msgSendAddr)
		purego.RegisterFunc(&mtlFnReplaceRegion, msgSendAddr)
		purego.RegisterFunc(&mtlFnBlitCopyTexBuf, msgSendAddr)
		purego.RegisterFunc(&mtlFnSetScissorRect, msgSendAddr)
		purego.RegisterFunc(&mtlFnSetBytes, msgSendAddr)
		purego.RegisterFunc(&mtlFnSetDrawableSz, msgSendAddr)
		purego.RegisterFunc(&mtlFnObjPtr, msgSendAddr)
	})
	return mtlLoadErr
}

func nsStringToGo(s id) string {
	if s == 0 {
		return ""
	}
	p := mtlFnObjPtr(s, uintptr(sel("UTF8String")))
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(p, n)) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(p), n))
}

func mtlNSErrorText(errObj id) string {
	if errObj == 0 {
		return "unknown Metal error"
	}
	return nsStringToGo(send(errObj, "localizedDescription"))
}

func sendObjcAddr(addr uintptr) id {
	r, _, _ := purego.SyscallN(addr)
	return id(r)
}

func sendClassNew(cls string) id {
	obj := send(class(cls), "alloc")
	return send(obj, "init")
}

type metalSharedState struct {
	dev, lib             id
	pipes                [3]id
	sampLinear, sampNear id
}

var (
	mtlSharedOnce sync.Once
	mtlShared     *metalSharedState
	mtlSharedErr  error
)

func getMetalShared() (*metalSharedState, error) {
	if err := loadMetalFunctions(); err != nil {
		return nil, err
	}
	mtlSharedOnce.Do(func() {
		dev := sendObjcAddr(mtlCreateDevAddr)
		if dev == 0 {
			mtlSharedErr = errors.New("MTLCreateSystemDefaultDevice returned nil")
			return
		}
		s := &metalSharedState{dev: dev}
		withPool(func() {
			var errObj id
			s.lib = send(dev, "newLibraryWithSource:options:error:", uintptr(nsString(metalShaderSource)), 0, uintptr(unsafe.Pointer(&errObj)))
			if s.lib == 0 {
				mtlSharedErr = errors.New("MSL compile failed: " + mtlNSErrorText(errObj))
				return
			}
			vs := send(s.lib, "newFunctionWithName:", uintptr(nsString("metalVS")))
			if vs == 0 {
				mtlSharedErr = errors.New("MSL vertex function metalVS missing")
				return
			}
			fsNames := [3]string{"fs_solid", "fs_shadow", "fs_tex"}
			for i, fname := range fsNames {
				fs := send(s.lib, "newFunctionWithName:", uintptr(nsString(fname)))
				if fs == 0 {
					mtlSharedErr = fmt.Errorf("MSL fragment function %s missing", fname)
					return
				}
				p, err := buildMetalPipeline(dev, vs, fs)
				send(fs, "release")
				if err != nil {
					mtlSharedErr = err
					return
				}
				s.pipes[i] = p
			}
			send(vs, "release")
			if mtlSharedErr != nil {
				return
			}
			s.sampLinear = newMetalSampler(dev, mtlFilterLinear)
			s.sampNear = newMetalSampler(dev, mtlFilterNearest)
			if s.sampLinear == 0 || s.sampNear == 0 {
				mtlSharedErr = errors.New("MTLSamplerState creation failed")
			}
		})
		if mtlSharedErr != nil {
			return
		}
		// Global device, library, pipelines and samplers stay retained once per
		// process (never per window), matching existing CTLine/Lib caches.
		mtlShared = s
	})
	return mtlShared, mtlSharedErr
}

func buildMetalPipeline(dev, vs, fs id) (id, error) {
	var pipe id
	var buildErr error
	withPool(func() {
		desc := sendClassNew("MTLRenderPipelineDescriptor")
		defer send(desc, "release")
		send(desc, "setVertexFunction:", uintptr(vs))
		send(desc, "setFragmentFunction:", uintptr(fs))
		ca := send(desc, "colorAttachments")
		att := send(ca, "objectAtIndexedSubscript:", 0)
		send(att, "setPixelFormat:", mtlPixelFormatBGRA8Unorm)
		send(att, "setBlendingEnabled:", 1)
		send(att, "setRgbBlendOperation:", mtlBlendOperationAdd)
		send(att, "setAlphaBlendOperation:", mtlBlendOperationAdd)
		send(att, "setSourceRGBBlendFactor:", mtlBlendFactorOne)
		send(att, "setSourceAlphaBlendFactor:", mtlBlendFactorOne)
		send(att, "setDestinationRGBBlendFactor:", mtlBlendFactorOneMinusSourceAlpha)
		send(att, "setDestinationAlphaBlendFactor:", mtlBlendFactorOneMinusSourceAlpha)
		var errObj id
		pipe = send(dev, "newRenderPipelineStateWithDescriptor:options:reflection:error:", uintptr(desc), 0, 0, uintptr(unsafe.Pointer(&errObj)))
		if pipe == 0 {
			buildErr = errors.New("newRenderPipelineState failed: " + mtlNSErrorText(errObj))
		}
	})
	return pipe, buildErr
}

func newMetalSampler(dev id, filter uint64) id {
	s := id(0)
	withPool(func() {
		desc := sendClassNew("MTLSamplerDescriptor")
		defer send(desc, "release")
		send(desc, "setMinFilter:", uintptr(filter))
		send(desc, "setMagFilter:", uintptr(filter))
		send(desc, "setSAddressMode:", mtlAddressClampToEdge)
		send(desc, "setTAddressMode:", mtlAddressClampToEdge)
		s = send(dev, "newSamplerStateWithDescriptor:", uintptr(desc))
	})
	return s
}

func newMetalTexture(dev id, pixelFormat uint64, w, h int, usage uint64) id {
	var tex id
	withPool(func() {
		desc := send(class("MTLTextureDescriptor"), "texture2DDescriptorWithPixelFormat:width:height:mipmapped:",
			uintptr(pixelFormat), uintptr(w), uintptr(h), 0)
		send(desc, "setUsage:", uintptr(usage))
		send(desc, "setStorageMode:", mtlStorageModeManaged)
		tex = send(dev, "newTextureWithDescriptor:", uintptr(desc))
	})
	return tex
}

func releaseMetalObj(o id) {
	if o != 0 {
		send(o, "release")
	}
}

type metalBatch struct {
	pipe      int
	texture   id
	nearest   bool
	scissor   mtlScissorRect
	startInst int
	instCount int
}

type metalTask struct {
	target    id
	clear     bool
	batchFrom int
	batchTo   int
}

// MetalFrameStats reports per-submission GPU workload statistics.
type MetalFrameStats struct {
	Instances int
	DrawCalls int
	Passes    int
	Commits   int
}

// MetalRenderer is Kite's optional pure-purego Metal consumer of ui.Scene.
// Build and submit on one thread (main thread for native windows).
type MetalRenderer struct {
	dev, queue id
	closed     bool

	ringBufs [3]id
	ringCap  int
	slotCmds [3]id // retained command buffers for in-flight ring protection
	slotNext int

	instBuf     []gpuInstance
	batches     []metalBatch
	tasks       []metalTask
	offTarget   id
	offW, offH  int
	readbackBuf id
	readbackCap int

	textTex      *metalTextCache
	pathTexCache *lruCache[metalPathKey]
	imgTexCache  *lruCache[*ui.Image]
	lutTexCache  *lruCache[paintGradientKey]
	groupPool    []metalPoolTarget
	tempGroupTex []id

	rasterizations uint64
	commitsTotal   uint64
	peakDrawCalls  uint64
}

type metalPoolTarget struct {
	wPx, hPx int
	tex      id
	busy     bool
}

func newMetalRenderer() (*MetalRenderer, error) {
	shared, err := getMetalShared()
	if err != nil {
		return nil, err
	}
	r := &MetalRenderer{dev: shared.dev, ringCap: defaultMetalRingCap}
	r.queue = send(r.dev, "newCommandQueue")
	if r.queue == 0 {
		return nil, errors.New("MTLCommandQueue creation failed")
	}
	for i := range 3 {
		r.ringBufs[i] = send(r.dev, "newBufferWithLength:options:",
			uintptr(r.ringCap)*unsafe.Sizeof(gpuInstance{}), mtlStorageModeShared)
		if r.ringBufs[i] == 0 {
			r.close()
			return nil, fmt.Errorf("ring MTLBuffer %d allocation failed", i)
		}
	}
	r.textTex = newMetalTextCache(maxCachedMetalTexts)
	r.pathTexCache = newLRUCache[metalPathKey](maxCachedMetalPaths)
	r.imgTexCache = newLRUCache[*ui.Image](maxCachedMetalImgs)
	r.lutTexCache = newLRUCache[paintGradientKey](maxCachedMetalLUTs)
	return r, nil
}

// close is idempotent and releases all renderer-owned native objects. The shared
// per-process device/library/pipelines/samplers intentionally stay cached.
func (r *MetalRenderer) close() {
	if r == nil || r.closed {
		return
	}
	r.closed = true
	for i := range 3 {
		releaseMetalObj(r.ringBufs[i])
		r.ringBufs[i] = 0
		releaseMetalObj(r.slotCmds[i])
		r.slotCmds[i] = 0
	}
	releaseMetalObj(r.queue)
	r.queue = 0
	releaseMetalObj(r.offTarget)
	r.offTarget = 0
	releaseMetalObj(r.readbackBuf)
	r.readbackBuf = 0
	r.readbackCap = 0
	if r.textTex != nil {
		r.textTex.reset()
	}
	if r.pathTexCache != nil {
		r.pathTexCache.reset(releaseMetalTextureHandle)
	}
	if r.imgTexCache != nil {
		r.imgTexCache.reset(releaseMetalTextureHandle)
	}
	if r.lutTexCache != nil {
		r.lutTexCache.reset(releaseMetalTextureHandle)
	}
	for _, pt := range r.groupPool {
		releaseMetalObj(pt.tex)
	}
	r.groupPool = nil
	r.instBuf = nil
	r.batches = nil
	r.tasks = nil
}

func (r *MetalRenderer) growRingBuffers(need int) {
	cap := r.ringCap
	for cap < need {
		cap *= 2
	}
	for i := range 3 {
		if c := r.slotCmds[i]; c != 0 {
			send(c, "waitUntilCompleted")
			releaseMetalObj(c)
			r.slotCmds[i] = 0
		}
		releaseMetalObj(r.ringBufs[i])
		r.ringBufs[i] = send(r.dev, "newBufferWithLength:options:",
			uintptr(cap)*unsafe.Sizeof(gpuInstance{}), mtlStorageModeShared)
	}
	r.ringCap = cap
}

func finiteTransform(m ui.AffineTransform) bool {
	return !(math.IsNaN(m.A) || math.IsInf(m.A, 0) || math.IsNaN(m.B) || math.IsInf(m.B, 0) ||
		math.IsNaN(m.C) || math.IsInf(m.C, 0) || math.IsNaN(m.D) || math.IsInf(m.D, 0) ||
		math.IsNaN(m.Tx) || math.IsInf(m.Tx, 0) || math.IsNaN(m.Ty) || math.IsInf(m.Ty, 0))
}

func affineInstanceFields(m ui.AffineTransform, scale float64) (a, b, c, d, tx, ty float32) {
	s := float32(scale)
	return float32(m.A) * s, float32(m.B) * s, float32(m.C) * s, float32(m.D) * s, float32(m.Tx) * s, float32(m.Ty) * s
}

// addBatchInstance appends an instance and merges adjacent compatible draws into batches.
func (r *MetalRenderer) addBatchInstance(pipe int, tex id, nearest bool, scissor mtlScissorRect, inst gpuInstance) {
	n := len(r.instBuf)
	merge := false
	if len(r.batches) > 0 {
		last := &r.batches[len(r.batches)-1]
		if last.pipe == pipe && last.texture == tex && last.nearest == nearest &&
			last.scissor == scissor && last.startInst+last.instCount == n {
			last.instCount++
			merge = true
		}
	}
	if !merge {
		r.batches = append(r.batches, metalBatch{
			pipe: pipe, texture: tex, nearest: nearest, scissor: scissor, startInst: n, instCount: 1,
		})
	}
	r.instBuf = append(r.instBuf, inst)
}

func intersectScissor(a, b mtlScissorRect) mtlScissorRect {
	x0 := max(a.X, b.X)
	y0 := max(a.Y, b.Y)
	x1 := min(a.X+a.Width, b.X+b.Width)
	y1 := min(a.Y+a.Height, b.Y+b.Height)
	if x1 <= x0 || y1 <= y0 {
		return mtlScissorRect{}
	}
	return mtlScissorRect{X: x0, Y: y0, Width: x1 - x0, Height: y1 - y0}
}

func (r *MetalRenderer) renderOffscreen(viewW, viewH, scale float64, scene ui.Scene, dstBGRA []byte) (MetalFrameStats, error) {
	wPx := int(math.Ceil(viewW * scale))
	hPx := int(math.Ceil(viewH * scale))
	if wPx <= 0 || hPx <= 0 || len(dstBGRA) < wPx*hPx*4 {
		return MetalFrameStats{}, fmt.Errorf("metal: invalid offscreen dims %dx%d for dst len %d", wPx, hPx, len(dstBGRA))
	}
	if r.offTarget == 0 || r.offW != wPx || r.offH != hPx {
		releaseMetalObj(r.offTarget)
		r.offTarget = newMetalTexture(r.dev, mtlPixelFormatBGRA8Unorm, wPx, hPx, mtlUsageRenderTarget|mtlUsageShaderRead)
		r.offW, r.offH = wPx, hPx
		if r.offTarget == 0 {
			return MetalFrameStats{}, errors.New("metal: offscreen target texture allocation failed")
		}
	}
	st, err := r.renderToTexture(viewW, viewH, scale, r.offTarget, scene, 0, true, dstBGRA[:wPx*hPx*4])
	if err != nil {
		return st, err
	}
	if st.Commits == 0 {
		clear(dstBGRA[:wPx*hPx*4])
	}
	return st, nil
}

func (r *MetalRenderer) renderToTexture(viewW, viewH, scale float64, targetTex id, scene ui.Scene, present id, wait bool, readbackDst []byte) (MetalFrameStats, error) {
	var st MetalFrameStats
	if r == nil || r.closed || targetTex == 0 || viewW <= 0 || viewH <= 0 || scale <= 0 {
		return st, errors.New("metal: invalid renderToTexture arguments")
	}
	if err := r.buildSceneCommands(viewW, viewH, scale, scene, targetTex); err != nil {
		return st, err
	}
	defer r.recycleGroupTargets()
	if len(r.batches) == 0 {
		return st, nil
	}
	if len(r.instBuf) > r.ringCap {
		r.growRingBuffers(len(r.instBuf))
	}

	var slot int
	var cmdBuf id
	withPool(func() {
		// Acquire ring slot after ensuring previous GPU command on it has finished.
		slot = r.slotNext
		r.slotNext = (r.slotNext + 1) % 3
		if prev := r.slotCmds[slot]; prev != 0 {
			if status := send(prev, "status"); uint64(status) < mtlCommandBufferCompleted {
				send(prev, "waitUntilCompleted")
			}
			releaseMetalObj(prev)
			r.slotCmds[slot] = 0
		}
		buf := r.ringBufs[slot]
		ptr := mtlFnObjPtr(buf, uintptr(sel("contents")))
		instSlice := unsafe.Slice((*gpuInstance)(ptr), r.ringCap)
		copy(instSlice[:len(r.instBuf)], r.instBuf)

		cmdBuf = send(r.queue, "commandBuffer")
		if cmdBuf == 0 {
			return
		}
		send(cmdBuf, "retain") // owned by slotCmds until next ring reuse / close
		r.slotCmds[slot] = cmdBuf

		shared := mtlShared
		for _, task := range r.tasks {
			if task.batchFrom >= task.batchTo {
				continue
			}
			tw := uint64(uintptr(send(task.target, "width")))
			th := uint64(uintptr(send(task.target, "height")))
			if tw == 0 || th == 0 {
				continue
			}
			passDesc := send(class("MTLRenderPassDescriptor"), "renderPassDescriptor")
			colorAtts := send(passDesc, "colorAttachments")
			att0 := send(colorAtts, "objectAtIndexedSubscript:", 0)
			send(att0, "setTexture:", uintptr(task.target))
			if task.clear {
				send(att0, "setLoadAction:", mtlLoadActionClear)
				mtlFnSetClearColor(uintptr(att0), uintptr(sel("setClearColor:")), mtlClearColor{0, 0, 0, 0})
			} else {
				send(att0, "setLoadAction:", mtlLoadActionLoad)
			}
			send(att0, "setStoreAction:", mtlStoreActionStore)
			enc := send(cmdBuf, "renderCommandEncoderWithDescriptor:", uintptr(passDesc))
			if enc == 0 {
				continue
			}
			buf := r.ringBufs[slot]
			send(enc, "setVertexBuffer:offset:atIndex:", uintptr(buf), 0, 0)
			send(enc, "setFragmentBuffer:offset:atIndex:", uintptr(buf), 0, 0)
			buf4 := [4]float32{float32(tw), float32(th), 0, 0}
			pinner := &runtime.Pinner{}
			pinner.Pin(&buf4[0])
			mtlFnSetBytes(uintptr(enc), uintptr(sel("setVertexBytes:length:atIndex:")), unsafe.Pointer(&buf4[0]), 16, 1)

			lastPipe := -1
			var lastTex id
			lastNearest := false
			sampBound := false
			var lastScissor mtlScissorRect
			scissorSet := false
			for bi := task.batchFrom; bi < task.batchTo; bi++ {
				b := r.batches[bi]
				if b.instCount == 0 {
					continue
				}
				buf4 := [4]float32{float32(tw), float32(th), float32(b.startInst), 0}
				mtlFnSetBytes(uintptr(enc), uintptr(sel("setVertexBytes:length:atIndex:")), unsafe.Pointer(&buf4[0]), 16, 1)
				if lastPipe != b.pipe {
					send(enc, "setRenderPipelineState:", uintptr(shared.pipes[b.pipe]))
					lastPipe = b.pipe
					lastTex = 0
					sampBound = false
				}
				if b.pipe == mtlPipeTex && b.texture != 0 {
					if b.texture != lastTex {
						send(enc, "setFragmentTexture:atIndex:", uintptr(b.texture), 0)
						lastTex = b.texture
					}
					if !sampBound || b.nearest != lastNearest {
						samp := shared.sampLinear
						if b.nearest {
							samp = shared.sampNear
						}
						send(enc, "setFragmentSamplerState:atIndex:", uintptr(samp), 0)
						lastNearest = b.nearest
						sampBound = true
					}
				}
				if !scissorSet || b.scissor != lastScissor {
					mtlFnSetScissorRect(uintptr(enc), uintptr(sel("setScissorRect:")), b.scissor)
					lastScissor = b.scissor
					scissorSet = true
				}
				send(enc, "drawPrimitives:vertexStart:vertexCount:instanceCount:",
					mtlPrimitiveTypeTriangle, 0, 6, uintptr(b.instCount))
				st.DrawCalls++
			}
			pinner.Unpin()
			send(enc, "endEncoding")
			st.Passes++
		}
		if len(readbackDst) > 0 {
			wPx := int(math.Ceil(viewW * scale))
			hPx := int(math.Ceil(viewH * scale))
			bpr := wPx * 4
			need := bpr * hPx
			if r.readbackBuf == 0 || r.readbackCap < need {
				releaseMetalObj(r.readbackBuf)
				r.readbackCap = (need + 65535) &^ 65535
				r.readbackBuf = send(r.dev, "newBufferWithLength:options:", uintptr(r.readbackCap), mtlStorageModeShared)
			}
			if r.readbackBuf != 0 {
				// Canonical GPU->CPU readback via blit into a Shared MTLBuffer (works
				// on Intel/discrete/virtual GPUs where getBytes on Managed RT is 0).
				blit := send(cmdBuf, "blitCommandEncoder")
				if blit != 0 {
					mtlFnBlitCopyTexBuf(uintptr(blit),
						uintptr(sel("copyFromTexture:sourceSlice:sourceLevel:sourceOrigin:sourceSize:toBuffer:destinationOffset:destinationBytesPerRow:destinationBytesPerImage:")),
						uintptr(targetTex), 0, 0, mtlOrigin{0, 0, 0}, mtlSize{uint64(wPx), uint64(hPx), 1},
						uintptr(r.readbackBuf), 0, uintptr(bpr), uintptr(bpr*hPx))
					send(blit, "endEncoding")
				}
			}
		}
	})
	if cmdBuf == 0 {
		return st, errors.New("metal: commandBuffer creation failed")
	}
	st.Instances = len(r.instBuf)
	if present != 0 {
		send(cmdBuf, "presentDrawable:", uintptr(present))
	}
	send(cmdBuf, "commit")
	st.Commits++
	r.commitsTotal++
	if uint64(st.DrawCalls) > r.peakDrawCalls {
		r.peakDrawCalls = uint64(st.DrawCalls)
	}
	if wait || len(readbackDst) > 0 {
		send(cmdBuf, "waitUntilCompleted")
	}
	if len(readbackDst) > 0 {
		wPx := int(math.Ceil(viewW * scale))
		bpr := wPx * 4
		need := bpr * int(math.Ceil(viewH*scale))
		if r.readbackBuf != 0 {
			ptr := mtlFnObjPtr(r.readbackBuf, uintptr(sel("contents")))
			if ptr != nil {
				src := unsafe.Slice((*byte)(ptr), need)
				copy(readbackDst[:need], src)
			}
		}
	}
	return st, nil
}
