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
	n := e.hitTest(x, y)
	if n == nil || n.effectiveDisabled() {
		return CursorArrow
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
	}
	return CursorArrow
}
