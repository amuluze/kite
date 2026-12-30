//go:build darwin && !ios

package macos

import (
	"errors"
	"math"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const (
	nsWindowStyleFullScreen = 1 << 14
	// kCGNormalWindowLevelKey=4, kCGFloatingWindowLevelKey=5 in CGWindowLevel.h.
	cgNormalWindowLevelKey   = 4
	cgFloatingWindowLevelKey = 5
)

var (
	windowShellMsgOnce  sync.Once
	msgSetFramePoint    func(obj id, sel_ objc.SEL, p NSPoint)
	msgSetFrameRectD    func(obj id, sel_ objc.SEL, r NSRect, display bool)
	msgSetFloatValue    func(obj id, sel_ objc.SEL, v float64)
	cgWindowLevelForKey func(key int32) int32
)

func loadWindowShellMsgs() {
	windowShellMsgOnce.Do(func() {
		load()
		purego.RegisterFunc(&msgSetFramePoint, msgSendAddr)
		purego.RegisterFunc(&msgSetFrameRectD, msgSendAddr)
		purego.RegisterFunc(&msgSetFloatValue, msgSendAddr)
		purego.RegisterLibFunc(&cgWindowLevelForKey, libCG, "CGWindowLevelForKey")
	})
}

func primaryScreenHeightNS() float64 {
	screens := send(class("NSScreen"), "screens")
	if screens == 0 || sendInt(screens, "count") == 0 {
		return 900
	}
	sc := send(screens, "objectAtIndex:", 0)
	fr := msgRect(sc, sel("frame"))
	if fr.Size.Height > 0 {
		return fr.Size.Height
	}
	return 900
}

// VisibleScreenFrames returns NSScreen.screens visibleFrame rects in Cocoa
// bottom-left screen coordinates.
func (w *Window) VisibleScreenFrames() []NSRect {
	screens := send(class("NSScreen"), "screens")
	if screens == 0 {
		return nil
	}
	n := sendInt(screens, "count")
	out := make([]NSRect, 0, n)
	for i := 0; i < n; i++ {
		sc := send(screens, "objectAtIndex:", uintptr(i))
		if sc == 0 {
			continue
		}
		out = append(out, msgRect(sc, sel("visibleFrame")))
	}
	return out
}

// NativeHandle returns the underlying NSWindow pointer as uintptr for native
// interop (0 when closed or nil).
func (w *Window) NativeHandle() uintptr {
	if w == nil || w.closed.Load() {
		return 0
	}
	return uintptr(w.ns)
}

// FrameScreen returns NSWindow's outer frame in Cocoa screen coordinates.
func (w *Window) FrameScreen() NSRect {
	loadWindowShellMsgs()
	if w == nil || w.closed.Load() || w.ns == 0 {
		return NSRect{}
	}
	return msgRect(w.ns, sel("frame"))
}

// SetFrameScreen sets NSWindow's outer frame in Cocoa screen coordinates.
func (w *Window) SetFrameScreen(r NSRect) error {
	loadWindowShellMsgs()
	if w == nil || w.closed.Load() || w.ns == 0 {
		return errors.New("kite: window is closed")
	}
	if !isMainThread() {
		return errors.New("kite: SetFrameScreen must be called on the main thread")
	}
	msgSetFrameRectD(w.ns, sel("setFrame:display:"), r, true)
	w.Invalidate()
	return nil
}

// Position returns the window frame's top-left corner in primary-screen
// top-left coordinates (points).
func (w *Window) Position() (float64, float64) {
	fr := w.FrameScreen()
	ph := primaryScreenHeightNS()
	return fr.Origin.X, ph - fr.Origin.Y - fr.Size.Height
}

// SetPosition moves the window frame's top-left corner to (x, y) in
// primary-screen top-left coordinates.
func (w *Window) SetPosition(x, y float64) error {
	loadWindowShellMsgs()
	if w == nil || w.closed.Load() || w.ns == 0 {
		return errors.New("kite: window is closed")
	}
	if !isMainThread() {
		return errors.New("kite: SetPosition must be called on the main thread")
	}
	fr := msgRect(w.ns, sel("frame"))
	cy := primaryScreenHeightNS() - y - fr.Size.Height
	msgSetFramePoint(w.ns, sel("setFrameOrigin:"), NSPoint{X: x, Y: cy})
	w.Invalidate()
	return nil
}

// ContentSize returns the window's content size in points.
func (w *Window) ContentSize() (float64, float64) {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return 0, 0
	}
	v := send(w.ns, "contentView")
	if v == 0 {
		return 0, 0
	}
	b := msgRect(v, sel("bounds"))
	return b.Size.Width, b.Size.Height
}

