package ui

import "math"

// Span is one styled run inside a RichText node.
//   - FontSize <= 0 inherits the node's FontSize.
//   - FontWeight defaults to WeightRegular (zero value).
//   - Color may be nil (inherit node Foreground, or Muted when disabled),
//     a concrete Color, or a semantic ThemeColor resolved against the current
//     theme at paint time.
//   - OnClick or URL makes the run an inline link: it is underlined and
//     activates when pressed and released on the same link run. Activation
//     invokes OnClick when non-nil; otherwise a non-empty URL is passed to the
//     Engine URL opener (installed via SetURLOpener). A RichText with links
//     joins Tab focus as one group: Left/Right/Up/Down and Home/End switch the
//     focused link span, Enter/Space activates it, and Tab moves out.
type Span struct {
	Text          string
	FontSize      float64
	FontWeight    FontWeight
	Color         any
	OnClick       func()
	URL           string
	Underline     bool
	Strikethrough bool
}

// LinkSpan returns a convenience hyperlink Span with Accent color and the
// given click callback (underlined at paint time as an inline link).
func LinkSpan(text string, onClick func()) Span {
	return Span{Text: text, Color: ThemeAccent, OnClick: onClick}
}

// URLLinkSpan returns a convenience hyperlink Span with Accent color and URL.
// Clicking it opens the URL through the Engine's URL opener (macOS NSWorkspace
// by default in kite apps) when no OnClick override is set on the Span.
func URLLinkSpan(text, url string) Span {
	return Span{Text: text, Color: ThemeAccent, URL: url}
}

// SetURLOpener installs the handler for RichText Span URLs that have no
// OnClick callback. kite apps wire this to NSWorkspace openURL by default.
func (e *Engine) SetURLOpener(fn func(string)) {
	if e == nil {
		return
	}
	e.urlOpener = fn
}

func (e *Engine) activateRichLink(n *Node, idx int) {
	if !n.runIsLink(idx) {
		return
	}
	sp := n.spans[idx]
	if sp.OnClick != nil {
		sp.OnClick()
		return
	}
	if sp.URL != "" && e.urlOpener != nil {
		e.urlOpener(sp.URL)
	}
}

func (s Span) clickableLink() bool { return s.OnClick != nil || s.URL != "" }

func (n *Node) hasLinkSpans() bool {
	if n == nil || n.kind != kindRichText {
		return false
	}
	for _, sp := range n.spans {
		if sp.clickableLink() {
			return true
		}
	}
	return false
}

func (n *Node) runIsLink(idx int) bool {
	return n != nil && idx >= 0 && idx < len(n.spans) && n.spans[idx].clickableLink()
}

func (n *Node) linkSpanIndices() []int {
	if n == nil || n.kind != kindRichText {
		return nil
	}
	var out []int
	for i, sp := range n.spans {
		if sp.clickableLink() {
			out = append(out, i)
		}
	}
	return out
}

func (n *Node) activeLinkSpan() (int, bool) {
	if n == nil || n.kind != kindRichText {
		return 0, false
	}
	if n.linkFocusIdx >= 0 && n.linkFocusIdx < len(n.spans) && n.spans[n.linkFocusIdx].clickableLink() {
		return n.linkFocusIdx, true
	}
	for i, sp := range n.spans {
		if sp.clickableLink() {
			return i, true
		}
	}
	return 0, false
}

func (e *Engine) moveRichLinkFocus(n *Node, links []int, delta int) {
	if len(links) == 0 {
		return
	}
	cur, _ := n.activeLinkSpan()
	pos := 0
	for i, idx := range links {
		if idx == cur {
			pos = i
			break
		}
	}
	next := pos + delta
	if next < 0 {
		next = 0
	} else if next >= len(links) {
		next = len(links) - 1
	}
	n.linkFocusIdx = links[next]
	e.invalidateNow()
}

type richItem struct {
	r         rune
	size      float64
	weight    FontWeight
	color     any
	width     float64
	spanIdx   int
	srcIdx    int
	underline bool
	strike    bool
}

