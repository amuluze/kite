package ui

import "testing"

func countLinkFocusRings(sc Scene, th Theme, target Rect) int {
	n := 0
	for _, op := range sc.Ops {
		if op.Kind != OpStrokeRect || op.Color != th.Focus {
			continue
		}
		// Ring should overlap target link rect area and be close to its position.
		r := op.Rect
		if r.X < target.X+target.W+8 && r.X+r.W > target.X-8 && r.Y < target.Y+target.H+4 && r.Y+r.H > target.Y-4 {
			n++
		}
	}
	return n
}

func TestRichTextLinksKeyboardFocusNavigationAndActivation(t *testing.T) {
	a, b := 0, 0
	opened := ""
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Button("Before").Key("before")
			RichText(
				LinkSpan("first link", func() { a++ }),
				Span{Text: " and "},
				LinkSpan("second link", func() { b++ }),
				Span{Text: " plain"},
			).Key("rt").Width(320).Height(60)
			Button("After").Key("after")
		})
	}, 380, 260)
	eng := tt.Engine()
	eng.SetURLOpener(func(u string) { opened = u })
	rt := tt.FindKey("rt")
	before := tt.FindKey("before")
	after := tt.FindKey("after")

	// Tab 1 -> before, Tab 2 -> RichText link group (not individual link 1 then link 2).
	eng.HandleKey(KeyEvent{Key: "Tab"})
	if eng.focused != before {
		t.Fatalf("first Tab focused %v, want before button", eng.focused)
	}
	eng.HandleKey(KeyEvent{Key: "Tab"})
	if eng.focused != rt {
		t.Fatalf("second Tab should focus RichText link group, got kind=%v", eng.focused.kind)
	}

	// Enter on first link fires callback, not URL opener.
	eng.HandleKey(KeyEvent{Key: "Enter"})
	if a != 1 || b != 0 || opened != "" {
		t.Fatalf("Enter on first link: a=%d b=%d opened=%q", a, b, opened)
	}

	// Right moves to second link; focus ring moves from link0 to link1.
	l0 := linkRectForSpan(eng, rt, 0)
	l1 := linkRectForSpan(eng, rt, 2)
	if n := countLinkFocusRings(tt.Scene(), DefaultTheme, l0); n == 0 {
		t.Fatal("expected Focus stroke ring around first link before arrow move")
	}
	eng.HandleKey(KeyEvent{Key: "Right"})
	sc := tt.Scene()
	if n := countLinkFocusRings(sc, DefaultTheme, l1); n == 0 {
		t.Fatal("expected Focus stroke ring around second link after Right")
	}
	// At last link, Right clamps (does not wrap or exit group).
	eng.HandleKey(KeyEvent{Key: "Right"})
	eng.HandleKey(KeyEvent{Key: "Enter", Repeat: true}) // repeat ignored
	eng.HandleKey(KeyEvent{Key: "Enter"})
	if a != 1 || b != 1 {
		t.Fatalf("after Right clamp Enter: a=%d b=%d, want a=1 b=1", a, b)
	}

	// Space via Key=" " and via Text=" " both activate, ignoring repeats.
	eng.HandleKey(KeyEvent{Key: "Home"})
	eng.HandleKey(KeyEvent{Key: " ", Repeat: true})
	eng.HandleKey(KeyEvent{Key: " "})
	eng.HandleKey(KeyEvent{Text: " "})
	if a != 3 || b != 1 {
		t.Fatalf("Space activation counts a=%d b=%d, want a=3 b=1", a, b)
	}
	eng.HandleKey(KeyEvent{Key: "End"})
	eng.HandleKey(KeyEvent{Key: "Down"}) // clamp at last
	eng.HandleKey(KeyEvent{Key: "Up"})
	eng.HandleKey(KeyEvent{Key: "Up"}) // clamp at first
	if idx, ok := rt.activeLinkSpan(); !ok || idx != 0 {
		t.Fatalf("after End/Down/Up/Up active link = %d ok=%v, want span 0", idx, ok)
	}

	// Tab leaves link group directly to After button; Shift+Tab returns to RichText (resets to first link).
	eng.HandleKey(KeyEvent{Key: "Right"})
	eng.HandleKey(KeyEvent{Key: "Tab"})
	if eng.focused != after {
		t.Fatalf("Tab from RichText should focus After button, got kind=%v", eng.focused.kind)
	}
	eng.HandleKey(KeyEvent{Key: "Tab", Mods: ModShift})
	if eng.focused != rt {
		t.Fatal("Shift+Tab should return focus to RichText")
	}
	if idx, _ := rt.activeLinkSpan(); idx != 0 {
		t.Fatalf("re-focused RichText active link = %d, want 0", idx)
	}

	// SetSpans shrinking link list keeps active link valid without out-of-range activation.
	eng.HandleKey(KeyEvent{Key: "End"})
	rt.SetSpans(URLLinkSpan("only", "https://example.com/only"))
	tt.Scene()
	eng.HandleKey(KeyEvent{Key: "Enter"})
	if opened != "https://example.com/only" {
		t.Fatalf("Enter on shrunk URL link opened %q", opened)
	}

	// Escape blurs link group; disabled RichText skipped by Tab traversal.
	eng.HandleKey(KeyEvent{Key: "Escape"})
	if eng.focused != nil {
		t.Fatal("Escape should blur RichText link group")
	}
	rt.Disabled(true)
	eng.HandleKey(KeyEvent{Key: "Tab"})
	if eng.focused == rt {
		t.Fatal("disabled RichText must not receive Tab focus")
	}
}
