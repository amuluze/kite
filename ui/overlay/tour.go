package overlay

import (
	"fmt"

	"github.com/amuluze/kite/ui"
)

const (
	tourNextKey     = "ui-tour-next"
	tourBackKey     = "ui-tour-back"
	tourSkipKey     = "ui-tour-skip"
	tourProgressKey = "ui-tour-progress"
	tourTitleKey    = "ui-tour-title"
	tourDescKey     = "ui-tour-description"
)

// TourStep describes one step of a Tour.
type TourStep struct {
	// Title is the step heading rendered in bold.
	Title string
	// Description is supporting text rendered below Title.
	Description string
	// Content optionally declares custom step content built while the step is
	// active and disposed when leaving it.
	Content func()
}

// TourOptions configures a Tour.
type TourOptions struct {
	// Steps are the ordered tour steps. An empty slice makes Tour inert.
	Steps []TourStep
	// NextLabel is the next button label (default "Next").
	NextLabel string
	// DoneLabel is the final-step confirm label (default "Done").
	DoneLabel string
	// BackLabel is the back button label (default "Back").
	BackLabel string
	// SkipLabel is the skip button label (default "Skip"). Use HideSkip to omit
	// the skip button.
	SkipLabel string
	// HideSkip omits the skip button.
	HideSkip bool
	// StartStep is the zero-based step shown when the tour opens (clamped to the
	// valid range; < 0 defaults to 0).
	StartStep int
	// Width is the dialog card width in points (<= 0 defaults to 460).
	Width float64
	// CloseOnScrim closes the tour when pressing the dimmed scrim outside the card.
	CloseOnScrim bool
	// DisableEscape prevents Escape from closing the tour.
	DisableEscape bool
	// OnStepChange runs after the active step index changes (forward or back).
	OnStepChange func(index int)
	// OnDone runs when the final step's done button is activated, before closing.
	OnDone func()
	// OnSkip runs when the skip button is activated, before closing.
	OnSkip func()
	// OnClose receives every dialog close reason after the open signal updates.
	OnClose func(ui.DialogCloseReason)
}

// Tour mounts a modal multi-step guide bound to open and returns
// the host node to place in the layout. The host renders no visible content
// itself; the dialog card appears above page content while open is true.
//
// Tour resolves forward/back/done/skip and step bounds internally. Back is
// disabled on the first step; Next becomes Done on the last step and closes with
// OnDone. Skip closes with OnSkip. Escape and scrim follow DialogOptions and
// report through OnClose without invoking OnSkip. Each open resets the tour to
// StartStep. The initial step focuses the first enabled footer control. Stable
// keys: "ui-tour-next", "ui-tour-back", "ui-tour-skip", "ui-tour-progress",
// "ui-tour-title", and "ui-tour-description". A nil open signal or empty Steps
// returns an inert host node.
func Tour(open *ui.Signal[bool], opts TourOptions) *ui.Node {
	host := ui.Column()
	if open == nil || len(opts.Steps) == 0 {
		return host
	}
	m := ui.DefaultTheme.Metrics
	steps := append([]TourStep(nil), opts.Steps...)
	last := len(steps) - 1
	start := opts.StartStep
	if start < 0 {
		start = 0
	}
	if start > last {
		start = last
	}
	nextLabel := opts.NextLabel
	if nextLabel == "" {
		nextLabel = "Next"
	}
	doneLabel := opts.DoneLabel
	if doneLabel == "" {
		doneLabel = "Done"
	}
	backLabel := opts.BackLabel
	if backLabel == "" {
		backLabel = "Back"
	}
	skipLabel := opts.SkipLabel
	if skipLabel == "" {
		skipLabel = "Skip"
	}
	width := opts.Width
	if width <= 0 {
		width = 460
	}
	step := ui.NewSignal(start)
	finish := func(callback func()) {
		if callback != nil {
			callback()
		}
		if open.Peek() {
			open.Set(false)
		}
	}
	host.Dialog(open, ui.DialogOptions{
		Width:           width,
		DisableEscape:   opts.DisableEscape,
		CloseOnScrim:    opts.CloseOnScrim,
		HideCloseButton: true,
		OnClose:         opts.OnClose,
	}, func() {
		if step.Peek() != start {
			step.Set(start)
		}
		root := ui.Column().FillWidth().Align(ui.AlignStretch).Gap(m.SpaceSM)
		root.Children(func() {
			ui.Text(func() string {
				return steps[clampStep(step.Get(), last)].Title
			}).Key(tourTitleKey).Bold().FontSize(m.FontSizeBody + 2).Foreground(ui.ThemeText)
			ui.Wrap(func() string {
				return steps[clampStep(step.Get(), last)].Description
			}).Key(tourDescKey).FontSize(m.FontSizeBody).Foreground(ui.ThemeMuted)
			for i := range steps {
				idx := i
				if steps[idx].Content == nil {
					continue
				}
				ui.Show(func() bool { return clampStep(step.Get(), last) == idx }, func() {
					steps[idx].Content()
				})
			}
			footer := ui.Row().FillWidth().Align(ui.AlignCenter).Gap(m.SpaceSM)
			footer.Children(func() {
				ui.Text(func() string {
					return fmt.Sprintf("%d of %d", clampStep(step.Get(), last)+1, len(steps))
				}).Key(tourProgressKey).FontSize(m.FontSizeCaption).Foreground(ui.ThemeMuted)
				ui.Spacer()
				if !opts.HideSkip {
					ui.Button(skipLabel).Key(tourSkipKey).OnClick(func() {
						finish(opts.OnSkip)
					})
				}
				ui.Button(backLabel).Key(tourBackKey).
					Style(ui.Disabled(func() bool { return step.Get() <= 0 })).
					OnClick(func() {
						cur := step.Peek()
						if cur <= 0 {
							return
						}
						next := cur - 1
						step.Set(next)
						if opts.OnStepChange != nil {
							opts.OnStepChange(next)
						}
					})
				ui.Button(func() string {
					if clampStep(step.Get(), last) >= last {
						return doneLabel
					}
					return nextLabel
				}).Key(tourNextKey).OnClick(func() {
					cur := step.Peek()
					if cur >= last {
						finish(opts.OnDone)
						return
					}
					next := cur + 1
					step.Set(next)
					if opts.OnStepChange != nil {
						opts.OnStepChange(next)
					}
				})
			})
		})
	})
	return host
}

func clampStep(v, last int) int {
	if v < 0 {
		return 0
	}
	if v > last {
		return last
	}
	return v
}
