package chart

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/amuluze/kite/ui"
)

const (
	chartDefaultWidth  = 360.0
	chartDefaultHeight = 200.0
	chartMinWidth      = 240.0
	chartMinHeight     = 140.0
	chartAreaAlpha     = 0.18
	chartYIntervals    = 4 // five horizontal grid lines including both bounds
)

// Series is one named numeric series in a chart. Values are
// plotted in index order; NaN and infinite samples create gaps instead of
// lines, area fills, or bars.
type Series struct {
	Name   string
	Values []float64
}

// ChartData bundles the typed labels and series rendered by a
// chart. Labels align with sample positions for line/area charts and with
// category groups for bar charts; missing labels fall back to numeric indices
// and extra labels are ignored.
type ChartData struct {
	Labels []string
	Series []Series
}

// ChartOptions configures chart size, title, accessibility label
// and optional chrome. Zero Width/Height selects 360x200; sizes below the
// 240x140 minimum are clamped to it. HideLegend, HideGrid and HideTooltip
// remove the corresponding chrome while keeping the chart interactive.
type ChartOptions struct {
	Width, Height float64
	Title         string
	Label         string
	HideLegend    bool
	HideGrid      bool
	HideTooltip   bool
}

type chartMode uint8

const (
	chartModeLine chartMode = iota
	chartModeArea
	chartModeBar
)

type chartYTick struct {
	value float64
	y     float64
	label string
}

type chartXLabel struct {
	text string
	x    float64
}

type chartFrame struct {
	width, height float64
	plot          ui.Rect
	yMin, yMax    float64
	pad           float64
	titleBand     float64
	legendBand    float64
	labelH        float64
	xBand         float64
	yLabelW       float64
	ticks         []chartYTick
	hasTitle      bool
	hasLegend     bool
	hasData       bool
	samples       int
}

type chartPoint struct {
	x, y   float64
	value  float64
	finite bool
}

type chartBar struct {
	rect  ui.Rect
	rad   float64
	value float64
}

type chartSeriesGeometry struct {
	name      string
	points    []chartPoint
	fillPath  ui.Path
	linePath  ui.Path
	pointPath ui.Path
	bars      []chartBar
}

type chartLayout struct {
	data    ChartData
	frame   chartFrame
	mode    chartMode
	series  []chartSeriesGeometry
	grid    ui.Path
	axes    ui.Path
	xLabels []chartXLabel
	xSlotW  float64
}

// Chart returns a line chart node rendered with the public
// Canvas, Path and Rect API. Axes, a horizontal grid, a legend, a hover/click
// tooltip and keyboard sample inspection are built in. All colors come from
// the active ui.Theme tokens and update with light/dark theme changes.
func Chart(data ChartData, opts ...ChartOptions) *ui.Node {
	return buildChart(chartModeLine, data, firstChartOptions(opts))
}

// ChartArea returns an area chart node with the same axes,
// grid, legend, tooltip and keyboard navigation as Chart. Multiple series are
// overlaid with theme-token fills and line strokes; NaN samples break both the
// fill and the stroke.
func ChartArea(data ChartData, opts ...ChartOptions) *ui.Node {
	return buildChart(chartModeArea, data, firstChartOptions(opts))
}

// ChartBar returns a grouped bar chart node with the same axes,
// grid, legend, tooltip and keyboard navigation as Chart. Each category group
// places one bar per series side by side; the bar baseline is value zero and
// NaN/invalid samples omit that bar.
func ChartBar(data ChartData, opts ...ChartOptions) *ui.Node {
	return buildChart(chartModeBar, data, firstChartOptions(opts))
}

func firstChartOptions(opts []ChartOptions) ChartOptions {
	if len(opts) == 0 {
		return ChartOptions{}
	}
	return opts[0]
}

func sanitizeChartSize(w, h float64, defW, defH, minW, minH float64) (float64, float64) {
	if math.IsNaN(w) || w <= 0 {
		w = defW
	}
	if math.IsNaN(h) || h <= 0 {
		h = defH
	}
	if w < minW {
		w = minW
	}
	if h < minH {
		h = minH
	}
	return w, h
}

func cloneChartData(data ChartData) ChartData {
	out := ChartData{
		Labels: append([]string(nil), data.Labels...),
		Series: make([]Series, len(data.Series)),
	}
	for i, s := range data.Series {
		out.Series[i] = Series{Name: s.Name, Values: append([]float64(nil), s.Values...)}
	}
	return out
}

