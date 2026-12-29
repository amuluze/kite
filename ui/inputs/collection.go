package inputs

import (
	"fmt"

	"github.com/amuluze/kite/ui"
)

// TransferOptions configures a Transfer dual-listbox.
//
// TransferOptions is part of the opt-in inputs component package
// and may change before it reaches the stable API baseline.
type TransferOptions struct {
	// Label is the accessible name of the transfer group.
	Label string
	// SourceTitle and TargetTitle are the pane headings.
	SourceTitle string
	TargetTitle string
	// AddLabel and RemoveLabel are the accessible labels of the move buttons.
	AddLabel    string
	RemoveLabel string
	// Disabled disables every interaction.
	Disabled bool
	// Key optionally assigns a stable key prefix to items and move buttons.
	Key string
	// OnChange runs after a move changes the target selection.
	OnChange func([]string)
}

// Transfer renders a two-pane transfer control bound to target. Clicking a
// source or target row selects it; the move buttons transfer the selected item
// on click or Enter/Space. Target order follows the order of moves.
//
// Transfer composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func Transfer(items []string, target *ui.Signal[[]string], opts TransferOptions) *ui.Node {
	m := ui.DefaultTheme.Metrics
	sig := target
	if sig == nil {
		sig = ui.NewSignalFunc([]string(nil), equalStringSlice)
	}
	sourceItems := append([]string(nil), items...)
	leftSel := ui.NewSignal("")
	rightSel := ui.NewSignal("")

	contains := func(list []string, value string) bool { return containsString(list, value) }
	hasLeft := func() bool {
		sel := leftSel.Get()
		return sel != "" && contains(sourceItems, sel) && !contains(sig.Get(), sel)
	}
	hasRight := func() bool {
		sel := rightSel.Get()
		return sel != "" && contains(sig.Get(), sel)
	}
	canAdd := func() bool {
		if opts.Disabled {
			return false
		}
		return hasLeft()
	}
	canRemove := func() bool {
		if opts.Disabled {
			return false
		}
		return hasRight()
	}
	commit := func(next []string) {
		sig.Set(next)
		if opts.OnChange != nil {
			opts.OnChange(next)
		}
	}
	moveRight := func() {
		if !canAdd() {
			return
		}
		sel := leftSel.Peek()
		cur := append([]string(nil), sig.Peek()...)
		if contains(cur, sel) {
			return
		}
		next := append(cur, sel)
		leftSel.Set("")
		rightSel.Set(sel)
		commit(next)
	}
	moveLeft := func() {
		if !canRemove() {
			return
		}
		sel := rightSel.Peek()
		cur := sig.Peek()
		next := make([]string, 0, len(cur))
		found := false
		for _, item := range cur {
			if item == sel {
				found = true
				continue
			}
			next = append(next, item)
		}
		if !found {
			return
		}
		rightSel.Set("")
		leftSel.Set(sel)
		commit(next)
	}

	root := ui.Column().
		Key(opts.Key).
		FillWidth().
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Transfer")).
		Disabled(opts.Disabled)

	pane := func(title, emptyText string, keySuffix string, rowBuilder func()) *ui.Node {
		return ui.Column().
			Grow(1).
			FillWidth().
			MinWidth(140).
			MinHeight(160).
			Background(ui.ThemeSurface).
			Border(1, ui.ThemeBorder).
			Radius(m.RadiusControl).
			Pad(m.SpaceXS).
			Gap(m.SpaceXS / 2).
			Key(subKey(opts.Key, keySuffix)).
			Children(func() {
				ui.Text(title).FontSize(m.FontSizeBody).Foreground(ui.ThemeText).Bold()
				ui.Dynamic(func() {
					rowBuilder()
				})
			})
	}

	root.Children(func() {
		ui.Row().FillWidth().Align(ui.AlignStretch).Gap(m.SpaceSM).Children(func() {
			sourceTitle := defaultLabel(opts.SourceTitle, "Available")
			targetTitle := defaultLabel(opts.TargetTitle, "Selected")
			pane(sourceTitle, "No items", "-source", func() {
				cur := sig.Get()
				shown := 0
				for idx, item := range sourceItems {
					if contains(cur, item) {
						continue
					}
					shown++
					i := idx
					label := item
					selected := ui.Condition(func(*ui.Node) bool { return leftSel.Get() == label })
					row := ui.ButtonBase().
						FillWidth().
						Key(subKey(opts.Key, fmt.Sprintf("-source-item-%d", i))).
						Role(ui.AXRoleRow).
						AccessibilityLabel(label).
						AccessibilityValue(func() string {
							if leftSel.Get() == label {
								return "1"
							}
							return "0"
						}).
						BaseStyle(
							ui.Background(ui.ThemeSurface),
							ui.Radius(m.RadiusSmall),
							ui.PaddingXY(m.SpaceXS, m.SpaceXS/2),
							ui.MinHeight(m.RowHeight),
							ui.BorderWidth(1),
							ui.BorderColor(ui.ColorClear),
						).
						Style(
							ui.StyleWhen(selected, ui.Background(ui.ThemeHover), ui.BorderColor(ui.ThemeAccent)),
							ui.StyleWhen(ui.Focused(), ui.BorderColor(ui.ThemeFocus)),
						)
					row.Children(func() {
						ui.Text(label).Foreground(ui.ThemeText).FontSize(m.FontSizeBody)
					})
					row.OnClick(func() {
						if opts.Disabled {
							return
						}
						leftSel.Set(label)
					})
				}
				if shown == 0 {
					ui.Text("No items").Foreground(ui.ThemeMuted).FontSize(m.FontSizeCaption)
				}
			})
			ui.Column().
				Width(88).
				Align(ui.AlignCenter).
				Justify(ui.JustifyCenter).
				Gap(m.SpaceXS).
				Children(func() {
					add := ui.Button(defaultLabel(opts.AddLabel, "Move right")).
						Key(subKey(opts.Key, "-add")).
						AccessibilityLabel(defaultLabel(opts.AddLabel, "Move right")).
						OnClick(moveRight)
					add.Style(ui.Disabled(func() bool { return !canAdd() }))
					remove := ui.Button(defaultLabel(opts.RemoveLabel, "Move left")).
						Key(subKey(opts.Key, "-remove")).
						AccessibilityLabel(defaultLabel(opts.RemoveLabel, "Move left")).
						OnClick(moveLeft)
					remove.Style(ui.Disabled(func() bool { return !canRemove() }))
				})
			pane(targetTitle, "Empty", "-target", func() {
				cur := sig.Get()
				if len(cur) == 0 {
					ui.Text("Empty").Foreground(ui.ThemeMuted).FontSize(m.FontSizeCaption)
					return
				}
				for idx, item := range cur {
					i := idx
					label := item
					selected := ui.Condition(func(*ui.Node) bool { return rightSel.Get() == label })
					row := ui.ButtonBase().
						FillWidth().
						Key(subKey(opts.Key, fmt.Sprintf("-target-item-%d", i))).
						Role(ui.AXRoleRow).
						AccessibilityLabel(label).
						AccessibilityValue(func() string {
							if rightSel.Get() == label {
								return "1"
							}
							return "0"
						}).
						BaseStyle(
							ui.Background(ui.ThemeSurface),
							ui.Radius(m.RadiusSmall),
							ui.PaddingXY(m.SpaceXS, m.SpaceXS/2),
							ui.MinHeight(m.RowHeight),
							ui.BorderWidth(1),
							ui.BorderColor(ui.ColorClear),
						).
						Style(
							ui.StyleWhen(selected, ui.Background(ui.ThemeHover), ui.BorderColor(ui.ThemeAccent)),
							ui.StyleWhen(ui.Focused(), ui.BorderColor(ui.ThemeFocus)),
						)
					row.Children(func() {
						ui.Text(label).Foreground(ui.ThemeText).FontSize(m.FontSizeBody)
					})
					row.OnClick(func() {
						if opts.Disabled {
							return
						}
						rightSel.Set(label)
					})
				}
			})
		})
	})
	_ = pane
	return root
}

