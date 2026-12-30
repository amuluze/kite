package ui

import "unicode/utf8"

// Experimental: MonoSpan is one run of monospace cells emitted by Canvas.DrawMonoLine.
//
// Col is the starting column offset in cells from the line's left edge. Cells
// is the reserved width in columns; when Cells <= 0 it defaults to
// utf8.RuneCountInString(Text) (callers with full-width CJK text pass 2 per
// wide rune so alignment stays exact). When HasBG is true the span's cell
// rectangle is filled with BG before the text is drawn. Bold uses
// WeightBold in the same monospaced font.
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
// baselineY - lineHeight*0.8. Zero-size cells or empty spans emit nothing.
func (c *Canvas) DrawMonoLine(x, baselineY, lineHeight, cellWidth, fontSize float64, spans []MonoSpan) {
	if c == nil || c.s == nil || cellWidth <= 0 || lineHeight <= 0 {
		return
	}
	if fontSize <= 0 {
		fontSize = c.Theme().Metrics.FontSizeBody
	}
	top := baselineY - lineHeight*0.8
	for _, s := range spans {
		if s.HasBG {
			cells := s.Cells
			if cells <= 0 {
				cells = utf8.RuneCountInString(s.Text)
			}
			if cells > 0 {
				c.s.Ops = append(c.s.Ops, Op{
					Kind:  OpRect,
					Rect:  Rect{X: x + float64(s.Col)*cellWidth, Y: top, W: float64(cells) * cellWidth, H: lineHeight},
					Color: s.BG,
				})
			}
		}
		if s.Text == "" {
			continue
		}
		w := WeightRegular
		if s.Bold {
			w = WeightBold
		}
		c.s.Ops = append(c.s.Ops, Op{
			Kind:       OpTextMono,
			X:          x + float64(s.Col)*cellWidth,
			Y:          baselineY,
			Text:       s.Text,
			Color:      s.Color,
			FontSize:   fontSize,
			FontWeight: w,
		})
	}
}
