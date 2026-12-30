package ui

import "math"

// IMENotFound is returned by CharacterIndexForPoint when the point is not on a
// focused text widget (matches macOS NSNotFound = NSIntegerMax on 64-bit).
const IMENotFound uint = math.MaxInt64

// FocusedIMEText returns the string an input method should index into: the
// focused text widget's composed text (including active preedit, masked with
// bullets for password fields) or its plain text when no preedit is active.
func (e *Engine) FocusedIMEText() (string, bool) {
	if e == nil {
		return "", false
	}
	if s, _, found := e.focusedIMESurface(); found {
		comp, _ := composedSurfaceText(s.IMESurfaceState())
		return comp, true
	}
	n := e.focused
	if n == nil || (n.kind != kindTextInput && n.kind != kindTextArea) || n.effectiveDisabled() {
		return "", false
	}
	display, _, _, _ := e.textInputDisplay(n)
	return display, true
}

// CharacterIndexForPoint maps a view point (top-left origin, points) to a
// UTF-16 code unit index in FocusedIMEText, or IMENotFound when no text widget
// is focused or (x, y) lies outside the widget bounds.
func (e *Engine) CharacterIndexForPoint(x, y float64) uint {
	if e == nil {
		return IMENotFound
	}
	e.ensureLayout()
	n := e.focused
	if n == nil || (n.kind != kindTextInput && n.kind != kindTextArea) || n.effectiveDisabled() {
		return IMENotFound
	}
	x, y = e.viewPointToLocal(n, x, y)
	if !n.abs.Contains(x, y) {
		return IMENotFound
	}
	cr := n.contentRect()
	display, _, _, _ := e.textInputDisplay(n)
	runes := []rune(display)
	if len(runes) == 0 {
		return 0
	}

	var runeIdx int
	if n.kind == kindTextInput {
		runeIdx = e.textIndexAtXMode(runes, x-cr.X+n.scrollX, n.st.FontSize, n.st.FontWeight, n.st.Monospace)
	} else {
		lines := e.textAreaVisualLines(n, display)
		lineH, _ := e.multiLineHeight(n)
		li := 0
		if lineH > 0 {
			li = int(math.Floor((y - cr.Y + n.scrollY) / lineH))
		}
		if li < 0 {
			li = 0
		}
		if li >= len(lines) {
			li = len(lines) - 1
		}
		vl := lines[li]
		baseX := cr.X - n.scrollX + textAreaLineBaseOffset(cr.W, e.measureNodeText(n, vl.text).Width, n.st.TextAlign)
		col := e.textIndexAtXMode([]rune(vl.text), x-baseX, n.st.FontSize, n.st.FontWeight, n.st.Monospace)
		runeIdx = vl.startRune + col
		runeIdx = snapGraphemeBoundaryDown(runes, runeIdx)
	}
	runeIdx = max(0, min(runeIdx, len(runes)))
	return uint(UTF16IndexFromRuneIndex(display, runeIdx))
}
