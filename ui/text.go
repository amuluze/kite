package ui

import (
	"math"
	"strings"
	"unicode/utf8"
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

// MonospaceMeasurer is an optional interface a TextMeasurer may implement to
// measure text drawn with the platform monospaced font. Engines use
// MeasureMonospace for nodes marked Monospace when the installed measurer
// implements it, and otherwise fall back to a deterministic heuristic.
type MonospaceMeasurer interface {
	MeasureMonospace(text string, size float64, weight FontWeight) TextMetrics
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

func (heuristicMeasurer) MeasureMonospace(text string, size float64, weight FontWeight) TextMetrics {
	var w float64
	for _, r := range text {
		if r >= 0x2E80 {
			w += size
		} else {
			w += size * 0.6
		}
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
	mono   bool
}

// measureText returns the metrics of a single line, caching them. Layout
// measures a node more than once per pass and painting measures every text op
// of every frame, while a platform measurer builds a glyph line per call.
// wrapText greedily breaks text into lines no wider than maxWidth, preferring
// spaces in Latin text and breaking between runes for CJK and long words.
// Explicit newlines are always preserved.
func (e *Engine) wrapText(text string, size float64, weight FontWeight, maxWidth float64) []string {
	return e.wrapTextMode(text, size, weight, maxWidth, false)
}

func (e *Engine) wrapTextMode(text string, size float64, weight FontWeight, maxWidth float64, mono bool) []string {
	lines, _ := e.wrapTextModeStarts(text, size, weight, maxWidth, mono, false)
	return lines
}

// wrapTextModeStarts wraps text like wrapTextMode. When wantStarts is true it
// also returns the byte offset in text where each wrapped line's first rune
// starts, so a text that only grew at the end can resume wrapping at its last
// line instead of wrapping every earlier line again.
func (e *Engine) wrapTextModeStarts(text string, size float64, weight FontWeight, maxWidth float64, mono bool, wantStarts bool) ([]string, []int) {
	if maxWidth <= 0 {
		lines := strings.Split(text, "\n")
		if !wantStarts {
			return lines, nil
		}
		starts := make([]int, len(lines))
		off := 0
		for i, ln := range lines {
			starts[i] = off
			off += len(ln) + 1
		}
		return lines, starts
	}
	var lines []string
	var starts []int
	for paraStart := 0; ; {
		rel := strings.IndexByte(text[paraStart:], '\n')
		end := len(text)
		next := -1
		if rel >= 0 {
			end = paraStart + rel
			next = end + 1
		}
		para := text[paraStart:end]
		runes := []rune(para)
		if len(runes) == 0 {
			lines = append(lines, "")
			if wantStarts {
				starts = append(starts, paraStart)
			}
		} else {
			var runeOff []int
			if wantStarts {
				runeOff = make([]int, len(runes)+1)
				bi, ri := 0, 0
				for bi < len(para) {
					runeOff[ri] = bi
					_, w := utf8.DecodeRuneInString(para[bi:])
					bi += w
					ri++
				}
				runeOff[len(runes)] = len(para)
			}
			// Step by grapheme clusters rather than raw runes so wrapping never
			// splits combining marks, emoji ZWJ sequences or regional flags.
			bs := graphemeBoundariesOfRunes(runes)
			m := len(bs) - 1
			clW := make([]float64, m)
			isSpace := make([]bool, m)
			for k := range m {
				r0, r1 := bs[k], bs[k+1]
				clW[k] = e.measureTextMode(string(runes[r0:r1]), size, weight, mono).Width
				isSpace[k] = r0+1 == r1 && runes[r0] == ' '
			}
			start := 0 // cluster index
			width := 0.0
			lastSpace := -1
			appendLine := func(s string, runeStart int) {
				lines = append(lines, s)
				if wantStarts {
					starts = append(starts, paraStart+runeOff[runeStart])
				}
			}
			for i := 0; i < m; {
				rw := clW[i]
				if width+rw > maxWidth && i > start {
					if isSpace[i] {
						appendLine(strings.TrimRight(string(runes[bs[start]:bs[i]]), " "), bs[start])
						start = i + 1
						width = 0
						lastSpace = -1
						i++
						continue
					}
					if lastSpace >= start {
						appendLine(strings.TrimRight(string(runes[bs[start]:bs[lastSpace]]), " "), bs[start])
						start = lastSpace + 1
					} else {
						appendLine(string(runes[bs[start]:bs[i]]), bs[start])
						start = i
					}
					width = 0
					lastSpace = -1
					for j := start; j < i; j++ {
						width += clW[j]
						if isSpace[j] {
							lastSpace = j
						}
					}
					continue
				}
				if isSpace[i] {
					lastSpace = i
				}
				width += rw
				i++
			}
			if start < m {
				line := strings.TrimRight(string(runes[bs[start]:]), " ")
				if line != "" || start == 0 {
					appendLine(line, bs[start])
				}
			}
		}
		if next < 0 {
			break
		}
		paraStart = next
	}
	if len(lines) == 0 {
		lines = append(lines, "")
		if wantStarts {
			starts = append(starts, 0)
		}
	}
	return lines, starts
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
	return e.wrapLinesMode(text, size, weight, maxWidth, maxLines, ellipsis, false, marker...)
}

func (e *Engine) wrapLinesMode(text string, size float64, weight FontWeight, maxWidth float64, maxLines int, ellipsis bool, mono bool, marker ...string) []string {
	lines := e.wrapTextMode(text, size, weight, maxWidth, mono)
	if maxLines <= 0 || len(lines) <= maxLines {
		return lines
	}
	out := make([]string, maxLines)
	copy(out, lines[:maxLines])
	if ellipsis {
		out[maxLines-1] = e.truncateLineEllipsisMode(out[maxLines-1], maxWidth, size, weight, true, mono, marker...)
	}
	return out
}

// truncateLineEllipsis fits s plus the marker ("…" by default) into maxW.
func (e *Engine) truncateLineEllipsis(s string, maxW, size float64, weight FontWeight, force bool, marker ...string) string {
	return e.truncateLineEllipsisMode(s, maxW, size, weight, force, false, marker...)
}

func (e *Engine) truncateLineEllipsisMode(s string, maxW, size float64, weight FontWeight, force, mono bool, marker ...string) string {
	mk := ellipsisMark(marker)
	if maxW <= 0 {
		return ""
	}
	if !force && e.measureTextMode(s, size, weight, mono).Width <= maxW {
		return s
	}
	if e.measureTextMode(mk, size, weight, mono).Width > maxW {
		return ""
	}
	runes := []rune(s)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if e.measureTextMode(string(runes[:mid])+mk, size, weight, mono).Width <= maxW {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:lo]) + mk
}

func (e *Engine) measureText(text string, size float64, weight FontWeight) TextMetrics {
	return e.measureTextMode(text, size, weight, false)
}

func (e *Engine) measureTextMode(text string, size float64, weight FontWeight, mono bool) TextMetrics {
	k := textKey{text: text, size: size, weight: weight, mono: mono}
	if m, ok := e.textCache[k]; ok {
		return m
	}
	v := e.rawMeasureMode(text, size, weight, mono)
	if e.textCache == nil {
		e.textCache = make(map[textKey]TextMetrics)
	} else if len(e.textCache) >= maxTextCache {
		clear(e.textCache)
	}
	e.textCache[k] = v
	return v
}

// rawMeasureMode measures without the cache. A measurer that lacks
// MeasureMonospace gets the deterministic mono heuristic.
func (e *Engine) rawMeasureMode(text string, size float64, weight FontWeight, mono bool) TextMetrics {
	m := e.textMeasure
	if m == nil {
		m = heuristicMeasurer{}
	}
	if !mono {
		return m.Measure(text, size, weight)
	}
	if mm, ok := m.(MonospaceMeasurer); ok {
		return mm.MeasureMonospace(text, size, weight)
	}
	return heuristicMeasurer{}.MeasureMonospace(text, size, weight)
}

// maxMonoFitCache bounds the memoized mono fits the way maxTextCache bounds
// measurements.
const maxMonoFitCache = 4096

// fitKey identifies one mono fit: a text at a size drawn into a reserved width.
type fitKey struct {
	text   string
	size   float64
	width  float64
	weight FontWeight
}

// monoFitSize returns the size text is drawn at so that its monospaced
// advance fits width: size itself when it already fits. A fallback glyph's
// advance is a step function of the size — Apple Color Emoji snaps to whole
// points — so an oversized text is bisected rather than scaled by its
// overshoot: lo fits, hi does not, and nine halvings settle within size/512.
// Fits are memoized apart from the text cache because a grid repaints the
// same cells every frame.
func (e *Engine) monoFitSize(text string, size, width float64, weight FontWeight) float64 {
	k := fitKey{text: text, size: size, width: width, weight: weight}
	if s, ok := e.monoFit[k]; ok {
		return s
	}
	s := size
	if e.rawMeasureMode(text, size, weight, true).Width > width {
		lo, hi := 0.0, size
		for range 9 {
			mid := (lo + hi) / 2
			if e.rawMeasureMode(text, mid, weight, true).Width <= width {
				lo = mid
			} else {
				hi = mid
			}
		}
		s = lo
	}
	if e.monoFit == nil {
		e.monoFit = make(map[fitKey]float64)
	} else if len(e.monoFit) >= maxMonoFitCache {
		clear(e.monoFit)
	}
	e.monoFit[k] = s
	return s
}

// measureNodeText measures text with the node's font size, weight and
// monospace setting, keeping layout and painting on the same source.
func (e *Engine) measureNodeText(n *Node, text string) TextMetrics {
	if n == nil {
		return e.measureText(text, 0, WeightRegular)
	}
	return e.measureTextMode(text, n.st.FontSize, n.st.FontWeight, n.st.Monospace)
}

func splitTextLines(s string) []string { return strings.Split(s, "\n") }

// textIndexAtX returns the nearest grapheme-boundary rune index to x inside one
// line, measuring prefixes up to cluster boundaries so a hit never lands in the
// middle of a combining sequence, ZWJ emoji or surrogate pair.
func (e *Engine) textIndexAtX(runes []rune, x, size float64, weight FontWeight) int {
	return e.textIndexAtXMode(runes, x, size, weight, false)
}

func (e *Engine) textIndexAtXMode(runes []rune, x, size float64, weight FontWeight, mono bool) int {
	if len(runes) == 0 {
		return 0
	}
	bs := graphemeBoundariesOfRunes(runes)
	best := bs[0]
	bestDist := math.Abs(x)
	for k := 1; k < len(bs); k++ {
		b := bs[k]
		w := e.measureTextMode(string(runes[:b]), size, weight, mono).Width
		if d := math.Abs(x - w); d < bestDist {
			bestDist = d
			best = b
		}
	}
	return best
}

// textIndexAtPoint maps a view point inside a text widget to a rune caret index.
func (e *Engine) textIndexAtPoint(n *Node, x, y float64) int {
	if n == nil {
		return 0
	}
	x, y = e.viewPointToLocal(n, x, y)
	cr := n.contentRect()
	if n.kind == kindTextInput {
		display, _, _, _ := e.textInputDisplay(n)
		return e.textIndexAtXMode([]rune(display), x-cr.X+n.scrollX, n.st.FontSize, n.st.FontWeight, n.st.Monospace)
	}
	vLines := e.textAreaVisualLines(n, n.text)
	return e.textAreaRuneIndexAtPoint(n, x, y, n.text, vLines)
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
		d, _, compEnd := n.composedText()
		display, caret = d, compEnd
	}
	lines, contentW := e.textAreaVisualLinesWidth(n, display, cr.W)
	lineH, _ := e.multiLineHeight(n)
	contentH := float64(len(lines)) * lineH
	n.scrollMax = math.Max(0, contentH-cr.H)
	n.scrollXMax = math.Max(0, contentW-cr.W)
	n.scrollY = clamp(n.scrollY, 0, n.scrollMax)
	n.scrollX = clamp(n.scrollX, 0, n.scrollXMax)
	if !revealCaret || cr.W <= 0 || cr.H <= 0 || len(lines) == 0 {
		return
	}

	caretX, _, top := e.textAreaCaretGeometry(n, lines, float64(caret), lineH)
	padX := math.Min(4, cr.W/4)
	if caretX < n.scrollX+padX {
		n.scrollX = math.Max(0, caretX-padX)
	} else if caretX > n.scrollX+cr.W-padX {
		n.scrollX = caretX - (cr.W - padX)
	}
	n.scrollX = clamp(n.scrollX, 0, n.scrollXMax)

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
	caretX := e.measureNodeText(n, runePrefix(display, caret)).Width
	totalW := e.measureNodeText(n, display).Width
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
