package ui

import "testing"

func TestCustomFocusableTabAndRequestFocus(t *testing.T) {
	tt := NewTester(func() {
		Column().Gap(4).Children(func() {
			Button("A").Key("a")
			Column().Key("c1").Width(80).Height(30).Focusable()
			Column().Key("c2").Width(80).Height(30).Focusable(true)
			Column().Key("off").Width(80).Height(30).Focusable(false)
			Column().Key("dis").Width(80).Height(30).Focusable().Disabled(true)
		})
	}, 300, 300)

	tt.Press("Tab")
	if tt.FocusedKey() != "a" {
		t.Fatalf("first Tab focus = %q, want a", tt.FocusedKey())
	}
	tt.Press("Tab")
	if tt.FocusedKey() != "c1" {
		t.Fatalf("second Tab focus = %q, want c1", tt.FocusedKey())
	}
	c1 := tt.FindKey("c1")
	if !c1.IsFocused() || !c1.FocusedSig().Peek() {
		t.Fatal("c1 should report IsFocused and FocusedSig true")
	}
	tt.Press("Tab")
	if tt.FocusedKey() != "c2" {
		t.Fatalf("third Tab should skip Focusable(false) and disabled, got %q", tt.FocusedKey())
	}
	tt.Press("Tab")
	if tt.FocusedKey() != "a" {
		t.Fatalf("fourth Tab should wrap to a, got %q", tt.FocusedKey())
	}
	tt.PressWithMods("Tab", ModShift)
	if tt.FocusedKey() != "c2" {
		t.Fatalf("Shift+Tab from a should wrap to c2, got %q", tt.FocusedKey())
	}

	tt.FindKey("off").RequestFocus()
	tt.FindKey("dis").RequestFocus()
	if tt.FocusedKey() != "c2" {
		t.Fatalf("non-focusable/disabled RequestFocus changed focus to %q", tt.FocusedKey())
	}

	c2Sig := tt.FindKey("c2").FocusedSig()
	var seen []bool
	eff := Bind(c2Sig.Get, func(v bool) { seen = append(seen, v) })
	defer eff.Stop()
	c1.RequestFocus()
	if tt.FocusedKey() != "c1" || !c1.IsFocused() || tt.FindKey("c2").IsFocused() {
		t.Fatalf("c1.RequestFocus focus state wrong: %q", tt.FocusedKey())
	}
	if len(seen) < 2 || seen[len(seen)-1] != false {
		t.Fatalf("c2 FocusedSig did not go false on blur: %v", seen)
	}
	c1.Blur()
	if tt.Engine().Focused() != nil || c1.IsFocused() || c1.FocusedSig().Peek() {
		t.Fatal("Blur did not clear focus state")
	}

	tt.FindKey("off").Focusable(true).Focus()
	if tt.FocusedKey() != "off" {
		t.Fatalf("Focus() did not focus newly enabled node: %q", tt.FocusedKey())
	}
}

func TestCustomKeyBubbleConsumeAndTabPassThrough(t *testing.T) {
	var childKeys, parentKeys []string
	tt := NewTester(func() {
		Column().Children(func() {
			Column().Key("parent").Width(200).Height(120).OnKey(func(ev KeyEvent) bool {
				parentKeys = append(parentKeys, ev.Key+ev.Text)
				return ev.Key == "F8"
			}).Children(func() {
				Column().Key("child").Width(100).Height(40).Focusable().OnKey(func(ev KeyEvent) bool {
					childKeys = append(childKeys, ev.Key+ev.Text)
					return ev.Key == "Right"
				})
				Button("Next").Key("next")
			})
		})
	}, 300, 250)
	tt.FindKey("child").RequestFocus()

	tt.Press("Right")
	if len(childKeys) != 1 || childKeys[0] != "Right" || len(parentKeys) != 0 {
		t.Fatalf("consumed Right not isolated: child=%v parent=%v", childKeys, parentKeys)
	}
	tt.Press("Left")
	if len(parentKeys) != 1 || parentKeys[0] != "Left" {
		t.Fatalf("unconsumed Left did not bubble to parent: %v", parentKeys)
	}
	tt.Type("x")
	if childKeys[len(childKeys)-1] != "x" || parentKeys[len(parentKeys)-1] != "x" {
		t.Fatalf("printable text not delivered through OnKey bubble: child=%v parent=%v", childKeys, parentKeys)
	}

	tt.Press("Tab")
	if tt.FocusedKey() != "next" {
		t.Fatalf("unconsumed Tab should move focus to next, got %q", tt.FocusedKey())
	}
}

