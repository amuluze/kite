package navigation

import (
	"fmt"
	"strings"

	"github.com/amuluze/kite/ui"
)

// EditableTabsOptions configures an EditableTabs strip.
//
// EditableTabsOptions is part of the opt-in navigation component
// package and may change before it reaches the stable API baseline.
type EditableTabsOptions struct {
	// Label is the accessible name of the tab strip.
	Label string
	// Disabled disables tab selection, rename, close and add actions.
	Disabled bool
	// Key optionally assigns a stable key prefix to tabs and actions.
	Key string
	// OnChange runs after selection, rename, close or add changes the tab state.
	OnChange func(tabs []string, active string)
}

// EditableTabs renders a tab strip bound to tabs and active with inline rename
// (Enter commits, Escape cancels), active-tab close, and add-tab actions. Tab
// labels are kept unique and non-empty when renamed; closing the last tab leaves
// active empty.
//
// EditableTabs composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func EditableTabs(tabs *ui.Signal[[]string], active *ui.Signal[string], opts EditableTabsOptions) *ui.Node {
	m := metrics()
	tabSig := tabs
	if tabSig == nil {
		tabSig = ui.NewSignalFunc([]string(nil), equalStringSliceNav)
	}
	activeSig := active
	if activeSig == nil {
		activeSig = ui.NewSignal("")
	}
	editing := ui.NewSignal(false)
	draft := ui.NewSignal("")

	notify := func() {
		if opts.OnChange != nil {
			opts.OnChange(append([]string(nil), tabSig.Peek()...), activeSig.Peek())
		}
	}
	commitRename := func(oldLabel string) {
		nextLabel := strings.TrimSpace(draft.Peek())
		cur := tabSig.Peek()
		if nextLabel == "" {
			editing.Set(false)
			return
		}
		idx := -1
		for i, label := range cur {
			if label == oldLabel {
				idx = i
				continue
			}
			if label == nextLabel {
				editing.Set(false)
				return
			}
		}
		if idx < 0 {
			editing.Set(false)
			return
		}
		next := append([]string(nil), cur...)
		next[idx] = nextLabel
		editing.Set(false)
		tabSig.Set(next)
		activeSig.Set(nextLabel)
		notify()
	}
	closeTab := func(label string) {
		cur := tabSig.Peek()
		idx := -1
		for i, item := range cur {
			if item == label {
				idx = i
				break
			}
		}
		if idx < 0 {
			return
		}
		next := make([]string, 0, len(cur)-1)
		next = append(next, cur[:idx]...)
		next = append(next, cur[idx+1:]...)
		editing.Set(false)
		tabSig.Set(next)
		if len(next) == 0 {
			activeSig.Set("")
		} else if activeSig.Peek() == label {
			if idx >= len(next) {
				idx = len(next) - 1
			}
			activeSig.Set(next[idx])
		}
		notify()
	}
	selectTab := func(label string) {
		if opts.Disabled {
			return
		}
		if activeSig.Peek() != label {
			activeSig.Set(label)
		}
		editing.Set(false)
		notify()
	}
	addTab := func() {
		if opts.Disabled {
			return
		}
		cur := tabSig.Peek()
		name := "Tab 1"
		for n := 1; ; n++ {
			name = fmt.Sprintf("Tab %d", n)
			exists := false
			for _, label := range cur {
				if label == name {
					exists = true
					break
				}
			}
			if !exists {
				break
			}
		}
		next := append(append([]string(nil), cur...), name)
		tabSig.Set(next)
		activeSig.Set(name)
		editing.Set(false)
		notify()
	}

	root := ui.Row().
		Key(opts.Key).
		Align(ui.AlignCenter).
		Gap(m.SpaceXS).
		Pad(m.SpaceXS).
		Background(ui.ThemeSurface).
		Border(1, ui.ThemeBorder).
		Radius(m.RadiusControl).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Editable tabs")).
		Disabled(opts.Disabled)

	root.Children(func() {
		ui.Dynamic(func() {
			list := tabSig.Get()
			selected := activeSig.Get()
			isEditing := editing.Get()
			for i, label := range list {
				idx := i
				tabLabel := label
				isPassive := opts.Disabled || editing.Get()
				selectedCond := ui.Condition(func(*ui.Node) bool { return activeSig.Get() == tabLabel })
				tab := ui.Row().
					Key(subKey(opts.Key, fmt.Sprintf("-tab-row-%d", idx))).
					Align(ui.AlignCenter).
					Gap(m.SpaceXS/2).
					PadXY(m.SpaceXS, m.SpaceXS/2).
					Radius(m.RadiusSmall).
					Background(ui.ThemeSurfaceAlt).
					Border(1, ui.ColorClear)
				tab.Style(
					ui.StyleWhen(selectedCond, ui.Background(ui.ThemeHover), ui.BorderColor(ui.ThemeAccent)),
					ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
				)
				tab.Children(func() {
					if isEditing && selected == tabLabel {
						edit := ui.TextFieldBase(draft).
							Key(subKey(opts.Key, "-edit")).
							Width(max(80, m.SpaceSM*6)).
							AccessibilityLabel("Rename " + tabLabel)
						edit.OnKey(func(ev ui.KeyEvent) bool {
							switch ev.Key {
							case "Enter":
								commitRename(tabLabel)
								return true
							case "Escape":
								editing.Set(false)
								return true
							}
							return false
						})
						edit.RequestFocus()
					} else {
						labelBtn := ui.ButtonBase().
							Key(subKey(opts.Key, fmt.Sprintf("-tab-%d", idx))).
							AccessibilityLabel(tabLabel).
							AccessibilityValue(func() string {
								if activeSig.Get() == tabLabel {
									return "1"
								}
								return "0"
							}).
							Disabled(isPassive).
							OnClick(func() { selectTab(tabLabel) })
						labelBtn.Children(func() {
							ui.Text(tabLabel).FontSize(m.FontSizeBody).Foreground(ui.ThemeText)
						})
					}
					if selected == tabLabel && !isEditing {
						renameBtn := ui.Button("✎").
							Key(subKey(opts.Key, "-rename")).
							AccessibilityLabel("Rename " + tabLabel).
							Disabled(opts.Disabled).
							OnClick(func() {
								draft.Set(tabLabel)
								editing.Set(true)
							})
						_ = renameBtn
						closeBtn := ui.Button("×").
							Key(subKey(opts.Key, "-close")).
							AccessibilityLabel("Close " + tabLabel).
							Disabled(opts.Disabled).
							OnClick(func() { closeTab(tabLabel) })
						_ = closeBtn
					}
				})
			}
		})
		add := ui.Button("+").
			Key(subKey(opts.Key, "-add")).
			AccessibilityLabel(defaultLabel("Add tab", "Add tab")).
			Disabled(opts.Disabled).
			OnClick(addTab)
		_ = add
	})
	return root
}

func equalStringSliceNav(a, b []string) bool {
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