// Center centers the window on its screen.
func (w *Window) Center() {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return
	}
	send(w.ns, "center")
}

// Minimize miniaturizes the window.
func (w *Window) Minimize() {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return
	}
	send(w.ns, "miniaturize:", 0)
}

// Zoom toggles the window zoom state.
func (w *Window) Zoom() {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return
	}
	send(w.ns, "zoom:", 0)
}

// IsFullscreen reports NSWindowStyleMaskFullScreen in styleMask.
func (w *Window) IsFullscreen() bool {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return false
	}
	return isFullscreenStyleMask(sendInt(w.ns, "styleMask"))
}

func isFullscreenStyleMask(mask int) bool {
	return mask&nsWindowStyleFullScreen != 0
}

// SetFullscreen requests entering or leaving native macOS full screen.
func (w *Window) SetFullscreen(full bool) error {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return errors.New("kite: window is closed")
	}
	if !isMainThread() {
		return errors.New("kite: SetFullscreen must be called on the main thread")
	}
	if w.IsFullscreen() != full {
		send(w.ns, "toggleFullScreen:", 0)
	}
	return nil
}

func normalWindowLevelNS() int32 {
	loadWindowShellMsgs()
	return cgWindowLevelForKey(cgNormalWindowLevelKey)
}

func floatingWindowLevelNS() int32 {
	loadWindowShellMsgs()
	return cgWindowLevelForKey(cgFloatingWindowLevelKey)
}

// SetAlwaysOnTop sets the window's level to floating (always on top) or normal.
func (w *Window) SetAlwaysOnTop(on bool) error {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return errors.New("kite: window is closed")
	}
	lvl := normalWindowLevelNS()
	if on {
		lvl = floatingWindowLevelNS()
	}
	send(w.ns, "setLevel:", uintptr(lvl))
	return nil
}

// IsAlwaysOnTop reports whether the window level is above normal level.
func (w *Window) IsAlwaysOnTop() bool {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return false
	}
	return sendInt(w.ns, "level") > int(normalWindowLevelNS())
}

// SetOpacity sets NSWindow alphaValue clamped to [0, 1].
func (w *Window) SetOpacity(alpha float64) error {
	loadWindowShellMsgs()
	if w == nil || w.closed.Load() || w.ns == 0 {
		return errors.New("kite: window is closed")
	}
	if math.IsNaN(alpha) || alpha < 0 {
		alpha = 0
	} else if alpha > 1 {
		alpha = 1
	}
	msgSetFloatValue(w.ns, sel("setAlphaValue:"), alpha)
	return nil
}

// Opacity returns the window's NSWindow alphaValue.
func (w *Window) Opacity() float64 {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return 1
	}
	return msgSendFloat(w.ns, sel("alphaValue"))
}

// Show orders the window front without activating the application.
func (w *Window) Show() {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return
	}
	send(w.ns, "orderFront:", 0)
	if w.state != nil && w.state.needsPaintOnShow {
		w.state.needsPaintOnShow = false
		send(w.view, "setNeedsDisplay:", 1)
	}
	w.syncDisplayClockRun()
}

// Hide hides the window (orderOut, does not close or release it).
func (w *Window) Hide() {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return
	}
	send(w.ns, "orderOut:", 0)
	w.syncDisplayClockRun()
}

// Focus makes the window key and front and focuses its content view.
func (w *Window) Focus() {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return
	}
	send(w.ns, "makeKeyAndOrderFront:", 0)
	if w.view != 0 {
		send(w.ns, "makeFirstResponder:", uintptr(w.view))
	}
}