// UploadOptions configures an Upload drop zone.
//
// UploadOptions is part of the opt-in inputs component package
// and may change before it reaches the stable API baseline.
type UploadOptions struct {
	// Label is the main drop-zone heading.
	Label string
	// Hint describes accepted files and is shown under the heading.
	Hint string
	// BrowseLabel is the browse button label (default "Browse files").
	BrowseLabel string
	// Disabled disables drops and browsing.
	Disabled bool
	// Key optionally assigns a stable key to the drop zone and browse button.
	Key string
	// OnDrop receives the dropped absolute file paths.
	OnDrop func([]string)
	// OnBrowse runs when the browse button or Enter/Space on the zone is
	// activated; callers integrate a native file dialog here.
	OnBrowse func()
}

// Upload renders a file drop zone with an optional browse action. Dropped files
// are recorded in a local list and reported through OnDrop; keyboard
// activation of the zone invokes OnBrowse. The node uses the core file-drop
// target contract so disabled zones ignore drops.
//
// Upload composes public Kite controls for opt-in use and remains
// experimental until validated and promoted.
func Upload(opts UploadOptions) *ui.Node {
	m := ui.DefaultTheme.Metrics
	label := defaultLabel(opts.Label, "Upload files")
	hint := opts.Hint
	if hint == "" {
		hint = "Drop files here"
	}
	pending := ui.NewSignalFunc([]string(nil), equalStringSlice)
	browse := func() {
		if opts.Disabled || opts.OnBrowse == nil {
			return
		}
		opts.OnBrowse()
	}

	root := ui.Column().
		Key(opts.Key).
		FillWidth().
		Align(ui.AlignCenter).
		Justify(ui.JustifyCenter).
		Gap(m.SpaceXS).
		Pad(m.SpaceMD).
		MinHeight(120).
		Background(ui.ThemeSurfaceAlt).
		Border(1, ui.ThemeBorder).
		Radius(m.RadiusControl).
		Focusable(!opts.Disabled).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(label).
		AccessibilityHint(hint).
		Disabled(opts.Disabled).
		Style(
			ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
			ui.StyleWhen(ui.Focused(), ui.BorderWidth(2), ui.BorderColor(ui.ThemeFocus)),
		).
		OnDropFiles(func(paths []string) {
			if opts.Disabled || len(paths) == 0 {
				return
			}
			copyPaths := append([]string(nil), paths...)
			pending.Set(copyPaths)
			if opts.OnDrop != nil {
				opts.OnDrop(copyPaths)
			}
		}).
		OnKey(func(ev ui.KeyEvent) bool {
			if opts.Disabled || ev.Repeat {
				return false
			}
			if ev.Key == "Enter" || ev.Key == " " || (ev.Key == "" && ev.Text == " ") {
				browse()
				return true
			}
			return false
		})

	root.Children(func() {
		ui.Text("⇧⤓").FontSize(m.FontSizeTitle).Foreground(ui.ThemeAccent)
		ui.Text(label).FontSize(m.FontSizeBody).Foreground(ui.ThemeText).Bold()
		ui.Text(hint).FontSize(m.FontSizeCaption).Foreground(ui.ThemeMuted)
		if opts.OnBrowse != nil {
			ui.Button(defaultLabel(opts.BrowseLabel, "Browse files")).
				Key(subKey(opts.Key, "-browse")).
				AccessibilityLabel(defaultLabel(opts.BrowseLabel, "Browse files")).
				OnClick(browse)
		}
		ui.Show(func() bool { return len(pending.Get()) > 0 }, func() {
			ui.Column().Gap(m.SpaceXS / 2).Align(ui.AlignCenter).Children(func() {
				ui.Dynamic(func() {
					for _, path := range pending.Get() {
						ui.Text(path).
							Key(subKey(opts.Key, "-pending")).
							FontSize(m.FontSizeCaption).
							Foreground(ui.ThemeMuted)
					}
				})
			})
		})
	})
	return root
}

