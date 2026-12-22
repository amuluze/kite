//go:build darwin && !ios

package macos

import (
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

type viewState struct {
	callbacks Callbacks
	window    *Window
}

var viewStates sync.Map // map[uintptr]*viewState keyed by the view's objc.ID

func lookupView(self id) *viewState {
	if v, ok := viewStates.Load(uintptr(self)); ok {
		return v.(*viewState)
	}
	return nil
}

func registerViewClass() {
	registerClass("KiteView", "NSView", nil, []objc.MethodDef{
		method("acceptsFirstResponder", func(self id, _ objc.SEL) bool { return true }),
		method("acceptsFirstMouse:", func(self id, _ objc.SEL, ev id) bool { return true }),
		method("becomeFirstResponder", func(self id, _ objc.SEL) bool { return true }),
		method("resignFirstResponder", func(self id, _ objc.SEL) bool { return true }),
		// Called on the main thread by Invalidate when the caller is elsewhere.
		method("kiteInvalidate:", func(self id, _ objc.SEL, arg id) {
			send(self, "setNeedsDisplay:", 1)
		}),
		method("drawRect:", func(self id, _ objc.SEL, dirty NSRect) {
			st := lookupView(self)
			if st == nil || st.callbacks.OnPaint == nil {
				return
			}
			bounds := msgRect(self, sel("bounds"))
			gc := send(class("NSGraphicsContext"), "currentContext")
			if gc == 0 {
				return
			}
			ctx := send(gc, "CGContext")
			if ctx == 0 {
				return
			}
			scale := 1.0
			if win := send(self, "window"); win != 0 {
				scale = msgSendFloat(win, sel("backingScaleFactor"))
			}
			st.callbacks.OnPaint(uintptr(ctx), bounds.Size.Width, bounds.Size.Height, scale)
		}),
		method("mouseDown:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			if st == nil {
				return
			}
			if win := send(self, "window"); win != 0 {
				send(win, "makeFirstResponder:", uintptr(self))
			}
			x, y := eventPoint(self, ev)
			if st.callbacks.OnMouseDown != nil {
				st.callbacks.OnMouseDown(x, y)
			}
		}),
		method("mouseUp:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			if st == nil || st.callbacks.OnMouseUp == nil {
				return
			}
			x, y := eventPoint(self, ev)
			st.callbacks.OnMouseUp(x, y)
		}),
		method("mouseDragged:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			if st == nil || st.callbacks.OnMouseMove == nil {
				return
			}
			x, y := eventPoint(self, ev)
			st.callbacks.OnMouseMove(x, y)
		}),
		method("mouseMoved:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			if st == nil || st.callbacks.OnMouseMove == nil {
				return
			}
			x, y := eventPoint(self, ev)
			st.callbacks.OnMouseMove(x, y)
		}),
		method("mouseExited:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			if st != nil && st.callbacks.OnMouseLeave != nil {
				st.callbacks.OnMouseLeave()
			}
		}),
		method("keyDown:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			if st == nil || st.callbacks.OnKey == nil {
				return
			}
			code := msgUShort(ev, sel("keyCode"))
			chars := goString(send(ev, "characters"))
			repeat := sendBool(ev, "isARepeat")
			flags := msgUint(ev, sel("modifierFlags"))
			mods := ui.Modifiers(0)
			if flags&(1<<17) != 0 { // Shift
				mods |= ui.ModShift
			}
			if flags&(1<<18) != 0 { // Control
				mods |= ui.ModCtrl
			}
			if flags&(1<<19) != 0 { // Option
				mods |= ui.ModAlt
			}
			if flags&(1<<20) != 0 { // Command
				mods |= ui.ModCmd
			}
			if mods&ui.ModCmd != 0 && (chars == "q" || chars == "Q") {
				if activeApp != nil {
					activeApp.Quit()
				}
				return
			}
			key := keyName(code)
			ke := ui.KeyEvent{Key: key, Mods: mods, Repeat: repeat}
			if key == "" && mods&(ui.ModCmd|ui.ModCtrl) == 0 && printableText(chars) {
				ke.Text = chars
			}
			st.callbacks.OnKey(ke)
		}),
	})
}

func eventPoint(self, ev id) (float64, float64) {
	p := msgPoint(ev, sel("locationInWindow"))
	q := msgConvertPoint(self, sel("convertPoint:fromView:"), p, 0)
	b := msgRect(self, sel("bounds"))
	return q.X, b.Size.Height - q.Y
}

// printableText reports whether s is text a field should receive. AppKit
// reports function keys and other special keys as private-use code points
// (U+F700-U+F8FF), which must not reach a text field.
func printableText(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f || (r >= 0xF700 && r <= 0xF8FF) {
			return false
		}
	}
	return true
}

func keyName(code uint16) string {
	switch code {
	case 51:
		return "Backspace"
	case 117:
		return "Delete"
	case 36, 76:
		return "Enter"
	case 48:
		return "Tab"
	case 53:
		return "Escape"
	case 123:
		return "Left"
	case 124:
		return "Right"
	case 125:
		return "Down"
	case 126:
		return "Up"
	case 115:
		return "Home"
	case 119:
		return "End"
	}
	return ""
}
