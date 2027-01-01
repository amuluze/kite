//go:build darwin && !ios

package macos

import (
	"math"
	"sync"
	"unicode/utf8"

	"github.com/amuluze/kite/ui"
)

type textSpanBoundsKey struct {
	text   string
	size   float64
	ls     float64
	weight ui.FontWeight
	mono   bool
}

// Cached text bounds are relative to the op's own origin: the same glyph
// sequence appears at many absolute positions in one window, so absolute
// coordinates must never be shared across hits.
type textSpanBounds struct {
	dx, dy, w, h float64
}

var textSpanBoundsCache struct {
	mu sync.Mutex
	m  map[textSpanBoundsKey]textSpanBounds
}

// sceneSpanTable precomputes, purely in Go, conservative bounds for balanced
// push..pop blocks and leaf draw ops so damage-filtered painting can skip whole
// spans without ever unbalancing CG state. Pop ops always have skipOK == false.
type sceneSpanTable struct {
	bounds []ui.Rect
	end    []int
	skipOK []bool
}

type spanStackFrame struct {
	start    int
	kind     ui.OpKind
	bounds   ui.Rect
	nonEmpty bool
	skipOK   bool // false inside a transform scope (local coords unknown)
}

func paintRectsIntersect(a, b ui.Rect) bool {
	if a.W <= 0 || a.H <= 0 || b.W <= 0 || b.H <= 0 {
		return false
	}
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func paintUnionRect(a, b ui.Rect) ui.Rect {
	if b.W <= 0 || b.H <= 0 {
		return a
	}
	if a.W <= 0 || a.H <= 0 {
		return b
	}
	x0 := math.Min(a.X, b.X)
	y0 := math.Min(a.Y, b.Y)
	x1 := math.Max(a.X+a.W, b.X+b.W)
	y1 := math.Max(a.Y+a.H, b.Y+b.H)
	return ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

func paintExpandRect(r ui.Rect, pad float64) ui.Rect {
	if pad <= 0 || r.W <= 0 || r.H <= 0 {
		return r
	}
	return r.Inset(-pad)
}

func leafOpPaintBounds(op ui.Op, scene ui.Scene) (ui.Rect, bool) {
	switch op.Kind {
	case ui.OpRect, ui.OpClip, ui.OpImage, ui.OpLinearGradient:
		return paintExpandRect(op.Rect, 2), true
	case ui.OpStrokeRect:
		return paintExpandRect(op.Rect, op.Width+2), true
	case ui.OpLine:
		w := math.Max(0, op.Width)
		x0 := math.Min(op.X, op.X2)
		y0 := math.Min(op.Y, op.Y2)
		x1 := math.Max(op.X, op.X2)
		y1 := math.Max(op.Y, op.Y2)
		r := ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
		return paintExpandRect(r, w/2+4), true
	case ui.OpText, ui.OpTextMono:
		// Exact CoreText typographic bounds from the shared CTLine cache, plus
		// explicit character-spacing advance and overhang margins. Only computed
		// when building partial-redraw span tables, never on full PaintScene.
		key := textSpanBoundsKey{text: op.Text, size: op.FontSize, ls: op.LetterSpacing, weight: op.FontWeight, mono: op.Kind == ui.OpTextMono}
		textSpanBoundsCache.mu.Lock()
		cached, ok := textSpanBoundsCache.m[key]
		textSpanBoundsCache.mu.Unlock()
		if ok {
			return ui.Rect{X: op.X + cached.dx, Y: op.Y + cached.dy, W: cached.w, H: cached.h}, true
		}
		load()
		line := lineForMode(op.Text, op.FontSize, op.FontWeight, op.Kind == ui.OpTextMono)
		if line == 0 {
			return ui.Rect{X: op.X - 8, Y: op.Y - 2*op.FontSize, W: 64 * op.FontSize, H: 3 * op.FontSize}, true
		}
		var asc, desc, lead float64
		width := ctLineBounds(line, &asc, &desc, &lead)
		n := float64(utf8.RuneCountInString(op.Text))
		rel := textSpanBounds{
			dx: -6,
			dy: -(asc + 5),
			w:  width + math.Abs(op.LetterSpacing)*n + 14,
			h:  (asc + desc) + 10,
		}
		textSpanBoundsCache.mu.Lock()
		if textSpanBoundsCache.m == nil {
			textSpanBoundsCache.m = make(map[textSpanBoundsKey]textSpanBounds, 256)
		}
		if len(textSpanBoundsCache.m) >= 2048 {
			clear(textSpanBoundsCache.m)
		}
		textSpanBoundsCache.m[key] = rel
		textSpanBoundsCache.mu.Unlock()
		return ui.Rect{X: op.X + rel.dx, Y: op.Y + rel.dy, W: rel.w, H: rel.h}, true
	case ui.OpShadow:
		if op.Ref >= 0 && op.Ref < len(scene.Shadows) {
			sh := scene.Shadows[op.Ref]
			pad := math.Max(0, sh.Blur)*2 + math.Abs(sh.OffsetX) + math.Abs(sh.OffsetY) + math.Abs(sh.Spread) + 8
			return paintExpandRect(op.Rect, pad), true
		}
		return ui.Rect{}, false
	case ui.OpPath:
		if op.Ref >= 0 && op.Ref < len(scene.Paths) {
			pad := 6.0
			if op.Ref < len(scene.PathStyles) {
				pad = math.Max(0, scene.PathStyles[op.Ref].StrokeWidth)/2 + 6
			}
			return paintExpandRect(scene.Paths[op.Ref].Bounds(), pad), true
		}
		return ui.Rect{}, false
	default:
		return ui.Rect{}, false
	}
}

func isSpanPushKind(k ui.OpKind) bool {
	return k == ui.OpClip || k == ui.OpPushLayer || k == ui.OpPushTransform
}

func isSpanPopKind(k ui.OpKind) bool {
	return k == ui.OpUnclip || k == ui.OpPopLayer || k == ui.OpPopTransform
}

func matchingPopKind(push ui.OpKind) ui.OpKind {
	switch push {
	case ui.OpClip:
		return ui.OpUnclip
	case ui.OpPushLayer:
		return ui.OpPopLayer
	case ui.OpPushTransform:
		return ui.OpPopTransform
	}
	return 255
}

// buildSceneSpanTable returns (table, balanced). When balanced is false the
// caller must fall back to unfiltered full painting.
func buildSceneSpanTable(scene ui.Scene, viewW, viewH float64) (*sceneSpanTable, bool) {
	n := len(scene.Ops)
	t := &sceneSpanTable{
		bounds: make([]ui.Rect, n),
		end:    make([]int, n),
		skipOK: make([]bool, n),
	}
	full := ui.Rect{X: 0, Y: 0, W: viewW, H: viewH}
	var stack []spanStackFrame
	balanced := true

	mergeIntoStack := func(b ui.Rect, skippable bool) {
		for i := range stack {
			stack[i].bounds = paintUnionRect(stack[i].bounds, b)
			stack[i].nonEmpty = true
			if !skippable {
				stack[i].skipOK = false
			}
		}
	}

	for i, op := range scene.Ops {
		inTransform := false
		for k := range stack {
			if stack[k].kind == ui.OpPushTransform {
				inTransform = true
				break
			}
		}
		switch {
		case isSpanPushKind(op.Kind):
			sk := op.Kind != ui.OpPushTransform && !inTransform
			stack = append(stack, spanStackFrame{start: i, kind: op.Kind, bounds: full, nonEmpty: true, skipOK: sk})
			// Merge conservative full-view span bounds? Children merge themselves;
			// for transform span we already set skipOK=false so bounds is irrelevant.
			t.bounds[i] = full
			t.end[i] = i
			t.skipOK[i] = sk
		case isSpanPopKind(op.Kind):
			if len(stack) == 0 || matchingPopKind(stack[len(stack)-1].kind) != op.Kind {
				balanced = false
				t.bounds[i] = full
				t.end[i] = i
				t.skipOK[i] = false
				continue
			}
			f := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			t.bounds[i] = full
			t.end[i] = i
			t.skipOK[i] = false // pop ops are never skipped in place
			t.bounds[f.start] = f.bounds
			t.end[f.start] = i
			t.skipOK[f.start] = f.skipOK && f.nonEmpty
		default:
			b, ok := leafOpPaintBounds(op, scene)
			sk := ok && !inTransform
			if !ok {
				b = full
			}
			t.bounds[i] = b
			t.end[i] = i
			t.skipOK[i] = sk
			mergeIntoStack(b, sk)
		}
	}
	if len(stack) != 0 {
		balanced = false
	}
	return t, balanced
}
