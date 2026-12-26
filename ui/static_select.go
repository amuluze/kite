package ui

import (
	"math"
	"strings"
)

// Selectable makes static Text, Wrap, or RichText selectable with the mouse
// (click-drag, Shift-click, double-click word, triple-click all) and supports
// Cmd/Ctrl+A select-all and Cmd/Ctrl+C copy while it has focus. It never edits
// text or span content; on Text/Wrap and link-less RichText it stays out of the
// Tab focus chain (like native read-only labels) and shows an I-beam cursor.
// On RichText that contains links, Tab focus for link navigation is preserved
// (link keys still navigate links while text selection is collapsed and Shift
// is not held; plain click on a link without dragging still activates it).
func (n *Node) Selectable(on ...bool) *Node {
	if n == nil || (n.kind != kindText && n.kind != kindWrap && n.kind != kindRichText) {
		return n
	}
	b := true
	if len(on) > 0 {
		b = on[0]
	}
	if n.textSelectable == b {
		return n
	}
	n.textSelectable = b
	if !b {
		n.roSelA, n.roSelB = 0, 0
		if n.engine != nil {
			if n.engine.roSelDrag == n {
				n.engine.roSelDrag = nil
			}
			if n.engine.focused == n {
				n.engine.setFocused(nil)
			}
		}
	}
	n.paintChanged()
	return n
}

func (n *Node) clearStaticSelection() {
	if n == nil {
		return
	}
	n.roSelA, n.roSelB = 0, 0
	n.paintChanged()
}

func (n *Node) staticSelBounds(total int) (int, int) {
	a, b := n.roSelA, n.roSelB
	if a < 0 {
		a = 0
	} else if a > total {
		a = total
	}
	if b < 0 {
		b = 0
	} else if b > total {
		b = total
	}
	if a > b {
		return b, a
	}
	return a, b
}

type staticLineInfo struct {
	text             string
	lineRunes        []rune
	srcStart, srcLen int
	x, top, baseline float64
	w, h             float64
}

// staticLineInfos returns display lines with exact source rune spans matching
// how paintText/emitText and paintWrap position them.
func (e *Engine) staticLineInfos(n *Node) []staticLineInfo {
	cr := n.contentRect()
	if cr.W <= 0 {
		return nil
	}
	if n.kind == kindText {
		if n.text == "" {
			return nil
		}
		m := e.measureNodeText(n, n.text)
		lineH := math.Ceil(m.Ascent + m.Descent)
		if lineH <= 0 {
			lineH = n.st.FontSize
		}
		baseX := cr.X
		switch n.st.TextAlign {
		case TextCenter:
			baseX += (cr.W - m.Width) / 2
		case TextEnd:
			baseX += cr.W - m.Width
		}
		line := n.text
		baseline := cr.Y + (cr.H-lineH)/2 + m.Ascent
		return []staticLineInfo{{
			text: line, lineRunes: []rune(line), srcStart: 0, srcLen: len([]rune(line)),
			x: baseX, top: baseline - m.Ascent, baseline: baseline, w: m.Width, h: m.Ascent + m.Descent,
		}}
	}

	lines := e.wrapLinesMode(n.text, n.st.FontSize, n.st.FontWeight, cr.W, n.maxLines, n.ellipsis, n.st.Monospace, n.ellipsisMarker())
	lineH, m := e.multiLineHeight(n)
	srcRunes := []rune(n.text)
	cursor := 0
	out := make([]staticLineInfo, 0, len(lines))
	for _, ls := range lines {
		probe := ls
		srcStart, srcLen := cursor, 0
		idx := -1
		if cursor <= len(srcRunes) && probe != "" {
			sub := string(srcRunes[cursor:])
			byteIdx := strings.Index(sub, probe)
			if byteIdx >= 0 {
				idx = byteIdx
			}
		}
		if mark := n.ellipsisMarker(); idx < 0 && mark != "" && strings.HasSuffix(ls, mark) {
			probe = strings.TrimSuffix(ls, mark)
			if probe != "" && cursor <= len(srcRunes) {
				sub := string(srcRunes[cursor:])
				if bi := strings.Index(sub, probe); bi >= 0 {
					idx = bi
				}
			}
		}
		if probe != "" && idx >= 0 {
			prefixBytes := string(srcRunes[cursor:])[:idx]
			srcStart = cursor + len([]rune(prefixBytes))
			srcLen = len([]rune(probe))
		} else {
			srcStart = cursor
			srcLen = 0
		}
		cursor = srcStart + srcLen
		if cursor > len(srcRunes) {
			cursor = len(srcRunes)
		}

		lm := e.measureNodeText(n, ls)
		x := cr.X
		switch n.st.TextAlign {
		case TextCenter:
			x += (cr.W - lm.Width) / 2
		case TextEnd:
			x += cr.W - lm.Width
		}
		baseline := cr.Y + float64(len(out))*lineH + m.Ascent
		out = append(out, staticLineInfo{
			text: ls, lineRunes: []rune(ls), srcStart: srcStart, srcLen: srcLen,
			x: x, top: baseline - m.Ascent, baseline: baseline, w: lm.Width, h: lineH,
		})
	}
	return out
}