type richRun struct {
	text      string
	size      float64
	weight    FontWeight
	color     any
	width     float64
	spanIdx   int
	srcStart  int // source rune offset in concatenated spans, or -1 for ellipsis glyph
	underline bool
	strike    bool
}

type richPlacedRun struct {
	run      richRun
	x        float64
	top      float64
	baseline float64
	h        float64
}

type richLine struct {
	runs    []richRun
	width   float64
	ascent  float64
	descent float64
}

// RichText builds an inline multi-style text block that wraps runs at word and
// CJK boundaries like Wrap while preserving per-run font size, weight, and
// color. It supports .MaxLines, .TextAlign, and node padding/background styles.
func RichText(spans ...Span) *Node {
	n := newElement(kindRichText)
	n.spans = append([]Span(nil), spans...)
	n.st.FontSize = n.resolvedTheme().Metrics.FontSizeBody
	n.st.FontWeight = WeightRegular
	n.st.Foreground = n.resolvedTheme().Text
	return n
}

// SetSpans replaces all spans in place and invalidates layout and painting.
func (n *Node) SetSpans(spans ...Span) *Node {
	if n == nil || n.kind != kindRichText {
		return n
	}
	n.spans = append([]Span(nil), spans...)
	n.spansRev++
	n.roSelA, n.roSelB = 0, 0
	if n.engine != nil {
		if n.engine.roSelDrag == n {
			n.engine.roSelDrag = nil
		}
		n.engine.layoutNodeChanged(n, true)
	} else {
		n.layoutDirty = true
		n.measureDirty = true
	}
	return n
}

func (n *Node) baseFontSize() float64 {
	if n.st.FontSize > 0 {
		return n.st.FontSize
	}
	return n.resolvedTheme().Metrics.FontSizeBody
}

func richSpanFont(sp Span, defSize float64) (float64, FontWeight) {
	sz := sp.FontSize
	if sz <= 0 {
		sz = defSize
	}
	return sz, sp.FontWeight
}

func (e *Engine) richParagraphs(n *Node) [][]richItem {
	defSize := n.baseFontSize()
	var paras [][]richItem
	var cur []richItem
	srcPos := 0
	for si, sp := range n.spans {
		sz, wt := richSpanFont(sp, defSize)
		for _, r := range sp.Text {
			if r == '\n' {
				paras = append(paras, cur)
				cur = nil
				srcPos++
				continue
			}
			m := e.measureTextMode(string(r), sz, wt, n.st.Monospace)
			cur = append(cur, richItem{r: r, size: sz, weight: wt, color: sp.Color, width: m.Width, spanIdx: si, srcIdx: srcPos, underline: sp.Underline, strike: sp.Strikethrough})
			srcPos++
		}
	}
	paras = append(paras, cur)
	return paras
}

func trimRightRichSpace(items []richItem) []richItem {
	end := len(items)
	for end > 0 && items[end-1].r == ' ' {
		end--
	}
	return items[:end]
}

func sameRichColor(a, b any) bool {
	switch x := a.(type) {
	case nil:
		return b == nil
	case Color:
		y, ok := b.(Color)
		return ok && x == y
	case ThemeColor:
		y, ok := b.(ThemeColor)
		return ok && x == y
	default:
		return false
	}
}

