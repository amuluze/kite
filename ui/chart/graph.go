package chart

import (
	"math"

	"github.com/amuluze/kite/ui"
)

const (
	graphDefaultWidth  = 360.0
	graphDefaultHeight = 220.0
	graphMinWidth      = 240.0
	graphMinHeight     = 160.0
	graphHitSlop       = 4.0
)

// GraphNode is one node in a Graph. X and Y are normalized
// positions in [0, 1] across the graph plotting area (out-of-range and
// non-finite coordinates are clamped to the nearest valid position). An empty
// ID falls back to Label; duplicate IDs and nodes without either are ignored.
type GraphNode struct {
	ID    string
	Label string
	X, Y  float64
}

// GraphEdge connects two GraphNode IDs. Edges referencing an
// unknown or empty endpoint, and self edges, are ignored.
type GraphEdge struct {
	From string
	To   string
}

// GraphOptions configures Graph size, title, accessibility label,
// optional controlled selection and the selection callback. Zero Width/Height
// selects 360x220; sizes below the 240x160 minimum are clamped to it.
type GraphOptions struct {
	Width, Height float64
	Title         string
	Label         string
	Selected      *ui.Signal[string]
	OnSelect      func(GraphNode)
}

type graphNodeLayout struct {
	node   GraphNode
	id     string
	label  string
	cx, cy float64
	circle ui.Path
	ring   ui.Path
	labelW float64
	labelH float64
	labelX float64
	labelY float64
}

type graphFrame struct {
	width, height float64
	plot          ui.Rect
	pad           float64
	titleBand     float64
	labelH        float64
	radius        float64
	hasTitle      bool
	nodes         []graphNodeLayout
	edgesPath     ui.Path
	idIndex       map[string]int
}

func graphNodeID(n GraphNode) string {
	if n.ID != "" {
		return n.ID
	}
	return n.Label
}

