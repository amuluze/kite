package code

import (
	"strconv"
	"strings"

	"github.com/amuluze/kite/ui"
)

// EditorInputKey is the stable node key assigned to the
// TextArea inside CodeEditor so tests and automation can locate and focus it.
const EditorInputKey = "kite-code-editor-input"

// EditorOptions configures CodeEditor.
type EditorOptions struct {
	// Height fixes the scroll viewport height in points; values <= 0 use 240.
	Height float64
	// HideLineNumbers omits the line number gutter.
	HideLineNumbers bool
	// ReadOnly blocks edits (typing, paste, cut, delete, undo/redo and AX
	// setValue) while keeping focus, caret movement, selection and copy.
	ReadOnly bool
	// Disabled disables the whole editor: no focus, input or AX actions, and
	// content paints muted.
	Disabled bool
	// Placeholder is passed to the wrapped TextArea.
	Placeholder string
	// Label sets the TextArea accessibility label; empty uses "Code editor".
	Label string
	// OnSubmit is called on Cmd/Ctrl+Enter inside the wrapped TextArea.
	OnSubmit func()
}

// CodeEditor returns a real code editor node built on the core
// ui.TextArea bound to value. When value is nil an internal signal is used. The
// wrapped TextArea has Monospace and NoWrap enabled, with the code font size,
// row line height and theme colors; a scrollable viewport hosts a line number
// gutter beside it so gutter and code scroll together (the TextArea itself fills
// the content height, so vertical wheel scrolling and ScrollTo act on the
// returned Scroll; long lines still scroll horizontally inside the TextArea).
// Editing, undo/redo, selection and IME stay in the core TextArea. ReadOnly
// blocks mutating keys and AX setValue while preserving navigation and copy;
// Disabled disables the subtree. Line numbers rebuild deterministically from
// the bound signal's line count. The returned node is a vertically scrolling
// container.
func CodeEditor(value *ui.Signal[string], opts ...EditorOptions) *ui.Node {
	var o EditorOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	sig := value
	if sig == nil {
		sig = ui.NewSignal("")
	}
	metrics := ui.DefaultTheme.Metrics
	height := resolvedViewHeight(o.Height)
	lineH := codeRowHeight()
	label := o.Label
	if label == "" {
		label = "Code editor"
	}

	root := codeScroll(height, label)
	if o.Disabled {
		root.Disabled(true)
	}

	root.Children(func() {
		row := ui.Row().
			FillWidth().
			MinHeight(height).
			Background(ui.ThemeField)
		row.Children(func() {
			if !o.HideLineNumbers {
				gutter := ui.Column().
					Width(func() ui.Dim {
						return ui.Px(editorGutterWidth(editorLineCount(sig.Get())))
					}).
					FillHeight().
					Background(ui.ThemeSurfaceAlt)
				gutter.Children(func() {
					ui.DynamicOn(
						func() int { return editorLineCount(sig.Get()) },
						func(count int) {
							gutterW := editorGutterWidth(count)
							numberW := gutterW - metrics.SpaceXS
							if numberW < 0 {
								numberW = 0
							}
							for line := 1; line <= count; line++ {
								ui.Row().
									Width(gutterW).
									Height(lineH).
									Children(func() {
										ui.Text(strconv.Itoa(line)).
											Width(numberW).
											Monospace().
											FontSize(codeFontSize()).
											Foreground(ui.ThemeMuted).
											TextAlign(ui.TextEnd)
									})
							}
						},
					)
				})
			}

			input := ui.TextArea(sig).
				Key(EditorInputKey).
				Monospace().
				NoWrap().
				PadXY(metrics.SpaceXS, 0).
				Radius(0).
				Border(1, ui.ThemeBorder).
				Background(ui.ThemeField).
				Foreground(ui.ThemeText).
				FillWidth().
				FillHeight().
				LineHeight(lineH).
				AccessibilityLabel(label)
			if o.Placeholder != "" {
				input.Placeholder(o.Placeholder)
			}
			if o.OnSubmit != nil {
				input.OnSubmit(o.OnSubmit)
			}
			if o.ReadOnly {
				input.
					OnKey(readOnlyKeyGuard(o.OnSubmit != nil)).
					OnAXSetValue(func(string) bool { return false }).
					AccessibilityHint("Read-only")
			}
		})
	})
	return root
}

func editorLineCount(text string) int {
	if text == "" {
		return 1
	}
	return strings.Count(text, "\n") + 1
}

func editorGutterWidth(lines int) float64 {
	if lines < 1 {
		lines = 1
	}
	digits := len(strconv.Itoa(lines))
	return float64(digits+1) * codeFontSize()
}

// readOnlyKeyGuard consumes key events that would mutate a TextArea while
// allowing navigation, selection, copy, tab focus, escape and optional
// Cmd/Ctrl+Enter submission through to the core TextArea.
func readOnlyKeyGuard(allowSubmit bool) ui.KeyHandler {
	return func(ev ui.KeyEvent) bool {
		mods := ev.Mods & (ui.ModCmd | ui.ModCtrl)
		if ev.Key == "" && ev.Text != "" {
			if mods != 0 {
				switch strings.ToLower(ev.Text) {
				case "a", "c":
					return false
				}
				return true
			}
			return true
		}
		switch ev.Key {
		case "Backspace", "Delete":
			return true
		case "Enter":
			if allowSubmit && mods != 0 {
				return false
			}
			return true
		}
		return false
	}
}
