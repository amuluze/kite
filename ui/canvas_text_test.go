package ui

import (
	"math"
	"testing"
)

// fallbackMeasurer models a platform mono font: ASCII runes advance by cell
// em, wide runes are 1 em and so fit their two cells, and a color-emoji rune
// with or without a variation selector is emoji em wide at every size. Calls
// are counted to show that fits are memoized.
type fallbackMeasurer struct {
	cell  float64
	emoji float64
	calls int
}

func (m *fallbackMeasurer) Measure(text string, size float64, weight FontWeight) TextMetrics {
	return m.MeasureMonospace(text, size, weight)
}

func (m *fallbackMeasurer) MeasureMonospace(text string, size float64, weight FontWeight) TextMetrics {
	m.calls++
	w := 0.0
	for _, r := range text {
		switch {
		case r == '👍' || r == '⚠':
			w += size * m.emoji
		case r == 0xFE0F:
		case r >= 0x2E80:
			w += size
		default:
			w += size * m.cell
		}
	}
	return TextMetrics{Width: w, Ascent: size * 0.8, Descent: size * 0.2}
}

const (
	fitCell = 8.0361 // the mono advance at 13 pt
	fitSize = 13.0
	fitEm   = 1.4615 // an Apple Color Emoji glyph, in em
)

// paintMono runs one DrawMonoLine through an engine-built Canvas and returns
// the tester and the text ops it emitted, in span order.
func paintMono(t *testing.T, m TextMeasurer, spans ...MonoSpan) (*Tester, []Op) {
	t.Helper()
	tr := NewTester(func() {
		Column().Width(200).Height(100).Draw(func(c *Canvas, r Rect) {
			c.DrawMonoLine(0, 20, 16, fitCell, fitSize, spans)
		})
	}, 200, 100)
	if m != nil {
		tr.Engine().SetTextMeasurer(m)
	}
	return tr, monoOps(tr.Scene())
}

func monoOps(sc Scene) []Op {
	var ops []Op
	for _, op := range sc.Ops {
		if op.Kind == OpTextMono {
			ops = append(ops, op)
		}
	}
	return ops
}

func monoOp(t *testing.T, ops []Op, text string) Op {
	t.Helper()
	for _, op := range ops {
		if op.Text == text {
			return op
		}
	}
	t.Fatalf("no mono op for %q in %d ops", text, len(ops))
	return Op{}
}

// TestDrawMonoLineFitsFallbackGlyphToItsCells guards the emoji overflow: a
// color-emoji glyph is wider than the cells it reserves, so its span is drawn
// at a smaller size whose advance stays within them, at its own column, while
// spans the mono font or a fitting fallback covers keep the line's size.
func TestDrawMonoLineFitsFallbackGlyphToItsCells(t *testing.T) {
	m := &fallbackMeasurer{cell: fitCell / fitSize, emoji: fitEm}
	_, ops := paintMono(t, m,
		MonoSpan{Col: 0, Cells: 2, Text: "ab"},
		MonoSpan{Col: 2, Cells: 2, Text: "中"},
		MonoSpan{Col: 4, Cells: 2, Text: "👍"},
		MonoSpan{Col: 6, Cells: 3, Text: "⚠️ ok"},
		MonoSpan{Col: 9, Text: "👍"}, // Cells defaults to the rune count: one cell
	)
	if len(ops) != 5 {
		t.Fatalf("got %d mono ops, want 5", len(ops))
	}
	for _, text := range []string{"ab", "中"} {
		if got := monoOp(t, ops, text).FontSize; got != fitSize {
			t.Errorf("%q drawn at size %v, want the line size %v", text, got, fitSize)
		}
	}
	// Bisection settles within size/512 of the largest fitting size.
	const tol = fitSize/512 + 1e-9
	for i, c := range []struct {
		text  string
		col   int
		cells int
	}{
		{"👍", 4, 2},
		{"⚠️ ok", 6, 3},
		{"👍", 9, 1},
	} {
		op := ops[i+2] // the fitted spans follow "ab" and "中"
		if op.Text != c.text {
			t.Fatalf("span %d draws %q, want %q", i+2, op.Text, c.text)
		}
		width := float64(c.cells) * fitCell
		want := width / m.MeasureMonospace(c.text, 1, WeightRegular).Width
		if op.FontSize > want || op.FontSize < want-tol {
			t.Errorf("%q in %d cells drawn at size %v, want the largest fitting size %v ±%v", c.text, c.cells, op.FontSize, want, tol)
		}
		if got := m.MeasureMonospace(c.text, op.FontSize, WeightRegular).Width; got > width {
			t.Errorf("%q at size %v advances %v, past its %v reservation", c.text, op.FontSize, got, width)
		}
		if op.X != float64(c.col)*fitCell {
			t.Errorf("%q drawn at x %v, want its column %v", c.text, op.X, float64(c.col)*fitCell)
		}
	}
}

