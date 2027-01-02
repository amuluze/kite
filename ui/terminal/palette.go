package terminal

import "github.com/amuluze/kite/ui"

// Experimental: Palette is the content color space of the grid: the colors
// the program inside the terminal chose. Chrome colors (cursor, preedit,
// default background) fall back to ui.Theme tokens when left zero.
type Palette struct {
	// ANSI holds palette indices 0–15. Zero entries use the built-in xterm
	// table; indices 16–255 always use the xterm cube and grayscale formulas.
	ANSI [16]ui.Color
	// Foreground paints cells whose color is the default; zero means Theme.Text.
	Foreground ui.Color
	// Background paints cells whose color is the default; zero means Theme.Background.
	Background ui.Color
	// Cursor paints the cursor; zero means Theme.Text.
	Cursor ui.Color
}

// Experimental: Metrics is the glyph cell geometry in logical pixels. Zero
// fields derive from the theme caption size: the cell width is the monospaced
// font's advance at that size and the line height is 1.6 em.
type Metrics struct {
	FontSize   float64
	CellWidth  float64
	LineHeight float64
}

var xterm16 = [16][3]uint8{
	{0, 0, 0}, {205, 49, 49}, {13, 188, 121}, {229, 229, 16}, {36, 114, 200}, {188, 63, 188}, {17, 168, 205}, {229, 229, 229},
	{102, 102, 102}, {241, 76, 76}, {35, 209, 139}, {245, 245, 67}, {59, 142, 234}, {214, 112, 214}, {41, 184, 219}, {255, 255, 255},
}

// resolve returns the ui.Color a cell color paints with. background selects
// the Palette slot for the default color.
func (p Palette) resolve(th *ui.Theme, c Color, background bool) ui.Color {
	switch c.Kind() {
	case ColorTrue:
		r, g, b := c.RGB()
		return ui.RGB(r, g, b)
	case ColorPalette:
		i := c.Index()
		switch {
		case i < 16:
			if col := p.ANSI[i]; col != (ui.Color{}) {
				return col
			}
			return ui.RGB(xterm16[i][0], xterm16[i][1], xterm16[i][2])
		case i < 232:
			r, g, b := xtermCube(int(i - 16))
			return ui.RGB(r, g, b)
		default:
			g := uint8(8 + (i-232)*10)
			return ui.RGB(g, g, g)
		}
	}
	if background {
		if p.Background != (ui.Color{}) {
			return p.Background
		}
		return th.Background
	}
	if p.Foreground != (ui.Color{}) {
		return p.Foreground
	}
	return th.Text
}

// xtermCube maps palette indices 16–231 to the 6×6×6 color cube.
func xtermCube(n int) (r, g, b uint8) {
	steps := [6]uint8{0, 95, 135, 175, 215, 255}
	return steps[n/36], steps[(n/6)%6], steps[n%6]
}
