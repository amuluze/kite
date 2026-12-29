package inputs

import (
	"fmt"
	"math"

	"github.com/amuluze/kite/ui"
)

// RateOptions configures a Rate control.
//
// RateOptions is part of the opt-in inputs component package and
// may change before it reaches the stable API baseline.
type RateOptions struct {
	// Max is the number of stars. Values <= 0 default to 5.
	Max int
	// ReadOnly keeps the rating visible and focusable but blocks value changes.
	ReadOnly bool
	// Disabled disables pointer and keyboard interaction and removes focus.
	Disabled bool
	// StarSize is the star font size and cell width in points. Values <= 0 use
	// a size derived from the theme body and SpaceXS metrics.
	StarSize float64
	// Label is the accessible name for the rating slider.
	Label string
	// OnChange runs after a user action changes the rating.
	OnChange func(int)
}

// Rate returns a star rating bound to an int or float64 signal. Clicking,
// dragging and arrow keys change the rating clamped to [0, Max]; Home and End
// jump to the minimum and maximum. ReadOnly and Disabled prevent changes.
//
// Rate composes public Kite controls for opt-in use and remains
// experimental until validated and promoted.
func Rate[V ~int | ~float64](value *ui.Signal[V], opts RateOptions) *ui.Node {
	metrics := ui.DefaultTheme.Metrics
	if value == nil {
		value = ui.NewSignal(V(0))
	}
	maxStars := opts.Max
	if maxStars <= 0 {
		maxStars = 5
	}
	starSize := opts.StarSize
	if starSize <= 0 {
		starSize = metrics.FontSizeBody + metrics.SpaceXS
	}
	cellW := starSize + metrics.SpaceXS

	displayed := func(v V) int {
		f := float64(v)
		if math.IsNaN(f) {
			return 0
		}
		if math.IsInf(f, 0) {
			if f > 0 {
				return maxStars
			}
			return 0
		}
		n := int(math.Round(f))
		if n < 0 {
			return 0
		}
		if n > maxStars {
			return maxStars
		}
		return n
	}

	label := opts.Label
	if label == "" {
		label = "Rating"
	}

	root := ui.Row().
		Focusable().
		Align(ui.AlignCenter).
		MinHeight(metrics.ControlHeight).
		Role(ui.AXRoleSlider).
		AccessibilityLabel(label).
		AccessibilityValue(func() string {
			return fmt.Sprintf("%d of %d", displayed(value.Get()), maxStars)
		}).
		BaseStyle(
			ui.Background(ui.ColorClear),
			ui.Radius(metrics.RadiusSmall),
			ui.BorderWidth(2),
			ui.BorderColor(ui.ColorClear),
		).
		Style(
			ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
			ui.StyleWhen(ui.Focused(), ui.BorderColor(ui.ThemeFocus)),
		)

	apply := func(n int) {
		if opts.ReadOnly {
			return
		}
		if n < 0 {
			n = 0
		}
		if n > maxStars {
			n = maxStars
		}
		next := V(float64(n))
		if value.Peek() == next {
			return
		}
		value.Set(next)
		if opts.OnChange != nil {
			opts.OnChange(n)
		}
	}

	pressed := false
	root.Children(func() {
		for i := range maxStars {
			star := i + 1
			active := ui.Condition(func(n *ui.Node) bool {
				return displayed(value.Get()) >= star
			})
			ui.Text(func() string {
				if displayed(value.Get()) >= star {
					return "★"
				}
				return "☆"
			}).
				Width(cellW).
				FontSize(starSize).
				TextAlign(ui.TextCenter).
				BaseStyle(ui.Foreground(ui.ThemeMuted)).
				Style(ui.StyleWhen(active, ui.Foreground(ui.ThemeAccent)))
		}
	})

	root.OnPointerDown(func(ev ui.PointerEvent) bool {
		if opts.ReadOnly {
			return false
		}
		root.RequestFocus()
		pressed = true
		apply(int(ev.LocalX/cellW) + 1)
		return true
	})
	root.OnPointerMove(func(ev ui.PointerEvent) bool {
		if !pressed || opts.ReadOnly {
			return false
		}
		apply(int(ev.LocalX/cellW) + 1)
		return true
	})
	root.OnPointerUp(func(ev ui.PointerEvent) bool {
		pressed = false
		return true
	})
	root.OnKey(func(ev ui.KeyEvent) bool {
		if opts.ReadOnly {
			return false
		}
		switch ev.Key {
		case "Right", "Up":
			apply(displayed(value.Peek()) + 1)
			return true
		case "Left", "Down":
			apply(displayed(value.Peek()) - 1)
			return true
		case "Home":
			apply(0)
			return true
		case "End":
			apply(maxStars)
			return true
		case "Enter", " ":
			return true
		case "":
			if ev.Text == " " {
				return true
			}
		}
		return false
	})
	return root
}
