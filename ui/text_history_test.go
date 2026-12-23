package ui

import (
	"strings"
	"testing"
)

func TestTextInputUndoRedoAndWordEditing(t *testing.T) {
	text := NewSignal("start")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextInput(text).Key("in").FillWidth()
		})
	}, 240, 60)
	if !tt.ClickKey("in") {
		t.Fatal("ClickKey failed")
	}
	eng := tt.Engine()
	// An undo shortcut with no history still repaints a cleared IME preedit.
	eng.SetMarkedText("预")
	_ = eng.Scene(240, 60, 1)
	eng.HandleKey(KeyEvent{Text: "z", Mods: ModCmd})
	foundPreedit := false
	for _, op := range eng.Scene(240, 60, 1).Ops {
		if op.Kind == OpText && op.Text == "预" {
			foundPreedit = true
		}
	}
	if foundPreedit {
		t.Fatal("preedit remained in scene after empty-history undo")
	}
	tt.Press("End")
	tt.Type("!")
	tt.Type("?")
	tt.PressWithMods("z", ModCmd)
	tt.PressWithMods("z", ModCmd)
	if got := text.Peek(); got != "start" {
		t.Fatalf("after two undos = %q, want start", got)
	}
	tt.PressWithMods("z", ModCmd)
	if got := text.Peek(); got != "start" {
		t.Fatalf("undo past initial text = %q, want start", got)
	}
	tt.PressWithMods("z", ModCmd|ModShift)
	tt.PressWithMods("y", ModCtrl)
	if got := text.Peek(); got != "start!?" {
		t.Fatalf("after redo and Ctrl+Y = %q, want start!?", got)
	}

	// A new edit invalidates the redo branch.
	tt.Type("X")
	tt.PressWithMods("z", ModCmd|ModShift)
	if got := text.Peek(); got != "start!?X" {
		t.Fatalf("redo branch after new edit = %q, want start!?X", got)
	}
	tt.PressWithMods("z", ModCmd)
	if got := text.Peek(); got != "start!?" {
		t.Fatalf("undo after redo clear = %q, want start!?", got)
	}

	// IME commits participate in history, and external signal writes reset it.
	eng.SetMarkedText("中")
	eng.CommitText("中")
	if got := text.Peek(); got != "start!?中" {
		t.Fatalf("after IME commit = %q, want start!?中", got)
	}
	tt.PressWithMods("z", ModCmd)
	if got := text.Peek(); got != "start!?" {
		t.Fatalf("undo after IME commit = %q, want start!?", got)
	}
	text.Set("external")
	tt.PressWithMods("z", ModCmd)
	if got := text.Peek(); got != "external" {
		t.Fatalf("undo after external Set = %q, want external", got)
	}

	in := tt.FindKey("in")
	text.Set("one two three")
	tt.Press("End")
	tt.PressWithMods("Left", ModAlt)
	tt.PressWithMods("Left", ModAlt)
	if in.caret != 4 || in.selAnchor != 4 {
		t.Fatalf("two Alt+Left caret/anchor = %d/%d, want 4/4", in.caret, in.selAnchor)
	}
	tt.PressWithMods("Left", ModAlt|ModShift)
	if in.caret != 0 || in.selAnchor != 4 {
		t.Fatalf("Shift+Alt+Left caret/anchor = %d/%d, want 0/4", in.caret, in.selAnchor)
	}
	tt.Press("Home")
	tt.PressWithMods("Right", ModAlt)
	if in.caret != 3 {
		t.Fatalf("first Alt+Right caret = %d, want 3", in.caret)
	}
	tt.PressWithMods("Right", ModAlt)
	if in.caret != 7 {
		t.Fatalf("second Alt+Right caret = %d, want 7", in.caret)
	}

	text.Set("alpha beta gamma")
	tt.Press("End")
	tt.PressWithMods("Backspace", ModAlt)
	if got := text.Peek(); got != "alpha beta " {
		t.Fatalf("first Alt+Backspace = %q, want %q", got, "alpha beta ")
	}
	tt.PressWithMods("Backspace", ModAlt)
	if got := text.Peek(); got != "alpha " {
		t.Fatalf("second Alt+Backspace = %q, want %q", got, "alpha ")
	}
	tt.PressWithMods("z", ModCmd)
	if got := text.Peek(); got != "alpha beta " {
		t.Fatalf("undo word delete = %q, want %q", got, "alpha beta ")
	}

	text.Set("alpha beta")
	tt.Press("End")
	tt.PressWithMods("Left", ModAlt)
	tt.PressWithMods("Delete", ModAlt)
	if got := text.Peek(); got != "alpha " {
		t.Fatalf("Alt+Delete = %q, want %q", got, "alpha ")
	}
}

