package ui

import "testing"

func focusedIMEEng(t *testing.T, initial string) (*Signal[string], *Engine) {
	t.Helper()
	text := NewSignal(initial)
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextInput(text).Key("in").FillWidth()
		})
	}, 300, 80)
	if !tt.ClickKey("in") {
		t.Fatal("ClickKey failed")
	}
	eng := tt.Engine()
	eng.HandleKey(KeyEvent{Key: "End"})
	return text, eng
}

func TestSetMarkedTextRangeSubSelectionAndPartialEdit(t *testing.T) {
	text, eng := focusedIMEEng(t, "ab")

	// Preedit containing a surrogate pair ("😀" = 2 UTF-16 units, 1 rune).
	eng.SetMarkedTextRange("😀a", TextRange{Location: 2, Length: 1}, TextRange{Location: TextRangeNotFound})
	marked, selected, ok := eng.FocusedIMERanges()
	if !ok || marked != (TextRange{Location: 2, Length: 3}) || selected != (TextRange{Location: 4, Length: 1}) {
		t.Fatalf("ranges = marked %+v selected %+v ok=%v, want marked {2,3} selected {4,1}", marked, selected, ok)
	}
	if text.Peek() != "ab" {
		t.Fatalf("preedit modified bound signal: %q", text.Peek())
	}

	// Replace only "a" inside preedit (composed UTF-16 [4,5)) with "中".
	eng.SetMarkedTextRange("中", TextRange{Location: 0, Length: 1}, TextRange{Location: 4, Length: 1})
	if comp, ok := eng.FocusedIMEText(); !ok || comp != "ab😀中" {
		t.Fatalf("partial preedit edit composed = %q ok=%v, want %q", comp, ok, "ab😀中")
	}
	if _, sel, ok := eng.FocusedIMERanges(); !ok || sel != (TextRange{Location: 4, Length: 1}) {
		t.Fatalf("selectedRange relative to partial segment = %+v ok=%v, want {4,1}", sel, ok)
	}
	if txt, _, _, markedStr, ok := eng.FocusedTextState(); !ok || txt != "ab" || markedStr != "😀中" {
		t.Fatalf("underlying text=%q marked=%q, want ab / 😀中", txt, markedStr)
	}

	// Deleting remaining preedit runes with empty text inside preedit clears preedit cleanly.
	eng.SetMarkedTextRange("", TextRange{}, TextRange{Location: 2, Length: 3})
	if _, _, _, markedStr, _ := eng.FocusedTextState(); markedStr != "" {
		t.Fatalf("preedit should be empty, got %q", markedStr)
	}
	if text.Peek() != "ab" {
		t.Fatalf("cancel after partial edit changed text to %q, want %q", text.Peek(), "ab")
	}
}

func TestSetMarkedTextRangeExplicitDocumentRangeAndOutOfBounds(t *testing.T) {
	text, eng := focusedIMEEng(t, "ab")
	eng.SetMarkedText("X")

	// Explicit replacementRange before preedit: replace document UTF-16 [0,1) ("a") with "Z".
	// Preedit "X" stays active at new selection (index 0 after deletion).
	eng.SetMarkedTextRange("Y", TextRange{Location: TextRangeNotFound}, TextRange{Location: 0, Length: 1})
	if comp, ok := eng.FocusedIMEText(); !ok || comp != "Yb" {
		t.Fatalf("explicit replacement before preedit composed = %q, want %q", comp, "Yb")
	}

	// Out-of-bounds replacementRange must be ignored.
	eng.SetMarkedTextRange("坏", TextRange{Location: TextRangeNotFound}, TextRange{Location: 99, Length: 2})
	if comp, _ := eng.FocusedIMEText(); comp != "Yb" {
		t.Fatalf("out-of-bounds setMarkedText changed composed text to %q", comp)
	}
	eng.CommitTextRange("ok", TextRange{Location: TextRangeNotFound})
	if text.Peek() != "okb" {
		t.Fatalf("commit after explicit preedit = %q, want %q", text.Peek(), "okb")
	}
}

func TestCommitTextRangeExplicitReplacementAndSurrogatePairs(t *testing.T) {
	text, eng := focusedIMEEng(t, "a😀b")
	// Caret is at end (after "b"), so preedit "拼" occupies composed tail. Replacing a disjoint
	// explicit range ("😀" at UTF-16 [1,3)) replaces it and commits the preedit ("unmark" semantics),
	// never silently dropping preedit characters.
	eng.SetMarkedText("拼")
	eng.CommitTextRange("字", TextRange{Location: 1, Length: 2})
	if text.Peek() != "a字b拼" {
		t.Fatalf("CommitTextRange replacing emoji = %q, want %q", text.Peek(), "a字b拼")
	}
	// Empty insertText with explicit range deletes that UTF-16 span ("字" = [1,2)).
	eng.CommitTextRange("", TextRange{Location: 1, Length: 1})
	if text.Peek() != "ab拼" {
		t.Fatalf("CommitTextRange empty deletion = %q, want %q", text.Peek(), "ab拼")
	}
	// Caret should sit between a and b (rune index 1, UTF-16 index 1).
	_, sel, ok := eng.FocusedIMERanges()
	if !ok || sel != (TextRange{Location: 1, Length: 0}) {
		t.Fatalf("selection after deletion = %+v ok=%v, want {1,0}", sel, ok)
	}
}
