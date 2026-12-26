//go:build darwin && !ios

package macos

import (
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

type viewState struct {
	callbacks        Callbacks
	window           *Window
	axArr            id
	axElems          []id
	axPool           map[axElemKey]id
	axLastFocused    *ui.Node
	axSyncing        bool
	axCacheValid     bool
	needsPaintOnShow bool
}

var viewStates sync.Map // map[uintptr]*viewState keyed by the view's objc.ID

func lookupView(self id) *viewState {
	if v, ok := viewStates.Load(uintptr(self)); ok {
		return v.(*viewState)
	}
	return nil
}

// scrollWheelLineHeight approximates one wheel notch in points for
// non-precise scroll devices, whose scrollingDeltaY is reported in lines.
const scrollWheelLineHeight = 32

// normalizeScrollDelta maps AppKit's positive-up delta to the engine's
// positive-toward-later-content convention and converts line deltas to points.
func normalizeScrollDelta(dy float64, precise bool) float64 {
	if !precise {
		dy *= scrollWheelLineHeight
	}
	return -dy
}

// textString converts an AppKit text callback argument. IMEs may pass either
// NSString or NSAttributedString for insertText/setMarkedText.
func textString(obj id) string {
	if obj == 0 {
		return ""
	}
	if sendBool(obj, "isKindOfClass:", uintptr(class("NSString"))) {
		return goString(obj)
	}
	if sendBool(obj, "isKindOfClass:", uintptr(class("NSAttributedString"))) {
		return goString(send(obj, "string"))
	}
	return ""
}

func registerViewClass() {
	registerClass("KiteView", "NSView", []string{"NSTextInputClient", "NSDraggingDestination", "NSAccessibility"}, []objc.MethodDef{
		method("isAccessibilityElement", func(self id, _ objc.SEL) bool { return true }),
		method("accessibilityRole", func(self id, _ objc.SEL) id { return viewAXRole(self) }),
		method("accessibilityChildren", func(self id, _ objc.SEL) id { return viewAXChildren(self) }),
		method("accessibilityFocusedUIElement", func(self id, _ objc.SEL) id { return viewAXFocusedElement(self) }),
		method("accessibilityHitTest:", func(self id, _ objc.SEL, p NSPoint) id { return axHitTestElement(self, p) }),
		method("draggingEntered:", func(self id, _ objc.SEL, sender id) uintptr { return nativeFilesDragMove(self, sender) }),
		method("draggingUpdated:", func(self id, _ objc.SEL, sender id) uintptr { return nativeFilesDragMove(self, sender) }),
		method("draggingExited:", func(self id, _ objc.SEL, sender id) { nativeFilesDragExit(self, sender) }),
		method("performDragOperation:", func(self id, _ objc.SEL, sender id) bool { return nativePerformFileDrop(self, sender) }),
		method("acceptsFirstResponder", func(self id, _ objc.SEL) bool { return true }),
		method("acceptsFirstMouse:", func(self id, _ objc.SEL, ev id) bool { return true }),
		method("becomeFirstResponder", func(self id, _ objc.SEL) bool { return true }),
		method("resignFirstResponder", func(self id, _ objc.SEL) bool {
			if st := lookupView(self); st != nil && st.callbacks.OnFocusLoss != nil {
				st.callbacks.OnFocusLoss()
			}
			return true
		}),
		method("viewDidChangeEffectiveAppearance", func(self id, _ objc.SEL) {
			if st := lookupView(self); st != nil && st.callbacks.OnAppearanceChange != nil {
				st.callbacks.OnAppearanceChange(darkAppearance(self))
			}
		}),
		// Called on the main thread by Invalidate when the caller is elsewhere.
		method("kiteInvalidate:", func(self id, _ objc.SEL, arg id) {
			if st := lookupView(self); st != nil {
				// Clear the coalescing flag before OnWake so Invalidates arriving
				// during OnWake enqueue a fresh wakeup instead of being lost.
				if st.window != nil {
					st.window.invalidatePending.Store(false)
				}
				if st.callbacks.OnWake != nil {
					st.callbacks.OnWake()
				}
				refreshViewAXInvalidated(st, self)
				if st.window != nil {
					requestViewRedraw(st.window)
				} else {
					send(self, "setNeedsDisplay:", 1)
				}
			}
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
			refreshViewAXInvalidated(st, self)
			st.callbacks.OnPaint(uintptr(ctx), bounds.Size.Width, bounds.Size.Height, scale)
		}),
		method("mouseDown:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			if st == nil {
				return
			}
			if st.window != nil {
				st.window.rememberMouseEvent(ev)
			}
			x, y := eventPoint(self, ev)
			mods := modifiersFromFlags(msgUint(ev, sel("modifierFlags")))
			if mods&ui.ModCtrl != 0 {
				if st.callbacks.OnRightMouseDown != nil {
					st.callbacks.OnRightMouseDown(x, y, uintptr(ev))
				}
				return
			}
			viewHandleMouseDown(st, self, x, y, sendInt(ev, "clickCount"), mods, st.window)
		}),
		method("rightMouseDown:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			if st == nil || st.callbacks.OnRightMouseDown == nil {
				return
			}
			x, y := eventPoint(self, ev)
			st.callbacks.OnRightMouseDown(x, y, uintptr(ev))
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
			if st == nil {
				return
			}
			x, y := eventPoint(self, ev)
			if st.callbacks.OnMouseMove != nil {
				st.callbacks.OnMouseMove(x, y)
			}
			if st.callbacks.OnCursorKind != nil {
				applyCursor(st.callbacks.OnCursorKind(x, y))
			}
		}),
		method("mouseMoved:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			if st == nil {
				return
			}
			x, y := eventPoint(self, ev)
			if st.callbacks.OnMouseMove != nil {
				st.callbacks.OnMouseMove(x, y)
			}
			if st.callbacks.OnCursorKind != nil {
				applyCursor(st.callbacks.OnCursorKind(x, y))
			}
		}),
		method("mouseExited:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			if st != nil && st.callbacks.OnMouseLeave != nil {
				st.callbacks.OnMouseLeave()
			}
			applyCursor(ui.CursorArrow)
		}),
		method("scrollWheel:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			if st == nil || (st.callbacks.OnScroll == nil && st.callbacks.OnScrollPhase == nil) {
				return
			}
			x, y := eventPoint(self, ev)
			precise := sendBool(ev, "hasPreciseScrollingDeltas")
			dx := msgSendFloat(ev, sel("scrollingDeltaX"))
			dy := msgSendFloat(ev, sel("scrollingDeltaY"))
			viewHandleScroll(st, x, y, dx, dy, precise, uint(msgUint(ev, sel("momentumPhase"))))
		}),
		method("magnifyWithEvent:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			if st == nil || st.callbacks.OnMagnify == nil || ev == 0 {
				return
			}
			x, y := eventPoint(self, ev)
			viewHandleMagnify(st, x, y, msgSendFloat(ev, sel("magnification")))
		}),
		method("swipeWithEvent:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			// Do not hijack swipes when no callback is registered; leave scroll events untouched.
			if st == nil || st.callbacks.OnSwipe == nil || ev == 0 {
				return
			}
			viewHandleSwipe(st, msgSendFloat(ev, sel("deltaX")), msgSendFloat(ev, sel("deltaY")))
		}),
		// NSDraggingSource methods for file drag-out via StartFileDrag.
		method("draggingSession:sourceOperationMaskForDraggingContext:", func(self id, _ objc.SEL, session id, context int) uint {
			return nsDragOperationCopy
		}),
		method("draggingSession:endedAtPoint:operation:", func(self id, _ objc.SEL, session id, endPoint NSPoint, operation uint) {
		}),
		method("flagsChanged:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			if st == nil || st.callbacks.OnModifiers == nil || ev == 0 {
				return
			}
			st.callbacks.OnModifiers(modifiersFromFlags(msgUint(ev, sel("modifierFlags"))))
		}),
		method("keyDown:", func(self id, _ objc.SEL, ev id) {
			st := lookupView(self)
			if st == nil || st.callbacks.OnKey == nil {
				return
			}
			code := msgUShort(ev, sel("keyCode"))
			chars := goString(send(ev, "characters"))
			repeat := sendBool(ev, "isARepeat")
			mods := modifiersFromFlags(msgUint(ev, sel("modifierFlags")))
			// Cmd+Q is handled by the standard main-menu Quit item (terminate:),
			// not hardcoded here; without a menu item Cmd+Q reaches OnKey normally.
			key := keyName(code)
			ke := keyEvent(code, chars, mods, repeat)
			if mods&ui.ModCmd != 0 {
				st.callbacks.OnKey(ke)
				return
			}
			textFocus := false
			marked := ""
			if st.callbacks.OnTextState != nil {
				_, _, _, marked, textFocus = st.callbacks.OnTextState()
			}
			if textFocus && mods&ui.ModCtrl != 0 {
				st.callbacks.OnKey(ke)
				return
			}
			if textFocus && (marked != "" || (key == "" && printableText(chars))) {
				arr := send(class("NSArray"), "arrayWithObject:", uintptr(ev))
				send(self, "interpretKeyEvents:", uintptr(arr))
				return
			}
			st.callbacks.OnKey(ke)
		}),

		// NSTextInputClient: input methods read and edit the focused text widget.
		method("hasMarkedText", func(self id, _ objc.SEL) bool {
			st := lookupView(self)
			if st == nil || st.callbacks.OnTextState == nil {
				return false
			}
			_, _, _, marked, ok := st.callbacks.OnTextState()
			return ok && marked != ""
		}),
		method("markedRange", func(self id, _ objc.SEL) NSRange {
			st := lookupView(self)
			if st == nil || st.callbacks.OnIMERanges == nil {
				return NSRange{Location: nsNotFound}
			}
			marked, _, ok := st.callbacks.OnIMERanges()
			if !ok || marked.Location == ui.TextRangeNotFound {
				return NSRange{Location: nsNotFound}
			}
			return NSRange{Location: uint(marked.Location), Length: uint(marked.Length)}
		}),
		method("selectedRange", func(self id, _ objc.SEL) NSRange {
			st := lookupView(self)
			if st == nil || st.callbacks.OnIMERanges == nil {
				return NSRange{Location: nsNotFound}
			}
			_, selected, ok := st.callbacks.OnIMERanges()
			if !ok || selected.Location == ui.TextRangeNotFound {
				return NSRange{Location: nsNotFound}
			}
			return NSRange{Location: uint(selected.Location), Length: uint(selected.Length)}
		}),
		method("setMarkedText:selectedRange:replacementRange:", func(self id, _ objc.SEL, text id, selected, replacement NSRange) {
			if st := lookupView(self); st != nil && st.callbacks.OnSetMarkedText != nil {
				st.callbacks.OnSetMarkedText(textString(text), toUITextRange(selected), toUITextRange(replacement))
			}
		}),
		method("unmarkText", func(self id, _ objc.SEL) {
			if st := lookupView(self); st != nil && st.callbacks.OnUnmarkText != nil {
				st.callbacks.OnUnmarkText()
			}
		}),
		method("insertText:replacementRange:", func(self id, _ objc.SEL, text id, replacement NSRange) {
			if st := lookupView(self); st != nil && st.callbacks.OnInsertText != nil {
				st.callbacks.OnInsertText(textString(text), toUITextRange(replacement))
			}
		}),
		method("validAttributesForMarkedText", func(self id, _ objc.SEL) id {
			return send(class("NSArray"), "array")
		}),
		method("attributedSubstringForProposedRange:actualRange:", func(self id, _ objc.SEL, r NSRange, actual *NSRange) id {
			st := lookupView(self)
			if st == nil || st.callbacks.OnTextState == nil {
				return 0
			}
			var text string
			if st.callbacks.OnIMEText != nil {
				var ok bool
				text, ok = st.callbacks.OnIMEText()
				if !ok {
					return 0
				}
			} else {
				var ok bool
				text, _, _, _, ok = st.callbacks.OnTextState()
				if !ok {
					return 0
				}
			}
			runes := []rune(text)
			start := runeAtUTF16(runes, r.Location)
			end := runeAtUTF16(runes, r.Location+r.Length)
			if start > end {
				start, end = end, start
			}
			sub := string(runes[start:end])
			if actual != nil {
				*actual = NSRange{Location: utf16Prefix(runes, start), Length: utf16Units([]rune(sub))}
			}
			str := nsString(sub)
			attr := send(send(class("NSAttributedString"), "alloc"), "initWithString:", uintptr(str))
			release(str)
			return send(attr, "autorelease")
		}),
		method("characterIndexForPoint:", func(self id, _ objc.SEL, p NSPoint) uint {
			st := lookupView(self)
			if st == nil || st.callbacks.OnCharIndexForPoint == nil {
				return nsNotFound
			}
			vp := msgConvertPoint(self, sel("convertPoint:fromView:"), p, 0)
			idx := st.callbacks.OnCharIndexForPoint(vp.X, vp.Y)
			if idx == ui.IMENotFound {
				return nsNotFound
			}
			return idx
		}),
		method("firstRectForCharacterRange:actualRange:", func(self id, _ objc.SEL, r NSRange, actual *NSRange) cgRect {
			st := lookupView(self)
			if st == nil || st.callbacks.OnCaretRect == nil {
				return cgRect{}
			}
			x, y, w, h, ok := st.callbacks.OnCaretRect()
			if !ok {
				return cgRect{}
			}
			if actual != nil {
				*actual = r
			}
			bounds := msgRect(self, sel("bounds"))
			rect := NSRect{
				Origin: NSPoint{X: x, Y: bounds.Size.Height - (y + h)},
				Size:   NSSize{Width: max(w, 1), Height: max(h, 1)},
			}
			inWindow := msgConvertRectToView(self, sel("convertRect:toView:"), rect, 0)
			win := send(self, "window")
			if win == 0 {
				return cgRect{X: x, Y: y, W: w, H: h}
			}
			screen := msgConvertRectToScreen(win, sel("convertRectToScreen:"), inWindow)
			return cgRect{X: screen.Origin.X, Y: screen.Origin.Y, W: screen.Size.Width, H: screen.Size.Height}
		}),
		method("doCommandBySelector:", func(self id, _ objc.SEL, cmd objc.SEL) {
			st := lookupView(self)
			if st == nil || st.callbacks.OnKey == nil {
				return
			}
			if ev, ok := keyEventForSelector(cmd); ok {
				st.callbacks.OnKey(ev)
			}
		}),
		// Standard AppKit responder-chain editing selectors: when a menu item
		// or NSEditMenuInteraction targets these selectors on KiteView, route to
		// the engine's built-in MenuAction editing handler.
		method("undo:", func(self id, _ objc.SEL, sender id) {
			dispatchViewEditSelector(self, ui.MenuActionUndo)
		}),
		method("redo:", func(self id, _ objc.SEL, sender id) {
			dispatchViewEditSelector(self, ui.MenuActionRedo)
		}),
		method("cut:", func(self id, _ objc.SEL, sender id) {
			dispatchViewEditSelector(self, ui.MenuActionCut)
		}),
		method("copy:", func(self id, _ objc.SEL, sender id) {
			dispatchViewEditSelector(self, ui.MenuActionCopy)
		}),
		method("paste:", func(self id, _ objc.SEL, sender id) {
			dispatchViewEditSelector(self, ui.MenuActionPaste)
		}),
		method("selectAll:", func(self id, _ objc.SEL, sender id) {
			dispatchViewEditSelector(self, ui.MenuActionSelectAll)
		}),
	})
}

