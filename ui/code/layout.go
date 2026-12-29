package code

import (
	"math"
	"strconv"

	"github.com/amuluze/kite/ui"
)

// defaultViewHeight is the fallback scroll viewport height in points when an
// option leaves Height unset.
const defaultViewHeight = 240.0

func resolvedViewHeight(h float64) float64 {
	if h <= 0 || math.IsNaN(h) || math.IsInf(h, 0) {
		return defaultViewHeight
	}
	return h
}

func codeRowHeight() float64 {
	return ui.DefaultTheme.Metrics.RowHeight
}

func codeFontSize() float64 {
	return ui.DefaultTheme.Metrics.FontSizeBody
}

func lineNumberWidth(maxLine int) float64 {
	digits := 1
	if maxLine > 0 {
		digits = len(strconv.Itoa(maxLine))
	}
	return float64(digits+1) * codeFontSize()
}

type lineNumberCell struct {
	text  string
	width float64
}

func textCell(text string, width float64, color ui.ThemeColor, align ui.TextAlign) *ui.Node {
	cell := ui.Text(text).
		Monospace().
		FontSize(codeFontSize()).
		Foreground(color)
	if width > 0 {
		cell.Width(width)
	}
	if align != ui.TextStart {
		cell.TextAlign(align)
	}
	return cell
}

func codeRow(background ui.ThemeColor, children func()) *ui.Node {
	row := ui.Row().
		FillWidth().
		Height(codeRowHeight()).
		Gap(ui.DefaultTheme.Metrics.SpaceXS).
		Background(background)
	row.Children(children)
	return row
}

func stripeCell(color ui.ThemeColor) *ui.Node {
	metrics := ui.DefaultTheme.Metrics
	return ui.Column().
		Width(metrics.SpaceXS).
		Height(codeRowHeight()).
		Background(color)
}

func emptyCodeRow(message string) *ui.Node {
	metrics := ui.DefaultTheme.Metrics
	return ui.Row().
		FillWidth().
		Height(codeRowHeight()).
		PadXY(metrics.SpaceSM, 0).
		Background(ui.ThemeField).
		Children(func() {
			textCell(message, 0, ui.ThemeMuted, ui.TextStart)
		})
}

func codeScroll(height float64, accessibilityLabel string) *ui.Node {
	h := resolvedViewHeight(height)
	metrics := ui.DefaultTheme.Metrics
	return ui.Scroll().
		FillWidth().
		Height(h).
		Background(ui.ThemeField).
		Border(1, ui.ThemeBorder).
		Radius(metrics.RadiusControl).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(accessibilityLabel)
}
