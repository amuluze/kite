package ui

import "fmt"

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
	if len(s) > 0 && s[0] == '#' {
		s = s[1:]
	}
	var r, g, b, a uint8 = 0, 0, 0, 255
	if len(s) == 6 || len(s) == 8 {
		if _, err := fmt.Sscanf(s[:6], "%02x%02x%02x", &r, &g, &b); err == nil {
			if len(s) == 8 {
				if _, err := fmt.Sscanf(s[6:8], "%02x", &a); err != nil {
					return Color{}
				}
			}
			return RGBA(r, g, b, a)
		}
	}
	return Color{}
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
