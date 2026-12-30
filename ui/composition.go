package ui

import (
	"math"
	"unicode/utf16"
)

// TextRange is a UTF-16 code-unit range (not rune or grapheme index) in composed
// IME text coordinates (the string returned by FocusedIMEText). Convert rune
// indices at the IME boundary with UTF16IndexFromRuneIndex and
// RuneIndexFromUTF16Index. Location == TextRangeNotFound selects the default
// range: active marked text, or the current selection when unmarked.
const TextRangeNotFound = math.MaxInt64

type TextRange struct {
	Location int
	Length   int
}

func imeUTF16Len(runes []rune) int {
	n := 0
	for _, r := range runes {
		w := utf16.RuneLen(r)
		if w > 0 {
			n += w
		}
	}
	return n
}

func imeRuneIndexAtUTF16(runes []rune, units int) int {
	if units <= 0 {
		return 0
	}
	u := 0
	for i, r := range runes {
		w := utf16.RuneLen(r)
		if w <= 0 {
			w = 1
		}
		if u+w > units {
			return i
		}
		u += w
	}
	return len(runes)
}

func composedRunesOf(n *Node) (comp []rune, selA, selB, markLen int) {
	runes := []rune(n.text)
	selA, selB = n.selectionBounds(len(runes))
	mark := []rune(n.marked)
	markLen = len(mark)
	comp = make([]rune, 0, len(runes)-(selB-selA)+markLen)
	comp = append(comp, runes[:selA]...)
	comp = append(comp, mark...)
	comp = append(comp, runes[selB:]...)
	return comp, selA, selB, markLen
}

// SetMarkedText starts or updates the IME preedit shown at the focused text
// widget. The preedit is not written to the bound signal until CommitText; an
// empty string cancels the preedit.
func (e *Engine) SetMarkedText(text string) {
	e.SetMarkedTextRange(text, TextRange{Location: TextRangeNotFound}, TextRange{Location: TextRangeNotFound})
}

// SetMarkedTextRange applies NSTextInputClient setMarkedText with UTF-16 ranges:
// selected is relative to text (in UTF-16 units), replacement addresses the
// composed document text. replacement.Location == TextRangeNotFound replaces
// the current marked text (or selection) without touching underlying text.
func (e *Engine) SetMarkedTextRange(text string, selected, replacement TextRange) {
	if e == nil || e.closed.Load() {
		return
	}
	if s, _, ok := e.focusedIMESurface(); ok {
		s.SetMarkedText(text, selected, replacement)
		e.invalidateNow()
		return
	}
	n := e.focused
	if n == nil || (n.kind != kindTextInput && n.kind != kindTextArea) {
		return
	}
	applySelIn := func(segRunes []rune, baseRunes int) {
		if selected.Location == TextRangeNotFound {
			pos := baseRunes + len(segRunes)
			n.markCaret, n.markAnchor = pos, pos
			return
		}
		a := baseRunes + imeRuneIndexAtUTF16(segRunes, selected.Location)
		b := baseRunes + imeRuneIndexAtUTF16(segRunes, selected.Location+max(0, selected.Length))
		n.markAnchor, n.markCaret = a, b
	}
	applySel := func() {
		mRunes := []rune(n.marked)
		applySelIn(mRunes, 0)
	}
	refresh := func() {
		if n.kind == kindTextArea {
			n.textRevealCaret = true
			e.markNodeLayout(n, true)
		} else {
			e.markNodeLayout(n, false)
		}
		e.invalidateNow()
	}

	if replacement.Location == TextRangeNotFound {
		if text == "" {
			e.clearMarked(n)
			refresh()
			return
		}
		n.marked = text
		applySel()
		refresh()
		return
	}

	runes := []rune(n.text)
	comp, selA, selB, markLen := composedRunesOf(n)
	totalU16 := imeUTF16Len(comp)
	if replacement.Location < 0 || replacement.Location > totalU16 {
		return
	}
	r0 := imeRuneIndexAtUTF16(comp, replacement.Location)
	r1 := imeRuneIndexAtUTF16(comp, min(totalU16, replacement.Location+max(0, replacement.Length)))
	if r1 < r0 {
		r1 = r0
	}
	markA, markB := selA, selA+markLen

	if markLen > 0 && r0 >= markA && r1 <= markB {
		rel0, rel1 := r0-markA, r1-markA
		oldMark := comp[markA:markB]
		next := string(oldMark[:rel0]) + text + string(oldMark[rel1:])
		if next == "" {
			e.clearMarked(n)
		} else {
			n.marked = next
			applySelIn([]rune(text), rel0)
		}
		refresh()
		return
	}

	mapIdx := func(idx int, isEnd bool) int {
		if idx <= markA {
			return min(idx, selA)
		}
		if idx >= markB {
			return selB + (idx - markB)
		}
		if !isEnd {
			return selA
		}
		return selB
	}
	u0, u1 := mapIdx(r0, false), mapIdx(r1, true)
	if u1 < u0 {
		u1 = u0
	}
	if nextBase := string(runes[:u0]) + string(runes[u1:]); nextBase != n.text {
		before := n.textSnapshot()
		n.pushTextUndo(before)
		e.setTextValue(n, nextBase)
	}
	n.caret, n.selAnchor = u0, u0
	n.marked = text
	if text == "" {
		e.clearMarked(n)
	} else {
		applySel()
	}
	refresh()
}

