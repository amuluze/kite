package navigation

import (
	"strconv"

	"github.com/amuluze/kite/ui"
)

func metrics() ui.ThemeMetrics { return ui.DefaultTheme.Metrics }

// keyed assigns key when it is non-empty. Components accept an optional Key
// option and never create synthetic keys for unkeyed instances.
func keyed(n *ui.Node, key string) *ui.Node {
	if key != "" {
		n.Key(key)
	}
	return n
}

func subKey(base, suffix string) string {
	if base == "" {
		return ""
	}
	return base + suffix
}

func indexedKey(base, name string, index int) string {
	if base == "" {
		return ""
	}
	return base + "-" + name + "-" + strconv.Itoa(index)
}

// styleButton applies the shared button chrome: semantic surface background,
// theme border, metrics spacing, hover/pressed feedback and a focus border that
// is visible without relying on color alone (border width changes too).
func styleButton(n *ui.Node, padX, padY float64) *ui.Node {
	m := metrics()
	n.BaseStyle(
		ui.MinHeight(m.ControlHeight),
		ui.Background(ui.ThemeSurface),
		ui.Foreground(ui.ThemeText),
		ui.PaddingXY(padX, padY),
		ui.Radius(m.RadiusControl),
		ui.BorderWidth(1),
		ui.BorderColor(ui.ThemeBorder),
		ui.FontSize(m.FontSizeBody),
	)
	n.Style(
		ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
		ui.StyleWhen(ui.Pressed(), ui.Background(ui.ThemePressed)),
		ui.StyleWhen(ui.Focused(), ui.BorderWidth(2), ui.BorderColor(ui.ThemeFocus)),
	)
	return n
}

// isActivateSpace reports a non-repeat Space key event in either the named key
// form used by some backends/tests or the printable Text form.
func isActivateSpace(ev ui.KeyEvent) bool {
	return !ev.Repeat && (ev.Key == " " || (ev.Key == "" && ev.Text == " "))
}

// conditionalStyle applies a conditional style layer whose condition may
// already be true on mount. The gate signal is initially false so the layer is
// registered before the first true evaluation resolves it.
func conditionalStyle(n *ui.Node, cond func() bool, attrs ...ui.Attr) *ui.Node {
	gate := ui.NewSignal(false)
	n.Style(ui.StyleWhen(gate, attrs...))
	ui.Bind(cond, func(on bool) { gate.Set(on) })
	return n
}

func defaultLabel(label, fallback string) string {
	if label != "" {
		return label
	}
	return fallback
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampIndex(v, count int) int {
	if count <= 0 {
		return -1
	}
	return clampInt(v, 0, count-1)
}

func firstEnabled(enabled []bool) int {
	for i, ok := range enabled {
		if ok {
			return i
		}
	}
	return -1
}

func lastEnabled(enabled []bool) int {
	for i := len(enabled) - 1; i >= 0; i-- {
		if enabled[i] {
			return i
		}
	}
	return -1
}

// moveEnabled finds the nearest enabled index from cur in dir (-1 or +1)
// without wrapping. It returns cur when no enabled neighbor exists.
func moveEnabled(enabled []bool, cur, dir int) int {
	if cur < 0 || cur >= len(enabled) {
		return cur
	}
	for i := cur + dir; i >= 0 && i < len(enabled); i += dir {
		if enabled[i] {
			return i
		}
	}
	return cur
}
