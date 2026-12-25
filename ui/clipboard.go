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

// Experimental: not covered by the 1.0 frozen API contract.
//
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
