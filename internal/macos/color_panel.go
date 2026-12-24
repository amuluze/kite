//go:build darwin && !ios

package macos

import (
	"errors"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

var (
	colorPanelOnce     sync.Once
	msgGetColorRGBA    func(obj id, s objc.SEL, r, g, b, a *float64)
	colorPanelCbMu     sync.Mutex
	colorPanelCallback func(ui.Color)
	colorPanelOwnerWin *Window
)

func loadColorPanelMsgs() {
	colorPanelOnce.Do(func() {
		load()
		purego.RegisterFunc(&msgGetColorRGBA, msgSendAddr)
	})
}

func nsColorToUI(c id) ui.Color {
	if c == 0 {
		return ui.ColorClear
	}
	loadColorPanelMsgs()
	// Convert to device/generic RGB color space before reading components.
	cs := send(class("NSColorSpace"), "genericRGBColorSpace")
	if cs == 0 {
		cs = send(class("NSColorSpace"), "deviceRGBColorSpace")
	}
	rgb := c
	if cs != 0 {
		if conv := send(c, "colorUsingColorSpace:", uintptr(cs)); conv != 0 {
			rgb = conv
		}
	}
	var r, g, b, a float64
	msgGetColorRGBA(rgb, sel("getRed:green:blue:alpha:"), &r, &g, &b, &a)
	clamp01 := func(v float64) float64 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	}
	return ui.Color{R: clamp01(r), G: clamp01(g), B: clamp01(b), A: clamp01(a)}
}

// PickColor opens the system shared NSColorPanel (non-blocking) and invokes
// onChange with RGBA colors as the user picks colors. onChange must be non-nil.
// Call on the main thread.
func (w *Window) PickColor(initial ui.Color, onChange func(ui.Color)) error {
	if w == nil || w.closed.Load() || w.ns == 0 || w.app == nil {
		return errors.New("kite: window is closed")
	}
	if !isMainThread() {
		return errors.New("kite: PickColor must be called on the main thread")
	}
	if onChange == nil {
		return errors.New("kite: PickColor requires a non-nil onChange callback")
	}
	loadColorPanelMsgs()
	panel := send(class("NSColorPanel"), "sharedColorPanel")
	if panel == 0 {
		return errors.New("kite: NSColorPanel.sharedColorPanel unavailable")
	}
	colorPanelCbMu.Lock()
	colorPanelCallback = onChange
	colorPanelOwnerWin = w
	colorPanelCbMu.Unlock()
	send(panel, "setTarget:", uintptr(w.app.delegate))
	send(panel, "setAction:", uintptr(sel("kiteColorPanelChanged:")))
	send(panel, "setContinuous:", 1)
	send(panel, "setShowsAlpha:", 1)
	msgSetColor(panel, sel("setColor:"), nsColor(initial))
	send(panel, "orderFront:", 0)
	return nil
}

// ClearColorPanelCallback clears any registered PickColor callback (used on
// window close so callbacks never target closed windows/engines).
func ClearColorPanelCallback(w *Window) {
	colorPanelCbMu.Lock()
	if colorPanelOwnerWin == w {
		colorPanelCallback = nil
		colorPanelOwnerWin = nil
	}
	colorPanelCbMu.Unlock()
}

func dispatchColorPanelChanged(sender id) {
	colorPanelCbMu.Lock()
	fn := colorPanelCallback
	colorPanelCbMu.Unlock()
	if fn != nil {
		c := nsColorToUI(send(sender, "color"))
		fn(c)
	}
}