func (e *Engine) makeRichLine(items []richItem, defSize float64, defWeight FontWeight, mono bool) richLine {
	var line richLine
	for i := 0; i < len(items); {
		j := i + 1
		for j < len(items) && items[j].spanIdx == items[i].spanIdx && items[j].size == items[i].size && items[j].weight == items[i].weight && sameRichColor(items[j].color, items[i].color) {
			j++
		}
		text := stringRichRunes(items[i:j])
		w := e.measureTextMode(text, items[i].size, items[i].weight, mono).Width
		m := e.measureTextMode("x", items[i].size, items[i].weight, mono)
		line.runs = append(line.runs, richRun{
			text: text, size: items[i].size, weight: items[i].weight, color: items[i].color, width: w, spanIdx: items[i].spanIdx,
			srcStart: items[i].srcIdx, underline: items[i].underline, strike: items[i].strike,
		})
		line.width += w
		if m.Ascent > line.ascent {
			line.ascent = m.Ascent
		}
		if m.Descent > line.descent {
			line.descent = m.Descent
		}
		i = j
	}
	if line.ascent+line.descent <= 0 {
		m := e.measureTextMode("x", defSize, defWeight, mono)
		line.ascent, line.descent = m.Ascent, m.Descent
		if line.ascent+line.descent <= 0 {
			line.ascent, line.descent = defSize*0.8, defSize*0.2
		}
	}
	return line
}

func stringRichRunes(items []richItem) string {
	out := make([]rune, len(items))
	for i, it := range items {
		out[i] = it.r
	}
	return string(out)
}

// richLines lays out the node's spans into lines wrapped to maxW (content
// width) and applies MaxLines/ellipsis consistently for measure and paint.
func (e *Engine) richLines(n *Node, maxW float64) []richLine {
	defSize := n.baseFontSize()
	mono := n.st.Monospace
	key := richLinesKey{
		spansRev: n.spansRev,
		maxW:     maxW,
		defSize:  defSize,
		mono:     mono,
		maxLines: n.maxLines,
		ellipsis: n.ellipsis,
		marker:   n.ellipsisMarker(),
		epoch:    e.measureEpoch,
	}
	cache := n.richLinesCache()
	if cache.valid && cache.key == key {
		return cache.lines
	}
	if lines, ok := e.richAppendLines(n, maxW, defSize, mono); ok {
		*cache = richLinesCache{valid: true, key: key, lines: lines}
		return lines
	}
	paras := e.richParagraphs(n)
	lines := make([]richLine, 0, len(paras))
	for _, para := range paras {
		if len(para) == 0 {
			lines = append(lines, e.makeRichLine(nil, defSize, WeightRegular, mono))
			continue
		}
		lines = append(lines, e.wrapRichParagraph(para, defSize, mono, maxW)...)
	}

	if n.maxLines <= 0 || len(lines) > n.maxLines {
		if n.maxLines > 0 {
			lines = e.truncateRichLines(lines, n, defSize, mono, maxW)
		} else {
			e.rememberRichAppend(n, maxW, defSize, mono, lines)
		}
		*cache = richLinesCache{valid: true, key: key, lines: lines}
		return lines
	}
	e.rememberRichAppend(n, maxW, defSize, mono, lines)
	*cache = richLinesCache{valid: true, key: key, lines: lines}
	return lines
}

// wrapRichParagraph wraps one paragraph of rich items to maxW.
func (e *Engine) wrapRichParagraph(para []richItem, defSize float64, mono bool, maxW float64) []richLine {
	lines := make([]richLine, 0, 1)
	start, width, lastSpace := 0, 0.0, -1
	for i := 0; i < len(para); {
		rw := para[i].width
		if maxW > 0 && width+rw > maxW && i > start {
			if para[i].r == ' ' {
				lines = append(lines, e.makeRichLine(trimRightRichSpace(para[start:i]), defSize, WeightRegular, mono))
				start = i + 1
				width, lastSpace = 0, -1
				i++
				continue
			}
			if lastSpace >= start {
				lines = append(lines, e.makeRichLine(trimRightRichSpace(para[start:lastSpace]), defSize, WeightRegular, mono))
				start = lastSpace + 1
			} else {
				lines = append(lines, e.makeRichLine(para[start:i], defSize, WeightRegular, mono))
				start = i
			}
			width, lastSpace = 0, -1
			for j := start; j < i; j++ {
				width += para[j].width
				if para[j].r == ' ' {
					lastSpace = j
				}
			}
			continue
		}
		if para[i].r == ' ' {
			lastSpace = i
		}
		width += rw
		i++
	}
	if start < len(para) {
		rest := trimRightRichSpace(para[start:])
		if len(rest) > 0 || start == 0 {
			lines = append(lines, e.makeRichLine(rest, defSize, WeightRegular, mono))
		}
	}
	return lines
}

