//go:build darwin && !ios

package macos

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

var (
	metalViewClassOnce sync.Once
	quartzCoreLoaded   sync.Once
)

func ensureQuartzCoreLoaded() {
	quartzCoreLoaded.Do(func() {
		_, _ = purego.Dlopen("/System/Library/Frameworks/QuartzCore.framework/QuartzCore", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	})
}

// KiteMetalLayerView hosts a CAMetalLayer on top of KiteView. hitTest: returning
// nil lets every mouse click/drag/scroll reach KiteView unchanged; keyboard focus
// is also declined so accessibility and keyboard navigation stay on KiteView.
func ensureMetalLayerViewClass() {
	metalViewClassOnce.Do(func() {
		ensureQuartzCoreLoaded()
		registerClass("KiteMetalLayerView", "NSView", nil, []objc.MethodDef{
			method("hitTest:", func(self id, _ objc.SEL, pt NSPoint) id { return 0 }),
			method("acceptsFirstResponder", func(self id, _ objc.SEL) bool { return false }),
		})
	})
}

// SetMetalRendererEnabled opts this native window into Metal GPU rendering. It
// returns true when Metal is active (or disabled for enabled=false). When a
// particular frame contains ops not supported on the GPU, TryPaintSceneMetal
// returns false and the caller's CoreGraphics OnPaint draws that frame instead.
// Call on the main thread.
func (w *Window) SetMetalRendererEnabled(enabled bool) bool {
	if w == nil {
		return false
	}
	if !enabled {
		w.shutdownMetal()
		if w.view != 0 {
			w.Invalidate()
		}
		return true
	}
	if w.closed.Load() || w.view == 0 || w.ns == 0 {
		return false
	}
	if w.metalEnabled && w.metalRenderer != nil {
		return true
	}
	// Clean up any half-created state before rebuilding.
	if w.metalRenderer != nil || w.metalLayer != 0 || w.metalView != 0 {
		w.shutdownMetal()
	}
	mr, err := newMetalRenderer()
	if err != nil || mr == nil {
		return false
	}
	ensureMetalLayerViewClass()
	layer := id(0)
	mv := id(0)
	withPool(func() {
		layer = send(send(class("CAMetalLayer"), "alloc"), "init")
		if layer == 0 {
			return
		}
		send(layer, "setDevice:", uintptr(mr.dev))
		send(layer, "setPixelFormat:", mtlPixelFormatBGRA8Unorm)
		send(layer, "setFramebufferOnly:", 0)
		bounds := msgRect(w.view, sel("bounds"))
		scale := 1.0
		if win := send(w.view, "window"); win != 0 {
			scale = msgSendFloat(win, sel("backingScaleFactor"))
		}
		mtlFnSetDrawableSz(uintptr(layer), uintptr(sel("setDrawableSize:")),
			mtlDrawableSize{W: bounds.Size.Width * scale, H: bounds.Size.Height * scale})

		mv = msgInitRect(send(class("KiteMetalLayerView"), "alloc"), sel("initWithFrame:"), bounds)
		if mv == 0 {
			return
		}
		send(mv, "setWantsLayer:", 1)
		send(mv, "setLayer:", uintptr(layer))
		send(mv, "setAutoresizingMask:", 18) // NSViewWidthSizable(2) | NSViewHeightSizable(16)
		send(mv, "setHidden:", 1)            // stays hidden until first successful Metal present
		send(w.view, "addSubview:", uintptr(mv))
	})
	if layer == 0 || mv == 0 {
		releaseMetalObj(layer)
		if mv != 0 {
			releaseMetalObj(mv)
		}
		mr.close()
		return false
	}
	w.metalRenderer = mr
	w.metalLayer = layer
	w.metalView = mv
	w.metalEnabled = true
	w.Invalidate()
	return true
}

// IsMetalRendererEnabled reports whether Metal GPU rendering is currently opted in.
func (w *Window) IsMetalRendererEnabled() bool {
	return w != nil && w.metalEnabled && w.metalRenderer != nil
}

// MetalFrameCommits returns total GPU command buffers committed by the window's
// Metal renderer (0 before first Metal frame; useful for idle-commit checks).
func (w *Window) MetalFrameCommits() uint64 {
	if w == nil || w.metalRenderer == nil {
		return 0
	}
	return w.metalRenderer.commitsTotal
}

// TryPaintSceneMetal renders scene into the window's CAMetalLayer drawable and
// schedules asynchronous GPU present. It returns false (without presenting) when
// Metal is disabled, window hidden/miniaturized, drawable unavailable, or the
// scene needs CoreGraphics fallback.
func (w *Window) TryPaintSceneMetal(viewW, viewH, scale float64, scene ui.Scene) bool {
	if w == nil || !w.metalEnabled || w.metalRenderer == nil || w.metalLayer == 0 ||
		w.closed.Load() || w.ns == 0 || viewW <= 0 || viewH <= 0 || scale <= 0 {
		return false
	}
	if !sendBool(w.ns, "isVisible") || sendBool(w.ns, "isMiniaturized") {
		return false
	}
	mr := w.metalRenderer
	presented := false
	withPool(func() {
		mtlFnSetDrawableSz(uintptr(w.metalLayer), uintptr(sel("setDrawableSize:")),
			mtlDrawableSize{W: viewW * scale, H: viewH * scale})
		drawable := send(w.metalLayer, "nextDrawable")
		if drawable == 0 {
			return
		}
		tex := send(drawable, "texture")
		if tex == 0 {
			return
		}
		st, err := mr.renderToTexture(viewW, viewH, scale, tex, scene, drawable, false, nil)
		if err != nil || st.Commits == 0 {
			if w.metalView != 0 {
				send(w.metalView, "setHidden:", 1)
			}
			return
		}
		if w.metalView != 0 {
			send(w.metalView, "setHidden:", 0)
		}
		presented = true
	})
	return presented
}

// shutdownMetal is idempotent and must be called on the main thread.
func (w *Window) shutdownMetal() {
	if w == nil {
		return
	}
	w.metalEnabled = false
	if w.metalRenderer != nil {
		w.metalRenderer.close()
		w.metalRenderer = nil
	}
	if w.metalView != 0 {
		send(w.metalView, "removeFromSuperview")
		releaseOnMainThread(w.metalView)
		w.metalView = 0
	}
	if w.metalLayer != 0 {
		releaseMetalObj(w.metalLayer)
		w.metalLayer = 0
	}
}
