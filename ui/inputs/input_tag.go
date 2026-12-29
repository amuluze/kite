package inputs

import (
	"strings"

	"github.com/amuluze/kite/ui"
)

// InputTagOptions configures an InputTag.
//
// InputTagOptions is part of the opt-in inputs component package
// and may change before it reaches the stable API baseline.
type InputTagOptions struct {
	// Placeholder is the hint drawn while the draft field is empty.
	Placeholder string
	// Disabled disables the draft field and chip removal buttons.
	Disabled bool
	// AllowDuplicates allows adding the same tag more than once.
	AllowDuplicates bool
	// MaxTags limits the number of tags when > 0.
	MaxTags int
	// Label is the accessible name for the tag group and draft input.
	Label string
	// OnInvalid runs when a submitted tag is blank, a duplicate (when
	// duplicates are disabled), or rejected by MaxTags.
	OnInvalid func(tag string)
}

// InputTag returns a tag editor bound to value. Pressing Enter in the draft
// field adds the trimmed text when it is valid; each chip has a remove button.
// Blank input is cleared without adding a tag and invalid additions leave the
// bound value unchanged.
//
// InputTag composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func InputTag(value *ui.Signal[[]string], opts InputTagOptions) *ui.Node {
	metrics := ui.DefaultTheme.Metrics
	if value == nil {
		value = ui.NewSignalFunc([]string(nil), equalStringSlice)
	}
	draft := ui.NewSignal("")

	root := ui.Column().
		Gap(metrics.SpaceXS).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Tags")).
		Disabled(opts.Disabled)

	var input *ui.Node
	reject := func(tag string) {
		if opts.OnInvalid != nil {
			opts.OnInvalid(tag)
		}
	}
	deleteAt := func(idx int) {
		cur := value.Peek()
		if idx < 0 || idx >= len(cur) {
			return
		}
		next := make([]string, 0, len(cur)-1)
		next = append(next, cur[:idx]...)
		next = append(next, cur[idx+1:]...)
		value.Set(next)
	}
	commit := func() {
		tag := strings.TrimSpace(draft.Peek())
		if tag == "" {
			draft.Set("")
			reject("")
			return
		}
		cur := value.Peek()
		if !opts.AllowDuplicates && containsString(cur, tag) {
			reject(tag)
			return
		}
		if opts.MaxTags > 0 && len(cur) >= opts.MaxTags {
			reject(tag)
			return
		}
		next := make([]string, 0, len(cur)+1)
		next = append(next, cur...)
		next = append(next, tag)
		value.Set(next)
		draft.Set("")
	}

	hasTags := ui.NewMemo(func() bool { return len(value.Get()) > 0 })
	chipHeight := metrics.FontSizeBody + metrics.SpaceSM

	root.Children(func() {
		ui.Show(hasTags, func() {
			ui.Flow().Gap(metrics.SpaceXS).Align(ui.AlignCenter).Children(func() {
				ui.Dynamic(func() {
					tags := value.Get()
					for idx, tag := range tags {
						index := idx
						label := tag
						chip := ui.Row().
							Align(ui.AlignCenter).
							Gap(metrics.SpaceXS).
							MinHeight(chipHeight).
							Background(ui.ThemeSurfaceAlt).
							Radius(metrics.RadiusSmall).
							Style(ui.PaddingLTRB(metrics.SpaceSM, 0, metrics.SpaceXS, 0))
						chip.Children(func() {
							ui.Text(label).
								Foreground(ui.ThemeText).
								FontSize(metrics.FontSizeBody)
							ui.Button("×").
								AccessibilityLabel("Remove "+label).
								FontSize(metrics.FontSizeBody).
								Background(ui.ColorClear).
								PadXY(metrics.SpaceXS, 0).
								Radius(metrics.RadiusSmall).
								OnClick(func() { deleteAt(index) })
						})
					}
				})
			})
		})

		input = ui.TextFieldBase(draft).
			Placeholder(opts.Placeholder).
			AccessibilityLabel(defaultLabel(opts.Label, "Add tag")).
			FontSize(metrics.FontSizeBody).
			MinHeight(metrics.ControlHeight).
			OnSubmit(commit)
		input.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == "Backspace" && draft.Peek() == "" {
				cur := value.Peek()
				if len(cur) > 0 {
					deleteAt(len(cur) - 1)
					return true
				}
			}
			return false
		})
	})
	return root
}

func equalStringSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func containsString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}
