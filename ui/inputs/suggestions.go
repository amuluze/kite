package inputs

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/amuluze/kite/ui"
)

// AutocompleteOptions configures an Autocomplete field.
//
// AutocompleteOptions is part of the opt-in inputs component
// package and may change before it reaches the stable API baseline.
type AutocompleteOptions struct {
	// Placeholder is the input hint while empty.
	Placeholder string
	// Label is the accessible name of the input.
	Label string
	// Disabled disables the input and suggestions.
	Disabled bool
	// Key optionally assigns a stable key prefix to the input and suggestions.
	Key string
	// OnSelect runs after a suggestion is committed to value.
	OnSelect func(string)
}

// Autocomplete renders a text input with a filtered suggestion list bound to
// value. Suggestions appear while value contains a non-empty query (or a
// non-empty initial value); Up/Down move the active row, Enter commits it and
// Escape dismisses the list until the next value change.
//
// Autocomplete composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func Autocomplete(value *ui.Signal[string], options []string, opts AutocompleteOptions) *ui.Node {
	m := ui.DefaultTheme.Metrics
	sig := value
	if sig == nil {
		sig = ui.NewSignal("")
	}
	items := append([]string(nil), options...)
	active := ui.NewSignal(-1)
	dismissed := ui.NewSignal(false)
	filtered := ui.NewMemoFunc(func() []string {
		q := strings.ToLower(strings.TrimSpace(sig.Get()))
		if q == "" {
			return nil
		}
		out := make([]string, 0, len(items))
		for _, item := range items {
			if strings.Contains(strings.ToLower(item), q) {
				out = append(out, item)
			}
		}
		return out
	}, slices.Equal)
	show := ui.NewMemo(func() bool {
		return !dismissed.Get() && len(filtered.Get()) > 0
	})

	root := ui.Column().
		Gap(m.SpaceXS / 2).
		Align(ui.AlignStretch).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Autocomplete")).
		Disabled(opts.Disabled)

	var input *ui.Node
	commit := func(option string) {
		if opts.Disabled {
			return
		}
		if sig.Peek() != option {
			sig.Set(option)
		}
		if opts.OnSelect != nil {
			opts.OnSelect(option)
		}
		active.Set(-1)
		dismissed.Set(false)
		if input != nil {
			input.RequestFocus()
		}
	}
	root.Children(func() {
		input = ui.TextInput(sig).
			Key(subKey(opts.Key, "-input")).
			Placeholder(opts.Placeholder).
			AccessibilityLabel(defaultLabel(opts.Label, "Autocomplete"))
		input.OnKey(func(ev ui.KeyEvent) bool {
			if opts.Disabled {
				return false
			}
			if ev.Key == "Escape" {
				if show.Peek() {
					dismissed.Set(true)
					active.Set(-1)
					return true
				}
				return false
			}
			list := filtered.Peek()
			if len(list) == 0 {
				return false
			}
			switch ev.Key {
			case "Down", "ArrowDown":
				next := active.Peek() + 1
				if next < 0 || next >= len(list) {
					next = 0
				}
				active.Set(next)
				dismissed.Set(false)
				return true
			case "Up", "ArrowUp":
				next := active.Peek() - 1
				if next < 0 {
					next = len(list) - 1
				}
				active.Set(next)
				dismissed.Set(false)
				return true
			case "Enter":
				idx := active.Peek()
				if idx < 0 && len(list) > 0 {
					idx = 0
				}
				if idx >= 0 && idx < len(list) {
					commit(list[idx])
					return true
				}
			}
			return false
		})
		ui.Show(show, func() {
			panel := ui.Column().
				FillWidth().
				Align(ui.AlignStretch).
				Gap(m.SpaceXS/2).
				Background(ui.ThemeSurface).
				Border(1, ui.ThemeBorder).
				Radius(m.RadiusControl).
				Pad(m.SpaceXS).
				Key(subKey(opts.Key, "-suggestions"))
			panel.Children(func() {
				ui.Dynamic(func() {
					list := filtered.Get()
					for i, option := range list {
						idx := i
						label := option
						activeCond := ui.Condition(func(*ui.Node) bool { return active.Get() == idx })
						row := ui.ButtonBase().
							FillWidth().
							Key(subKey(opts.Key, fmt.Sprintf("-option-%d", idx))).
							AccessibilityLabel(label).
							BaseStyle(
								ui.Background(ui.ColorClear),
								ui.Radius(m.RadiusSmall),
								ui.PaddingXY(m.SpaceSM, m.SpaceXS),
								ui.FontSize(m.FontSizeBody),
							).
							Style(ui.StyleWhen(activeCond, ui.Background(ui.ThemeHover)))
						row.Children(func() {
							ui.Text(label).Foreground(ui.ThemeText).FontSize(m.FontSizeBody)
						})
						row.OnClick(func() { commit(label) })
					}
				})
			})
		})
	})

	ui.Watch(sig.Get, func(_, _ string) {
		active.Set(-1)
		dismissed.Set(false)
	})
	return root
}

// MentionsOptions configures a Mentions input.
//
// MentionsOptions is part of the opt-in inputs component package
// and may change before it reaches the stable API baseline.
type MentionsOptions struct {
	// Placeholder is the input hint while empty.
	Placeholder string
	// Label is the accessible name of the input.
	Label string
	// Disabled disables typing and mention insertion.
	Disabled bool
	// Key optionally assigns a stable key prefix to the input and suggestions.
	Key string
	// OnSelect runs after a mention is inserted.
	OnSelect func(string)
}

