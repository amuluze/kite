package navigation

import "github.com/amuluze/kite/ui"

// TimelineStatus selects a Timeline event state. Each status maps
// to a theme token and also renders a distinct glyph and text label so the
// state is never conveyed by color alone.
type TimelineStatus uint8

const (
	// TimelineAccent is the default informational status (ThemeAccent).
	TimelineAccent TimelineStatus = iota
	// TimelineSuccess marks a completed event (ThemeSuccess).
	TimelineSuccess
	// TimelineWarning marks a warning event (ThemeWarning).
	TimelineWarning
	// TimelineError marks a failed event (ThemeError).
	TimelineError
)

func timelineStyle(status TimelineStatus) (glyph, label string, token ui.ThemeColor) {
	switch status {
	case TimelineSuccess:
		return "✓", "Completed", ui.ThemeSuccess
	case TimelineWarning:
		return "!", "Warning", ui.ThemeWarning
	case TimelineError:
		return "×", "Failed", ui.ThemeError
	default:
		return "•", "Active", ui.ThemeAccent
	}
}

// TimelineEvent describes one Timeline entry.
type TimelineEvent struct {
	// Time is the timestamp or date label.
	Time string
	// Title is the event headline.
	Title string
	// Description is optional supporting text.
	Description string
	// Status selects the semantic state. The zero value is TimelineAccent.
	Status TimelineStatus
}

// TimelineOptions configures a Timeline event list.
type TimelineOptions struct {
	// Events lists timeline entries in display order.
	Events []TimelineEvent
	// Label overrides the accessibility label of the timeline group.
	Label string
	// Key assigns a stable key prefix to the root and event nodes.
	Key string
}

// Timeline renders a non-interactive chronological list of
// events. Each event shows a colored status dot containing a glyph, plus a
// status text label mapped from ThemeAccent, ThemeSuccess, ThemeWarning and
// ThemeError.
func Timeline(opts TimelineOptions) *ui.Node {
	m := metrics()
	dotSize := m.SpaceMD + m.SpaceXS
	root := ui.Column().Key(opts.Key).Gap(m.SpaceSM).Align(ui.AlignStart).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Timeline"))
	root.Children(func() {
		for i, event := range opts.Events {
			index := i
			ev := event
			glyph, label, token := timelineStyle(ev.Status)
			row := ui.Row().
				Key(indexedKey(opts.Key, "event", index)).
				Gap(m.SpaceSM).
				Align(ui.AlignStart)
			row.Children(func() {
				dot := ui.Column().
					Key(indexedKey(opts.Key, "dot", index)).
					Width(dotSize).Height(dotSize).Radius(dotSize / 2).
					Align(ui.AlignCenter).Justify(ui.JustifyCenter).
					Background(token)
				dot.Children(func() {
					ui.Text(glyph).
						Key(indexedKey(opts.Key, "glyph", index)).
						FontSize(m.FontSizeCaption).
						Foreground(ui.ThemeOnAccent).
						Style(ui.FontWeightOf(ui.WeightSemibold))
				})

				body := ui.Column().Gap(m.SpaceXS).Align(ui.AlignStart)
				body.Children(func() {
					head := ui.Row().Gap(m.SpaceXS).Align(ui.AlignCenter)
					head.Children(func() {
						if ev.Time != "" {
							ui.Text(ev.Time).
								Key(indexedKey(opts.Key, "time", index)).
								FontSize(m.FontSizeCaption).
								Foreground(ui.ThemeMuted)
						}
						ui.Text(label).
							Key(indexedKey(opts.Key, "status", index)).
							FontSize(m.FontSizeCaption).
							Style(ui.FontWeightOf(ui.WeightSemibold)).
							Foreground(token)
					})
					if ev.Title != "" {
						ui.Text(ev.Title).
							Key(indexedKey(opts.Key, "title", index)).
							Style(ui.FontWeightOf(ui.WeightMedium))
					}
					if ev.Description != "" {
						ui.Text(ev.Description).
							Key(indexedKey(opts.Key, "description", index)).
							FontSize(m.FontSizeCaption).
							Foreground(ui.ThemeMuted)
					}
				})
			})
		}
		if len(opts.Events) == 0 {
			ui.Text("No events").FontSize(m.FontSizeCaption).Foreground(ui.ThemeMuted)
		}
	})
	return root
}
