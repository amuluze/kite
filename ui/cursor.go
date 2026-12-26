package ui

// CursorKind identifies a platform pointer cursor shape.
type CursorKind uint8

const (
	// CursorArrow is the standard arrow pointer (default).
	CursorArrow CursorKind = iota
	// CursorIBeam is the text-editing I-beam cursor.
	CursorIBeam
	// CursorPointingHand is the pointing-hand cursor for inline hyperlinks.
	CursorPointingHand
	// CursorResizeLeftRight is the horizontal column/pane resize cursor.
	CursorResizeLeftRight
	// CursorResizeUpDown is the vertical row/pane resize cursor.
	CursorResizeUpDown
)

// CursorKindAt returns the pointer cursor to display at view point (x, y).
// Enabled TextInput and TextArea nodes use IBeam (and an active text-selection
// drag keeps IBeam), clickable RichText link runs use PointingHand, and all
// other points (including disabled inputs and non-link text) use Arrow.
func (e *Engine) CursorKindAt(x, y float64) CursorKind {
	if e == nil || e.closed.Load() {
		return CursorArrow
	}
	e.ensureLayout()
	if e.dragText != nil && !e.dragText.detached && !e.dragText.effectiveDisabled() {
		return CursorIBeam
	}
	if e.pointerCapture != nil && !e.pointerCapture.detached && e.pointerCapture.inter != nil && e.pointerCapture.inter.cursorSet {
		return e.pointerCapture.inter.cursorKind
	}
	n := e.hitTest(x, y)
	if n == nil || n.effectiveDisabled() {
		return CursorArrow
	}
	if n.inter != nil && n.inter.cursorSet {
		return n.inter.cursorKind
	}
	switch n.kind {
	case kindTextInput, kindTextArea:
		return CursorIBeam
	case kindText, kindWrap:
		if n.textSelectable {
			return CursorIBeam
		}
	case kindRichText:
		if e.richLinkSpanAtPoint(n, x, y) >= 0 {
			return CursorPointingHand
		}
		if n.textSelectable {
			return CursorIBeam
		}
	}
	return CursorArrow
}
