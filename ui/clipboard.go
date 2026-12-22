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
