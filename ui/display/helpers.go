package display

import (
	"fmt"
	"math"

	"github.com/amuluze/kite/ui"
)

func metrics() ui.ThemeMetrics {
	return ui.DefaultTheme.Metrics
}

func colorEqual(a, b ui.Color) bool {
	const eps = 1e-9
	return math.Abs(a.R-b.R) <= eps &&
		math.Abs(a.G-b.G) <= eps &&
		math.Abs(a.B-b.B) <= eps &&
		math.Abs(a.A-b.A) <= eps
}

func colorComponent(v float64) uint8 {
	if v != v || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return uint8(math.Round(v * 255))
}

func colorHex(c ui.Color) string {
	r, g, b, a := colorComponent(c.R), colorComponent(c.G), colorComponent(c.B), colorComponent(c.A)
	if a == 255 {
		return fmt.Sprintf("#%02x%02x%02x", r, g, b)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", r, g, b, a)
}

func toneColors(tone BadgeTone) (bg, fg ui.ThemeColor) {
	switch tone {
	case BadgeAccent:
		return ui.ThemeAccent, ui.ThemeOnAccent
	case BadgeSuccess:
		return ui.ThemeSuccess, ui.ThemeBackground
	case BadgeWarning:
		return ui.ThemeWarning, ui.ThemeBackground
	case BadgeError:
		return ui.ThemeError, ui.ThemeBackground
	default:
		return ui.ThemeSurfaceAlt, ui.ThemeText
	}
}

func toneDotColor(tone BadgeTone) ui.ThemeColor {
	switch tone {
	case BadgeAccent:
		return ui.ThemeAccent
	case BadgeSuccess:
		return ui.ThemeSuccess
	case BadgeWarning:
		return ui.ThemeWarning
	case BadgeError:
		return ui.ThemeError
	default:
		return ui.ThemeMuted
	}
}
