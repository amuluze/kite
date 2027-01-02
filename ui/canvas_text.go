package ui

import (
	"strings"
	"unicode/utf8"
)

// Experimental: MonoSpan is one run of monospace cells emitted by Canvas.DrawMonoLine.
//
// Col is the starting column offset in cells from the line's left edge. Cells
// is the reserved width in columns; when Cells <= 0 it defaults to
// utf8.RuneCountInString(Text) (callers with full-width CJK text pass 2 per
// wide rune so alignment stays exact). The text is drawn from its column with
// natural advances, and a span whose glyphs overflow its reservation is drawn
// at a smaller size that fits, so it never reaches into the columns after it;
// a cell with an oversized glyph is emitted as its own span to keep its
// neighbours on the grid. When HasBG is true the span's cell rectangle is
// filled with BG before the text is drawn. Bold uses WeightBold in the same
// monospaced font.
type MonoSpan struct {
	Col   int
	Cells int
	Text  string
	Color Color
	BG    Color
	Bold  bool
	HasBG bool
}

// Experimental: DrawText emits a single-line text run at baseline point (x, y) in local
// coordinates. When mono is true the run uses the platform monospaced font
// (OpTextMono), otherwise the proportional font (OpText). fontSize <= 0 uses
// Theme().Metrics.FontSizeBody. weight defaults to WeightRegular.
func (c *Canvas) DrawText(text string, x, y, fontSize float64, color Color, mono bool, weight ...FontWeight) {
	if c == nil || c.s == nil || text == "" {
		return
	}
	if fontSize <= 0 {
		fontSize = c.Theme().Metrics.FontSizeBody
	}
	w := WeightRegular
	if len(weight) > 0 {
		w = weight[0]
	}
	kind := OpText
	if mono {
		kind = OpTextMono
	}
	c.s.Ops = append(c.s.Ops, Op{
		Kind:       kind,
		X:          x,
		Y:          y,
		Text:       text,
		Color:      color,
		FontSize:   fontSize,
		FontWeight: w,
	})
}

// Experimental: DrawMonoLine emits a batch of monospace spans on one row directly into the
// current display list without building ui.Node children or running layout.
// Each span starts at x + Col*cellWidth on baseline baselineY; background
// rectangles are cellWidth*Cells wide and lineHeight tall with their top at
// baselineY - lineHeight*0.8. A span with a rune outside ASCII is measured,
// and one wider than cellWidth*Cells is drawn at a smaller font size that
// fits: the mono font's own glyphs are one cell each, but a fallback glyph —
// a color emoji is 1.46 em — can be wider than the cells it reserves.
// Zero-size cells or empty spans emit nothing.
func (c *Canvas) DrawMonoLine(x, baselineY, lineHeight, cellWidth, fontSize float64, spans []MonoSpan) {
	if c == nil || c.s == nil || cellWidth <= 0 || lineHeight <= 0 {
		return
	}
	if fontSize <= 0 {
		fontSize = c.Theme().Metrics.FontSizeBody
	}
	top := baselineY - lineHeight*0.8
	for _, s := range spans {
		cells := s.Cells
		if cells <= 0 {
			cells = utf8.RuneCountInString(s.Text)
		}
		if s.HasBG && cells > 0 {
			c.s.Ops = append(c.s.Ops, Op{
				Kind:  OpRect,
				Rect:  Rect{X: x + float64(s.Col)*cellWidth, Y: top, W: float64(cells) * cellWidth, H: lineHeight},
				Color: s.BG,
			})
		}
		if s.Text == "" {
			continue
		}
		w := WeightRegular
		if s.Bold {
			w = WeightBold
		}
		size := fontSize
		if strings.ContainsFunc(s.Text, func(r rune) bool { return r >= utf8.RuneSelf }) {
			size = c.eng.monoFitSize(s.Text, size, float64(cells)*cellWidth, w)
		}
		c.s.Ops = append(c.s.Ops, Op{
			Kind:       OpTextMono,
			X:          x + float64(s.Col)*cellWidth,
			Y:          baselineY,
			Text:       s.Text,
			Color:      s.Color,
			FontSize:   size,
			FontWeight: w,
		})
	}
}

// Experimental: MonoAdvance returns the advance of one character of the
// platform monospaced font at fontSize — the font DrawMonoLine and DrawText
// with mono draw with — so a caller derives its cell width from the font.
// fontSize <= 0 uses Theme().Metrics.FontSizeBody. It is 0 on a Canvas that
// no engine built.
func (c *Canvas) MonoAdvance(fontSize float64) float64 {
	if c == nil || c.eng == nil {
		return 0
	}
	if fontSize <= 0 {
		fontSize = c.Theme().Metrics.FontSizeBody
	}
	return c.eng.measureTextMode("M", fontSize, WeightRegular, true).Width
}
