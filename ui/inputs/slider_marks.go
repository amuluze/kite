package inputs

import (
	"math"

	"github.com/amuluze/kite/ui"
)

// SliderMark describes one tick mark on a SliderMarks track.
//
// SliderMark is part of the opt-in inputs component package and
// may change before it reaches the stable API baseline.
type SliderMark struct {
	// Value is the mark position in the slider's [min, max] range.
	Value float64
	// Label, when non-empty, is rendered under the track with the other mark
	// labels.
	Label string
}

// SliderMarksOptions configures a SliderMarks control.
//
// SliderMarksOptions is part of the opt-in inputs component
// package and may change before it reaches the stable API baseline.
type SliderMarksOptions struct {
	// Step sets the core Slider step increment. Values <= 0 keep the core
	// continuous range behavior.
	Step float64
	// Disabled disables the slider.
	Disabled bool
	// Label is the accessible name for the slider. Empty defaults to "Slider
	// with marks".
	Label string
}

// SliderMarks returns a core Slider bound to value with drawn tick marks at the
// given values and optional labels below the track. Marks outside [min, max]
// and non-finite values are ignored. Signal binding, keyboard, pointer and
// Disabled behavior are inherited from the public Slider control.
//
// SliderMarks composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func SliderMarks(value *ui.Signal[float64], min, max float64, marks []SliderMark, opts SliderMarksOptions) *ui.Node {
	metrics := ui.DefaultTheme.Metrics
	if value == nil {
		value = ui.NewSignal(0.0)
	}
	if max < min {
		min, max = max, min
	}
	markCopy := append([]SliderMark(nil), marks...)
	hasLabels := false
	for _, mark := range markCopy {
		if mark.Label != "" {
			hasLabels = true
			break
		}
	}

	root := ui.Column().
		Gap(metrics.SpaceXS).
		Disabled(opts.Disabled)

	root.Children(func() {
		var slider *ui.Node
		slider = ui.Slider(value, min, max).
			Step(opts.Step).
			FillWidth().
			AccessibilityLabel(defaultLabel(opts.Label, "Slider with marks"))

		slider.DrawOver(func(c *ui.Canvas, _ ui.Rect) {
			track, ok := slider.PartRect(ui.PartTrack)
			if !ok || track.W <= 0 {
				return
			}
			th := c.Theme()
			tickH := th.Metrics.SpaceXS
			if tickH <= 0 {
				tickH = 2
			}
			for _, mark := range markCopy {
				if math.IsNaN(mark.Value) || math.IsInf(mark.Value, 0) {
					continue
				}
				if mark.Value < min || mark.Value > max {
					continue
				}
				frac := 0.0
				if max > min {
					frac = (mark.Value - min) / (max - min)
				}
				x := track.X + frac*track.W
				c.FillRect(ui.Rect{
					X: x - 0.5,
					Y: track.Y + track.H,
					W: 1,
					H: tickH,
				}, th.Muted)
			}
		})

		if hasLabels {
			labels := ui.Row().
				FillWidth().
				Gap(metrics.SpaceSM).
				Justify(ui.JustifySpaceBetween)
			labels.Children(func() {
				for _, mark := range markCopy {
					if mark.Label == "" {
						continue
					}
					ui.Text(mark.Label).
						FontSize(metrics.FontSizeCaption).
						Foreground(ui.ThemeMuted)
				}
			})
		}
	})
	return root
}