// truncateRichLines applies MaxLines and the optional ellipsis to lines.
func (e *Engine) truncateRichLines(lines []richLine, n *Node, defSize float64, mono bool, maxW float64) []richLine {
	if n.maxLines <= 0 || len(lines) <= n.maxLines {
		return lines
	}
	out := make([]richLine, n.maxLines)
	copy(out, lines[:n.maxLines])
	last := &out[n.maxLines-1]
	last.runs = append([]richRun(nil), last.runs...)

	if n.ellipsis {
		ellSize, ellWeight, ellColor := defSize, WeightRegular, any(nil)
		if len(last.runs) > 0 {
			lr := last.runs[len(last.runs)-1]
			ellSize, ellWeight, ellColor = lr.size, lr.weight, lr.color
		}
		mark := n.ellipsisMarker()
		ellWidth := e.measureTextMode(mark, ellSize, ellWeight, mono).Width
		if maxW <= 0 || last.width+ellWidth <= maxW {
			last.runs = append(last.runs, richRun{text: mark, size: ellSize, weight: ellWeight, color: ellColor, width: ellWidth, spanIdx: -1, srcStart: -1})
		} else if ellWidth <= maxW {
			// Trim trailing runes from the last line until "…" fits within maxW.
			totalRunes := 0
			for _, r := range last.runs {
				totalRunes += len([]rune(r.text))
			}
			for removed := 0; removed < totalRunes && last.width+ellWidth > maxW; removed++ {
				ri := len(last.runs) - 1
				for ri >= 0 && len(last.runs[ri].text) == 0 {
					ri--
				}
				if ri < 0 {
					break
				}
				rr := []rune(last.runs[ri].text)
				last.runs[ri].text = string(rr[:len(rr)-1])
				if last.runs[ri].text == "" {
					last.runs = last.runs[:ri]
				} else {
					last.runs[ri].width = e.measureTextMode(last.runs[ri].text, last.runs[ri].size, last.runs[ri].weight, mono).Width
				}
				last.width = 0
				for _, r := range last.runs {
					last.width += r.width
				}
			}
			last.runs = append(last.runs, richRun{text: mark, size: ellSize, weight: ellWeight, color: ellColor, width: ellWidth, spanIdx: -1, srcStart: -1})
		}
	}
	last.width, last.ascent, last.descent = 0, 0, 0
	for _, r := range last.runs {
		last.width += r.width
		m := e.measureTextMode("x", r.size, r.weight, mono)
		if m.Ascent > last.ascent {
			last.ascent = m.Ascent
		}
		if m.Descent > last.descent {
			last.descent = m.Descent
		}
	}
	if last.ascent+last.descent <= 0 {
		m := e.measureTextMode("x", defSize, WeightRegular, mono)
		last.ascent, last.descent = m.Ascent, m.Descent
	}
	return out
}

func richRunColor(color any, n *Node, th *Theme) Color {
	disabled := n.effectiveDisabled()
	switch c := color.(type) {
	case Color:
		return c
	case ThemeColor:
		return th.color(c)
	default:
		if disabled {
			return th.Muted
		}
		return n.st.Foreground
	}
}

func (e *Engine) richLineGeometry(n *Node, cr Rect, line richLine, y float64) (x, baseline, lh float64) {
	lh = line.ascent + line.descent
	if lh <= 0 {
		m := e.measureTextMode("x", n.baseFontSize(), WeightRegular, n.st.Monospace)
		lh = m.Ascent + m.Descent
	}
	x = cr.X
	switch n.st.TextAlign {
	case TextCenter:
		x += (cr.W - line.width) / 2
	case TextEnd:
		x += cr.W - line.width
	}
	return x, y + line.ascent, lh
}