func TestCustomOnKeyCanConsumeTab(t *testing.T) {
	tt := NewTester(func() {
		Row().Children(func() {
			Column().Key("trap").Width(60).Height(30).Focusable().OnKey(func(ev KeyEvent) bool {
				return ev.Key == "Tab"
			})
			Button("Outside").Key("out")
		})
	}, 300, 100)
	tt.FindKey("trap").RequestFocus()
	tt.Press("Tab")
	if tt.FocusedKey() != "trap" {
		t.Fatalf("OnKey consuming Tab must stop focus movement, got %q", tt.FocusedKey())
	}
}

func TestCustomPointerBubbleCaptureAndReleasePaths(t *testing.T) {
	var moves []float64
	ups := 0
	tt := NewTester(func() {
		Row().Pad(10).Children(func() {
			Column().Key("outer").Width(120).Height(60).OnPointerDown(func(ev PointerEvent) bool {
				return true
			}).OnPointerMove(func(ev PointerEvent) bool {
				moves = append(moves, ev.LocalX)
				return true
			}).OnPointerUp(func(ev PointerEvent) bool {
				ups++
				return true
			}).Children(func() {
				Column().Key("inner").Width(60).Height(40).OnPointerDown(func(ev PointerEvent) bool {
					return false
				})
			})
		})
	}, 400, 300)
	outer, inner := tt.FindKey("outer"), tt.FindKey("inner")
	ob, ib := outer.Bounds(), inner.Bounds()
	eng := tt.Engine()
	eng.HandleMouseDown(ib.X+10, ib.Y+10, 0)
	if eng.PointerCapture() != outer || !outer.pressed {
		t.Fatalf("bubbled PointerDown on inner should capture outer: cap=%v outer.pressed=%v", eng.PointerCapture(), outer.pressed)
	}

	outX, outY := ob.X+ob.W+80, ob.Y+20
	eng.HandleMouseMove(outX, outY)
	if eng.PointerCapture() != outer {
		t.Fatal("moving outside capture node but inside window must not release capture")
	}
	if len(moves) == 0 {
		t.Fatal("capture node did not receive PointerMove outside its bounds")
	}
	wantLocal := outX - outer.Bounds().X
	if last := moves[len(moves)-1]; last < wantLocal-1 || last > wantLocal+1 {
		t.Fatalf("PointerMove LocalX = %v, want ~%v", last, wantLocal)
	}

	eng.HandleMouseUp(outX, outY, 0)
	if eng.PointerCapture() != nil || outer.pressed || ups != 1 {
		t.Fatalf("after release capture=%v pressed=%v ups=%d, want nil/false/1", eng.PointerCapture(), outer.pressed, ups)
	}
	before := len(moves)
	eng.HandleMouseMove(outX+5, outY)
	if len(moves) != before {
		t.Fatal("released capture still received PointerMove")
	}

	for _, tc := range []struct {
		name string
		run  func(tt *Tester, n *Node)
	}{
		{"mouse-leave-window", func(tt *Tester, n *Node) { tt.Engine().HandleMouseLeave() }},
		{"window-focus-loss", func(tt *Tester, n *Node) { tt.Engine().HandleFocusLoss() }},
		{"escape-key", func(tt *Tester, n *Node) { tt.Engine().HandleKey(KeyEvent{Key: "Escape"}) }},
		{"self-disabled", func(tt *Tester, n *Node) { n.Disabled(true) }},
		{"parent-disabled", func(tt *Tester, n *Node) { n.parent.Disabled(true) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt2 := NewTester(func() {
				Column().Width(100).Height(100).Children(func() {
					Column().Key("cap").Width(60).Height(60).Focusable().OnPointerDown(func(ev PointerEvent) bool { return true })
				})
			}, 300, 300)
			n := tt2.FindKey("cap")
			b := n.Bounds()
			tt2.Engine().HandleMouseDown(b.X+5, b.Y+5, 0)
			if tt2.Engine().PointerCapture() != n || !n.pressed {
				t.Fatal("precondition capture failed")
			}
			tc.run(tt2, n)
			if tt2.Engine().PointerCapture() != nil || n.pressed {
				t.Fatalf("%s did not release capture/pressed: cap=%v pressed=%v", tc.name, tt2.Engine().PointerCapture(), n.pressed)
			}
		})
	}

	show := NewSignal(true)
	tt3 := NewTester(func() {
		Show(show, func() {
			Column().Key("cap").Width(60).Height(60).OnPointerDown(func(ev PointerEvent) bool { return true })
		})
	}, 300, 300)
	n := tt3.FindKey("cap")
	b := n.Bounds()
	tt3.Engine().HandleMouseDown(b.X+5, b.Y+5, 0)
	if tt3.Engine().PointerCapture() != n {
		t.Fatal("Show branch capture precondition failed")
	}
	show.Set(false)
	tt3.Scene()
	if tt3.Engine().PointerCapture() != nil || !n.detached {
		t.Fatalf("Show detach did not release capture: cap=%v detached=%v", tt3.Engine().PointerCapture(), n.detached)
	}
}

