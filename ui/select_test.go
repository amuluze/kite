package ui

import "testing"

func TestSelectClickPopupSelectionCancelAndOutsideRelease(t *testing.T) {
	labels := []string{"Red", "Green", "Blue"}
	sel := NewSignal("Green")
	tt := NewTester(func() {
		Column().Fill().Pad(20).Children(func() {
			Select(labels, sel).Key("sel").Width(140)
		})
	}, 260, 120)
	labels[0] = "OutsideMutated" // options copied on construction
	s := tt.FindKey("sel")
	calls, lastCurrent := 0, -1
	pickIndex, pickOK := 2, true
	tt.Engine().SetSelectPopupHandler(func(anchor Rect, current int, options []string) (int, bool) {
		calls++
		lastCurrent = current
		if anchor != s.contentRect() {
			t.Errorf("popup anchor = %+v, want contentRect %+v", anchor, s.contentRect())
		}
		options[0] = "MutatedByHandler" // copy passed to handler
		return pickIndex, pickOK
	})

	if s.selectedIndex != 1 {
		t.Fatalf("initial selectedIndex = %d, want 1", s.selectedIndex)
	}
	if !tt.ClickKey("sel") {
		t.Fatal("ClickKey failed")
	}
	if calls != 1 || lastCurrent != 1 || sel.Peek() != "Blue" || s.selectedIndex != 2 {
		t.Fatalf("after popup pick: calls=%d current=%d sel=%q idx=%d", calls, lastCurrent, sel.Peek(), s.selectedIndex)
	}
	if s.options[0] != "Red" || s.pressed {
		t.Fatalf("handler mutation leaked or pressed state stuck: options=%v pressed=%v", s.options, s.pressed)
	}
	if !sceneHasTextWithColor(tt.Scene(), "Blue", s.st.Foreground) {
		t.Fatalf("selected label Blue not painted: %v", tt.Texts())
	}

	// Cancelled popup leaves selection unchanged.
	pickOK = false
	tt.ClickKey("sel")
	if calls != 2 || sel.Peek() != "Blue" {
		t.Fatalf("cancel popup changed selection: calls=%d sel=%q", calls, sel.Peek())
	}

	// Press inside and release outside must not open the popup.
	pickOK = true
	pickIndex = 0
	r := s.Bounds()
	eng := tt.Engine()
	eng.HandleMouseDown(r.X+10, r.Y+10, 0)
	eng.HandleMouseMove(r.X+r.W+40, r.Y+10)
	eng.HandleMouseUp(r.X+r.W+40, r.Y+10, 0)
	tt.Scene()
	if calls != 2 {
		t.Fatalf("outside release opened popup: calls=%d, want 2", calls)
	}

	// External unmatched signal displays fallback without rewriting signal.
	sel.Set("Red")
	if s.selectedIndex != 0 {
		t.Fatalf("external Red index = %d", s.selectedIndex)
	}
	sel.Set("Missing")
	if s.selectedIndex != 0 || sel.Peek() != "Missing" {
		t.Fatalf("fallback behavior mismatch: idx=%d signal=%q", s.selectedIndex, sel.Peek())
	}
	eng.HandleKey(KeyEvent{Key: "Down"})
	if sel.Peek() != "Green" {
		t.Fatalf("Down from fallback = %q, want Green", sel.Peek())
	}
}

func TestSelectKeyboardFocusDisabledAndEmpty(t *testing.T) {
	sel := NewSignal("A")
	dis := NewSignal("A")
	tt := NewTester(func() {
		Column().Fill().Pad(16).Gap(10).Children(func() {
			Select([]string{"A", "B", "C"}, sel).Key("sel").Width(140)
			Select([]string{"A", "B"}, dis).Key("disabled").Disabled(true).Width(140)
			Select(nil, NewSignal("")).Key("empty").Width(140)
			Button("Next").Key("btn")
		})
	}, 260, 220)
	calls := 0
	tt.Engine().SetSelectPopupHandler(func(anchor Rect, current int, options []string) (int, bool) {
		calls++
		return 0, false
	})
	tt.Press("Tab")
	if tt.FocusedKey() != "sel" {
		t.Fatalf("first Tab focused %q, want sel", tt.FocusedKey())
	}
	if !sceneHasKindColor(tt.Scene(), OpStrokeRect, DefaultTheme.Focus) {
		t.Fatal("focused Select missing Focus border")
	}
	tt.Press("Down")
	tt.Press("Down")
	if sel.Peek() != "C" {
		t.Fatalf("two Down selected %q, want C", sel.Peek())
	}
	tt.Press("Down")
	if sel.Peek() != "C" {
		t.Fatal("Down past end should clamp")
	}
	tt.Press("Home")
	if sel.Peek() != "A" {
		t.Fatal("Home should select A")
	}
	tt.Press("End")
	if sel.Peek() != "C" {
		t.Fatal("End should select C")
	}

	// Space and non-repeat Enter open popup; repeat Enter does not.
	tt.Press(" ")
	tt.Press("Enter")
	tt.Engine().HandleKey(KeyEvent{Key: "Enter", Repeat: true})
	if calls != 2 {
		t.Fatalf("Space/Enter/repeat popup calls = %d, want 2", calls)
	}
	// Tab leaves to Button skipping disabled/empty Selects.
	tt.Press("Tab")
	if tt.FocusedKey() != "btn" {
		t.Fatalf("Tab from Select focused %q, want btn", tt.FocusedKey())
	}

	// Clicking disabled or empty Select does not invoke popup handler.
	dr := tt.FindKey("disabled").Bounds()
	tt.Click(dr.X+5, dr.Y+dr.H/2)
	er := tt.FindKey("empty").Bounds()
	tt.Click(er.X+5, er.Y+er.H/2)
	if calls != 2 {
		t.Fatalf("disabled/empty Select opened popup: calls=%d", calls)
	}
}

func TestSelectLongLabelClippedInsideField(t *testing.T) {
	sel := NewSignal("VeryLongOptionLabelThatMustBeClipped")
	tt := NewTester(func() {
		Column().Fill().Pad(10).Children(func() {
			Select([]string{"VeryLongOptionLabelThatMustBeClipped"}, sel).Key("sel").Width(80)
		})
	}, 140, 80)
	s := tt.FindKey("sel")
	cr := s.contentRect()
	clips, unclips := 0, 0
	for _, op := range tt.Scene().Ops {
		switch op.Kind {
		case OpClip:
			clips++
			if op.Rect != cr {
				t.Fatalf("Select clip rect = %+v, want %+v", op.Rect, cr)
			}
		case OpUnclip:
			unclips++
		}
	}
	if clips != 1 || unclips != 1 {
		t.Fatalf("Select clips/unclips = %d/%d, want 1/1", clips, unclips)
	}
}
