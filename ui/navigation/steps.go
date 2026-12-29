package navigation

import (
	"fmt"
	"strconv"

	"github.com/amuluze/kite/ui"
)

// StepItem describes one stage in a Steps indicator.
type StepItem struct {
	// Title is the stage name.
	Title string
	// Description is optional supporting text.
	Description string
	// Disabled prevents selecting this stage.
	Disabled bool
}

// StepsOptions configures a Steps sequence indicator.
type StepsOptions struct {
	// Steps lists stages in order.
	Steps []StepItem
	// Current binds the zero-based current step index to an external signal.
	// When nil the component owns an internal signal initialized from
	// DefaultCurrent.
	Current *ui.Signal[int]
	// DefaultCurrent sets the initial zero-based step when Current is nil.
	// Values are clamped to the step range.
	DefaultCurrent int
	// OnChange runs with the new index when the current step changes.
	OnChange func(index int)
	// Disabled disables the whole indicator.
	Disabled bool
	// Vertical stacks steps instead of laying them out horizontally.
	Vertical bool
	// Label overrides the accessibility label of the steps group.
	Label string
	// Key assigns a stable key prefix to the root and step nodes.
	Key string
}

func stepState(index, current int) string {
	switch {
	case index < current:
		return "Done"
	case index == current:
		return "Current"
	default:
		return "Pending"
	}
}

// Steps renders a step sequence indicator derived from the
// current index: steps before current are done, the current step is active, and
// later steps are pending. Each state is distinguished by glyph, status text,
// weight and color, and exposed through accessibility values. Click,
// Enter/Space and Left/Right/Up/Down/Home/End update the bound current index.
func Steps(opts StepsOptions) *ui.Node {
	m := metrics()
	total := len(opts.Steps)
	currentSig := opts.Current
	if currentSig == nil {
		currentSig = ui.NewSignal(clampIndex(opts.DefaultCurrent, total))
	}
	current := ui.NewMemo(func() int {
		return clampIndex(currentSig.Get(), total)
	})
	enabled := make([]bool, total)
	nodes := make([]*ui.Node, total)
	for i, item := range opts.Steps {
		enabled[i] = !opts.Disabled && !item.Disabled
	}

	activate := func(index int) {
		if index < 0 || index >= total || !enabled[index] {
			return
		}
		if current.Peek() == index {
			return
		}
		currentSig.Set(index)
		if opts.OnChange != nil {
			opts.OnChange(index)
		}
	}
	move := func(index int) {
		if index < 0 || index >= total || !enabled[index] {
			return
		}
		if nodes[index] != nil {
			nodes[index].RequestFocus()
		}
		activate(index)
	}
	summary := ui.NewMemo(func() string {
		cur := current.Get()
		if cur < 0 || cur >= total {
			return "0 of 0 steps"
		}
		title := defaultLabel(opts.Steps[cur].Title, fmt.Sprintf("Step %d", cur+1))
		return fmt.Sprintf("Step %d of %d: %s", cur+1, total, title)
	})
	dotSize := m.SpaceMD + m.SpaceXS

	var root *ui.Node
	if opts.Vertical {
		root = ui.Column().Gap(m.SpaceSM).Align(ui.AlignStart)
	} else {
		root = ui.Flow().Gap(m.SpaceMD).Align(ui.AlignCenter)
	}
	root.Key(opts.Key).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Steps")).
		AccessibilityValue(summary).
		Disabled(opts.Disabled)
	root.Children(func() {
		for i, item := range opts.Steps {
			index := i
			it := item
			doneCond := func() bool {
				cur := current.Get()
				return cur >= 0 && index < cur
			}
			currentCond := func() bool { return current.Get() == index }

			step := ui.ButtonBase().
				Key(indexedKey(opts.Key, "step", index)).
				Gap(m.SpaceSM).
				OnClick(func() { activate(index) }).
				Disabled(opts.Disabled || it.Disabled).
				AccessibilityLabel(defaultLabel(it.Title, fmt.Sprintf("Step %d", index+1))).
				AccessibilityValue(func() string {
					return stepState(index, current.Get())
				}).
				OnKey(func(ev ui.KeyEvent) bool {
					switch ev.Key {
					case "Right", "Down":
						move(moveEnabled(enabled, index, 1))
						return true
					case "Left", "Up":
						move(moveEnabled(enabled, index, -1))
						return true
					case "Home":
						move(firstEnabled(enabled))
						return true
					case "End":
						move(lastEnabled(enabled))
						return true
					}
					if isActivateSpace(ev) {
						activate(index)
						return true
					}
					return false
				}).
				Children(func() {
					indicator := ui.Column().
						Key(indexedKey(opts.Key, "indicator", index)).
						Width(dotSize).Height(dotSize).Radius(dotSize / 2).
						Align(ui.AlignCenter).Justify(ui.JustifyCenter)
					indicator.BaseStyle(
						ui.Background(ui.ThemeSurfaceAlt),
						ui.BorderWidth(1),
						ui.BorderColor(ui.ThemeBorder),
					)
					conditionalStyle(indicator, doneCond,
						ui.Background(ui.ThemeSuccess),
						ui.BorderColor(ui.ThemeSuccess),
					)
					conditionalStyle(indicator, currentCond,
						ui.Background(ui.ThemeAccent),
						ui.BorderColor(ui.ThemeAccent),
					)
					indicator.Children(func() {
						glyph := ui.Text(func() string {
							if currentCond() {
								return "●"
							}
							if doneCond() {
								return "✓"
							}
							return strconv.Itoa(index + 1)
						}).FontSize(m.FontSizeCaption)
						glyph.Foreground(ui.ThemeMuted)
						conditionalStyle(glyph, func() bool {
							return doneCond() || currentCond()
						}, ui.Foreground(ui.ThemeOnAccent), ui.FontWeightOf(ui.WeightSemibold))
					})

					textCol := ui.Column().Gap(m.SpaceXS).Align(ui.AlignStart)
					textCol.Children(func() {
						ui.Text(defaultLabel(it.Title, fmt.Sprintf("Step %d", index+1))).
							Style(ui.FontWeightOf(ui.WeightMedium))
						if it.Description != "" {
							ui.Text(it.Description).
								FontSize(m.FontSizeCaption).
								Foreground(ui.ThemeMuted)
						}
						status := ui.Text(func() string {
							return stepState(index, current.Get())
						}).FontSize(m.FontSizeCaption)
						status.Foreground(ui.ThemeMuted)
						conditionalStyle(status, doneCond, ui.Foreground(ui.ThemeSuccess))
						conditionalStyle(status, currentCond, ui.Foreground(ui.ThemeAccent))
					})
				})
			styleButton(step, m.SpaceSM, m.SpaceXS)
			conditionalStyle(step, currentCond,
				ui.Background(ui.ThemeSurfaceAlt),
				ui.BorderColor(ui.ThemeAccent),
			)
			step.Style(ui.StyleWhen(ui.Focused(), ui.BorderWidth(2), ui.BorderColor(ui.ThemeFocus)))
			nodes[index] = step
		}
		if total == 0 {
			ui.Text("No steps").FontSize(m.FontSizeCaption).Foreground(ui.ThemeMuted)
		}
	})
	return root
}