// TestDrawMonoLineKeepsSizeWhenFallbackFits covers spans that fit: the
// headless heuristic's 1 em emoji, and a platform whose emoji glyph is
// already as wide as its cells. Nothing shrinks.
func TestDrawMonoLineKeepsSizeWhenFallbackFits(t *testing.T) {
	for name, m := range map[string]TextMeasurer{
		"heuristic": nil,
		"fitting":   &fallbackMeasurer{cell: fitCell / fitSize, emoji: 1},
	} {
		_, ops := paintMono(t, m, MonoSpan{Col: 0, Cells: 2, Text: "👍"})
		if got := monoOp(t, ops, "👍").FontSize; got != fitSize {
			t.Errorf("%s: emoji drawn at size %v, want the line size %v", name, got, fitSize)
		}
	}
}

// TestCanvasMonoAdvance guards the cell-width source: the advance comes from
// the installed measurer's monospaced font, from the heuristic when none is,
// and a Canvas no engine built has none.
func TestCanvasMonoAdvance(t *testing.T) {
	for name, m := range map[string]TextMeasurer{"heuristic": nil, "platform": &fallbackMeasurer{cell: fitCell / fitSize}} {
		want := fitSize * 0.6
		if m != nil {
			want = fitCell
		}
		// The tester paints once before the measurer can be installed, so the
		// last paint is the one to judge.
		var got float64
		tr := NewTester(func() {
			Column().Width(100).Height(100).Draw(func(c *Canvas, r Rect) {
				got = c.MonoAdvance(fitSize)
			})
		}, 100, 100)
		if m != nil {
			tr.Engine().SetTextMeasurer(m)
		}
		tr.Scene()
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: MonoAdvance(%v) = %v, want %v", name, fitSize, got, want)
		}
	}
	if got := (&Canvas{}).MonoAdvance(fitSize); got != 0 {
		t.Fatalf("MonoAdvance on a bare Canvas = %v, want 0", got)
	}
}

// TestDrawMonoLineFitIsMemoized guards the per-frame cost of a grid: the
// same spans painted again measure nothing, until another measurer is
// installed and the cached fits no longer apply.
func TestDrawMonoLineFitIsMemoized(t *testing.T) {
	m := &fallbackMeasurer{cell: fitCell / fitSize, emoji: fitEm}
	tr, ops := paintMono(t, m, MonoSpan{Col: 0, Cells: 2, Text: "👍"})
	fitted := monoOp(t, ops, "👍").FontSize
	if fitted == fitSize {
		t.Fatal("emoji was not fitted")
	}
	calls := m.calls
	tr.Engine().Root().Repaint()
	if got := monoOp(t, monoOps(tr.Scene()), "👍").FontSize; got != fitted {
		t.Fatalf("second frame drew the emoji at %v, want the memoized %v", got, fitted)
	}
	if m.calls != calls {
		t.Fatalf("second frame made %d measurer calls, want 0", m.calls-calls)
	}
	m.emoji = 1
	tr.Engine().SetTextMeasurer(m)
	if got := monoOp(t, monoOps(tr.Scene()), "👍").FontSize; got != fitSize {
		t.Fatalf("after the measurer changed the emoji kept its old fit %v, want the line size %v", got, fitSize)
	}
}
