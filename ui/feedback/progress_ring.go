package feedback

import (
	"math"
	"strconv"

	"github.com/amuluze/kite/ui"
)

// ProgressRingOptions configures a circular ProgressRing.
type ProgressRingOptions struct {
	// Min is the lower bound of the progress range (default 0). When Max and
	// Min are both zero the range defaults to 0..100.
	Min float64
	// Max is the upper bound of the progress range (default 100 when Min and
	// Max are both zero). If Max < Min the bounds are swapped.
	Max float64
	// Size is the outer diameter in points. Zero, negative or NaN values use
	// Metrics.ControlHeight * 2.
	Size float64
	// Thickness is the stroke width in points. Zero, negative or NaN values use
	// Metrics.SpaceXS and clamp to half of Size.
	Thickness float64
	// Label is the accessible label. Empty defaults to "Progress".
	Label string
	// Disabled paints muted tokens and marks the ring disabled in AX.
	Disabled bool
}

// ProgressRing renders a circular progress indicator bound to
// value (int, float64, func, *ui.Signal or *ui.Memo). Values are clamped to
// [Min, Max] and updates repaint the Canvas-drawn track and arc.
func ProgressRing[V ui.NumberValue](value V, opts ...ProgressRingOptions) *ui.Node {
	m := feedbackMetrics()

	var o ProgressRingOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	min, max := 0.0, 100.0
	if len(opts) > 0 {
		if !math.IsNaN(o.Min) {
			min = o.Min
		}
		if math.IsNaN(o.Max) || (o.Min == 0 && o.Max == 0) {
			max = 100
		} else {
			max = o.Max
		}
		if max < min {
			min, max = max, min
		}
	}

	size := o.Size
	if size <= 0 || math.IsNaN(size) {
		size = m.ControlHeight * 2
	}
	thickness := o.Thickness
	if thickness <= 0 || math.IsNaN(thickness) {
		thickness = m.SpaceXS
	}
	if thickness > size/2 {
		thickness = size / 2
	}
	label := o.Label
	if label == "" {
		label = "Progress"
	}

	read := numberSource(value)
	state := &progressRingState{thickness: thickness, disabled: o.Disabled}

	node := ui.Column().
		Width(size).
		Height(size).
		Role(ui.AXRoleProgress).
		AccessibilityLabel(label).
		AccessibilityValue(func() string {
			return strconv.FormatFloat(clampProgress(read(), min, max), 'g', -1, 64)
		}).
		Style(ui.Disabled(o.Disabled))

	node.Draw(func(c *ui.Canvas, r ui.Rect) {
		state.draw(c, r)
	})

	ui.Bind(read, func(v float64) {
		clamped := clampProgress(v, min, max)
		ratio := 0.0
		if max > min {
			ratio = (clamped - min) / (max - min)
		}
		if math.IsNaN(ratio) {
			ratio = 0
		}
		state.ratio = math.Max(0, math.Min(1, ratio))
		if node != nil {
			node.Repaint()
		}
	})
	return node
}

func numberSource[V ui.NumberValue](v V) func() float64 {
	switch x := any(v).(type) {
	case int:
		return func() float64 { return float64(x) }
	case float64:
		return func() float64 { return x }
	case func() float64:
		if x == nil {
			return func() float64 { return 0 }
		}
		return x
	case func() int:
		if x == nil {
			return func() float64 { return 0 }
		}
		return func() float64 { return float64(x()) }
	case *ui.Signal[float64]:
		if x == nil {
			return func() float64 { return 0 }
		}
		return x.Get
	case *ui.Signal[int]:
		if x == nil {
			return func() float64 { return 0 }
		}
		return func() float64 { return float64(x.Get()) }
	case *ui.Memo[float64]:
		if x == nil {
			return func() float64 { return 0 }
		}
		return x.Get
	case *ui.Memo[int]:
		if x == nil {
			return func() float64 { return 0 }
		}
		return func() float64 { return float64(x.Get()) }
	}
	return func() float64 { return 0 }
}

func clampProgress(v, min, max float64) float64 {
	if math.IsNaN(v) {
		return min
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

type progressRingState struct {
	ratio     float64
	thickness float64
	disabled  bool
}

func (s *progressRingState) draw(c *ui.Canvas, r ui.Rect) {
	d := math.Min(r.W, r.H)
	if d <= 0 {
		return
	}
	thickness := s.thickness
	if thickness > d/2 {
		thickness = d / 2
	}
	if thickness <= 0 {
		return
	}
	radius := (d - thickness) / 2
	if radius <= 0 {
		return
	}
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	th := c.Theme()
	trackColor := th.Track
	arcColor := th.Accent
	if s.disabled {
		trackColor = th.SurfaceAlt
		arcColor = th.Muted
	}

	track := c.CachedPath("progress-ring-track", func() ui.Path {
		return ui.Path{}.Circle(cx, cy, radius)
	})
	c.DrawPath(track, ui.PathStyle{StrokeColor: trackColor, StrokeWidth: thickness})

	ratio := s.ratio
	if math.IsNaN(ratio) || ratio <= 0 {
		return
	}
	if ratio > 1 {
		ratio = 1
	}
	var arc ui.Path
	if ratio >= 1 {
		arc = ui.Path{}.Circle(cx, cy, radius)
	} else {
		start := -math.Pi / 2
		arc = ui.Path{}.Arc(cx, cy, radius, start, start+ratio*2*math.Pi)
	}
	c.DrawPath(arc, ui.PathStyle{
		StrokeColor: arcColor,
		StrokeWidth: thickness,
		LineCap:     ui.CapRound,
		LineJoin:    ui.JoinRound,
	})
}
