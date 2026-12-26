package ui

import "math"

// textAreaVisualLine is one painted visual row of a TextArea. startRune..endRune
// are rune indices into the display string for the row's content (excluding any
// dropped break space and trailing newline); runes is endRune - startRune.
type textAreaVisualLine struct {
	text      string
	startRune int
	endRune   int
	runes     int
}

type paraSpan struct {
	startRel int // relative rune start inside paragraph
	endRel   int // relative rune end (exclusive) inside paragraph
}

type taLineSlot struct {
	width, maxLineW float64
	display         string
	valid           bool
	lines           []textAreaVisualLine
}

// textAreaLineCache caches wrapped paragraph layouts keyed by paragraph text,
// plus up to two whole-document line layouts (measure width and layout width)
// so repeated layout/paint passes in one frame reuse the exact slice with zero
// string splitting. Unchanged paragraphs hit paras and are not re-wrapped when
// another paragraph is edited.
type taParaKey struct {
	w    float64
	text string
}

type textAreaLineCache struct {
	width             float64
	fontSize          float64
	fontWeight        FontWeight
	mono              bool
	paras             map[taParaKey][]paraSpan
	rebuiltParagraphs int
	slots             [2]taLineSlot
	slotFlip          int
	lastSlot          int
}

func (n *Node) textAreaLineCache() *textAreaLineCache {
	inter := n.ensureInter()
	if inter.taLines == nil {
		inter.taLines = &textAreaLineCache{}
	}
	return inter.taLines
}

// WrapLines enables or disables TextArea soft wrapping. With no argument it
// enables soft wrapping. Soft wrapping is enabled by default on new TextArea
// widgets (macOS NSTextView default); call NoWrap or WrapLines(false) to restore
// the legacy unwrapped, horizontally scrolling behavior.
func (n *Node) WrapLines(enable ...bool) *Node {
	if n == nil || n.kind != kindTextArea {
		return n
	}
	on := true
	if len(enable) > 0 {
		on = enable[0]
	}
	n.setTextAreaWrap(on)
	return n
}

// NoWrap disables soft wrapping on a TextArea so each logical line (separated by
// \n) stays on one visual row and overflows horizontally.
func (n *Node) NoWrap() *Node {
	if n == nil || n.kind != kindTextArea {
		return n
	}
	n.setTextAreaWrap(false)
	return n
}

func (n *Node) setTextAreaWrap(wrap bool) {
	inter := n.ensureInter()
	noWrap := !wrap
	if inter.taNoWrap == noWrap {
		return
	}
	inter.taNoWrap = noWrap
	inter.taGoalXSet = false
	inter.taLines = nil
	if n.engine != nil {
		n.engine.layoutNodeChanged(n, true)
	} else {
		n.paintChanged()
	}
}

func trimTrailingSpaceEnd(runes []rune, lo, end int) int {
	for end > lo && runes[end-1] == ' ' {
		end--
	}
	return end
}

// wrapParagraphSpans wraps one logical paragraph (runes without '\n') to maxW
// using grapheme cluster boundaries as the minimum break unit, mirroring
// wrapText's word-preferring greedy behavior and returning relative rune spans
// for each visual line.
func (e *Engine) wrapParagraphSpans(paraRunes []rune, maxW, size float64, weight FontWeight, mono bool) []paraSpan {
	if len(paraRunes) == 0 {
		return []paraSpan{{0, 0}}
	}
	if maxW <= 0 {
		return []paraSpan{{0, len(paraRunes)}}
	}
	bs := graphemeBoundariesOfRunes(paraRunes)
	m := len(bs) - 1 // cluster count
	if m <= 1 {
		return []paraSpan{{0, len(paraRunes)}}
	}
	clW := make([]float64, m)
	isSpace := make([]bool, m)
	for k := 0; k < m; k++ {
		r0, r1 := bs[k], bs[k+1]
		clW[k] = e.measureTextMode(string(paraRunes[r0:r1]), size, weight, mono).Width
		isSpace[k] = r0+1 == r1 && paraRunes[r0] == ' '
	}

	spans := make([]paraSpan, 0, m/4+1)
	start := 0
	width := 0.0
	lastSpace := -1
	for k := 0; k < m; {
		rw := clW[k]
		if width+rw > maxW && k > start {
			if isSpace[k] {
				endR := trimTrailingSpaceEnd(paraRunes, bs[start], bs[k])
				if endR <= bs[start] {
					endR = bs[k]
				}
				spans = append(spans, paraSpan{bs[start], endR})
				start = k + 1
				width, lastSpace = 0, -1
				k++
				continue
			}
			if lastSpace >= start {
				endR := trimTrailingSpaceEnd(paraRunes, bs[start], bs[lastSpace])
				if endR <= bs[start] {
					endR = bs[k]
				}
				spans = append(spans, paraSpan{bs[start], endR})
				start = lastSpace + 1
			} else {
				spans = append(spans, paraSpan{bs[start], bs[k]})
				start = k
			}
			width = 0
			lastSpace = -1
			for j := start; j < k; j++ {
				width += clW[j]
				if isSpace[j] {
					lastSpace = j
				}
			}
			continue
		}
		if isSpace[k] {
			lastSpace = k
		}
		width += rw
		k++
	}
	if start < m {
		spans = append(spans, paraSpan{bs[start], len(paraRunes)})
	}
	if len(spans) == 0 {
		spans = append(spans, paraSpan{0, 0})
	}
	return spans
}