func dispatchViewEditSelector(self id, action ui.MenuAction) {
	st := lookupView(self)
	if st != nil && st.callbacks.OnMenuAction != nil {
		st.callbacks.OnMenuAction(action)
	}
}

func keyEvent(code uint16, chars string, mods ui.Modifiers, repeat bool) ui.KeyEvent {
	key := keyName(code)
	ke := ui.KeyEvent{Key: key, Mods: mods, Repeat: repeat}
	if key == "" && printableText(chars) {
		ke.Text = chars
	} else if key == "" && mods&ui.ModCtrl != 0 && mods&ui.ModCmd == 0 {
		// Control combinations arrive as control bytes; recover the letter for
		// shortcuts such as Ctrl+A/C/V/X.
		switch code {
		case 0:
			ke.Text = "a"
		case 7:
			ke.Text = "x"
		case 8:
			ke.Text = "c"
		case 9:
			ke.Text = "v"
		case 6:
			ke.Text = "z"
		case 25:
			ke.Text = "y"
		}
	}
	return ke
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

func toUITextRange(r NSRange) ui.TextRange {
	if r.Location == nsNotFound {
		return ui.TextRange{Location: ui.TextRangeNotFound}
	}
	return ui.TextRange{Location: int(r.Location), Length: int(r.Length)}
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
	case 116:
		return "PageUp"
	case 119:
		return "End"
	case 121:
		return "PageDown"
	}
	return ""
}
