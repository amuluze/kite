package terminal

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestColorKindsRoundTrip(t *testing.T) {
	if got := Color(0).Kind(); got != ColorDefault {
		t.Fatalf("zero color kind = %v, want ColorDefault", got)
	}
	p := PaletteColor(200)
	if p.Kind() != ColorPalette || p.Index() != 200 {
		t.Fatalf("PaletteColor(200) = kind %v index %d", p.Kind(), p.Index())
	}
	c := TrueColor(10, 20, 30)
	r, g, b := c.RGB()
	if c.Kind() != ColorTrue || r != 10 || g != 20 || b != 30 {
		t.Fatalf("TrueColor(10,20,30) = kind %v rgb %d,%d,%d", c.Kind(), r, g, b)
	}
}

func TestPaletteResolveCoversDefaultPaletteAndTrueColor(t *testing.T) {
	th := &ui.Theme{Text: ui.RGB(1, 2, 3), Background: ui.RGB(4, 5, 6)}
	ansi := ui.RGB(9, 9, 9)
	p := Palette{ANSI: [16]ui.Color{1: ansi}}
	cases := []struct {
		name string
		c    Color
		bg   bool
		want ui.Color
	}{
		{"default fg", 0, false, th.Text},
		{"default bg", 0, true, th.Background},
		{"palette 1 from ANSI table", PaletteColor(1), false, ansi},
		{"palette 2 from xterm table", PaletteColor(2), false, ui.RGB(13, 188, 121)},
		{"cube 16 black", PaletteColor(16), false, ui.RGB(0, 0, 0)},
		{"cube 21 blue", PaletteColor(21), false, ui.RGB(0, 0, 255)},
		{"cube 196 red", PaletteColor(196), false, ui.RGB(255, 0, 0)},
		{"cube 231 white", PaletteColor(231), false, ui.RGB(255, 255, 255)},
		{"gray 232", PaletteColor(232), false, ui.RGB(8, 8, 8)},
		{"gray 255", PaletteColor(255), false, ui.RGB(238, 238, 238)},
		{"true color", TrueColor(10, 20, 30), false, ui.RGB(10, 20, 30)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := p.resolve(th, tc.c, tc.bg); got != tc.want {
				t.Fatalf("resolve(%v, bg=%v) = %v, want %v", tc.c, tc.bg, got, tc.want)
			}
		})
	}
}

func TestPaletteOverridesWinOverThemeDefaults(t *testing.T) {
	th := &ui.Theme{Text: ui.RGB(1, 2, 3), Background: ui.RGB(4, 5, 6)}
	p := Palette{Foreground: ui.RGB(7, 7, 7), Background: ui.RGB(8, 8, 8)}
	if got := p.resolve(th, 0, false); got != ui.RGB(7, 7, 7) {
		t.Fatalf("default fg with override = %v", got)
	}
	if got := p.resolve(th, 0, true); got != ui.RGB(8, 8, 8) {
		t.Fatalf("default bg with override = %v", got)
	}
}

// TestMetricsDeriveFromCaptionSizeWhenZero covers zero Metrics: the font and
// line height derive from the theme caption size and the cell width from the
// mono font's advance at that size — the headless heuristic's 0.6 em here —
// while explicit metrics win.
func TestMetricsDeriveFromCaptionSizeWhenZero(t *testing.T) {
	h := newHarness(t, nil)
	h.eng.SetTheme(ui.Theme{Metrics: ui.ThemeMetrics{FontSizeCaption: 10}})
	h.v.SetMetrics(Metrics{})
	h.paint()
	if h.v.font != 10 || h.v.lineH != 16 || !near(h.v.cellW, 6) {
		t.Fatalf("derived metrics = %.2f x %.2f @ %.2f, want 6 x 16 @ 10", h.v.cellW, h.v.lineH, h.v.font)
	}
	h.v.SetMetrics(Metrics{FontSize: 12, CellWidth: 8, LineHeight: 18})
	h.paint()
	if h.v.font != 12 || h.v.cellW != 8 || h.v.lineH != 18 {
		t.Fatalf("explicit metrics = %.2f x %.2f @ %.2f, want 8 x 18 @ 12", h.v.cellW, h.v.lineH, h.v.font)
	}
}