func (e *Engine) staticIndexAtPoint(n *Node, x, y float64) int {
	if n == nil {
		return 0
	}
	x, y = e.viewPointToLocal(n, x, y)
	runesLen := len([]rune(n.text))
	infos := e.staticLineInfos(n)
	if len(infos) == 0 || runesLen == 0 {
		return 0
	}
	cr := n.contentRect()
	var info staticLineInfo
	if n.kind == kindText {
		info = infos[0]
	} else {
		lineH := infos[0].h
		if lineH <= 0 {
			lineH = n.st.FontSize
		}
		li := int(math.Floor((y - cr.Y) / lineH))
		if li < 0 {
			li = 0
		}
		if li >= len(infos) {
			li = len(infos) - 1
		}
		info = infos[li]
	}
	col := e.textIndexAtXMode(info.lineRunes, x-info.x, n.st.FontSize, n.st.FontWeight, n.st.Monospace)
	if col > info.srcLen {
		col = info.srcLen
	}
	res := info.srcStart + col
	if res < 0 {
		return 0
	}
	if res > runesLen {
		return runesLen
	}
	return res
}

// paintStaticSelection emits translucent Accent selection rectangles before
// the node's glyphs are drawn. Returns nothing; called from paintNode.
func (e *Engine) paintStaticSelection(n *Node, s *Scene) {
	e.paintStaticSelectionVisible(n, s, 0, 0)
}

func (e *Engine) paintStaticSelectionVisible(n *Node, s *Scene, clipTop, clipBottom float64) {
	if n == nil || !n.textSelectable || n.effectiveDisabled() {
		return
	}
	total := len([]rune(n.text))
	a, b := n.staticSelBounds(total)
	if a >= b {
		return
	}
	cr := n.contentRect()
	if cr.W <= 0 || cr.H <= 0 {
		return
	}
	col := n.resolvedTheme().Accent.WithAlpha(0.25)
	for _, info := range e.staticLineInfos(n) {
		lo, hi := max(a, info.srcStart), min(b, info.srcStart+info.srcLen)
		if hi <= lo {
			continue
		}
		if clipBottom > clipTop && (info.top+info.h < clipTop || info.top > clipBottom) {
			continue
		}
		ca, cb := lo-info.srcStart, hi-info.srcStart
		if ca > len(info.lineRunes) {
			ca = len(info.lineRunes)
		}
		if cb > len(info.lineRunes) {
			cb = len(info.lineRunes)
		}
		x1 := info.x
		if ca > 0 {
			x1 += e.measureNodeText(n, string(info.lineRunes[:ca])).Width
		}
		x2 := info.x
		if cb > 0 {
			x2 += e.measureNodeText(n, string(info.lineRunes[:cb])).Width
		}
		// Clip highlight horizontally to the content box.
		x1 = math.Max(x1, cr.X)
		x2 = math.Min(x2, cr.X+cr.W)
		if x2 <= x1 {
			continue
		}
		s.Ops = append(s.Ops, Op{
			Kind:  OpRect,
			Rect:  Rect{X: x1, Y: info.top, W: x2 - x1, H: info.h},
			Color: col,
		})
	}
}

func wordSpanAtRunes(runes []rune, idx int) (int, int) {
	if idx < 0 || idx > len(runes) {
		return 0, 0
	}
	if len(runes) == 0 {
		return 0, 0
	}
	probe := idx
	if probe == len(runes) || !isWordRune(runes[probe]) {
		if probe > 0 && isWordRune(runes[probe-1]) {
			probe--
		} else {
			return idx, idx
		}
	}
	a, b := probe, probe
	for a > 0 && isWordRune(runes[a-1]) {
		a--
	}
	for b < len(runes) && isWordRune(runes[b]) {
		b++
	}
	return a, b
}

func (e *Engine) staticKey(n *Node, ev KeyEvent) bool {
	if !n.textSelectable {
		return false
	}
	runes := []rune(n.text)
	total := len(runes)
	low := strings.ToLower(ev.Text)
	if ev.Mods&(ModCmd|ModCtrl) != 0 {
		switch low {
		case "a":
			n.roSelA, n.roSelB = 0, total
			n.paintChanged()
			e.invalidateNow()
			return true
		case "c":
			a, b := n.staticSelBounds(total)
			if a < b && e.clipboard != nil {
				e.clipboard.WriteText(string(runes[a:b]))
			}
			return true
		case "x":
			// Read-only text never deletes on Cut; consume to avoid side effects.
			return true
		}
	}
	shift := ev.Mods&ModShift != 0
	moveFocus := func(target int) {
		if target < 0 {
			target = 0
		} else if target > total {
			target = total
		}
		if shift {
			n.roSelB = target
		} else {
			n.roSelA, n.roSelB = target, target
		}
		n.paintChanged()
		e.invalidateNow()
	}
	switch ev.Key {
	case "Left":
		if !shift {
			a, b := n.staticSelBounds(total)
			if a < b {
				n.roSelA, n.roSelB = a, a
				n.paintChanged()
				e.invalidateNow()
				return true
			}
		}
		moveFocus(min(n.roSelB, total) - 1)
		return true
	case "Right":
		if !shift {
			a, b := n.staticSelBounds(total)
			if a < b {
				n.roSelA, n.roSelB = b, b
				n.paintChanged()
				e.invalidateNow()
				return true
			}
		}
		moveFocus(max(0, min(n.roSelB, total)) + 1)
		return true
	case "Home":
		moveFocus(0)
		return true
	case "End":
		moveFocus(total)
		return true
	case "Escape":
		n.clearStaticSelection()
		e.setFocused(nil)
		return true
	}
	return false
}