func (e *Engine) textAreaVisualLines(n *Node, display string) []textAreaVisualLine {
	w := n.contentRect().W
	lines, _ := e.textAreaVisualLinesWidth(n, display, w)
	return lines
}

func (e *Engine) textAreaVisualLinesWidth(n *Node, display string, width float64) ([]textAreaVisualLine, float64) {
	c := n.textAreaLineCache()
	noWrap := n.inter != nil && n.inter.taNoWrap
	wrapW := width
	if noWrap || wrapW <= 0 {
		wrapW = 0 // 0 in cache key means unwrapped logical lines
	}
	// A font or monospace change invalidates both paragraphs and whole-line slots.
	if c.fontSize != n.st.FontSize || c.fontWeight != n.st.FontWeight || c.mono != n.st.Monospace || c.paras == nil {
		c.paras = make(map[taParaKey][]paraSpan)
		c.fontSize = n.st.FontSize
		c.fontWeight = n.st.FontWeight
		c.mono = n.st.Monospace
		c.slots = [2]taLineSlot{}
		c.slotFlip = 0
		c.lastSlot = 0
	}
	// Fast path: reuse most recently built slot.
	s := &c.slots[c.lastSlot]
	if s.valid && s.width == wrapW && s.display == display {
		return s.lines, s.maxLineW
	}
	for i := range c.slots {
		s2 := &c.slots[i]
		if s2.valid && s2.width == wrapW && s2.display == display {
			c.lastSlot = i
			return s2.lines, s2.maxLineW
		}
	}

	runes := []rune(display)
	var lines []textAreaVisualLine
	maxLineW := 0.0
	for pStart := 0; ; {
		pEnd := pStart
		for pEnd < len(runes) && runes[pEnd] != '\n' {
			pEnd++
		}
		pRunes := runes[pStart:pEnd]
		var spans []paraSpan
		if wrapW <= 0 {
			spans = []paraSpan{{0, len(pRunes)}}
		} else {
			key := taParaKey{w: wrapW, text: string(pRunes)}
			if cached, ok := c.paras[key]; ok {
				spans = cached
			} else {
				spans = e.wrapParagraphSpans(pRunes, wrapW, n.st.FontSize, n.st.FontWeight, n.st.Monospace)
				if len(c.paras) >= 4096 {
					clear(c.paras)
				}
				c.paras[key] = spans
				c.rebuiltParagraphs++
			}
		}
		for _, sp := range spans {
			sr, er := pStart+sp.startRel, pStart+sp.endRel
			lnText := string(runes[sr:er])
			lines = append(lines, textAreaVisualLine{
				text: lnText, startRune: sr, endRune: er, runes: er - sr,
			})
			if lw := e.measureNodeText(n, lnText).Width; lw > maxLineW {
				maxLineW = lw
			}
		}
		if pEnd >= len(runes) {
			break
		}
		pStart = pEnd + 1
	}
	if len(lines) == 0 {
		lines = []textAreaVisualLine{{text: "", startRune: 0, endRune: 0, runes: 0}}
	}

	// Two-slot round-robin keeps both the measure width and layout width resident
	// on consecutive lookups of two distinct widths without cache thrashing.
	slotIdx := c.slotFlip
	c.slotFlip ^= 1
	s = &c.slots[slotIdx]
	s.width = wrapW
	s.display = display
	s.lines = lines
	s.maxLineW = maxLineW
	s.valid = true
	c.lastSlot = slotIdx
	return lines, maxLineW
}

