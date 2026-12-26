package ui

// PerformMenuAction executes a built-in editing command and reports whether the
// command was routed. On a focused TextInput or TextArea it runs the text
// command as before (password fields block Copy/Cut; Paste with an empty
// clipboard or Undo with empty history still routes). On a focused virtualized
// List, Table/TableMulti or Tree/TreeMulti (or a non-text child inside a row) it
// supports MenuActionCopy (copies selected rows to the clipboard when a copy
// formatter and selected rows are available) and MenuActionSelectAll (selects
// all current items on multi-select containers). It returns false when the
// command is unsupported or has no eligible target. Must be called on the UI
// thread.
func (e *Engine) PerformMenuAction(action MenuAction) bool {
	if e == nil {
		return false
	}
	prevCtx := e.enterEngineContext()
	defer prevCtx.restore()
	e.DrainPosted()
	e.ensureLayout()
	n := e.focused
	if n != nil && n.kind != kindTextInput && n.kind != kindTextArea {
		switch action {
		case MenuActionCopy:
			if e.clipboard != nil {
				if _, ok := e.focusedNonTextTextSel(); ok {
					e.HandleKey(KeyEvent{Text: "c", Mods: ModCmd})
					return true
				}
			}
			return e.copyFocusedDataSelection()
		case MenuActionSelectAll:
			if ls := e.focusedDataCopyList(); ls != nil {
				return ls.selectAllRows()
			}
			return false
		default:
			return false
		}
	}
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
// an effect (for native menu auto-validation). It is a side-effect-free query:
// on text widgets Undo/Redo require history, Cut/Copy require a non-password
// non-empty selection, and Paste requires non-empty clipboard text. On data
// containers MenuActionCopy requires a clipboard backend, non-disabled
// container with copy formatter and selected rows, and MenuActionSelectAll
// requires a non-empty multi-select container.
func (e *Engine) CanPerformMenuAction(action MenuAction) bool {
	if e == nil || e.closed.Load() {
		return false
	}
	n := e.focused
	if n != nil && n.kind != kindTextInput && n.kind != kindTextArea {
		if n.effectiveDisabled() {
			return false
		}
		switch action {
		case MenuActionCopy:
			if e.clipboard == nil {
				return false
			}
			if _, ok := e.focusedNonTextTextSel(); ok {
				return true
			}
			ls := e.focusedDataCopyList()
			if ls == nil {
				return false
			}
			_, ok := ls.copySelectionText()
			return ok
		case MenuActionSelectAll:
			if ls := e.focusedDataCopyList(); ls != nil {
				return ls.canSelectAllRows()
			}
			return false
		default:
			return false
		}
	}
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
