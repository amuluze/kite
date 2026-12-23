package ui

import (
	"math"
	"strings"
)

// TextMeasurer measures a single line of text in points, returning its
// advance width and ascent/descent from the baseline.
type TextMetrics struct {
	Width   float64
	Ascent  float64
	Descent float64
}

// TextMeasurer measures text with a platform text engine. The UI package has
// a deterministic fallback used by the headless tester; the macOS backend
// supplies a CoreText measurer.
type TextMeasurer interface {
	Measure(text string, size float64, weight FontWeight) TextMetrics
}

// heuristicMeasurer is used when no platform measurer is installed, keeping
// tests deterministic across machines.
type heuristicMeasurer struct{}

func (heuristicMeasurer) Measure(text string, size float64, weight FontWeight) TextMetrics {
	var w float64
	for _, r := range text {
		if r >= 0x2E80 {
			w += size
		} else if r == ' ' {
			w += size * 0.28
		} else if r >= '0' && r <= '9' {
			w += size * 0.56
		} else {
			w += size * 0.52
		}
	}
	if weight == WeightBold || weight == WeightSemibold {
		w *= 1.02
	}
	return TextMetrics{Width: w, Ascent: size * 0.8, Descent: size * 0.2}
}

// maxTextCache bounds the engine's measurement cache. Text that changes on
// every keystroke would otherwise grow it without limit, so at the bound the
// engine drops the whole cache instead of tracking ages.
const maxTextCache = 512

// textKey identifies one measurement: a string in one font.
type textKey struct {
	text   string
	size   float64
	weight FontWeight
}

// measureText returns the metrics of a single line, caching them. Layout
// measures a node more than once per pass and painting measures every text op
// of every frame, while a platform measurer builds a glyph line per call.
// wrapText greedily breaks text into lines no wider than maxWidth, preferring
// spaces in Latin text and breaking between runes for CJK and long words.
// Explicit newlines are always preserved.
func (e *Engine) wrapText(text string, size float64, weight FontWeight, maxWidth float64) []string {
	paragraphs := strings.Split(text, "\n")
	if maxWidth <= 0 {
		return paragraphs
	}
	lines := make([]string, 0, len(paragraphs))
	for _, para := range paragraphs {
		runes := []rune(para)
		if len(runes) == 0 {
			lines = append(lines, "")
			continue
		}
		start := 0
		width := 0.0
		lastSpace := -1
		for i := 0; i < len(runes); {
			rw := e.measureText(string(runes[i]), size, weight).Width
			if width+rw > maxWidth && i > start {
				if runes[i] == ' ' {
					// A trailing space pushed the line over: break before it
					// and drop it instead of backing up to an earlier space.
					lines = append(lines, strings.TrimRight(string(runes[start:i]), " "))
					start = i + 1
					width = 0
					lastSpace = -1
					i++
					continue
				}
				if lastSpace >= start {
					lines = append(lines, strings.TrimRight(string(runes[start:lastSpace]), " "))
					start = lastSpace + 1
				} else {
					lines = append(lines, string(runes[start:i]))
					start = i
				}
				width = 0
				lastSpace = -1
				for j := start; j < i; j++ {
					width += e.measureText(string(runes[j]), size, weight).Width
					if runes[j] == ' ' {
						lastSpace = j
					}
				}
				continue
			}
			if runes[i] == ' ' {
				lastSpace = i
			}
			width += rw
			i++
		}
		if start < len(runes) {
			line := strings.TrimRight(string(runes[start:]), " ")
			if line != "" || start == 0 {
				lines = append(lines, line)
			}
		}
	}
	if len(lines) == 0 {
		lines = append(lines, "")
	}
	return lines
}

// wrapLines wraps text to maxWidth and applies maxLines/ellipsis consistently
// for natural height and painting.
func ellipsisMark(marker []string) string {
	if len(marker) > 0 && marker[0] != "" {
		return marker[0]
	}
	return "…"
}

func (e *Engine) wrapLines(text string, size float64, weight FontWeight, maxWidth float64, maxLines int, ellipsis bool, marker ...string) []string {
	lines := e.wrapText(text, size, weight, maxWidth)
	if maxLines <= 0 || len(lines) <= maxLines {
		return lines
	}
	out := make([]string, maxLines)
	copy(out, lines[:maxLines])
	if ellipsis {
		out[maxLines-1] = e.truncateLineEllipsis(out[maxLines-1], maxWidth, size, weight, true, marker...)
	}
	return out
}