// richPlacedRuns computes absolute positions for each painted run using the
// exact same geometry shared by painting and link hit-testing.
func (e *Engine) richPlacedRuns(n *Node, cr Rect) []richPlacedRun {
	lines := e.richLines(n, cr.W)
	var placed []richPlacedRun
	y := cr.Y
	for _, line := range lines {
		x, baseline, lh := e.richLineGeometry(n, cr, line, y)
		for _, run := range line.runs {
			placed = append(placed, richPlacedRun{run: run, x: x, top: y, baseline: baseline, h: lh})
			x += run.width
		}
		y += lh
	}
	return placed
}

func (e *Engine) richLinkSpanAtPoint(n *Node, x, y float64) int {
	if n == nil || n.kind != kindRichText {
		return -1
	}
	x, y = e.viewPointToLocal(n, x, y)
	cr := n.contentRect()
	if !cr.Contains(x, y) {
		return -1
	}
	for _, pr := range e.richPlacedRuns(n, cr) {
		if !n.runIsLink(pr.run.spanIdx) {
			continue
		}
		r := Rect{X: pr.x, Y: pr.top, W: pr.run.width, H: pr.h}
		// Intersect with the visible content area so clipped runs don't respond.
		if r.Contains(x, y) && y >= pr.top && y < cr.Y+cr.H {
			return pr.run.spanIdx
		}
	}
	return -1
}

func (e *Engine) paintRichText(n *Node, s *Scene) {
	cr := n.contentRect()
	if cr.W <= 0 || cr.H <= 0 {
		return
	}
	th := n.resolvedTheme()
	placed := e.richPlacedRuns(n, cr)
	s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: cr})
	e.paintRichSelection(n, s)
	for _, pr := range placed {
		run := pr.run
		col := richRunColor(run.color, n, th)
		isLink := n.runIsLink(run.spanIdx)
		if isLink && e.dragLinkNode == n && e.dragLinkSpan == run.spanIdx {
			s.Ops = append(s.Ops, Op{
				Kind:  OpRect,
				Rect:  Rect{X: pr.x, Y: pr.top, W: run.width, H: pr.h},
				Color: th.Hover,
			})
		}
		if run.text != "" {
			s.Ops = append(s.Ops, Op{
				Kind:       textOpKind(n.st.Monospace),
				X:          pr.x,
				Y:          pr.baseline,
				Text:       run.text,
				FontSize:   run.size,
				FontWeight: run.weight,
				Color:      col,
			})
		}
		if (isLink || run.underline) && run.width > 0 {
			underlineY := pr.baseline + max(1, math.Min(3, run.size*0.12))
			s.Ops = append(s.Ops, Op{
				Kind: OpLine, X: pr.x, Y: underlineY, X2: pr.x + run.width, Y2: underlineY,
				Width: 1, Color: col,
			})
		}
		if run.strike && run.width > 0 {
			strikeY := pr.baseline - run.size*0.28
			s.Ops = append(s.Ops, Op{
				Kind: OpLine, X: pr.x, Y: strikeY, X2: pr.x + run.width, Y2: strikeY,
				Width: 1, Color: col,
			})
		}
	}
	if n.focused && !n.effectiveDisabled() && (!n.textSelectable || (n.linkFocusIdx >= 0 && n.roSelA == n.roSelB)) {
		if idx, ok := n.activeLinkSpan(); ok {
			for _, pr := range placed {
				if pr.run.spanIdx == idx && pr.run.width > 0 {
					s.Ops = append(s.Ops, Op{
						Kind:   OpStrokeRect,
						Rect:   Rect{X: pr.x - 2, Y: pr.top, W: pr.run.width + 4, H: pr.h},
						Radius: 3,
						Color:  th.Focus,
						Width:  1.5,
					})
				}
			}
		}
	}
	s.Ops = append(s.Ops, Op{Kind: OpUnclip})
}
