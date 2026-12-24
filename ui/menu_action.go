package ui

// PerformMenuAction executes a built-in text editing command on the currently
// focused TextInput or TextArea and reports whether the command was routed.
// It returns false when no eligible text widget is focused, action is not a
// known command, or a password field blocks Copy/Cut. For Paste with an empty
// clipboard or Undo with empty history, routing still succeeds and text may
// remain unchanged. Must be called on the UI thread.
func (e *Engine) PerformMenuAction(action MenuAction) bool {
	if e == nil {
		return false
	}
	prevCtx := e.enterEngineContext()
	defer prevCtx.restore()
	e.DrainPosted()
	e.ensureLayout()
	n := e.focused
	if n == nil || (n.kind != kindTextInput && n.kind != kindTextArea) || n.effectiveDisabled() {
		return false
	}
	var ev KeyEvent
	switch action {
	case MenuActionUndo:
		ev = KeyEvent{Text: "z", Mods: ModCmd}
	case MenuActionRedo:
		ev = KeyEvent{Text: "z", Mods: ModCmd | ModShift}
	case MenuActionCut:
		if n.password {
			return false
		}
		ev = KeyEvent{Text: "x", Mods: ModCmd}
	case MenuActionCopy:
		if n.password {
			return false
		}
		ev = KeyEvent{Text: "c", Mods: ModCmd}
	case MenuActionPaste:
		ev = KeyEvent{Text: "v", Mods: ModCmd}
	case MenuActionSelectAll:
		ev = KeyEvent{Text: "a", Mods: ModCmd}
	default:
		return false
	}
	e.HandleKey(ev)
	return true
}

// CanPerformMenuAction reports whether a built-in editing command currently has
// an effect on the focused text widget (for native menu auto-validation). It is
// a side-effect-free query: Undo/Redo require history, Cut/Copy require a
// non-password non-empty selection, and Paste requires non-empty clipboard text.
func (e *Engine) CanPerformMenuAction(action MenuAction) bool {
	if e == nil || e.closed.Load() {
		return false
	}
	n := e.focused
	if n == nil || (n.kind != kindTextInput && n.kind != kindTextArea) || n.effectiveDisabled() {
		return false
	}
	runes := []rune(n.text)
	start, end := n.selectionBounds(len(runes))
	switch action {
	case MenuActionUndo:
		return len(n.undoStack) > 0
	case MenuActionRedo:
		return len(n.redoStack) > 0
	case MenuActionCut, MenuActionCopy:
		return !n.password && start < end
	case MenuActionPaste:
		return e.clipboard != nil && e.clipboard.ReadText() != ""
	case MenuActionSelectAll:
		return true
	default:
		return false
	}
}
