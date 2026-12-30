package ui

// Clipboard is the minimal text clipboard used by TextInput and TextArea
// shortcuts. The macOS backend wires NSPasteboard; tests can install their own
// implementation with Engine.SetClipboard.
type Clipboard interface {
	ReadText() string
	WriteText(text string)
}

// SetClipboard installs the clipboard implementation used by Cmd/Ctrl+C, X and
// V in focused text widgets.
func (e *Engine) SetClipboard(c Clipboard) {
	if e == nil {
		return
	}
	e.clipboard = c
}

// WriteClipboardText writes text to the engine's text clipboard (NSPasteboard in
// native windows, or the test clipboard installed via SetClipboard) and reports
// whether a clipboard backend is attached. It is intended for explicit
// application actions such as "Copy commit hash" that are not text-widget
// selections. Safe on a nil Engine.
func (e *Engine) WriteClipboardText(text string) bool {
	if e == nil || e.clipboard == nil {
		return false
	}
	e.clipboard.WriteText(text)
	return true
}

// Experimental: ReadClipboardText reads plain text from the engine's clipboard
// (NSPasteboard in native windows, or the clipboard installed via SetClipboard).
// It returns "" when no clipboard backend is attached. Safe on a nil Engine.
// Intended for explicit paste actions such as terminal Cmd+V handlers that run
// outside a TextInput/TextArea widget.
func (e *Engine) ReadClipboardText() string {
	if e == nil || e.clipboard == nil {
		return ""
	}
	return e.clipboard.ReadText()
}

// focusedNonTextTextSel returns the focused selectable static Text/Wrap or
// RichText node (and its normalized non-empty rune selection bounds) when that
// text widget itself owns a non-empty text selection.
func (e *Engine) focusedNonTextTextSel() (*Node, bool) {
	if e == nil || e.focused == nil || e.focused.effectiveDisabled() {
		return nil, false
	}
	n := e.focused
	if !n.textSelectable || (n.kind != kindText && n.kind != kindWrap && n.kind != kindRichText) {
		return nil, false
	}
	total := len([]rune(n.text))
	if n.kind == kindRichText {
		total = len(richSourceRunes(n))
	}
	if a, b := n.staticSelBounds(total); a < b {
		return n, true
	}
	return n, false
}

// focusedDataCopyList returns the nearest virtualized List controller that owns
// row selection for the current focus target, without stealing focus from text
// inputs or labels that currently own a text selection.
func (e *Engine) focusedDataCopyList() listBridge {
	if e == nil || e.focused == nil {
		return nil
	}
	n := e.focused
	if n.kind == kindTextInput || n.kind == kindTextArea || n.effectiveDisabled() {
		return nil
	}
	if _, ok := e.focusedNonTextTextSel(); ok {
		return nil
	}
	for p := n; p != nil; p = p.parent {
		if p.effectiveDisabled() {
			return nil
		}
		if ls := p.listData(); ls != nil {
			return ls
		}
		if p.inter != nil && p.inter.innerList != nil {
			return p.inter.innerList.listData()
		}
	}
	return nil
}

func (e *Engine) copyFocusedDataSelection() bool {
	if e == nil || e.closed.Load() || e.clipboard == nil {
		return false
	}
	ls := e.focusedDataCopyList()
	if ls == nil {
		return false
	}
	text, ok := ls.copySelectionText()
	if !ok {
		return false
	}
	e.clipboard.WriteText(text)
	return true
}
