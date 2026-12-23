package ui

import "testing"

func TestShiftClickExtendsSelectionAndDrag(t *testing.T) {
	text := NewSignal("abcdefghij")
	tt := NewTester(func() {
		Column().Fill().Pad(20).Children(func() {
			TextInput(text).Key("in").Width(220).Height(36)
		})
	}, 280, 90)
	in := tt.FindKey("in")
	clip := &memoryClipboard{}
	tt.Engine().SetClipboard(clip)
	cr := in.contentRect()
	w := func(s string) float64 {
		return tt.e.measureText(s, in.st.FontSize, in.st.FontWeight).Width
	}
	xAt := func(index int) float64 {
		prefix := string([]rune(text.Peek())[:index])
		return cr.X + w(prefix) + w("x")*0.1
	}
	midY := cr.Y + cr.H/2

	// Plain click at boundary 2, then Shift+Click at boundary 7 selects runes 2..7.
	tt.Click(xAt(2), midY)
	tt.ClickWithMods(xAt(7), midY, ModShift)
	if in.selAnchor != 2 || in.caret != 7 {
		t.Fatalf("Shift+Click caret/anchor = %d/%d, want 7/2", in.caret, in.selAnchor)
	}
	tt.PressWithMods("c", ModCmd)
	if clip.text != "cdefg" {
		t.Fatalf("Shift+Click selection copied %q, want cdefg", clip.text)
	}

	// Shift+Click earlier keeps fixed anchor 2 and moves active caret left.
	tt.ClickWithMods(xAt(4), midY, ModShift) // collapse via earlier? Shift keeps anchor=2? caret was7 anchor2 -> anchor remains2
	if in.selAnchor != 2 || in.caret != 4 {
		t.Fatalf("second Shift+Click anchor/caret = %d/%d, want 2/4", in.selAnchor, in.caret)
	}
	tt.ClickWithMods(xAt(1), midY, ModShift)
	if in.selAnchor != 2 || in.caret != 1 {
		t.Fatalf("Shift+Click left of anchor = %d/%d, want caret1 anchor2", in.caret, in.selAnchor)
	}

	// Plain click collapses, then Shift+Click and dragging keeps fixed anchor.
	tt.Click(xAt(3), midY)
	eng := tt.Engine()
	eng.HandleMouseDownWithMods(xAt(8), midY, 0, 1, ModShift)
	eng.HandleMouseMove(xAt(5), midY)
	eng.HandleMouseUp(xAt(5), midY, 0)
	tt.Scene()
	if in.selAnchor != 3 || in.caret != 5 {
		t.Fatalf("drag after Shift+Click anchor/caret = %d/%d, want 3/5", in.selAnchor, in.caret)
	}
	tt.Type("Z")
	if text.Peek() != "abcZfghij" {
		t.Fatalf("typing over Shift+Click-drag selection = %q, want abcZfghij", text.Peek())
	}
}

func TestShiftClickMultilineAcrossLines(t *testing.T) {
	text := NewSignal("alpha\nbeta\ngamma")
	tt := NewTester(func() {
		Column().Fill().Pad(20).Children(func() {
			TextArea(text).Key("area").Width(180).Height(90)
		})
	}, 240, 140)
	area := tt.FindKey("area")
	clip := &memoryClipboard{}
	tt.Engine().SetClipboard(clip)
	cr := area.contentRect()
	m := tt.e.measureText("x", area.st.FontSize, area.st.FontWeight)
	lineH := m.Ascent + m.Descent
	w := func(s string) float64 {
		return tt.e.measureText(s, area.st.FontSize, area.st.FontWeight).Width
	}
	// Click line 0 after "al" (index 2), then Shift+Click on line 2 after "ga" (index 12).
	x0 := cr.X + w("al") + w("p")*0.1
	x2 := cr.X + w("ga") + w("m")*0.1
	tt.Click(x0, cr.Y+lineH*0.5)
	tt.ClickWithMods(x2, cr.Y+lineH*2.5, ModShift)
	tt.PressWithMods("c", ModCmd)
	if clip.text != "pha\nbeta\nga" {
		t.Fatalf("multiline Shift+Click selection = %q, want %q", clip.text, "pha\nbeta\nga")
	}
}

func TestDisabledControlsSwallowPressAndPreserveFocus(t *testing.T) {
	parentClicks := 0
	disToggle := NewSignal(false)
	disSlider := NewSignal(30.0)
	tt := NewTester(func() {
		Column().Fill().Pad(10).Gap(10).Children(func() {
			TextInput(NewSignal("focus")).Key("field").Width(200).Height(32)
			Row().OnClick(func() { parentClicks++ }).Gap(10).Pad(8).Children(func() {
				Button("Blocked").Disabled(true).Key("disabledBtn")
				Checkbox(disToggle, "Opt").Disabled(true).Key("disabledCb")
				Slider(disSlider, 0, 100).Disabled(true).Key("disabledSl")
			})
		})
	}, 420, 220)
	if !tt.ClickKey("field") || tt.FocusedKey() != "field" {
		t.Fatal("setup failed to focus field")
	}

	for _, key := range []string{"disabledBtn", "disabledCb", "disabledSl"} {
		n := tt.FindKey(key)
		r := n.Bounds()
		tt.Click(r.X+r.W/2, r.Y+r.H/2)
		if tt.FocusedKey() != "field" {
			t.Fatalf("clicking %s changed focus to %q (should swallow and preserve)", key, tt.FocusedKey())
		}
	}
	if parentClicks != 0 {
		t.Fatalf("disabled controls leaked %d clicks to clickable ancestor", parentClicks)
	}
	if disToggle.Peek() || disSlider.Peek() != 30 {
		t.Fatal("disabled checkbox/slider changed value on click")
	}

	// Clicking genuine blank space still clears focus as usual.
	tt.Click(5, 5)
	if tt.FocusedKey() != "" {
		t.Fatalf("blank background click should clear focus, got %q", tt.FocusedKey())
	}
}
