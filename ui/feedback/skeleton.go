package feedback

import (
	"math"

	"github.com/amuluze/kite/ui"
)

// SkeletonOptions configures a static Skeleton placeholder block.
type SkeletonOptions struct {
	// Width is the placeholder width in points. Zero, negative or NaN values
	// use Metrics.SpaceLG * 6.
	Width float64
	// Height is the placeholder height in points. Zero, negative or NaN values
	// use Metrics.SpaceMD.
	Height float64
	// Radius is the corner radius in points. Zero, negative or NaN values use
	// Metrics.RadiusSmall; chain .Radius(0) for square corners.
	Radius float64
	// Label is the accessible label. Empty defaults to "Loading".
	Label string
	// Disabled marks the placeholder disabled in accessibility snapshots.
	Disabled bool
}

// Skeleton renders a static, measurable placeholder block using
// the SurfaceAlt theme token. It performs no animation and requests no frames.
func Skeleton(opts SkeletonOptions) *ui.Node {
	m := feedbackMetrics()

	width := opts.Width
	if width <= 0 || math.IsNaN(width) {
		width = m.SpaceLG * 6
	}
	height := opts.Height
	if height <= 0 || math.IsNaN(height) {
		height = m.SpaceMD
	}
	radius := opts.Radius
	if radius <= 0 || math.IsNaN(radius) {
		radius = m.RadiusSmall
	}
	label := opts.Label
	if label == "" {
		label = "Loading"
	}

	return ui.Column().
		Width(width).
		Height(height).
		Background(ui.ThemeSurfaceAlt).
		Radius(radius).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(label).
		Style(ui.Disabled(opts.Disabled))
}