// QuestionnaireQuestion declares one question in a Questionnaire.
//
// QuestionnaireQuestion is part of the opt-in inputs component
// package and may change before it reaches the stable API baseline.
type QuestionnaireQuestion struct {
	// ID is the answer key passed to OnSubmit.
	ID string
	// Prompt is the visible question text.
	Prompt string
	// Options are the selectable answers.
	Options []string
	// Multiple allows selecting more than one option.
	Multiple bool
	// Required requires at least one answer before submission succeeds.
	Required bool
}

// QuestionnaireOptions configures a Questionnaire.
//
// QuestionnaireOptions is part of the opt-in inputs component
// package and may change before it reaches the stable API baseline.
type QuestionnaireOptions struct {
	// Label is the accessible name of the questionnaire group.
	Label string
	// SubmitLabel is the submit button label (default "Submit").
	SubmitLabel string
	// Disabled disables questions and submission.
	Disabled bool
	// Key optionally assigns a stable key prefix to questions and submit.
	Key string
	// OnSubmit receives a map from question ID to selected option labels.
	OnSubmit func(map[string][]string)
}

// Questionnaire renders questions with single-choice or multi-choice answers
// and a submit button. Required unanswered questions keep submit disabled; on
// submit the collected answers are passed to OnSubmit with copied slices.
//
// Questionnaire composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func Questionnaire(questions []QuestionnaireQuestion, opts QuestionnaireOptions) *ui.Node {
	m := ui.DefaultTheme.Metrics
	type answerState struct {
		single   *ui.Signal[string]
		multiple *ui.Signal[[]string]
		question QuestionnaireQuestion
	}
	states := make([]answerState, len(questions))
	root := ui.Column().
		Key(opts.Key).
		FillWidth().
		Align(ui.AlignStretch).
		Gap(m.SpaceMD).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Questionnaire")).
		Disabled(opts.Disabled)

	answers := func() map[string][]string {
		out := make(map[string][]string, len(states))
		for _, st := range states {
			if st.question.Multiple {
				if vals := st.multiple.Peek(); len(vals) > 0 {
					out[st.question.ID] = append([]string(nil), vals...)
				}
			} else if val := st.single.Peek(); val != "" {
				out[st.question.ID] = []string{val}
			}
		}
		return out
	}
	missingRequired := func() bool {
		for _, st := range states {
			if !st.question.Required {
				continue
			}
			if st.question.Multiple {
				if len(st.multiple.Get()) == 0 {
					return true
				}
			} else if st.single.Get() == "" {
				return true
			}
		}
		return false
	}
	submit := func() {
		if opts.Disabled || missingRequired() {
			return
		}
		if opts.OnSubmit != nil {
			opts.OnSubmit(answers())
		}
	}

	root.Children(func() {
		for i, q := range questions {
			idx := i
			question := q
			if question.Multiple {
				states[idx] = answerState{
					multiple: ui.NewSignalFunc([]string(nil), equalStringSlice),
					question: question,
				}
			} else {
				states[idx] = answerState{
					single:   ui.NewSignal(""),
					question: question,
				}
			}
			ui.Column().
				FillWidth().
				Align(ui.AlignStretch).
				Gap(m.SpaceXS / 2).
				Key(subKey(opts.Key, fmt.Sprintf("-question-%d", idx))).
				Children(func() {
					prompt := question.Prompt
					if prompt == "" {
						prompt = question.ID
					}
					ui.Text(prompt).FontSize(m.FontSizeBody).Foreground(ui.ThemeText).Bold()
					if question.Multiple {
						MultiSelect(question.Options, states[idx].multiple, MultiSelectOptions{
							Label:    prompt,
							Disabled: opts.Disabled,
							Key:      subKey(opts.Key, fmt.Sprintf("-q-%d", idx)),
						})
					} else {
						rg := ui.RadioGroup(question.Options, states[idx].single).
							Key(subKey(opts.Key, fmt.Sprintf("-q-%d", idx))).
							AccessibilityLabel(prompt).
							Disabled(opts.Disabled)
						_ = rg
					}
				})
		}
		btn := ui.Button(defaultLabel(opts.SubmitLabel, "Submit")).
			Key(subKey(opts.Key, "-submit")).
			AccessibilityLabel(defaultLabel(opts.SubmitLabel, "Submit")).
			OnClick(submit)
		btn.Style(ui.Disabled(func() bool { return opts.Disabled || missingRequired() }))
	})
	return root
}
