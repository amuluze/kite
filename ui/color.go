package ui

// Color is an sRGB color with components in [0, 1].
type Color struct {
	R, G, B, A float64
}

// RGB returns an opaque color from 8-bit components.
func RGB(r, g, b uint8) Color {
	return Color{R: float64(r) / 255, G: float64(g) / 255, B: float64(b) / 255, A: 1}
}

// RGBA returns a color from 8-bit components.
func RGBA(r, g, b, a uint8) Color {
	return Color{R: float64(r) / 255, G: float64(g) / 255, B: float64(b) / 255, A: float64(a) / 255}
}

// Hex returns a color from #RRGGBB or #RRGGBBAA. Invalid input returns clear.
func Hex(s string) Color {
	if (len(s) != 7 && len(s) != 9) || s[0] != '#' {
		return Color{}
	}
	r, okR := hexByte(s[1], s[2])
	g, okG := hexByte(s[3], s[4])
	b, okB := hexByte(s[5], s[6])
	if !okR || !okG || !okB {
		return Color{}
	}
	a := uint8(255)
	if len(s) == 9 {
		var okA bool
		a, okA = hexByte(s[7], s[8])
		if !okA {
			return Color{}
		}
	}
	return RGBA(r, g, b, a)
}

func hexNibble(c byte) (uint8, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

func hexByte(hi, lo byte) (uint8, bool) {
	h, okH := hexNibble(hi)
	l, okL := hexNibble(lo)
	if !okH || !okL {
		return 0, false
	}
	return h<<4 | l, true
}

// WithAlpha returns c with alpha replaced by a.
func (c Color) WithAlpha(a float64) Color {
	c.A = a
	return c
}

var (
	ColorClear = Color{}
	ColorWhite = RGB(255, 255, 255)
	ColorBlack = RGB(0, 0, 0)
)