func clampGraphPosition(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func newGraphFrame(nodes []GraphNode, edges []GraphEdge, opts GraphOptions) graphFrame {
	m := ui.DefaultTheme.Metrics
	w, h := sanitizeChartSize(opts.Width, opts.Height, graphDefaultWidth, graphDefaultHeight, graphMinWidth, graphMinHeight)
	f := graphFrame{
		width:     w,
		height:    h,
		pad:       m.SpaceMD,
		titleBand: m.FontSizeBody + m.SpaceXS,
		labelH:    m.FontSizeCaption + m.SpaceXS,
		radius:    m.ControlHeight / 2,
		hasTitle:  opts.Title != "",
		idIndex:   make(map[string]int),
	}
	if f.pad <= 0 {
		f.pad = m.SpaceSM
	}
	if f.radius <= 0 {
		f.radius = 14
	}
	top := f.pad
	if f.hasTitle {
		top += f.titleBand
	}
	f.plot = ui.Rect{
		X: f.pad,
		Y: top,
		W: math.Max(1, w-2*f.pad),
		H: math.Max(1, h-f.pad-top),
	}

	labelW := math.Max(m.FontSizeCaption*8, 64)
	labelW = math.Min(labelW, math.Max(m.FontSizeCaption*2, w-2*f.pad))
	insetX := f.radius + m.SpaceSM
	insetTop := f.radius + m.SpaceSM
	insetBottom := f.radius + m.SpaceXS + f.labelH
	area := ui.Rect{
		X: f.plot.X + insetX,
		Y: f.plot.Y + insetTop,
		W: math.Max(0, f.plot.W-2*insetX),
		H: math.Max(0, f.plot.H-insetTop-insetBottom),
	}

	for _, raw := range nodes {
		id := graphNodeID(raw)
		if id == "" {
			continue
		}
		if _, exists := f.idIndex[id]; exists {
			continue
		}
		label := raw.Label
		if label == "" {
			label = id
		}
		cx := area.X + clampGraphPosition(raw.X)*area.W
		cy := area.Y + clampGraphPosition(raw.Y)*area.H
		lx := clampChart(cx-labelW/2, f.pad, math.Max(f.pad, w-f.pad-labelW))
		ly := cy + f.radius + m.SpaceXS
		ly = clampChart(ly, f.plot.Y, math.Max(f.plot.Y, h-f.pad-f.labelH))
		idx := len(f.nodes)
		f.idIndex[id] = idx
		f.nodes = append(f.nodes, graphNodeLayout{
			node:   raw,
			id:     id,
			label:  label,
			cx:     cx,
			cy:     cy,
			circle: ui.Path{}.Circle(cx, cy, f.radius),
			ring:   ui.Path{}.Circle(cx, cy, f.radius+3),
			labelW: labelW,
			labelH: f.labelH,
			labelX: lx,
			labelY: ly,
		})
	}

	for _, e := range edges {
		if e.From == "" || e.To == "" || e.From == e.To {
			continue
		}
		fromIdx, okFrom := f.idIndex[e.From]
		toIdx, okTo := f.idIndex[e.To]
		if !okFrom || !okTo {
			continue
		}
		from := f.nodes[fromIdx]
		to := f.nodes[toIdx]
		if !finiteChartValue(from.cx) || !finiteChartValue(from.cy) || !finiteChartValue(to.cx) || !finiteChartValue(to.cy) {
			continue
		}
		f.edgesPath = f.edgesPath.MoveTo(from.cx, from.cy).LineTo(to.cx, to.cy)
	}
	return f
}

// Graph returns a static-layout node-link graph node with
// deterministic positions. It draws edges, node circles and labels using the
// public Canvas/Path API, highlights hovered nodes, selects nodes on click or
// arrow keys, and reports selections through OnSelect and an optional Selected
// signal. Empty graphs render a factual "No nodes" message. There is no random
// layout or idle animation loop.
func Graph(nodes []GraphNode, edges []GraphEdge, opts ...GraphOptions) *ui.Node {
	var o GraphOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	frame := newGraphFrame(nodes, edges, o)
	m := ui.DefaultTheme.Metrics

	hover := ui.NewSignal(-1)
	selected := o.Selected
	if selected == nil {
		selected = ui.NewSignal("")
	}
	var node *ui.Node
	hasNodes := len(frame.nodes) > 0

	axLabel := o.Label
	if axLabel == "" {
		axLabel = o.Title
	}
	if axLabel == "" {
		axLabel = "Graph"
	}

	axValue := ui.NewMemo(func() string {
		if !hasNodes {
			return "No nodes"
		}
		id := selected.Get()
		if id == "" {
			return "No selection"
		}
		if idx, ok := frame.idIndex[id]; ok {
			return frame.nodes[idx].label
		}
		return "No selection"
	})

	repaint := func() {
		if node != nil {
			node.Repaint()
		}
	}

	selectedIndex := func() int {
		id := selected.Peek()
		if id == "" {
			return -1
		}
		if idx, ok := frame.idIndex[id]; ok {
			return idx
		}
		return -1
	}

	selectNode := func(idx int, notify bool) {
		if idx < 0 || idx >= len(frame.nodes) {
			return
		}
		item := frame.nodes[idx]
		selected.Set(item.id)
		if notify && o.OnSelect != nil {
			o.OnSelect(item.node)
		}
		repaint()
	}

	hitTest := func(lx, ly float64) int {
		if !hasNodes {
			return -1
		}
		limit := frame.radius + graphHitSlop
		best := -1
		bestD := limit*limit + 1
		for i := range frame.nodes {
			n := &frame.nodes[i]
			dx := lx - n.cx
			dy := ly - n.cy
			d2 := dx*dx + dy*dy
			if d2 <= limit*limit && d2 < bestD {
				best = i
				bestD = d2
			}
		}
		return best
	}

	if o.Selected != nil {
		ui.NewEffect(func() {
			_ = selected.Get()
			repaint()
		})
	}

	draw := func(c *ui.Canvas, r ui.Rect) {
		th := c.Theme()
		if !frame.edgesPath.Empty() {
			c.DrawPath(frame.edgesPath, ui.PathStyle{
				StrokeColor: th.Border,
				StrokeWidth: 1.5,
				LineCap:     ui.CapRound,
				LineJoin:    ui.JoinRound,
			})
		}
		hoverIdx := hover.Peek()
		selID := selected.Peek()
		for i := range frame.nodes {
			n := &frame.nodes[i]
			isSelected := selID != "" && n.id == selID
			isHover := i == hoverIdx
			fill, stroke, width := th.SurfaceAlt, th.Border, 1.5
			switch {
			case isSelected:
				fill, stroke, width = th.Accent, th.AccentPressed, 2
			case isHover:
				fill, stroke, width = th.Hover, th.Accent, 2
			}
			c.DrawPath(n.circle, ui.PathStyle{
				FillColor:   fill,
				StrokeColor: stroke,
				StrokeWidth: width,
			})
		}
	}

	drawOver := func(c *ui.Canvas, r ui.Rect) {
		th := c.Theme()
		hoverIdx := hover.Peek()
		selID := selected.Peek()
		for i := range frame.nodes {
			n := &frame.nodes[i]
			isSelected := selID != "" && n.id == selID
			isHover := i == hoverIdx
			if isSelected {
				c.DrawPath(n.ring, ui.PathStyle{
					StrokeColor: th.Focus,
					StrokeWidth: 2.5,
				})
			} else if isHover {
				c.DrawPath(n.ring, ui.PathStyle{
					StrokeColor: th.Accent,
					StrokeWidth: 1.5,
				})
			}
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
			if !hasNodes {
				return false
			}
			cur := selectedIndex()
			n := len(frame.nodes)
			switch ev.Key {
			case "Left", "Up":
				next := 0
				if cur < 0 {
					next = n - 1
				} else {
					next = (cur - 1 + n) % n
				}
				selectNode(next, true)
				return true
			case "Right", "Down":
				next := 0
				if cur >= 0 {
					next = (cur + 1) % n
				}
				selectNode(next, true)
				return true
			case "Home":
				selectNode(0, true)
				return true
			case "End":
				selectNode(n-1, true)
				return true
			case "Enter", "Space", " ":
				idx := hover.Peek()
				if idx < 0 {
					idx = cur
				}
				if idx < 0 {
					idx = 0
				}
				selectNode(idx, true)
				return true
			}
			if ev.Text == " " {
				idx := hover.Peek()
				if idx < 0 {
					idx = cur
				}
				if idx < 0 {
					idx = 0
				}
				selectNode(idx, true)
				return true
			}
			return false
		}).
		OnPointerDown(func(ev ui.PointerEvent) bool {
			if node != nil {
				node.RequestFocus()
			}
			idx := hitTest(ev.LocalX, ev.LocalY)
			if hover.Peek() != idx {
				hover.Set(idx)
			}
			if idx >= 0 {
				selectNode(idx, true)
			} else {
				repaint()
			}
			return true
		}).
		OnPointerMove(func(ev ui.PointerEvent) bool {
			idx := hitTest(ev.LocalX, ev.LocalY)
			if hover.Peek() != idx {
				hover.Set(idx)
				repaint()
			}
			return true
		}).
		OnPointerUp(func(ev ui.PointerEvent) bool {
			return true
		}).
		OnHover(func(inside bool) {
			if !inside && hover.Peek() != -1 {
				hover.Set(-1)
				repaint()
			}
		}).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(axLabel).
		AccessibilityValue(axValue).
		AccessibilityHint("Use arrow keys or click a node to select").
		Children(func() {
			if o.Title != "" {
				ui.Text(o.Title).
					Width(math.Max(1, frame.width-2*frame.pad)).
					Height(frame.titleBand).
					MarginLTRB(frame.pad, frame.pad, 0, 0).
					FontSize(m.FontSizeBody).
					Style(ui.FontWeightOf(ui.WeightSemibold)).
					Foreground(ui.ThemeText).
					MaxLines(1, true)
			}
			for i := range frame.nodes {
				n := &frame.nodes[i]
				ui.Text(n.label).
					Width(n.labelW).
					Height(n.labelH).
					MarginLTRB(n.labelX, n.labelY, 0, 0).
					FontSize(m.FontSizeCaption).
					Foreground(ui.ThemeText).
					TextAlign(ui.TextCenter)
			}
			if !hasNodes {
				noNodesW := math.Min(160, frame.plot.W)
				noNodesH := m.FontSizeBody + m.SpaceXS
				ui.Text("No nodes").
					Width(noNodesW).
					Height(noNodesH).
					MarginLTRB(frame.plot.X+(frame.plot.W-noNodesW)/2, frame.plot.Y+(frame.plot.H-noNodesH)/2, 0, 0).
					FontSize(m.FontSizeBody).
					Foreground(ui.ThemeMuted).
					TextAlign(ui.TextCenter)
			}
		})
	return node
}