// truncateLineEllipsis fits s plus the marker ("…" by default) into maxW.
func (e *Engine) truncateLineEllipsis(s string, maxW, size float64, weight FontWeight, force bool, marker ...string) string {
	mk := ellipsisMark(marker)
	if maxW <= 0 {
		return ""
	}
	if !force && e.measureText(s, size, weight).Width <= maxW {
		return s
	}
	if e.measureText(mk, size, weight).Width > maxW {
		return ""
	}
	runes := []rune(s)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if e.measureText(string(runes[:mid])+mk, size, weight).Width <= maxW {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:lo]) + mk
}

func (e *Engine) measureText(text string, size float64, weight FontWeight) TextMetrics {
	k := textKey{text: text, size: size, weight: weight}
	if m, ok := e.textCache[k]; ok {
		return m
	}
	m := e.textMeasure
	if m == nil {
		m = heuristicMeasurer{}
	}
	v := m.Measure(text, size, weight)
	if e.textCache == nil {
		e.textCache = make(map[textKey]TextMetrics)
	} else if len(e.textCache) >= maxTextCache {
		clear(e.textCache)
	}
	e.textCache[k] = v
	return v
}

func splitTextLines(s string) []string { return strings.Split(s, "\n") }

// textIndexAtX returns the nearest rune boundary to x inside one line.
func (e *Engine) textIndexAtX(runes []rune, x, size float64, weight FontWeight) int {
	best := 0
	bestDist := math.Abs(x)
	width := 0.0
	for i, r := range runes {
		width += e.measureText(string(r), size, weight).Width
		if d := math.Abs(x - width); d < bestDist {
			bestDist = d
			best = i + 1
		}
	}
	return best
}

// textIndexAtPoint maps a view point inside a text widget to a rune caret index.
func (e *Engine) textIndexAtPoint(n *Node, x, y float64) int {
	if n == nil {
		return 0
	}
	cr := n.contentRect()
	if n.kind == kindTextInput {
		display, _, _, _ := e.textInputDisplay(n)
		return e.textIndexAtX([]rune(display), x-cr.X+n.scrollX, n.st.FontSize, n.st.FontWeight)
	}
	lines := splitTextLines(n.text)
	m := e.measureText("x", n.st.FontSize, n.st.FontWeight)
	lineH := math.Ceil(m.Ascent + m.Descent)
	if lineH <= 0 {
		lineH = n.st.FontSize
	}
	lineIdx := 0
	if lineH > 0 {
		lineIdx = int(math.Floor((y - cr.Y + n.scrollY) / lineH))
	}
	if lineIdx < 0 {
		lineIdx = 0
	}
	if lineIdx >= len(lines) {
		lineIdx = len(lines) - 1
	}
	line := lines[lineIdx]
	lineW := e.measureText(line, n.st.FontSize, n.st.FontWeight).Width
	baseX := cr.X
	switch n.st.TextAlign {
	case TextCenter:
		baseX += (cr.W - lineW) / 2
	case TextEnd:
		baseX += cr.W - lineW
	}
	col := e.textIndexAtX([]rune(line), x-baseX+n.scrollX, n.st.FontSize, n.st.FontWeight)
	start := 0
	for i := 0; i < lineIdx; i++ {
		start += len([]rune(lines[i])) + 1
	}
	return start + col
}

func caretLineCol(runes []rune, caret int) (line, col int) {
	if caret < 0 {
		caret = 0
	}
	if caret > len(runes) {
		caret = len(runes)
	}
	for _, r := range runes[:caret] {
		if r == '\n' {
			line++
			col = 0
		} else {
			col++
		}
	}
	return line, col
}

func lineBounds(runes []rune, caret int) (start, end int) {
	if caret < 0 {
		caret = 0
	}
	if caret > len(runes) {
		caret = len(runes)
	}
	start = caret
	for start > 0 && runes[start-1] != '\n' {
		start--
	}
	end = caret
	for end < len(runes) && runes[end] != '\n' {
		end++
	}
	return start, end
}

func moveCaretVertical(runes []rune, caret, delta int) int {
	if caret < 0 {
		caret = 0
	}
	if caret > len(runes) {
		caret = len(runes)
	}
	start, end := lineBounds(runes, caret)
	col := caret - start
	if delta < 0 {
		if start == 0 {
			return start
		}
		prevEnd := start - 1
		prevStart := prevEnd
		for prevStart > 0 && runes[prevStart-1] != '\n' {
			prevStart--
		}
		return prevStart + min(col, prevEnd-prevStart)
	}
	if end == len(runes) {
		return end
	}
	nextStart := end + 1
	nextEnd := nextStart
	for nextEnd < len(runes) && runes[nextEnd] != '\n' {
		nextEnd++
	}
	return nextStart + min(col, nextEnd-nextStart)
}

