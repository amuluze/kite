package feedback

import (
	"math"

	"github.com/amuluze/kite/ui"
)

// SpinnerOptions configures a deterministic Spinner indicator.
type SpinnerOptions struct {
	// Size is the outer diameter in points. Zero, negative or NaN values use
	// Metrics.ControlHeight.
	Size float64
	// Thickness is the stroke width in points. Zero, negative or NaN values use
	// Metrics.SpaceXS and clamp to half of Size.
	Thickness float64
	// Phase rotates the fixed 270-degree arc as a fraction of a full turn. It
	// is wrapped modulo 1; NaN or infinite values fall back to 0. The phase is
	// static for a given node (no animation loop).
	Phase float64
	// Label is the accessible label. Empty defaults to "Loading".
	Label string
	// Disabled paints muted tokens and marks the indicator disabled in AX.
	Disabled bool
}

// Spinner renders a deterministic static spinner from a track and
// a fixed 270-degree accent arc. It never runs an animation loop or idle frame
// timer.
func Spinner(opts SpinnerOptions) *ui.Node {
	m := feedbackMetrics()

	size := opts.Size
	if size <= 0 || math.IsNaN(size) {
		size = m.ControlHeight
	}
	thickness := opts.Thickness
	if thickness <= 0 || math.IsNaN(thickness) {
		thickness = m.SpaceXS
	}
	if thickness > size/2 {
		thickness = size / 2
	}
	phase := opts.Phase
	if math.IsNaN(phase) || math.IsInf(phase, 0) {
		phase = 0
	}
	phase = math.Mod(phase, 1)
	if phase < 0 {
		phase += 1
	}
	label := opts.Label
	if label == "" {
		label = "Loading"
	}

	n := ui.Column().
		Width(size).
		Height(size).
		Role(ui.AXRoleProgress).
		AccessibilityLabel(label).
		Style(ui.Disabled(opts.Disabled))

	n.Draw(func(c *ui.Canvas, r ui.Rect) {
		drawSpinner(c, r, thickness, phase, opts.Disabled)
	})
	return n
}

func drawSpinner(c *ui.Canvas, r ui.Rect, thickness, phase float64, disabled bool) {
	d := math.Min(r.W, r.H)
	if d <= 0 {
		return
	}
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
	if disabled {
		trackColor = th.SurfaceAlt
		arcColor = th.Muted
	}

	track := c.CachedPath("spinner-track", func() ui.Path {
		return ui.Path{}.Circle(cx, cy, radius)
	})
	c.DrawPath(track, ui.PathStyle{StrokeColor: trackColor, StrokeWidth: thickness})

	start := -math.Pi/2 + phase*2*math.Pi
	arc := ui.Path{}.Arc(cx, cy, radius, start, start+3*math.Pi/2)
	c.DrawPath(arc, ui.PathStyle{
		StrokeColor: arcColor,
		StrokeWidth: thickness,
		LineCap:     ui.CapRound,
		LineJoin:    ui.JoinRound,
	})
}
