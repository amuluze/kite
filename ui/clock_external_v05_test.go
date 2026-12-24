package ui_test

import (
	"testing"
	"time"

	"github.com/amuluze/kite/ui"
)

// TestExternalTypeaheadWindowWithVirtualClock verifies a consumer in an external
// package (package ui_test) can write deterministic typeahead timing tests using
// only public APIs, with no time.Sleep and <100ms wall-clock runtime.
func TestExternalTypeaheadWindowWithVirtualClock(t *testing.T) {
	start := time.Now()

	// Case 1: within 699ms (<700ms window) subsequent key extends prefix (no reset).
	sel1 := ui.NewSignal("Bravo")
	tt1 := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Select([]string{"Apricot", "Able", "Abacus", "Bravo", "Banana"}, sel1).Key("sel").Width(180)
		})
	}, 260, 80)
	defer tt1.Engine().Close()
	tt1.Press("Tab")
	if tt1.FocusedKey() != "sel" {
		t.Fatalf("expected Select focused by Tab, got %q", tt1.FocusedKey())
	}
	tt1.SetClock(time.Unix(10_000, 0))
	tt1.PressWithMods("a", 0) // fresh "a" -> Apricot
	if sel1.Peek() != "Apricot" {
		t.Fatalf("initial 'a' selected %q, want Apricot", sel1.Peek())
	}
	tt1.Advance(699 * time.Millisecond)
	tt1.PressWithMods("b", 0) // still within 700ms -> "ab" prefix -> Able
	if sel1.Peek() != "Able" {
		t.Fatalf("at 699ms 'ab' must not reset prefix: got %q, want Able", sel1.Peek())
	}

	// Case 2: advance one more millisecond past last key boundary: fresh key at
	// cumulative 700ms from its previous key resets buffer. Use clean tester where
	// 699ms + 1ms = 700ms from the single 'a' press -> 'b' is fresh "b" -> Bravo.
	sel2 := ui.NewSignal("Apricot")
	tt2 := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Select([]string{"Apricot", "Able", "Bravo"}, sel2).Key("sel2").Width(180)
		})
	}, 260, 80)
	defer tt2.Engine().Close()
	tt2.Press("Tab")
	tt2.SetClock(time.Unix(20_000, 0))
	// sel2 currently Apricot(index 0): pressing "b" fresh -> Bravo; press "a" after moving selection to Bravo first:
	tt2.PressWithMods("b", 0) // fresh buffer (SetClock reset state? ensure clean baseline with Escape or timeout)
	if sel2.Peek() != "Bravo" {
		t.Fatalf("setup 'b' selected %q, want Bravo", sel2.Peek())
	}
	tt2.Advance(2 * time.Second) // well past timeout so next "a" is fresh -> Apricot (index 0)
	tt2.PressWithMods("a", 0)    // "a" -> Apricot
	if sel2.Peek() != "Apricot" {
		t.Fatalf("fresh 'a' selected %q, want Apricot", sel2.Peek())
	}
	tt2.Advance(699 * time.Millisecond)
	tt2.Advance(1 * time.Millisecond) // total 700ms >= 700ms timeout -> resets
	tt2.PressWithMods("b", 0)         // resets -> fresh "b" -> Bravo
	if sel2.Peek() != "Bravo" {
		t.Fatalf("at 700ms (699ms+1ms) typeahead should have reset: got %q, want Bravo", sel2.Peek())
	}

	// Public AssertTexts (exact Texts() slice equality) and WaitFor exercised.
	if !tt2.AssertTexts("Bravo") {
		t.Fatalf("AssertTexts exact match failed: got %v", tt2.Texts())
	}
	if tt2.AssertTexts("Apricot") {
		t.Fatal("AssertTexts matched wrong text")
	}
	if !tt2.WaitFor(func() bool { return tt2.HasText("Bravo") }, time.Millisecond) {
		t.Fatal("WaitFor returned false for immediately true condition")
	}

	if elapsed := time.Since(start); elapsed >= 100*time.Millisecond {
		t.Fatalf("virtual-clock tests took %v wall time, want < 100ms (must not sleep)", elapsed)
	}
}