func TestCustomPointerUpVetoesDefaultClick(t *testing.T) {
	clicks := 0
	tt := NewTester(func() {
		Column().Key("veto").Width(100).Height(50).OnClick(func() { clicks++ }).OnPointerUp(func(ev PointerEvent) bool { return true })
		Column().Key("allow").Width(100).Height(50).OnClick(func() { clicks += 10 }).OnPointerUp(func(ev PointerEvent) bool { return false })
	}, 300, 200)
	tt.ClickKey("veto")
	if clicks != 0 {
		t.Fatalf("consumed PointerUp should veto onClick, clicks=%d", clicks)
	}
	tt.ClickKey("allow")
	if clicks != 10 {
		t.Fatalf("unconsumed PointerUp should allow onClick, clicks=%d", clicks)
	}
}

func TestCustomHoverChainLifecycleAndDisabled(t *testing.T) {
	show := NewSignal(true)
	var cardEvents, innerEvents []bool
	tt := NewTester(func() {
		Show(show, func() {
			Column().Key("card").Width(200).Height(120).OnHover(func(in bool) { cardEvents = append(cardEvents, in) }).Children(func() {
				Column().Key("inner").Width(60).Height(40).OnHover(func(in bool) { innerEvents = append(innerEvents, in) })
			})
		})
	}, 300, 200)
	card, inner := tt.FindKey("card"), tt.FindKey("inner")
	cb, ib := card.Bounds(), inner.Bounds()

	tt.Move(ib.X+10, ib.Y+10)
	if len(cardEvents) != 1 || !cardEvents[0] || len(innerEvents) != 1 || !innerEvents[0] {
		t.Fatalf("hover enter should fire once on both card and inner: card=%v inner=%v", cardEvents, innerEvents)
	}
	tt.Move(cb.X+cb.W-10, cb.Y+cb.H-10)
	if cardEvents[len(cardEvents)-1] != true || len(cardEvents) != 1 {
		t.Fatalf("card hover flickered on move between child and card: %v", cardEvents)
	}
	if len(innerEvents) != 2 || innerEvents[1] != false || inner.hovered {
		t.Fatalf("inner should leave hover when moving to sibling area: %v", innerEvents)
	}
	card.Disabled(true)
	if card.hovered || len(cardEvents) != 2 || cardEvents[1] != false {
		t.Fatalf("disable card did not clear hover state/events: hovered=%v events=%v", card.hovered, cardEvents)
	}
	card.Disabled(false)
	tt.Move(ib.X+5, ib.Y+5)
	if !inner.hovered {
		t.Fatal("re-enabled card inner did not hover")
	}
	show.Set(false)
	tt.Scene()
	if inner.hovered || card.hovered {
		t.Fatal("Show detach did not clear hover flags")
	}
}
