//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

// fittedMonoSize paints one two-cell span through a headless engine with the
// CoreText measurer and returns the font size its text op was drawn at.
func fittedMonoSize(t *testing.T, cell, size float64, text string) float64 {
	t.Helper()
	tr := ui.NewTester(func() {
		ui.Column().Width(200).Height(100).Draw(func(c *ui.Canvas, r ui.Rect) {
			c.DrawMonoLine(0, 20, 16, cell, size, []ui.MonoSpan{{Col: 0, Cells: 2, Text: text}})
		})
	}, 200, 100)
	t.Cleanup(tr.Engine().Close)
	tr.Engine().SetTextMeasurer(TextMeasurer{})
	for _, op := range tr.Scene().Ops {
		if op.Kind == ui.OpTextMono && op.Text == text {
			return op.FontSize
		}
	}
	t.Fatalf("no mono op for %q", text)
	return 0
}

// TestMonoLineFitsColorEmojiToTwoCells pins the real fallback: an Apple
// Color Emoji glyph is 1.46 em wide with its advance snapped to whole points,
// and a two-cell span must end up no wider than its cells while staying a
// two-cell glyph. A CJK head, 1 em, is never touched.
func TestMonoLineFitsColorEmojiToTwoCells(t *testing.T) {
	load()
	m := TextMeasurer{}
	for _, size := range []float64{10, 11.5, 13, 16, 20, 24} {
		cell := m.MeasureMonospace("M", size, ui.WeightRegular).Width
		for _, text := range []string{"👍", "🐱", "🇨🇳", "1️⃣", "✅"} {
			got := fittedMonoSize(t, cell, size, text)
			w := m.MeasureMonospace(text, got, ui.WeightRegular).Width
			if w > 2*cell+1e-6 {
				t.Errorf("size %v %q drawn at %v advances %v, past two cells %v", size, text, got, w, 2*cell)
			}
			if w < 1.75*cell {
				t.Errorf("size %v %q drawn at %v advances %v, shrunk past 1.75 cells %v", size, text, got, w, 1.75*cell)
			}
		}
		if got := fittedMonoSize(t, cell, size, "中"); got != size {
			t.Errorf("size %v CJK head drawn at %v, want the line size", size, got)
		}
	}
}
