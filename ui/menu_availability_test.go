package ui

import "testing"

func TestCanPerformMenuActionAvailability(t *testing.T) {
	text := NewSignal("hello")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextInput(text).Key("in").Width(200).Height(32)
			TextInput(NewSignal("pw")).Key("pw").Password().Width(200).Height(32)
		})
	}, 240, 100)
	eng := tt.Engine()
	clip := &memoryClipboard{text: ""}
	eng.SetClipboard(clip)

	// No focus yet: nothing available.
	for _, a := range []MenuAction{MenuActionUndo, MenuActionRedo, MenuActionCut, MenuActionCopy, MenuActionPaste, MenuActionSelectAll} {
		if eng.CanPerformMenuAction(a) {
			t.Fatalf("unfocused CanPerformMenuAction(%v) should be false", a)
		}
	}

	tt.ClickKey("in")
	eng.HandleKey(KeyEvent{Key: "End"}) // collapse selection at end so Copy/Cut disabled
	if eng.CanPerformMenuAction(MenuActionCopy) || eng.CanPerformMenuAction(MenuActionCut) {
		t.Fatal("Copy/Cut should be false with collapsed selection")
	}
	if eng.CanPerformMenuAction(MenuActionUndo) || eng.CanPerformMenuAction(MenuActionRedo) {
		t.Fatal("Undo/Redo should start false on clean text widget")
	}
	if !eng.CanPerformMenuAction(MenuActionSelectAll) {
		t.Fatal("SelectAll should be true on focused text input")
	}
	if eng.CanPerformMenuAction(MenuActionPaste) {
		t.Fatal("Paste should be false with empty clipboard")
	}
	clip.text = "clip"
	if !eng.CanPerformMenuAction(MenuActionPaste) {
		t.Fatal("Paste should be true with non-empty clipboard")
	}

	eng.PerformMenuAction(MenuActionSelectAll)
	if !eng.CanPerformMenuAction(MenuActionCopy) || !eng.CanPerformMenuAction(MenuActionCut) {
		t.Fatal("Copy/Cut should be true after SelectAll")
	}
	eng.PerformMenuAction(MenuActionCut) // cuts "hello" -> "" and pushes undo
	if text.Peek() != "" || !eng.CanPerformMenuAction(MenuActionUndo) {
		t.Fatalf("after Cut text=%q, want empty and undo available", text.Peek())
	}
	eng.PerformMenuAction(MenuActionUndo)
	if text.Peek() != "hello" || !eng.CanPerformMenuAction(MenuActionRedo) {
		t.Fatalf("after Undo text=%q, want hello and redo available", text.Peek())
	}
	if eng.CanPerformMenuAction(MenuActionUndo) {
		t.Fatal("Undo should be false after undoing only edit")
	}

	// Password field: SelectAll allowed, Paste allowed, Copy/Cut always false.
	tt.ClickKey("pw")
	eng.PerformMenuAction(MenuActionSelectAll)
	if eng.CanPerformMenuAction(MenuActionCopy) || eng.CanPerformMenuAction(MenuActionCut) {
		t.Fatal("password field must never report Copy/Cut available")
	}
	if !eng.CanPerformMenuAction(MenuActionPaste) || !eng.CanPerformMenuAction(MenuActionSelectAll) {
		t.Fatal("password field should report Paste/SelectAll available")
	}

	// Escape blurs focus.
	tt.Press("Escape")
	if eng.CanPerformMenuAction(MenuActionPaste) || eng.CanPerformMenuAction(MenuActionSelectAll) {
		t.Fatal("blurred engine should report all menu actions unavailable")
	}
	eng.Close()
	if eng.CanPerformMenuAction(MenuActionSelectAll) {
		t.Fatal("closed engine should report menu actions unavailable")
	}
}
