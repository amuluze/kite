package ui

import "strings"

// wrapLayoutKey is everything besides the text that decides a wrapped line
// layout. A cached result is valid only for the same key and text.
type wrapLayoutKey struct {
	width    float64
	size     float64
	weight   FontWeight
	mono     bool
	maxLines int
	ellipsis bool
	marker   string
}

// wrapLayoutResult is one node's cached wrapped lines plus the byte offset in
// text where each line starts (needed to resume wrapping after an append).
type wrapLayoutResult struct {
	valid  bool
	key    wrapLayoutKey
	text   string
	lines  []string
	starts []int
}

// wrapAppendEntry is an engine-level recent wrap layout, kept across node
// rebuilds. Markdown re-creates a code block's Wrap node for every streamed
// delta; matching the grown text against this entry keeps earlier lines.
type wrapAppendEntry struct {
	has    bool
	key    wrapLayoutKey
	text   string
	lines  []string
	starts []int
	seq    uint64
}

func (n *Node) wrapLayoutCache() *wrapLayoutResult {
	inter := n.ensureInter()
	if inter.wrapCache == nil {
		inter.wrapCache = &wrapLayoutResult{}
	}
	return inter.wrapCache
}

// wrapNodeLines wraps n.text and caches the result on the node so measure and
// paint (and later layout passes) reuse unchanged lines. A text that only grew
// at the end reuses all earlier lines and wraps from the start of the last one.
func (e *Engine) wrapNodeLines(n *Node, maxWidth float64) []string {
	key := wrapLayoutKey{
		width:    maxWidth,
		size:     n.st.FontSize,
		weight:   n.st.FontWeight,
		mono:     n.st.Monospace,
		maxLines: n.maxLines,
		ellipsis: n.ellipsis,
		marker:   n.ellipsisMarker(),
	}
	text := n.text
	cache := n.wrapLayoutCache()
	if cache.valid && cache.key == key && cache.text == text {
		return cache.lines
	}
	if key.maxLines <= 0 && len(text) > 0 {
		// Same node grew: resume from its last line.
		if cache.valid && cache.key == key && len(cache.lines) > 0 && len(cache.lines) == len(cache.starts) &&
			len(text) > len(cache.text) && strings.HasPrefix(text, cache.text) {
			if lines, starts, ok := e.wrapAppendFrom(cache.text, text, cache.lines, cache.starts, key); ok {
				*cache = wrapLayoutResult{valid: true, key: key, text: text, lines: lines, starts: starts}
				e.rememberWrap(key, text, lines, starts)
				return lines
			}
		}
		// A rebuilt node (e.g. the last Markdown block) grew from a recent
		// layout: resume from that entry's last line.
		for i := range e.wrapAppend {
			entry := &e.wrapAppend[i]
			if !entry.has || entry.key != key || len(entry.lines) != len(entry.starts) || len(entry.lines) == 0 {
				continue
			}
			if len(text) <= len(entry.text) || !strings.HasPrefix(text, entry.text) {
				continue
			}
			if lines, starts, ok := e.wrapAppendFrom(entry.text, text, entry.lines, entry.starts, key); ok {
				*cache = wrapLayoutResult{valid: true, key: key, text: text, lines: lines, starts: starts}
				e.rememberWrap(key, text, lines, starts)
				return lines
			}
		}
	}
	lines, starts := e.wrapTextModeStarts(text, key.size, key.weight, key.width, key.mono, key.maxLines <= 0)
	if key.maxLines > 0 {
		if len(lines) > key.maxLines {
			out := make([]string, key.maxLines)
			copy(out, lines[:key.maxLines])
			if key.ellipsis {
				out[key.maxLines-1] = e.truncateLineEllipsisMode(out[key.maxLines-1], key.width, key.size, key.weight, true, key.mono, key.marker)
			}
			lines = out
		}
		starts = nil
	} else if len(text) > 0 {
		e.rememberWrap(key, text, lines, starts)
	}
	*cache = wrapLayoutResult{valid: true, key: key, text: text, lines: lines, starts: starts}
	return lines
}

// wrapAppendFrom returns the wrapped lines for newText (which starts with
// oldText) by keeping every old line except the last and wrapping again from
// where that last line started. Greedy line breaking only depends on text up
// to each line start, so appending at the end cannot change earlier lines.
func (e *Engine) wrapAppendFrom(oldText, newText string, oldLines []string, oldStarts []int, key wrapLayoutKey) ([]string, []int, bool) {
	if len(oldLines) == 0 || len(oldLines) != len(oldStarts) || !strings.HasPrefix(newText, oldText) {
		return nil, nil, false
	}
	resume := oldStarts[len(oldStarts)-1]
	if resume < 0 || resume > len(newText) || resume > len(oldText) {
		return nil, nil, false
	}
	kept := len(oldLines) - 1
	tailLines, tailStarts := e.wrapTextModeStarts(newText[resume:], key.size, key.weight, key.width, key.mono, true)
	lines := make([]string, 0, kept+len(tailLines))
	lines = append(lines, oldLines[:kept]...)
	lines = append(lines, tailLines...)
	starts := make([]int, 0, kept+len(tailStarts))
	starts = append(starts, oldStarts[:kept]...)
	for _, s := range tailStarts {
		starts = append(starts, resume+s)
	}
	return lines, starts, true
}

