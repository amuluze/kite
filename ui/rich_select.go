package ui

import (
	"math"
	"strings"
)

// richSourceRunes returns the concatenated span text as a flat rune slice.
// Indices into this slice are the canonical source offsets used by RichText
// selection; '\n' runes are preserved (so copying across paragraphs keeps '\n').
func richSourceRunes(n *Node) []rune {
	if n == nil {
		return nil
	}
	total := 0
	for _, sp := range n.spans {
		total += len([]rune(sp.Text))
	}
	out := make([]rune, 0, total)
	for _, sp := range n.spans {
		out = append(out, []rune(sp.Text)...)
	}
	return out
}

type richSelRun struct {
	x, w     float64
	text     []rune
	size     float64
	weight   FontWeight
	srcStart int
	srcLen   int
}

type richSelLine struct {
	top, h         float64
	runs           []richSelRun
	srcMin, srcMax int
}

// richSelectionLines lays out visible (non-ellipsis) runs per display line with
// exact source rune offsets, sharing richLineGeometry with richPlacedRuns.
func (e *Engine) richSelectionLines(n *Node) []richSelLine {
	cr := n.contentRect()
	if cr.W <= 0 || cr.H <= 0 {
		return nil
	}
	lines := e.richLines(n, cr.W)
	out := make([]richSelLine, 0, len(lines))
	y := cr.Y
	prevEnd := 0
	for _, line := range lines {
		x, _, lh := e.richLineGeometry(n, cr, line, y)
		info := richSelLine{top: y, h: lh}
		lineStart, lineEnd := -1, -1
		rx := x
		for _, r := range line.runs {
			rw := r.width
			if r.srcStart >= 0 {
				sr := len([]rune(r.text))
				if sr > 0 {
					info.runs = append(info.runs, richSelRun{
						x: rx, w: rw, text: []rune(r.text), size: r.size, weight: r.weight,
						srcStart: r.srcStart, srcLen: sr,
					})
					if lineStart < 0 {
						lineStart = r.srcStart
					}
					lineEnd = r.srcStart + sr
				}
			}
			rx += rw
		}
		if lineStart < 0 {
			// Empty paragraph (or fully trimmed line): place caret at the cursor
			// immediately after the previous visible line.
			info.srcMin, info.srcMax = prevEnd, prevEnd
		} else {
			info.srcMin, info.srcMax = lineStart, lineEnd
			prevEnd = lineEnd
		}
		out = append(out, info)
		y += lh
	}
	return out
}

func (e *Engine) richIndexAtPoint(n *Node, x, y float64) int {
	if n == nil || n.kind != kindRichText {
		return 0
	}
	x, y = e.viewPointToLocal(n, x, y)
	infos := e.richSelectionLines(n)
	if len(infos) == 0 {
		return 0
	}
	li := len(infos) - 1
	for i, info := range infos {
		if y < info.top+info.h {
			li = i
			break
		}
	}
	info := infos[li]
	if len(info.runs) == 0 {
		return info.srcMin
	}
	for i, r := range info.runs {
		if x < r.x+r.w || i == len(info.runs)-1 {
			col := e.textIndexAtXMode(r.text, x-r.x, r.size, r.weight, n.st.Monospace)
			if col > r.srcLen {
				col = r.srcLen
			}
			res := r.srcStart + col
			if res < info.srcMin {
				res = info.srcMin
			}
			if res > info.srcMax {
				res = info.srcMax
			}
			return res
		}
	}
	return info.srcMax
}

func (e *Engine) paintRichSelection(n *Node, s *Scene) {
	if n == nil || n.kind != kindRichText || !n.textSelectable || n.effectiveDisabled() {
		return
	}
	total := len(richSourceRunes(n))
	a, b := n.staticSelBounds(total)
	if a >= b {
		return
	}
	cr := n.contentRect()
	if cr.W <= 0 || cr.H <= 0 {
		return
	}
	col := n.resolvedTheme().Accent.WithAlpha(0.25)
	for _, info := range e.richSelectionLines(n) {
		top := math.Max(info.top, cr.Y)
		bottom := math.Min(info.top+info.h, cr.Y+cr.H)
		if bottom <= top {
			continue
		}
		for _, r := range info.runs {
			lo, hi := max(a, r.srcStart), min(b, r.srcStart+r.srcLen)
			if hi <= lo {
				continue
			}
			ca := min(max(lo-r.srcStart, 0), len(r.text))
			cb := min(max(hi-r.srcStart, 0), len(r.text))
			if ca >= cb {
				continue
			}
			x1 := r.x
			if ca > 0 {
				x1 += e.measureTextMode(string(r.text[:ca]), r.size, r.weight, n.st.Monospace).Width
			}
			x2 := x1 + e.measureTextMode(string(r.text[ca:cb]), r.size, r.weight, n.st.Monospace).Width
			x1 = math.Max(x1, cr.X)
			x2 = math.Min(x2, cr.X+cr.W)
			if x2 <= x1 {
				continue
			}
			s.Ops = append(s.Ops, Op{
				Kind:  OpRect,
				Rect:  Rect{X: x1, Y: top, W: x2 - x1, H: bottom - top},
				Color: col,
			})
		}
	}
}

func (e *Engine) richSelectKey(n *Node, ev KeyEvent) bool {
	if n == nil || !n.textSelectable {
		return false
	}
	runes := richSourceRunes(n)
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
			return true // read-only text never deletes on Cut
		}
	}
	if ev.Key == "Escape" {
		n.clearStaticSelection()
		if !n.hasLinkSpans() {
			e.setFocused(nil)
		}
		return true
	}
	if n.hasLinkSpans() && ev.Mods&ModShift == 0 && n.roSelA == n.roSelB {
		// No active text selection and no Shift: leave arrow/Home/End to link navigation.
		return false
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
	}
	return false
}
