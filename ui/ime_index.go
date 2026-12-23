package ui

import (
	"math"
	"unicode/utf16"
)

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
	if n == nil || (n.kind != kindTextInput && n.kind != kindTextArea) || n.effectiveDisabled() || !n.abs.Contains(x, y) {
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
		runeIdx = e.textIndexAtX(runes, x-cr.X+n.scrollX, n.st.FontSize, n.st.FontWeight)
	} else {
		lines := splitTextLines(display)
		m := e.measureText("x", n.st.FontSize, n.st.FontWeight)
		lineH := math.Ceil(m.Ascent + m.Descent)
		if lineH <= 0 {
			lineH = n.st.FontSize
		}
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
		lineRunes := []rune(lines[li])
		baseX := cr.X - n.scrollX
		lineW := e.measureText(lines[li], n.st.FontSize, n.st.FontWeight).Width
		switch n.st.TextAlign {
		case TextCenter:
			baseX += (cr.W - lineW) / 2
		case TextEnd:
			baseX += cr.W - lineW
		}
		col := e.textIndexAtX(lineRunes, x-baseX, n.st.FontSize, n.st.FontWeight)
		start := 0
		for i := 0; i < li; i++ {
			start += len([]rune(lines[i])) + 1
		}
		runeIdx = start + col
	}
	if runeIdx < 0 {
		runeIdx = 0
	} else if runeIdx > len(runes) {
		runeIdx = len(runes)
	}
	units := 0
	for _, r := range runes[:runeIdx] {
		u := utf16.RuneLen(r)
		if u > 0 {
			units += u
		}
	}
	return uint(units)
}