// Mentions renders a text input with @-mention suggestions bound to value. A
// trailing @token (characters without whitespace) filters users by substring;
// Up/Down move the active suggestion, Enter or a click replaces the token with
// "@user " and Escape dismisses the list until the next value change.
//
// Mentions composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func Mentions(value *ui.Signal[string], users []string, opts MentionsOptions) *ui.Node {
	m := ui.DefaultTheme.Metrics
	sig := value
	if sig == nil {
		sig = ui.NewSignal("")
	}
	userList := append([]string(nil), users...)
	active := ui.NewSignal(-1)
	dismissed := ui.NewSignal(false)
	type queryState struct {
		start int
		query string
		ok    bool
	}
	query := ui.NewMemo(func() queryState {
		text := sig.Get()
		idx := strings.LastIndex(text, "@")
		if idx < 0 {
			return queryState{}
		}
		if idx > 0 {
			prev, _ := utf8.DecodeLastRuneInString(text[:idx])
			if prev != ' ' && prev != '\t' && prev != '\n' && prev != '\r' {
				return queryState{}
			}
		}
		tail := text[idx+1:]
		if strings.IndexFunc(tail, func(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' }) >= 0 {
			return queryState{}
		}
		return queryState{start: idx, query: strings.ToLower(tail), ok: true}
	})
	filtered := ui.NewMemoFunc(func() []string {
		q := query.Get()
		if !q.ok {
			return nil
		}
		out := make([]string, 0, len(userList))
		for _, user := range userList {
			if strings.Contains(strings.ToLower(user), q.query) {
				out = append(out, user)
			}
		}
		return out
	}, slices.Equal)
	show := ui.NewMemo(func() bool {
		return !dismissed.Get() && query.Get().ok && len(filtered.Get()) > 0
	})

	root := ui.Column().
		Gap(m.SpaceXS / 2).
		Align(ui.AlignStretch).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Mentions")).
		Disabled(opts.Disabled)

	var input *ui.Node
	commit := func(user string) {
		if opts.Disabled {
			return
		}
		q := query.Peek()
		if !q.ok {
			return
		}
		text := sig.Peek()
		if q.start > len(text) {
			return
		}
		next := text[:q.start] + "@" + user + " "
		sig.Set(next)
		if opts.OnSelect != nil {
			opts.OnSelect(user)
		}
		active.Set(-1)
		dismissed.Set(false)
		if input != nil {
			input.RequestFocus()
		}
	}
	root.Children(func() {
		input = ui.TextInput(sig).
			Key(subKey(opts.Key, "-input")).
			Placeholder(opts.Placeholder).
			AccessibilityLabel(defaultLabel(opts.Label, "Mentions"))
		input.OnKey(func(ev ui.KeyEvent) bool {
			if opts.Disabled {
				return false
			}
			if ev.Key == "Escape" {
				if show.Peek() {
					dismissed.Set(true)
					active.Set(-1)
					return true
				}
				return false
			}
			list := filtered.Peek()
			if len(list) == 0 || !query.Peek().ok {
				return false
			}
			switch ev.Key {
			case "Down", "ArrowDown":
				next := active.Peek() + 1
				if next < 0 || next >= len(list) {
					next = 0
				}
				active.Set(next)
				dismissed.Set(false)
				return true
			case "Up", "ArrowUp":
				next := active.Peek() - 1
				if next < 0 {
					next = len(list) - 1
				}
				active.Set(next)
				dismissed.Set(false)
				return true
			case "Enter":
				idx := active.Peek()
				if idx < 0 && len(list) > 0 {
					idx = 0
				}
				if idx >= 0 && idx < len(list) {
					commit(list[idx])
					return true
				}
			}
			return false
		})
		ui.Show(show, func() {
			panel := ui.Column().
				FillWidth().
				Align(ui.AlignStretch).
				Gap(m.SpaceXS/2).
				Background(ui.ThemeSurface).
				Border(1, ui.ThemeBorder).
				Radius(m.RadiusControl).
				Pad(m.SpaceXS).
				Key(subKey(opts.Key, "-suggestions"))
			panel.Children(func() {
				ui.Dynamic(func() {
					list := filtered.Get()
					for i, user := range list {
						idx := i
						name := user
						label := "@" + name
						activeCond := ui.Condition(func(*ui.Node) bool { return active.Get() == idx })
						row := ui.ButtonBase().
							FillWidth().
							Key(subKey(opts.Key, fmt.Sprintf("-option-%d", idx))).
							AccessibilityLabel(label).
							BaseStyle(
								ui.Background(ui.ColorClear),
								ui.Radius(m.RadiusSmall),
								ui.PaddingXY(m.SpaceSM, m.SpaceXS),
								ui.FontSize(m.FontSizeBody),
							).
							Style(ui.StyleWhen(activeCond, ui.Background(ui.ThemeHover)))
						row.Children(func() {
							ui.Text(label).Foreground(ui.ThemeText).FontSize(m.FontSizeBody)
						})
						row.OnClick(func() { commit(name) })
					}
				})
			})
		})
	})

	ui.Watch(sig.Get, func(_, _ string) {
		active.Set(-1)
		dismissed.Set(false)
	})
	return root
}
