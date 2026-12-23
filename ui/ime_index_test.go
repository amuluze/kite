package ui

import "testing"

func TestFocusedIMETextAndCharacterIndexForPointUTF16(t *testing.T) {
	// "😀abc": 😀 is 1 rune but 2 UTF-16 code units.
	tt := NewTester(func() {
		TextInput(NewSignal("😀abc")).Key("in").Width(200).Height(36).Pad(0)
	}, 260, 80)
	in := tt.FindKey("in")
	tt.Scene()
	eng := tt.Engine()

	// Not focused initially -> IMENotFound.
	b := in.Bounds()
	if got := eng.CharacterIndexForPoint(b.X+5, b.Y+5); got != IMENotFound {
		t.Fatalf("unfocused CharacterIndexForPoint = %d, want IMENotFound", got)
	}
	if _, ok := eng.FocusedIMEText(); ok {
		t.Fatal("FocusedIMEText should be false when unfocused")
	}

	// Focus TextInput via Tab.
	tt.Press("Tab")
	if tt.FocusedKey() != "in" {
		t.Fatalf("Tab focus = %q, want in", tt.FocusedKey())
	}
	s, ok := eng.FocusedIMEText()
	if !ok || s != "😀abc" {
		t.Fatalf("FocusedIMEText = %q, %v", s, ok)
	}

	// Left of first char inside box -> 0 UTF-16 units; right of emoji -> 2 UTF-16 units.
	emojiW := eng.measureText("😀", in.st.FontSize, in.st.FontWeight).Width
	xLeft := b.X + 1
	// Position just past emoji center -> index 1 rune -> 2 UTF-16 units.
	xAfterEmoji := b.X + emojiW + eng.measureText("a", in.st.FontSize, in.st.FontWeight).Width*0.2
	if got := eng.CharacterIndexForPoint(xLeft, b.Y+b.H/2); got != 0 {
		t.Fatalf("CharacterIndexForPoint at far left = %d, want 0", got)
	}
	if got := eng.CharacterIndexForPoint(xAfterEmoji, b.Y+b.H/2); got != 2 {
		t.Fatalf("CharacterIndexForPoint after 😀 = %d, want 2 UTF-16 units", got)
	}
	// Outside bounds -> IMENotFound.
	if got := eng.CharacterIndexForPoint(b.X+b.W+20, b.Y+b.H/2); got != IMENotFound {
		t.Fatalf("outside point = %d, want IMENotFound", got)
	}

	// Preedit "拼" composed at end (or caret) -> FocusedIMEText and UTF-16 index share buffer.
	eng.SetMarkedText("拼")
	disp, ok := eng.FocusedIMEText()
	if !ok || len([]rune(disp)) != 5 {
		t.Fatalf("composed FocusedIMEText = %q (runes %d), want 5 runes", disp, len([]rune(disp)))
	}

	// TextArea path also maps points.
	tt2 := NewTester(func() {
		TextArea(NewSignal("ab\ncd")).Key("ta").Width(160).Height(60).Pad(0)
	}, 200, 100)
	tt2.Press("Tab")
	ta := tt2.FindKey("ta").Bounds()
	got := tt2.Engine().CharacterIndexForPoint(ta.X+ta.W-4, ta.Y+ta.H*0.75)
	if got == IMENotFound {
		t.Fatal("TextArea CharacterIndexForPoint returned IMENotFound inside bounds")
	}
}