var chartPaletteTokens = [...]ui.ThemeColor{
	ui.ThemeAccent,
	ui.ThemeError,
	ui.ThemeText,
	ui.ThemeMuted,
}

func chartPaletteToken(i int) ui.ThemeColor {
	n := len(chartPaletteTokens)
	if n == 0 {
		return ui.ThemeAccent
	}
	i %= n
	if i < 0 {
		i += n
	}
	return chartPaletteTokens[i]
}

func chartPaletteColor(th *ui.Theme, i int) ui.Color {
	if th == nil {
		th = &ui.DefaultTheme
	}
	switch chartPaletteToken(i) {
	case ui.ThemeAccent:
		return th.Accent
	case ui.ThemeError:
		return th.Error
	case ui.ThemeText:
		return th.Text
	case ui.ThemeMuted:
		return th.Muted
	}
	return th.Accent
}

func chartSeriesName(s Series, i int) string {
	if s.Name != "" {
		return s.Name
	}
	return fmt.Sprintf("Series %d", i+1)
}

func finiteChartValue(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func formatChartNumber(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "—"
	}
	if math.Abs(v) < 1e-9 {
		return "0"
	}
	av := math.Abs(v)
	dec := 0
	switch {
	case av < 0.01:
		dec = 4
	case av < 1:
		dec = 3
	case av < 100:
		dec = 2
	case av < 1000:
		dec = 1
	}
	s := strconv.FormatFloat(v, 'f', dec, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	if s == "-0" || s == "" {
		return "0"
	}
	return s
}

func estimateChartTextWidth(s string, fontSize float64) float64 {
	if s == "" {
		return 0
	}
	return float64(len([]rune(s))) * fontSize * 0.62
}

func newChartFrame(data ChartData, opts ChartOptions) chartFrame {
	m := ui.DefaultTheme.Metrics
	w, h := sanitizeChartSize(opts.Width, opts.Height, chartDefaultWidth, chartDefaultHeight, chartMinWidth, chartMinHeight)
	f := chartFrame{
		width:     w,
		height:    h,
		pad:       m.SpaceSM,
		titleBand: m.FontSizeBody + m.SpaceXS,
		labelH:    m.FontSizeCaption + m.SpaceXS,
		hasTitle:  opts.Title != "",
		hasLegend: !opts.HideLegend && len(data.Series) > 0,
	}
	f.legendBand = f.labelH
	f.xBand = f.labelH + m.SpaceXS

	lo, hi := 0.0, 1.0
	found := false
	for _, s := range data.Series {
		if len(s.Values) > f.samples {
			f.samples = len(s.Values)
		}
		for _, v := range s.Values {
			if !finiteChartValue(v) {
				continue
			}
			if !found {
				lo, hi = math.Min(0, v), math.Max(0, v)
				found = true
				continue
			}
			lo = math.Min(lo, math.Min(0, v))
			hi = math.Max(hi, math.Max(0, v))
		}
	}
	if !found {
		lo, hi = 0, 1
	}
	if hi <= lo {
		hi = lo + 1
	}
	f.yMin, f.yMax = lo, hi
	f.hasData = found

	tickValues := make([]float64, chartYIntervals+1)
	maxTickLabelW := 0.0
	for i := range tickValues {
		t := float64(i) / float64(chartYIntervals)
		v := hi - (hi-lo)*t
		if math.Abs(v) < 1e-9 {
			v = 0
		}
		tickValues[i] = v
		lbl := formatChartNumber(v)
		if tw := estimateChartTextWidth(lbl, m.FontSizeCaption); tw > maxTickLabelW {
			maxTickLabelW = tw
		}
	}
	f.yLabelW = math.Max(m.FontSizeCaption*2.5, maxTickLabelW+m.SpaceXS)

	top := f.pad
	if f.hasTitle {
		top += f.titleBand
	}
	if f.hasLegend {
		top += f.legendBand
	}
	plotX := f.pad + f.yLabelW + m.SpaceXS
	plotW := math.Max(1, w-plotX-f.pad)
	plotH := math.Max(1, h-f.pad-f.xBand-top)
	f.plot = ui.Rect{X: plotX, Y: top, W: plotW, H: plotH}

	f.ticks = make([]chartYTick, len(tickValues))
	for i, v := range tickValues {
		f.ticks[i] = chartYTick{
			value: v,
			y:     f.plot.Y + f.plot.H*(hi-v)/(hi-lo),
			label: formatChartNumber(v),
		}
	}
	return f
}

func (f chartFrame) mapY(v float64) float64 {
	return f.plot.Y + f.plot.H*(f.yMax-v)/(f.yMax-f.yMin)
}

func (f chartFrame) lineX(index int) float64 {
	if f.samples <= 1 {
		return f.plot.X + f.plot.W/2
	}
	return f.plot.X + f.plot.W*float64(index)/float64(f.samples-1)
}

func (f chartFrame) barGroupX(index int) float64 {
	if f.samples <= 0 {
		return f.plot.X
	}
	return f.plot.X + float64(index)*f.plot.W/float64(f.samples)
}

func (f chartFrame) barCenterX(index int) float64 {
	if f.samples <= 0 {
		return f.plot.X + f.plot.W/2
	}
	return f.plot.X + (float64(index)+0.5)*f.plot.W/float64(f.samples)
}

func chartXLabelText(labels []string, index int) string {
	if index >= 0 && index < len(labels) && labels[index] != "" {
		return labels[index]
	}
	return formatChartNumber(float64(index))
}

func newChartLayout(mode chartMode, data ChartData, f chartFrame) chartLayout {
	l := chartLayout{
		data:  data,
		frame: f,
		mode:  mode,
	}
	m := ui.DefaultTheme.Metrics

	plot := f.plot
	if !f.hasData {
		// Keep axes and a deterministic frame for the empty state.
	}

	grid := ui.Path{}
	for i, t := range f.ticks {
		y := t.y
		if i == 0 || i == len(f.ticks)-1 {
			y = clampChart(y, plot.Y, plot.Y+plot.H)
		}
		grid = grid.MoveTo(plot.X, y).LineTo(plot.X+plot.W, y)
	}
	l.grid = grid
	l.axes = ui.Path{}.
		MoveTo(plot.X, plot.Y).
		LineTo(plot.X, plot.Y+plot.H).
		MoveTo(plot.X, plot.Y+plot.H).
		LineTo(plot.X+plot.W, plot.Y+plot.H)

	// X labels: show a deterministic subset that fits the plot width.
	if f.samples > 0 {
		maxLabels := int(plot.W / (m.FontSizeCaption * 4))
		if maxLabels < 2 {
			maxLabels = 2
		}
		if maxLabels > 8 {
			maxLabels = 8
		}
		indices := chartLabelIndices(f.samples, maxLabels)
		dataLabels := make([]string, 0, len(indices))
		maxLabelW := m.FontSizeCaption * 4
		for _, idx := range indices {
			text := chartXLabelText(data.Labels, idx)
			dataLabels = append(dataLabels, text)
			if tw := estimateChartTextWidth(text, m.FontSizeCaption) + m.SpaceSM; tw > maxLabelW {
				maxLabelW = tw
			}
		}
		slotW := math.Max(m.FontSizeCaption*4, maxLabelW)
		slotW = math.Min(slotW, math.Max(m.FontSizeCaption*4, f.width-2*f.pad))
		l.xSlotW = slotW
		for i, idx := range indices {
			x := f.lineX(idx)
			if mode == chartModeBar {
				x = f.barCenterX(idx)
			}
			left := x - slotW/2
			left = clampChart(left, f.pad, math.Max(f.pad, f.width-f.pad-slotW))
			l.xLabels = append(l.xLabels, chartXLabel{text: dataLabels[i], x: left})
		}
	}

	barBaseY := clampChart(f.mapY(0), plot.Y, plot.Y+plot.H)
	barY := func(v float64) float64 {
		return clampChart(f.mapY(v), plot.Y, plot.Y+plot.H)
	}

	for si, s := range data.Series {
		g := chartSeriesGeometry{
			name:   chartSeriesName(s, si),
			points: make([]chartPoint, len(s.Values)),
		}
		if mode == chartModeBar {
			g.bars = make([]chartBar, f.samples)
			seriesCount := len(data.Series)
			groupW := plot.W / float64(max(1, f.samples))
			innerPad := math.Min(groupW*0.16, m.SpaceSM)
			slotW := (groupW - 2*innerPad) / float64(max(1, seriesCount))
			barW := math.Min(math.Max(0, slotW*0.78), m.ControlHeight*2)
			for i := range f.samples {
				if i >= len(s.Values) {
					continue
				}
				v := s.Values[i]
				if !finiteChartValue(v) || v == 0 {
					continue
				}
				y := barY(v)
				top := math.Min(y, barBaseY)
				bottom := math.Max(y, barBaseY)
				x := plot.X + float64(i)*groupW + innerPad + float64(si)*slotW + (slotW-barW)/2
				rad := math.Min(m.RadiusSmall, math.Min(barW/2, (bottom-top)/2))
				g.bars[i] = chartBar{
					rect:  ui.Rect{X: x, Y: top, W: barW, H: bottom - top},
					rad:   math.Max(0, rad),
					value: v,
				}
			}
		} else {
			var fill ui.Path
			var line ui.Path
			var points ui.Path
			markerRadius := math.Max(3, m.SpaceXS*0.75)
			i := 0
			for i < len(s.Values) {
				if !finiteChartValue(s.Values[i]) {
					i++
					continue
				}
				start := i
				for i < len(s.Values) && finiteChartValue(s.Values[i]) {
					i++
				}
				end := i // exclusive
				for j := start; j < end; j++ {
					v := s.Values[j]
					x := f.lineX(j)
					y := clampChart(f.mapY(v), plot.Y, plot.Y+plot.H)
					g.points[j] = chartPoint{x: x, y: y, value: v, finite: true}
				}
				if end-start == 1 {
					p := g.points[start]
					points = points.Circle(p.x, p.y, markerRadius)
					continue
				}
				first := g.points[start]
				line = line.MoveTo(first.x, first.y)
				if mode == chartModeArea {
					fill = fill.MoveTo(first.x, first.y)
				}
				for j := start + 1; j < end; j++ {
					p := g.points[j]
					line = line.LineTo(p.x, p.y)
					if mode == chartModeArea {
						fill = fill.LineTo(p.x, p.y)
					}
				}
				if mode == chartModeArea {
					last := g.points[end-1]
					fill = fill.LineTo(last.x, barBaseY).
						LineTo(first.x, barBaseY).
						Close()
				}
			}
			g.fillPath = fill
			g.linePath = line
			g.pointPath = points
		}
		l.series = append(l.series, g)
	}
	return l
}

func chartLabelIndices(samples, maxLabels int) []int {
	if samples <= 0 {
		return nil
	}
	if samples == 1 {
		return []int{0}
	}
	if maxLabels <= 1 {
		return []int{0}
	}
	if samples <= maxLabels {
		out := make([]int, samples)
		for i := range out {
			out[i] = i
		}
		return out
	}
	out := make([]int, 0, maxLabels)
	last := -1
	for i := range maxLabels {
		idx := int(math.Round(float64(i) * float64(samples-1) / float64(maxLabels-1)))
		if idx <= last {
			idx = last + 1
		}
		if idx >= samples {
			idx = samples - 1
		}
		if idx <= last {
			continue
		}
		out = append(out, idx)
		last = idx
	}
	return out
}

func clampChart(v, lo, hi float64) float64 {
	if hi < lo {
		return lo
	}
	if math.IsNaN(v) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func chartIndexAt(l chartLayout, lx, ly float64) (int, bool) {
	if !l.frame.hasData || l.frame.samples <= 0 {
		return -1, false
	}
	plot := l.frame.plot
	if !plot.Contains(lx, ly) {
		return -1, false
	}
	if l.mode == chartModeBar {
		f := (lx - plot.X) / plot.W
		idx := int(math.Floor(f * float64(l.frame.samples)))
		idx = max(0, min(idx, l.frame.samples-1))
		return idx, true
	}
	if l.frame.samples == 1 {
		return 0, true
	}
	f := (lx - plot.X) / plot.W
	idx := int(math.Round(f * float64(l.frame.samples-1)))
	idx = max(0, min(idx, l.frame.samples-1))
	return idx, true
}

func chartTooltipText(l chartLayout, index int) string {
	parts := make([]string, 0, len(l.series))
	for si, g := range l.series {
		s := l.data.Series[si]
		if index >= len(s.Values) {
			continue
		}
		parts = append(parts, g.name+": "+formatChartNumber(s.Values[index]))
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, ", ")
}

func chartAnchorPoint(l chartLayout, index int) (float64, float64) {
	plot := l.frame.plot
	if l.mode == chartModeBar {
		x := l.frame.barCenterX(index)
		for si := range l.series {
			if index >= len(l.data.Series[si].Values) {
				continue
			}
			v := l.data.Series[si].Values[index]
			if finiteChartValue(v) && v != 0 {
				return x, clampChart(l.frame.mapY(v), plot.Y, plot.Y+plot.H)
			}
		}
		return x, clampChart(l.frame.mapY(0), plot.Y, plot.Y+plot.H)
	}
	x := l.frame.lineX(index)
	for _, g := range l.series {
		if index < len(g.points) && g.points[index].finite {
			return x, g.points[index].y
		}
	}
	return x, plot.Y + plot.H/2
}

func (f chartFrame) legendY() float64 {
	if f.hasTitle {
		return f.pad + f.titleBand
	}
	return f.pad
}

func chartTitleNode(opts ChartOptions, f chartFrame) *ui.Node {
	m := ui.DefaultTheme.Metrics
	return ui.Text(opts.Title).
		Width(math.Max(1, f.width-2*f.pad)).
		Height(f.titleBand).
		MarginLTRB(f.pad, f.pad, 0, 0).
		FontSize(m.FontSizeBody).
		Style(ui.FontWeightOf(ui.WeightSemibold)).
		Foreground(ui.ThemeText).
		MaxLines(1, true)
}

func chartLegendNode(data ChartData, f chartFrame) *ui.Node {
	m := ui.DefaultTheme.Metrics
	row := ui.Row().
		Height(f.legendBand).
		Align(ui.AlignCenter).
		Gap(m.SpaceSM).
		AlignSelf(ui.AlignEnd).
		MarginLTRB(0, f.legendY(), f.pad, 0)
	row.Children(func() {
		for i, s := range data.Series {
			token := chartPaletteToken(i)
			ui.Row().Align(ui.AlignCenter).Gap(m.SpaceXS).Children(func() {
				ui.Column().
					Width(m.SpaceSM).
					Height(m.SpaceSM).
					Background(token).
					Radius(math.Min(m.RadiusSmall, m.SpaceSM/2))
				ui.Text(chartSeriesName(s, i)).
					FontSize(m.FontSizeCaption).
					Foreground(ui.ThemeMuted)
			})
		}
	})
	return row
}

func buildChart(mode chartMode, data ChartData, opts ChartOptions) *ui.Node {
	cloned := cloneChartData(data)
	frame := newChartFrame(cloned, opts)
	layout := newChartLayout(mode, cloned, frame)
	m := ui.DefaultTheme.Metrics

	active := ui.NewSignal(-1)
	tooltipText := ui.NewSignal("")
	tooltipX := ui.NewSignal(0.0)
	tooltipY := ui.NewSignal(0.0)
	var node *ui.Node

	tipPadX := m.SpaceXS * 1.5
	tipPadY := m.SpaceXS
	tipW := math.Min(200, math.Max(120, frame.width-2*m.SpaceSM))
	tipH := math.Max(m.ControlHeight, m.FontSizeCaption+2*tipPadY+4)
	tipGap := m.SpaceSM
	tipEdge := m.SpaceXS

	axLabel := opts.Label
	if axLabel == "" {
		axLabel = opts.Title
	}
	if axLabel == "" {
		axLabel = "Chart"
	}

	axValue := ui.NewMemo(func() string {
		if !frame.hasData {
			return "No data"
		}
		idx := active.Get()
		if idx >= 0 {
			return tooltipText.Get()
		}
		unit := "samples"
		if mode == chartModeBar {
			unit = "categories"
		}
		return fmt.Sprintf("%d %s, %d series", frame.samples, unit, len(layout.series))
	})

	setActive := func(idx int) {
		if idx < 0 || !frame.hasData || frame.samples <= 0 {
			if active.Peek() != -1 {
				tooltipText.Set("")
				active.Set(-1)
				if node != nil {
					node.Repaint()
				}
			}
			return
		}
		if idx >= frame.samples {
			idx = frame.samples - 1
		}
		if active.Peek() == idx {
			return
		}
		txt := chartTooltipText(layout, idx)
		px, py := chartAnchorPoint(layout, idx)
		tx := px + tipGap
		if tx+tipW > frame.width-tipEdge {
			tx = px - tipW - tipGap
		}
		tx = clampChart(tx, tipEdge, math.Max(tipEdge, frame.width-tipW-tipEdge))
		ty := py - tipH - tipGap
		if ty < tipEdge {
			ty = py + tipGap
		}
		ty = clampChart(ty, tipEdge, math.Max(tipEdge, frame.height-tipH-tipEdge))
		tooltipText.Set(txt)
		tooltipX.Set(tx)
		tooltipY.Set(ty)
		active.Set(idx)
		if node != nil {
			node.Repaint()
		}
	}

	moveActive := func(delta int, absolute int, useAbsolute bool) {
		if !frame.hasData || frame.samples <= 0 {
			return
		}
		cur := active.Peek()
		if useAbsolute {
			setActive(absolute)
			return
		}
		if cur < 0 {
			if delta < 0 {
				setActive(frame.samples - 1)
			} else {
				setActive(0)
			}
			return
		}
		next := cur + delta
		next %= frame.samples
		if next < 0 {
			next += frame.samples
		}
		setActive(next)
	}

	draw := func(c *ui.Canvas, r ui.Rect) {
		th := c.Theme()
		c.FillRect(frame.plot, th.Field, m.RadiusSmall)
		if !opts.HideGrid && !layout.grid.Empty() {
			c.DrawPath(layout.grid, ui.PathStyle{StrokeColor: th.Border, StrokeWidth: 1})
		}
		if !layout.axes.Empty() {
			c.DrawPath(layout.axes, ui.PathStyle{StrokeColor: th.Muted, StrokeWidth: 1})
		}
		if mode == chartModeArea {
			for si, g := range layout.series {
				if g.fillPath.Empty() {
					continue
				}
				col := chartPaletteColor(th, si)
				c.PushOpacity(chartAreaAlpha)
				c.FillPath(g.fillPath, col)
				c.PopOpacity()
			}
			for si, g := range layout.series {
				col := chartPaletteColor(th, si)
				if !g.linePath.Empty() {
					c.DrawPath(g.linePath, ui.PathStyle{
						StrokeColor: col,
						StrokeWidth: 2,
						LineCap:     ui.CapRound,
						LineJoin:    ui.JoinRound,
					})
				}
				if !g.pointPath.Empty() {
					c.FillPath(g.pointPath, col)
				}
			}
			return
		}
		if mode == chartModeBar {
			for si, g := range layout.series {
				col := chartPaletteColor(th, si)
				for _, b := range g.bars {
					if b.rect.W <= 0 || b.rect.H <= 0 {
						continue
					}
					c.FillRect(b.rect, col, b.rad)
				}
			}
			return
		}
		for si, g := range layout.series {
			col := chartPaletteColor(th, si)
			if !g.linePath.Empty() {
				c.DrawPath(g.linePath, ui.PathStyle{
					StrokeColor: col,
					StrokeWidth: 2,
					LineCap:     ui.CapRound,
					LineJoin:    ui.JoinRound,
				})
			}
			if !g.pointPath.Empty() {
				c.FillPath(g.pointPath, col)
			}
		}
	}

	drawOver := func(c *ui.Canvas, r ui.Rect) {
		idx := active.Peek()
		if idx < 0 || !frame.hasData || frame.samples <= 0 {
			return
		}
		th := c.Theme()
		if mode == chartModeBar {
			groupW := frame.plot.W / float64(frame.samples)
			highlight := ui.Rect{
				X: frame.barGroupX(idx),
				Y: frame.plot.Y,
				W: groupW,
				H: frame.plot.H,
			}
			c.StrokeRect(highlight.Inset(0.5), th.Focus, 1.5, m.RadiusSmall)
			return
		}
		x := frame.lineX(idx)
		c.DrawPath(
			ui.Path{}.MoveTo(x, frame.plot.Y).LineTo(x, frame.plot.Y+frame.plot.H),
			ui.PathStyle{StrokeColor: th.Focus, StrokeWidth: 1, Dash: []float64{4, 3}},
		)
		markerRadius := math.Max(3, m.SpaceXS*0.75)
		for si, g := range layout.series {
			if idx >= len(g.points) || !g.points[idx].finite {
				continue
			}
			p := g.points[idx]
			marker := ui.Path{}.Circle(p.x, p.y, markerRadius+1)
			c.DrawPath(marker, ui.PathStyle{
				FillColor:   chartPaletteColor(th, si),
				StrokeColor: th.Field,
				StrokeWidth: 1.5,
			})
		}
	}

	node = ui.Stack().
		Width(frame.width).
		Height(frame.height).
		BaseStyle(
			ui.Background(ui.ThemeSurface),
			ui.Border(1, ui.ThemeBorder),
			ui.Radius(m.RadiusControl),
		).
		Style(ui.StyleWhen(ui.Focused(),
			ui.BorderColor(ui.ThemeFocus),
			ui.BorderWidth(2),
		)).
		Focusable().
		Draw(draw).
		DrawOver(drawOver).
		OnKey(func(ev ui.KeyEvent) bool {
			if !frame.hasData || frame.samples <= 0 {
				return false
			}
			switch ev.Key {
			case "Left", "Up":
				moveActive(-1, 0, false)
				return true
			case "Right", "Down":
				moveActive(1, 0, false)
				return true
			case "Home":
				moveActive(0, 0, true)
				return true
			case "End":
				moveActive(0, frame.samples-1, true)
				return true
			case "Escape":
				if active.Peek() >= 0 {
					setActive(-1)
					return true
				}
				return false
			}
			return false
		}).
		OnPointerDown(func(ev ui.PointerEvent) bool {
			if node != nil {
				node.RequestFocus()
			}
			if idx, ok := chartIndexAt(layout, ev.LocalX, ev.LocalY); ok {
				setActive(idx)
			} else {
				setActive(-1)
			}
			return true
		}).
		OnPointerMove(func(ev ui.PointerEvent) bool {
			if idx, ok := chartIndexAt(layout, ev.LocalX, ev.LocalY); ok {
				setActive(idx)
			} else {
				setActive(-1)
			}
			return true
		}).
		OnPointerUp(func(ev ui.PointerEvent) bool {
			return true
		}).
		OnHover(func(inside bool) {
			if !inside {
				setActive(-1)
			}
		}).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(axLabel).
		AccessibilityValue(axValue).
		AccessibilityHint("Use Left and Right arrows to inspect data points").
		Children(func() {
			if opts.Title != "" {
				chartTitleNode(opts, frame)
			}
			if frame.hasLegend {
				chartLegendNode(cloned, frame)
			}
			for _, tick := range frame.ticks {
				ui.Text(tick.label).
					Width(frame.yLabelW).
					Height(frame.labelH).
					MarginLTRB(frame.pad, tick.y-frame.labelH/2, 0, 0).
					FontSize(m.FontSizeCaption).
					Foreground(ui.ThemeMuted).
					TextAlign(ui.TextEnd)
			}
			xSlotW := math.Max(m.FontSizeCaption*4, layout.xSlotW)
			for _, xl := range layout.xLabels {
				ui.Text(xl.text).
					Width(xSlotW).
					Height(frame.labelH).
					MarginLTRB(xl.x, frame.plot.Y+frame.plot.H+m.SpaceXS/2, 0, 0).
					FontSize(m.FontSizeCaption).
					Foreground(ui.ThemeMuted).
					TextAlign(ui.TextCenter)
			}
			if !frame.hasData {
				noDataW := math.Min(160, frame.plot.W)
				noDataH := m.FontSizeBody + m.SpaceXS
				ui.Text("No data").
					Width(noDataW).
					Height(noDataH).
					MarginLTRB(frame.plot.X+(frame.plot.W-noDataW)/2, frame.plot.Y+(frame.plot.H-noDataH)/2, 0, 0).
					FontSize(m.FontSizeBody).
					Foreground(ui.ThemeMuted).
					TextAlign(ui.TextCenter)
			}
			if !opts.HideTooltip {
				visible := func() bool { return active.Get() >= 0 }
				ui.Show(visible, func() {
					ui.Stack().
						Width(tipW).
						Height(tipH).
						Style(ui.MarginLTRB(tooltipX, tooltipY, 0, 0)).
						BaseStyle(
							ui.Background(ui.ThemeSurface),
							ui.Border(1, ui.ThemeBorder),
							ui.Radius(m.RadiusSmall),
						).
						PadXY(tipPadX, tipPadY).
						Children(func() {
							ui.Text(tooltipText).
								Width(math.Max(1, tipW-2*tipPadX)).
								Height(math.Max(1, tipH-2*tipPadY)).
								FontSize(m.FontSizeCaption).
								Foreground(ui.ThemeText).
								MaxLines(1, true)
						})
				})
			}
		})
	return node
}
