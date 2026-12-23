package ui

import (
	"testing"
	"time"
)

func TestSelectTypeaheadPrefixAndCycle(t *testing.T) {
	options := []string{"Apple", "Apricot", "Avocado", "Banana", "Blueberry", "Blackberry", "樱桃"}
	sel := NewSignal("Banana")
	tt := NewTester(func() {
		Column().Children(func() {
			Select(options, sel).Key("sel").Width(180)
			Button("Next").Key("next")
		})
	}, 300, 80)
	now := time.Unix(1000, 0)
	tt.Engine().nowFn = func() time.Time { return now }

	// Focus Select via Tab and jump with case-insensitive single character.
	tt.Press("Tab")
	if tt.FocusedKey() != "sel" {
		t.Fatalf("expected Select focused, got %q", tt.FocusedKey())
	}
	// Current Banana (index 3). Press "b" once: cycles to Blueberry (index 4).
	tt.PressWithMods("b", 0)
	if sel.Peek() != "Blueberry" {
		t.Fatalf("first 'b' from Banana = %q, want Blueberry", sel.Peek())
	}
	// Press "B" (Shift) -> still plain Text? PressWithMods("B", ModShift) sets Mods ModShift (allowed).
	tt.PressWithMods("B", ModShift)
	if sel.Peek() != "Blackberry" {
		t.Fatalf("Shift+B cycle from Blueberry = %q, want Blackberry", sel.Peek())
	}
	tt.PressWithMods("B", ModShift)
	if sel.Peek() != "Banana" {
		t.Fatalf("third B cycle should wrap to Banana, got %q", sel.Peek())
	}

	// Distinct characters extend a multi-character prefix: from Banana type "ap" -> Apricot (first after Banana).
	now = now.Add(2 * time.Second) // ensure fresh buffer from previous test steps
	tt.PressWithMods("a", 0)
	if sel.Peek() != "Apple" {
		t.Fatalf("'a' = %q, want Apple", sel.Peek())
	}
	// Pressing 'p' quickly extends to "ap" which matches Apple/Apricot -> next match Apricot.
	now = now.Add(50 * time.Millisecond)
	tt.PressWithMods("p", 0)
	if sel.Peek() != "Apricot" {
		t.Fatalf("'ap' prefix = %q, want Apricot", sel.Peek())
	}

	// Timeout resets the multi-character buffer to a fresh single-char search.
	now = now.Add(2 * selectTypeaheadTimeout)
	tt.PressWithMods("b", 0)
	if sel.Peek() != "Banana" {
		t.Fatalf("after timeout 'b' = %q, want Banana", sel.Peek())
	}
	now = now.Add(50 * time.Millisecond)
	tt.PressWithMods("l", 0) // "bl" -> Blueberry
	if sel.Peek() != "Blueberry" {
		t.Fatalf("'bl' prefix = %q, want Blueberry", sel.Peek())
	}
	now = now.Add(50 * time.Millisecond)
	tt.PressWithMods("q", 0) // "blq" -> no match -> buffer cleared
	if sel.Peek() != "Blueberry" {
		t.Fatalf("unmatched 'blu' should not change selection, got %q", sel.Peek())
	}
	now = now.Add(50 * time.Millisecond)
	tt.PressWithMods("a", 0) // fresh "a" after miss reset, not "blua"
	if sel.Peek() != "Apple" {
		t.Fatalf("after miss, 'a' = %q, want Apple", sel.Peek())
	}

	// Modifiers other than Shift are ignored for typeahead.
	sel.Set("Banana")
	now = now.Add(2 * selectTypeaheadTimeout)
	tt.PressWithMods("a", ModCmd)
	tt.PressWithMods("b", ModCtrl)
	tt.PressWithMods("a", ModAlt)
	if sel.Peek() != "Banana" {
		t.Fatalf("modified keys triggered typeahead: %q", sel.Peek())
	}

	// Navigation and focus change clear typeahead.
	tt.PressWithMods("b", 0) // Blueberry
	tt.Press("Up")           // Banana and clears buffer
	now = now.Add(20 * time.Millisecond)
	tt.PressWithMods("l", 0) // fresh 'l': no 'l...' option -> unchanged (Banana)
	if sel.Peek() != "Banana" {
		t.Fatalf("'l' after ArrowUp should not extend previous 'b' prefix, got %q", sel.Peek())
	}
	tt.Press("Tab") // focus Button Next
	if tt.FocusedKey() != "next" {
		t.Fatalf("expected focus on next button, got %q", tt.FocusedKey())
	}
}

func TestSelectTypeaheadCJKAndDisabledAndNoMatch(t *testing.T) {
	options := []string{"苹果", "香蕉", "橙子", "樱桃", "葡萄"}
	sel := NewSignal("香蕉")
	tt := NewTester(func() {
		Select(options, sel).Key("sel").Width(160)
	}, 200, 50)
	now := time.Unix(2000, 0)
	tt.Engine().nowFn = func() time.Time { return now }

	tt.ClickKey("sel")
	// Use a nil popup handler override so click opens nothing: override handler to no-op.
	tt.Engine().SetSelectPopupHandler(func(Rect, int, []string) (int, bool) { return 0, false })
	tt.ClickKey("sel")

	tt.Type("橙")
	if sel.Peek() != "橙子" {
		t.Fatalf("CJK typeahead '橙' = %q, want 橙子", sel.Peek())
	}
	tt.PressWithMods("z", 0)
	if sel.Peek() != "橙子" {
		t.Fatalf("no-match typeahead changed selection to %q", sel.Peek())
	}

	// Disabled Select ignores typeahead.
	tt.Engine().HandleKey(KeyEvent{Key: "Tab"})
	// Re-focus Select programmatically via click on enabled then set disabled through fresh Tester.
	v := NewSignal(true)
	sel2 := NewSignal("香蕉")
	tt2 := NewTester(func() {
		Select(options, sel2).Key("sel2").Style(Disabled(v))
	}, 200, 50)
	tt2.ClickKey("sel2")
	tt2.PressWithMods("苹", 0)
	if sel2.Peek() != "香蕉" {
		t.Fatalf("disabled Select changed selection via typeahead to %q", sel2.Peek())
	}
	if tt2.FocusedKey() != "" {
		t.Fatalf("disabled Select should not be focusable, got %q", tt2.FocusedKey())
	}
}
