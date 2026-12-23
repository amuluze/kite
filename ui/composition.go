package ui

import "math"

// SetMarkedText starts or updates the IME preedit shown at the focused text
// widget. The preedit is not written to the bound signal until CommitText; an
// empty string cancels the preedit.
func (e *Engine) SetMarkedText(text string) {
	if e == nil || e.closed.Load() {
		return
	}
	n := e.focused
	if n == nil || (n.kind != kindTextInput && n.kind != kindTextArea) {
		return
	}
	n.marked = text
	if n.kind == kindTextArea {
		n.textRevealCaret = true
		e.markNodeLayout(n, true)
	} else {
		e.markNodeLayout(n, false)
	}
	e.invalidateNow()
}

// UnmarkText clears the IME preedit without changing the bound text.
func (e *Engine) UnmarkText() {
	if e == nil || e.closed.Load() {
		return
	}
	n := e.focused
	if n == nil || n.marked == "" {
		return
	}
	e.clearMarked(n)
	if n.kind == kindTextArea {
		n.textRevealCaret = true
		e.markNodeLayout(n, false)
	}
	e.invalidateNow()
}

// CommitText replaces the focused widget's selection with text, clears any IME
// preedit, and writes the new value to the bound signal.
func (e *Engine) CommitText(text string) {
	if e == nil || e.closed.Load() {
		return
	}
	n := e.focused
	if n == nil || (n.kind != kindTextInput && n.kind != kindTextArea) {
		return
	}
	if text == "" {
		e.clearMarked(n)
		e.invalidateNow()
		return
	}
	runes := []rune(n.text)
	before := n.textSnapshot()
	start, end := n.selectionBounds(len(runes))
	rs := []rune(text)
	next := make([]rune, 0, len(runes)-(end-start)+len(rs))
	next = append(next, runes[:start]...)
	next = append(next, rs...)
	next = append(next, runes[end:]...)
	n.caret = start + len(rs)
	n.selAnchor = n.caret
	e.clearMarked(n)
	if string(next) != before.text {
		n.pushTextUndo(before)
	}
	e.setTextValue(n, string(next))
	if n.kind == kindTextArea {
		n.textRevealCaret = true
	}
	e.markNodeLayout(n, false)
	e.invalidateNow()
}

// FocusedTextState reports the focused text widget's underlying text, caret
// and selection anchor in rune indices, plus the current IME preedit.
func (e *Engine) FocusedTextState() (text string, caret, anchor int, marked string, ok bool) {
	n := e.focused
	if n == nil || (n.kind != kindTextInput && n.kind != kindTextArea) {
		return "", 0, 0, "", false
	}
	runes := []rune(n.text)
	caret, anchor = n.caret, n.selAnchor
	if caret < 0 {
		caret = 0
	}
	if caret > len(runes) {
		caret = len(runes)
	}
	if anchor < 0 {
		anchor = 0
	}
	if anchor > len(runes) {
		anchor = len(runes)
	}
	return n.text, caret, anchor, n.marked, true
}

// composedText returns the display text with the current selection replaced by
// the IME preedit, plus the preedit's rune range in display text. Without a
// preedit it returns the underlying text and -1 ranges.
func (n *Node) composedText() (display string, start, end int) {
	if n == nil || n.marked == "" {
		return "", -1, -1
	}
	runes := []rune(n.text)
	a, b := n.selectionBounds(len(runes))
	mark := []rune(n.marked)
	out := make([]rune, 0, len(runes)-(b-a)+len(mark))
	out = append(out, runes[:a]...)
	out = append(out, mark...)
	out = append(out, runes[b:]...)
	return string(out), a, a + len(mark)
}

// FocusedCaretRect returns the caret rectangle in view points (top-left
// origin), for placing an IME candidate window. It returns false when no text
// widget is focused.
func (e *Engine) FocusedCaretRect() (Rect, bool) {
	n := e.focused
	if n == nil || (n.kind != kindTextInput && n.kind != kindTextArea) {
		return Rect{}, false
	}
	e.ensureLayout()
	cr := n.contentRect()
	if n.kind == kindTextInput {
		display, caret, _, _ := e.textInputDisplay(n)
		runes := []rune(display)
		if caret < 0 {
			caret = 0
		} else if caret > len(runes) {
			caret = len(runes)
		}
		x := cr.X - n.scrollX + e.measureText(runePrefix(display, caret), n.st.FontSize, n.st.FontWeight).Width
		return Rect{X: x, Y: cr.Y, W: 1, H: cr.H}, true
	}

	m := e.measureText("x", n.st.FontSize, n.st.FontWeight)
	lineH := math.Ceil(m.Ascent + m.Descent)
	if lineH <= 0 {
		lineH = n.st.FontSize
	}
	display := n.text
	caret := n.caret
	if n.marked != "" {
		display, _, caret = n.composedText()
	}
	runes := []rune(display)
	if caret < 0 {
		caret = 0
	} else if caret > len(runes) {
		caret = len(runes)
	}
	lines := splitTextLines(display)
	line, col := caretLineCol(runes, caret)
	lineText := ""
	if line >= 0 && line < len(lines) {
		lineText = lines[line]
	}
	prefix := runePrefix(lineText, col)
	lineWidth := e.measureText(lineText, n.st.FontSize, n.st.FontWeight).Width
	base := cr.X - n.scrollX + textLineAlignOffset(cr.W, lineWidth, n.st.TextAlign)
	x := base + e.measureText(prefix, n.st.FontSize, n.st.FontWeight).Width
	top := cr.Y + float64(line)*lineH - n.scrollY
	return Rect{X: x, Y: top + 2, W: 1, H: max(1, lineH-4)}, true
}
