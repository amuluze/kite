package ui

// Experimental: IMESurfaceState is a snapshot of a custom IME surface's composition and
// selection state.
//
// Text, SelStart and SelEnd describe the underlying committed text and
// selection in rune indices; Marked is the active preedit text (empty when
// unmarked). Caret is the caret rectangle in the owning node's local
// coordinates used to place the IME candidate window when HasCaret is true.
type IMESurfaceState struct {
	Text     string
	SelStart int
	SelEnd   int
	Marked   string
	Caret    Rect
	HasCaret bool
}

// Experimental: IMESurface lets a non-text-input focusable node (such as a terminal grid)
// host native IME composition without owning a ui.TextInput buffer.
//
// When a node with an IMESurface has focus, Engine.SetMarkedText,
// Engine.UnmarkText, Engine.CommitText, FocusedTextState, FocusedIMEText,
// FocusedIMERanges and FocusedCaretRect delegate to the surface. On macOS the
// native keyDown bridge then routes marked-text keys (including Enter while
// marked) through NSTextInputContext interpretKeyEvents so Enter confirms the
// IME candidate via CommitText instead of reaching the node's OnKey handler.
//
// All callbacks run on the UI thread.
type IMESurface interface {
	IMESurfaceState() IMESurfaceState
	// SetMarkedText updates the preedit. replacement.Location ==
	// TextRangeNotFound replaces the current preedit (or selection when
	// unmarked); an empty text clears the preedit.
	SetMarkedText(text string, selected, replacement TextRange)
	// UnmarkText ends any active preedit on unmarkText or focus loss without
	// inserting committed text.
	UnmarkText()
	// CommitText commits text replacing replacement (TextRangeNotFound means
	// current preedit or selection) and clears any preedit.
	CommitText(text string, replacement TextRange)
}

// Experimental: IMESurface attaches a custom IME surface to a focusable node (and enables
// Focusable on it). Passing nil detaches the surface and restores ordinary
// non-text focus behavior.
func (n *Node) IMESurface(surface IMESurface) *Node {
	if n == nil {
		return n
	}
	n.ensureInter().imeSurface = surface
	if surface != nil {
		n.Focusable(true)
	}
	return n
}

func (n *Node) imeHandler() IMESurface {
	if n == nil || n.inter == nil {
		return nil
	}
	return n.inter.imeSurface
}

func (e *Engine) focusedIMESurface() (IMESurface, *Node, bool) {
	if e == nil || e.focused == nil {
		return nil, nil, false
	}
	n := e.focused
	if n.detached || n.effectiveDisabled() {
		return nil, nil, false
	}
	s := n.imeHandler()
	if s == nil {
		return nil, nil, false
	}
	return s, n, true
}

func clampRuneRange(runes int, a, b int) (int, int) {
	a = max(0, min(a, runes))
	b = max(0, min(b, runes))
	if a > b {
		a, b = b, a
	}
	return a, b
}

// composedSurfaceText returns committed text with [selStart, selEnd) replaced
// by marked, plus the rune offset of the preedit's start in composed text.
func composedSurfaceText(st IMESurfaceState) (string, int) {
	runes := []rune(st.Text)
	a, b := clampRuneRange(len(runes), st.SelStart, st.SelEnd)
	out := make([]rune, 0, len(runes)-(b-a)+len([]rune(st.Marked)))
	out = append(out, runes[:a]...)
	out = append(out, []rune(st.Marked)...)
	out = append(out, runes[b:]...)
	return string(out), a
}