func textLineAlignOffset(viewW, lineW float64, align TextAlign) float64 {
	switch align {
	case TextCenter:
		return (viewW - lineW) / 2
	case TextEnd:
		return viewW - lineW
	default:
		return 0
	}
}

// syncTextAreaScroll updates vertical and horizontal scroll ranges and clamps
// offsets to content bounds. When revealCaret is true (typing, caret movement,
// focus, IME preedit), it also scrolls to keep the caret/preedit end visible;
// wheel-only layout passes false so manual scrolling is not undone.
func (e *Engine) syncTextAreaScroll(n *Node, revealCaret bool) {
	cr := n.contentRect()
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
	m := e.measureText("x", n.st.FontSize, n.st.FontWeight)
	lineH := math.Ceil(m.Ascent + m.Descent)
	if lineH <= 0 {
		lineH = n.st.FontSize
	}
	contentW := 0.0
	for _, line := range lines {
		if lw := e.measureText(line, n.st.FontSize, n.st.FontWeight).Width; lw > contentW {
			contentW = lw
		}
	}
	contentH := float64(len(lines)) * lineH
	n.scrollMax = math.Max(0, contentH-cr.H)
	n.scrollXMax = math.Max(0, contentW-cr.W)
	n.scrollY = clamp(n.scrollY, 0, n.scrollMax)
	n.scrollX = clamp(n.scrollX, 0, n.scrollXMax)
	if !revealCaret || cr.W <= 0 || cr.H <= 0 {
		return
	}

	line, col := caretLineCol(runes, caret)
	if line < 0 || line >= len(lines) {
		return
	}
	lineText := lines[line]
	lineW := e.measureText(lineText, n.st.FontSize, n.st.FontWeight).Width
	caretX := textLineAlignOffset(cr.W, lineW, n.st.TextAlign) + e.measureText(runePrefix(lineText, col), n.st.FontSize, n.st.FontWeight).Width
	padX := math.Min(4, cr.W/4)
	if caretX < n.scrollX+padX {
		n.scrollX = math.Max(0, caretX-padX)
	} else if caretX > n.scrollX+cr.W-padX {
		n.scrollX = caretX - (cr.W - padX)
	}
	n.scrollX = clamp(n.scrollX, 0, n.scrollXMax)

	top := float64(line) * lineH
	bottom := top + lineH
	if top < n.scrollY {
		n.scrollY = top
	} else if bottom > n.scrollY+cr.H {
		n.scrollY = bottom - cr.H
	}
	n.scrollY = clamp(n.scrollY, 0, n.scrollMax)
}

// syncTextInputScroll keeps the caret (or IME preedit end) inside a clipped
// TextInput viewport and clamps the horizontal offset to the content width.
func (e *Engine) syncTextInputScroll(n *Node) {
	cr := n.contentRect()
	if !n.focused || cr.W <= 0 {
		n.scrollX = 0
		return
	}
	display, caret, _, _ := e.textInputDisplay(n)
	runes := []rune(display)
	if caret < 0 {
		caret = 0
	} else if caret > len(runes) {
		caret = len(runes)
	}
	caretX := e.measureText(runePrefix(display, caret), n.st.FontSize, n.st.FontWeight).Width
	totalW := e.measureText(display, n.st.FontSize, n.st.FontWeight).Width
	maxScroll := math.Max(0, totalW-cr.W)
	pad := math.Min(2, cr.W/4)
	if caretX < n.scrollX {
		n.scrollX = math.Max(0, caretX-pad)
	}
	if caretX > n.scrollX+cr.W-pad {
		n.scrollX = caretX - (cr.W - pad)
	}
	n.scrollX = clamp(n.scrollX, 0, maxScroll)
}

// textInputDisplay returns the string drawn inside a TextInput (with password
// masking applied), the caret rune index in that display string, and any
// visible IME preedit rune range.
func (e *Engine) textInputDisplay(n *Node) (display string, caret, compStart, compEnd int) {
	display = n.text
	caret = n.caret
	compStart, compEnd = -1, -1
	if n.focused && !n.effectiveDisabled() && n.marked != "" {
		display, compStart, compEnd = n.composedText()
		caret = compEnd
	}
	if n.password {
		display = strings.Repeat("•", len([]rune(display)))
		compStart, compEnd = -1, -1
	}
	return
}