// UnmarkText clears the IME preedit without changing the bound text.
func (e *Engine) UnmarkText() {
	if e == nil || e.closed.Load() {
		return
	}
	if s, _, ok := e.focusedIMESurface(); ok {
		s.UnmarkText()
		e.invalidateNow()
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
	if s, _, ok := e.focusedIMESurface(); ok {
		s.CommitText(text, TextRange{Location: TextRangeNotFound})
		e.invalidateNow()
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
	n.caret = snapGraphemeBoundaryDown([]rune(next), n.caret)
	n.selAnchor = n.caret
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

// CommitTextRange applies NSTextInputClient insertText:replacementRange:. An
// explicit UTF-16 replacement range in composed text is spliced directly into
// the committed string (replacing any active preedit); TextRangeNotFound uses
// CommitText semantics.
func (e *Engine) CommitTextRange(text string, replacement TextRange) {
	if replacement.Location == TextRangeNotFound {
		e.CommitText(text)
		return
	}
	if e == nil || e.closed.Load() {
		return
	}
	if s, _, ok := e.focusedIMESurface(); ok {
		s.CommitText(text, replacement)
		e.invalidateNow()
		return
	}
	n := e.focused
	if n == nil || (n.kind != kindTextInput && n.kind != kindTextArea) {
		return
	}
	comp, _, _, _ := composedRunesOf(n)
	totalU16 := imeUTF16Len(comp)
	if replacement.Location < 0 || replacement.Location > totalU16 {
		return
	}
	r0 := imeRuneIndexAtUTF16(comp, replacement.Location)
	r1 := imeRuneIndexAtUTF16(comp, min(totalU16, replacement.Location+max(0, replacement.Length)))
	if r1 < r0 {
		r1 = r0
	}
	rs := []rune(text)
	nextRunes := make([]rune, 0, len(comp)-(r1-r0)+len(rs))
	nextRunes = append(nextRunes, comp[:r0]...)
	nextRunes = append(nextRunes, rs...)
	nextRunes = append(nextRunes, comp[r1:]...)
	next := string(nextRunes)

	before := n.textSnapshot()
	e.clearMarked(n)
	n.caret = r0 + len(rs)
	n.selAnchor = n.caret
	n.caret = snapGraphemeBoundaryDown(nextRunes, n.caret)
	n.selAnchor = n.caret
	if next != before.text {
		n.pushTextUndo(before)
	}
	e.setTextValue(n, next)
	if n.kind == kindTextArea {
		n.textRevealCaret = true
	}
	e.markNodeLayout(n, false)
	e.invalidateNow()
}

// FocusedTextState reports the focused text widget's underlying text, caret
// and selection anchor in rune indices (0..len([]rune(text)), maintained on
// grapheme cluster boundaries), plus the current IME preedit. For NSTextInputClient
// UTF-16 code-unit positions use FocusedIMERanges or UTF16IndexFromRuneIndex.
func (e *Engine) FocusedTextState() (text string, caret, anchor int, marked string, ok bool) {
	if s, _, found := e.focusedIMESurface(); found {
		st := s.IMESurfaceState()
		runes := []rune(st.Text)
		a, b := clampRuneRange(len(runes), st.SelStart, st.SelEnd)
		return st.Text, a, b, st.Marked, true
	}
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

// FocusedIMERanges returns markedRange and selectedRange in UTF-16 units of
// FocusedIMEText (composed text including preedit). When no preedit is active,
// marked.Location is TextRangeNotFound.
func (e *Engine) FocusedIMERanges() (marked, selected TextRange, ok bool) {
	if e == nil {
		return TextRange{}, TextRange{}, false
	}
	if s, _, found := e.focusedIMESurface(); found {
		st := s.IMESurfaceState()
		comp, markStart := composedSurfaceText(st)
		prefixU16 := imeUTF16Len([]rune(comp)[:markStart])
		if st.Marked != "" {
			mLen := imeUTF16Len([]rune(st.Marked))
			return TextRange{Location: prefixU16, Length: mLen}, TextRange{Location: prefixU16 + mLen, Length: 0}, true
		}
		return TextRange{Location: TextRangeNotFound}, TextRange{Location: prefixU16, Length: 0}, true
	}
	n := e.focused
	if n == nil || (n.kind != kindTextInput && n.kind != kindTextArea) || n.effectiveDisabled() {
		return TextRange{}, TextRange{}, false
	}
	comp, selA, _, _ := composedRunesOf(n)
	if n.marked != "" {
		mRunes := []rune(n.marked)
		prefixU16 := imeUTF16Len(comp[:selA])
		marked = TextRange{Location: prefixU16, Length: imeUTF16Len(mRunes)}
		a := min(max(n.markAnchor, 0), len(mRunes))
		b := min(max(n.markCaret, 0), len(mRunes))
		lo, hi := min(a, b), max(a, b)
		selected = TextRange{
			Location: prefixU16 + imeUTF16Len(mRunes[:lo]),
			Length:   imeUTF16Len(mRunes[lo:hi]),
		}
		return marked, selected, true
	}
	runes := []rune(n.text)
	start, end := n.selectionBounds(len(runes))
	marked = TextRange{Location: TextRangeNotFound}
	selected = TextRange{Location: imeUTF16Len(runes[:start]), Length: imeUTF16Len(runes[start:end])}
	return marked, selected, true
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
	if s, n, found := e.focusedIMESurface(); found {
		e.ensureLayout()
		st := s.IMESurfaceState()
		if !st.HasCaret {
			return Rect{}, false
		}
		return e.mapRectToView(n, st.Caret), true
	}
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
		x := cr.X - n.scrollX + e.measureNodeText(n, runePrefix(display, caret)).Width
		return e.mapRectToView(n, Rect{X: x, Y: cr.Y, W: 1, H: cr.H}), true
	}

	lineH, _ := e.multiLineHeight(n)
	display := n.text
	caret := n.caret
	if n.marked != "" {
		d, _, compEnd := n.composedText()
		display, caret = d, compEnd
	}
	vLines := e.textAreaVisualLines(n, display)
	offX, _, topInContent := e.textAreaCaretGeometry(n, vLines, float64(caret), lineH)
	x := cr.X - n.scrollX + offX
	top := cr.Y - n.scrollY + topInContent
	return e.mapRectToView(n, Rect{X: x, Y: top + 2, W: 1, H: max(1, lineH-4)}), true
}