func TestTextAreaUndoAndLineDocumentShortcuts(t *testing.T) {
	initial := "alpha\nbeta gamma"
	text := NewSignal(initial)
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextArea(text).Key("area").Width(240).Height(100)
		})
	}, 280, 140)
	if !tt.ClickKey("area") {
		t.Fatal("ClickKey failed")
	}
	area := tt.FindKey("area")
	total := len([]rune(initial))

	tt.PressWithMods("Down", ModCmd)
	if area.caret != total || area.selAnchor != total {
		t.Fatalf("Cmd+Down caret/anchor = %d/%d, want %d", area.caret, area.selAnchor, total)
	}
	tt.PressWithMods("Up", ModCmd)
	tt.PressWithMods("Right", ModCmd)
	if area.caret != 5 {
		t.Fatalf("Cmd+Right on first line = %d, want 5", area.caret)
	}
	tt.PressWithMods("Left", ModCmd)
	if area.caret != 0 {
		t.Fatalf("Cmd+Left on first line = %d, want 0", area.caret)
	}
	tt.PressWithMods("Right", ModCmd|ModShift)
	if area.caret != 5 || area.selAnchor != 0 {
		t.Fatalf("Shift+Cmd+Right caret/anchor = %d/%d, want 5/0", area.caret, area.selAnchor)
	}
	tt.PressWithMods("Down", ModCmd|ModShift)
	if area.caret != total || area.selAnchor != 0 {
		t.Fatalf("Shift+Cmd+Down caret/anchor = %d/%d, want %d/0", area.caret, area.selAnchor, total)
	}

	tt.PressWithMods("Down", ModCmd)
	tt.PressWithMods("Backspace", ModCmd)
	if got := text.Peek(); got != "alpha\n" {
		t.Fatalf("Cmd+Backspace on last line = %q, want %q", got, "alpha\n")
	}
	tt.PressWithMods("z", ModCmd)
	if got := text.Peek(); got != initial || area.caret != total {
		t.Fatalf("undo line delete = %q caret %d, want %q caret %d", got, area.caret, initial, total)
	}
	tt.PressWithMods("Z", ModCmd|ModShift)
	if got := text.Peek(); got != "alpha\n" {
		t.Fatalf("Shift+Cmd+Z redo = %q, want %q", got, "alpha\n")
	}
	tt.PressWithMods("z", ModCmd)
	if got := text.Peek(); got != initial {
		t.Fatalf("undo after Shift+Cmd+Z = %q, want %q", got, initial)
	}
}

func TestTextHistoryIsBounded(t *testing.T) {
	text := NewSignal("")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextInput(text).Key("in").FillWidth()
		})
	}, 200, 60)
	tt.ClickKey("in")
	for range 110 {
		tt.Engine().HandleText("x")
	}
	for range 100 {
		tt.Engine().HandleKey(KeyEvent{Text: "z", Mods: ModCmd})
	}
	if got := text.Peek(); got != strings.Repeat("x", 10) {
		t.Fatalf("after 100 bounded undos text length = %d, want 10", len(got))
	}
	tt.Engine().HandleKey(KeyEvent{Text: "z", Mods: ModCmd})
	if got := text.Peek(); got != strings.Repeat("x", 10) {
		t.Fatalf("undo past bounded history = %q, want 10 chars", got)
	}
}
