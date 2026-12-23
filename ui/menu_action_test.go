package ui

import "testing"

func TestPerformMenuActionOnFocusedTextInput(t *testing.T) {
	text := NewSignal("hello world")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextInput(text).Key("in").FillWidth()
		})
	}, 240, 60)
	clip := &memoryClipboard{}
	tt.Engine().SetClipboard(clip)
	eng := tt.Engine()

	// No focus -> commands are not routed and text/clipboard unchanged.
	if eng.PerformMenuAction(MenuActionSelectAll) || eng.PerformMenuAction(MenuActionPaste) {
		t.Fatal("PerformMenuAction should return false without focused text widget")
	}
	if !tt.ClickKey("in") {
		t.Fatal("ClickKey failed")
	}
	if !eng.PerformMenuAction(MenuActionSelectAll) {
		t.Fatal("SelectAll was not routed")
	}
	_, caret, anchor, _, ok := eng.FocusedTextState()
	if !ok || caret != 11 || anchor != 0 {
		t.Fatalf("SelectAll caret/anchor = %d/%d, want 11/0", caret, anchor)
	}
	if !eng.PerformMenuAction(MenuActionCopy) || clip.text != "hello world" {
		t.Fatalf("Copy failed: routed clip=%q", clip.text)
	}
	if !eng.PerformMenuAction(MenuActionCut) || text.Peek() != "" || clip.text != "hello world" {
		t.Fatalf("Cut failed: text=%q clip=%q", text.Peek(), clip.text)
	}
	if !eng.PerformMenuAction(MenuActionPaste) || text.Peek() != "hello world" {
		t.Fatalf("Paste failed: text=%q", text.Peek())
	}

	tt.Type("!")
	if text.Peek() != "hello world!" {
		t.Fatalf("setup type = %q", text.Peek())
	}
	if !eng.PerformMenuAction(MenuActionUndo) || text.Peek() != "hello world" {
		t.Fatalf("Menu Undo = %q, want %q", text.Peek(), "hello world")
	}
	if !eng.PerformMenuAction(MenuActionRedo) || text.Peek() != "hello world!" {
		t.Fatalf("Menu Redo = %q, want %q", text.Peek(), "hello world!")
	}
	// Non-command enum values are rejected.
	if eng.PerformMenuAction(MenuActionNone) || eng.PerformMenuAction(MenuAction(255)) {
		t.Fatal("None/unknown MenuAction should return false")
	}

	// Blur prevents menu edit commands from mutating the unfocused field.
	tt.Press("Escape")
	before := text.Peek()
	if eng.PerformMenuAction(MenuActionCut) || eng.PerformMenuAction(MenuActionUndo) || text.Peek() != before {
		t.Fatal("menu command mutated unfocused field")
	}
}

func TestPerformMenuActionPasswordPolicyAndMultiline(t *testing.T) {
	pwText := NewSignal("secret")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextInput(pwText).Key("pw").Password().Width(200).Height(32)
			TextArea(pwText).Key("area").Width(200).Height(80)
		})
	}, 260, 140)
	clip := &memoryClipboard{text: "keep"}
	tt.Engine().SetClipboard(clip)
	eng := tt.Engine()

	tt.ClickKey("pw")
	if !eng.PerformMenuAction(MenuActionSelectAll) {
		t.Fatal("password SelectAll should route")
	}
	if eng.PerformMenuAction(MenuActionCopy) || eng.PerformMenuAction(MenuActionCut) {
		t.Fatal("password Copy/Cut must not route")
	}
	if pwText.Peek() != "secret" || clip.text != "keep" {
		t.Fatalf("password leaked via menu command: text=%q clip=%q", pwText.Peek(), clip.text)
	}
	clip.text = "pasted\nsecret"
	if !eng.PerformMenuAction(MenuActionPaste) || pwText.Peek() != "pasted secret" {
		t.Fatalf("password Paste policy = %q, want pasted secret (single-line normalized)", pwText.Peek())
	}

	tt.ClickKey("area")
	if !eng.PerformMenuAction(MenuActionSelectAll) {
		t.Fatal("TextArea SelectAll failed")
	}
	clip.text = "line1\nline2"
	if !eng.PerformMenuAction(MenuActionPaste) || pwText.Peek() != "line1\nline2" {
		t.Fatalf("TextArea multiline menu paste = %q, want line1\\nline2", pwText.Peek())
	}
}