func (e *Engine) rememberWrap(key wrapLayoutKey, text string, lines []string, starts []int) {
	if key.maxLines > 0 || key.width <= 0 || len(lines) == 0 || len(lines) != len(starts) {
		return
	}
	e.wrapAppendSeq++
	slot, oldest, empty := -1, 0, -1
	for i := range e.wrapAppend {
		entry := &e.wrapAppend[i]
		if !entry.has {
			if empty < 0 {
				empty = i
			}
			continue
		}
		if entry.key == key {
			slot = i
			break
		}
		if entry.seq < e.wrapAppend[oldest].seq {
			oldest = i
		}
	}
	if slot < 0 {
		if empty >= 0 {
			slot = empty
		} else {
			slot = oldest
		}
	}
	e.wrapAppend[slot] = wrapAppendEntry{has: true, key: key, text: text, lines: lines, starts: starts, seq: e.wrapAppendSeq}
}

// richLinesKey is everything a RichText line layout depends on. spansRev
// changes whenever SetSpans replaces the spans.
type richLinesKey struct {
	spansRev uint64
	maxW     float64
	defSize  float64
	mono     bool
	maxLines int
	ellipsis bool
	marker   string
	epoch    uint64
}

type richLinesCache struct {
	valid bool
	key   richLinesKey
	lines []richLine
}

func (n *Node) richLinesCache() *richLinesCache {
	inter := n.ensureInter()
	if inter.richCache == nil {
		inter.richCache = &richLinesCache{}
	}
	return inter.richCache
}

// richAppendKey identifies a single-span RichText layout eligible for append
// reuse. Only plain spans whose layout depends solely on text + size + weight
// and width are cached; links, colors and multi-span paragraphs take the full
// path.
type richAppendKey struct {
	maxW       float64
	defSize    float64
	mono       bool
	spanSize   float64
	spanWeight FontWeight
}

type richAppendEntry struct {
	has   bool
	key   richAppendKey
	text  string
	lines []richLine
	seq   uint64
}

func richAppendEligible(n *Node, maxW float64) (richAppendKey, Span, bool) {
	if n.maxLines > 0 || maxW <= 0 || len(n.spans) != 1 {
		return richAppendKey{}, Span{}, false
	}
	sp := n.spans[0]
	if sp.Text == "" || sp.Color != nil || sp.OnClick != nil || sp.URL != "" || sp.Underline || sp.Strikethrough {
		return richAppendKey{}, Span{}, false
	}
	if strings.ContainsRune(sp.Text, '\n') {
		return richAppendKey{}, Span{}, false
	}
	return richAppendKey{
		maxW: maxW, defSize: n.baseFontSize(), mono: n.st.Monospace,
		spanSize: sp.FontSize, spanWeight: sp.FontWeight,
	}, sp, true
}

func runeIndexToByte(s string, runeIdx int) (int, bool) {
	if runeIdx < 0 {
		return 0, false
	}
	idx := 0
	for pos := range s {
		if idx == runeIdx {
			return pos, true
		}
		idx++
	}
	if idx == runeIdx {
		return len(s), true
	}
	return 0, false
}

// richAppendLines rewraps only the last line of a single-span RichText whose
// text grew at the end since the recent layout remembered by the engine.
func (e *Engine) richAppendLines(n *Node, maxW, defSize float64, mono bool) ([]richLine, bool) {
	key, sp, ok := richAppendEligible(n, maxW)
	if !ok {
		return nil, false
	}
	text := sp.Text
	for i := range e.richAppend {
		en := &e.richAppend[i]
		if !en.has || en.key != key || len(en.lines) == 0 {
			continue
		}
		if len(text) <= len(en.text) || !strings.HasPrefix(text, en.text) {
			continue
		}
		last := en.lines[len(en.lines)-1]
		if len(last.runs) == 0 {
			continue
		}
		resumeSrc := last.runs[0].srcStart
		byteOff, ok := runeIndexToByte(en.text, resumeSrc)
		if !ok || byteOff >= len(text) {
			continue
		}
		suffix := text[byteOff:]
		sz, wt := richSpanFont(sp, defSize)
		items := make([]richItem, 0, len(suffix))
		srcBase := resumeSrc
		for _, r := range suffix {
			m := e.measureTextMode(string(r), sz, wt, mono)
			items = append(items, richItem{
				r: r, size: sz, weight: wt, color: sp.Color, width: m.Width,
				spanIdx: 0, srcIdx: srcBase, underline: sp.Underline, strike: sp.Strikethrough,
			})
			srcBase++
		}
		tail := e.wrapRichParagraph(items, defSize, mono, maxW)
		lines := make([]richLine, 0, len(en.lines)-1+len(tail))
		lines = append(lines, en.lines[:len(en.lines)-1]...)
		lines = append(lines, tail...)
		e.rememberRichEntry(key, text, lines)
		return lines, true
	}
	return nil, false
}

func (e *Engine) rememberRichAppend(n *Node, maxW, defSize float64, mono bool, lines []richLine) {
	if len(lines) == 0 {
		return
	}
	key, sp, ok := richAppendEligible(n, maxW)
	if !ok || len(lines[len(lines)-1].runs) == 0 {
		return
	}
	e.rememberRichEntry(key, sp.Text, lines)
}

func (e *Engine) rememberRichEntry(key richAppendKey, text string, lines []richLine) {
	e.richAppendSeq++
	slot, oldest, empty := -1, 0, -1
	for i := range e.richAppend {
		entry := &e.richAppend[i]
		if !entry.has {
			if empty < 0 {
				empty = i
			}
			continue
		}
		if entry.key == key {
			slot = i
			break
		}
		if entry.seq < e.richAppend[oldest].seq {
			oldest = i
		}
	}
	if slot < 0 {
		if empty >= 0 {
			slot = empty
		} else {
			slot = oldest
		}
	}
	e.richAppend[slot] = richAppendEntry{has: true, key: key, text: text, lines: lines, seq: e.richAppendSeq}
}