// visualLineIndexForCaret returns the visual line whose content/caret region
// contains rune caret position c (largest startRune <= c). Callers compute the
// in-line rune column as clamp(c - line.startRune, 0, line.runes) so paint,
// caret rect, click mapping and scroll reveal all use the identical mapping.
func visualLineIndexForCaret(lines []textAreaVisualLine, c int) int {
	if len(lines) == 0 {
		return 0
	}
	lo, hi := 0, len(lines)-1
	if c <= lines[0].startRune {
		return 0
	}
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if lines[mid].startRune <= c {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo
}

// textAreaDisplayState returns the text laid out by TextArea paint, its caret
// rune position in that string (preedit start while marked), and preedit range.
func (e *Engine) textAreaDisplayState(n *Node) (display string, caret, compStart, compEnd int) {
	display = n.text
	caret = n.caret
	compStart, compEnd = -1, -1
	if n.focused && !n.effectiveDisabled() && n.marked != "" {
		display, compStart, compEnd = n.composedText()
		caret = compEnd
	}
	return
}

// textAreaLineX returns base X offset (relative to content left, excluding
// scrollX) for a visual line of given width.
func textAreaLineBaseOffset(viewW, lineW float64, align TextAlign) float64 {
	return textLineAlignOffset(viewW, lineW, align)
}

func (e *Engine) textAreaCaretGeometry(n *Node, lines []textAreaVisualLine, caret, lineH float64) (offX float64, visIdx int, topInContent float64) {
	if len(lines) == 0 {
		return 0, 0, 0
	}
	i := visualLineIndexForCaret(lines, int(caret))
	vl := lines[i]
	col := max(0, min(int(caret)-vl.startRune, vl.runes))
	cr := n.contentRect()
	lw := e.measureNodeText(n, vl.text).Width
	offX = textAreaLineBaseOffset(cr.W, lw, n.st.TextAlign) + e.measureNodeText(n, runePrefix(vl.text, col)).Width
	return offX, i, float64(i) * lineH
}

func (e *Engine) moveTextAreaVerticalCaret(n *Node, runes []rune, delta int) int {
	display := n.text
	lines := e.textAreaVisualLines(n, display)
	lineH, _ := e.multiLineHeight(n)
	if len(lines) == 0 {
		return 0
	}
	inter := n.ensureInter()
	offX, curI, _ := e.textAreaCaretGeometry(n, lines, float64(n.caret), lineH)
	goalX := offX
	if inter.taGoalXSet {
		goalX = inter.taGoalX
	} else {
		inter.taGoalX = goalX
		inter.taGoalXSet = true
	}
	targetI := curI + delta
	if targetI < 0 {
		targetI = 0
	}
	if targetI >= len(lines) {
		targetI = len(lines) - 1
	}
	if targetI == curI {
		if delta < 0 {
			return lines[curI].startRune
		}
		return lines[curI].endRune
	}
	vl := lines[targetI]
	col := e.textIndexAtXMode([]rune(vl.text), goalX, n.st.FontSize, n.st.FontWeight, n.st.Monospace)
	to := vl.startRune + col
	if to < vl.startRune {
		to = vl.startRune
	} else if to > vl.endRune {
		to = vl.endRune
	}
	return snapGraphemeBoundaryDown(runes, to)
}

// textAreaRuneIndexAtPoint maps a view point inside a laid-out TextArea to a
// rune index in n.text on a grapheme boundary, using the exact same visual
// lines, align offsets and lineH as paintTextAreaVisible.
func (e *Engine) textAreaRuneIndexAtPoint(n *Node, x, y float64, display string, lines []textAreaVisualLine) int {
	cr := n.contentRect()
	lineH, _ := e.multiLineHeight(n)
	if len(lines) == 0 || lineH <= 0 {
		return 0
	}
	i := int(math.Floor((y - cr.Y + n.scrollY) / lineH))
	if i < 0 {
		i = 0
	}
	if i >= len(lines) {
		i = len(lines) - 1
	}
	vl := lines[i]
	lw := e.measureNodeText(n, vl.text).Width
	baseX := cr.X - n.scrollX + textAreaLineBaseOffset(cr.W, lw, n.st.TextAlign)
	col := e.textIndexAtXMode([]rune(vl.text), x-baseX, n.st.FontSize, n.st.FontWeight, n.st.Monospace)
	res := vl.startRune + col
	runes := []rune(n.text)
	if res < 0 {
		res = 0
	}
	if res > len(runes) {
		res = len(runes)
	}
	return snapGraphemeBoundaryDown(runes, res)
}
