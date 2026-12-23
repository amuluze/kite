package ui

// ClickWithMods dispatches a press and release with keyboard modifiers at
// (x, y). ModShift on text fields extends selection from the current anchor.
func (t *Tester) ClickWithMods(x, y float64, mods Modifiers) {
	t.Move(x, y)
	t.e.HandleMouseDownWithMods(x, y, 0, 1, mods)
	t.e.HandleMouseUp(x, y, 0)
	t.Scene()
}
