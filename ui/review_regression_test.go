package ui

import "testing"

// Reviewer P1-1: focus then hover, then blur while still hovered must apply hover bg.
func TestReviewFocusThenHoverBlurRestoresHover(t *testing.T) {
	red, blue := Hex("#aa0000"), Hex("#0000bb")
	tt := NewTester(func() {
		Column().Children(func() {
			Column().Key("w").Width(100).Height(50).Focusable().
				Style(StyleWhen(Hovered(), Background(red)), StyleWhen(Focused(), Background(blue)))
			Button("Other").Key("other")
		})
	}, 300, 150)
	w := tt.FindKey("w")
	w.Focus()
	tt.Scene()
	if w.st.Background != blue {
		t.Fatalf("focus blue expected, got %+v", w.st.Background)
	}
	b := w.Bounds()
	tt.Move(b.X+5, b.Y+5) // pointer enters -> hover chain active while still focused (blue wins)
	if w.st.Background != blue {
		t.Fatalf("while both focused and hovered, later-declared Focused wins: %+v", w.st.Background)
	}
	w.Blur() // focus leaves, node is still hovered
	tt.Scene()
	if w.st.Background != red {
		t.Fatalf("blur while still hovered must show hover red: got %+v want %+v", w.st.Background, red)
	}
}

// Reviewer P1-2: hovering inner Button must not tint outer clickable container's n.hovered bg.
func TestReviewClickableAncestorNotTintedWhenChildHovered(t *testing.T) {
	tt := NewTester(func() {
		Column().Key("card").Width(200).Height(80).Background(Hex("#222222")).OnClick(func() {}).Children(func() {
			Button("Inner").Key("innerBtn")
		})
	}, 300, 120)
	card, inner := tt.FindKey("card"), tt.FindKey("innerBtn")
	ib := inner.Bounds()
	tt.Move(ib.X+inner.Bounds().W/2, ib.Y+ib.H/2)
	if card.hovered {
		t.Fatal("card.hovered (direct paint hover) must be false when hovering child Button")
	}
	if c, ok := rectColor(tt.Scene(), card.Bounds()); ok && c == DefaultTheme.Hover {
		t.Fatalf("clickable ancestor painted Hover tint %v while hovering inner child", c)
	}
	// Chain hover signal / Hovered() condition still true on ancestor for StyleWhen.
	if !card.hoverSignal().Peek() {
		t.Fatal("ancestor hover chain signal should still be true for StyleWhen(Hovered())")
	}
}

// Reviewer P1-3: Text with explicit Role emits exactly one AXNode with that role.
func TestReviewTextExplicitRoleSingleAXEntry(t *testing.T) {
	clicks := 0
	eng := NewEngine(func() {
		Column().Children(func() {
			Text("Docs").Key("lnkText").Role(AXRoleLink).AccessibilityValue("https://example.com")
			Button("After").OnClick(func() { clicks++ })
		})
	}, 200, 100)
	eng.Scene(200, 100, 1)
	snap := eng.AccessibilitySnapshot()
	textNodeCount := 0
	var txtEntry AXNode
	afterIdx := -1
	for i, a := range snap {
		if a.Role == AXRoleLink || a.Label == "Docs" {
			textNodeCount++
			txtEntry = a
		}
		if a.Role == AXRoleButton && a.Label == "After" {
			afterIdx = i
		}
	}
	if textNodeCount != 1 || txtEntry.Role != AXRoleLink || txtEntry.Label != "Docs" || txtEntry.Value != "https://example.com" {
		t.Fatalf("Text with explicit Role should produce 1 AXLink entry, got count=%d snap=%+v", textNodeCount, snap)
	}
	// Index-based action after it must not be shifted by a duplicate node.
	if afterIdx < 0 || !eng.AccessibilityAction(afterIdx, "press") || clicks != 1 {
		t.Fatalf("subsequent button index action shifted: afterIdx=%d clicks=%d", afterIdx, clicks)
	}
}

// Reviewer P2-6: hover leave callbacks fire inner-first.
func TestReviewHoverLeaveOrderInnerFirst(t *testing.T) {
	var seq []string
	tt := NewTester(func() {
		Column().Key("p").Width(120).Height(100).OnHover(func(in bool) {
			if in {
				seq = append(seq, "p+")
			} else {
				seq = append(seq, "p-")
			}
		}).Children(func() {
			Column().Key("c").Width(50).Height(30).OnHover(func(in bool) {
				if in {
					seq = append(seq, "c+")
				} else {
					seq = append(seq, "c-")
				}
			})
		})
	}, 200, 150)
	tt.Move(20, 10)   // inside child
	tt.Move(180, 140) // outside both
	if len(seq) != 4 || seq[0] != "p+" || seq[1] != "c+" || seq[2] != "c-" || seq[3] != "p-" {
		t.Fatalf("hover order want [p+ c+ c- p-], got %v", seq)
	}
}

// Reviewer P2-7: Escape consumed by OnKey still releases pointer capture.
func TestReviewEscapeConsumedStillReleasesCapture(t *testing.T) {
	tt := NewTester(func() {
		Column().Key("c").Width(80).Height(40).Focusable().
			OnKey(func(ev KeyEvent) bool { return ev.Key == "Escape" }).
			OnPointerDown(func(ev PointerEvent) bool { return true })
	}, 200, 100)
	n := tt.FindKey("c")
	b := n.Bounds()
	tt.Engine().HandleMouseDown(b.X+5, b.Y+5, 0)
	n.RequestFocus() // ensure focused so OnKey(Escape) genuinely runs and consumes
	if tt.Engine().PointerCapture() != n || tt.Engine().focused != n {
		t.Fatal("capture/focus precondition failed")
	}
	tt.Engine().HandleKey(KeyEvent{Key: "Escape"})
	if tt.Engine().PointerCapture() != nil || n.pressed {
		t.Fatal("Escape consumed by OnKey must still release pointer capture and pressed")
	}
	if tt.Engine().focused != n {
		t.Fatal("OnKey consuming Escape should have kept focus (no default blur)")
	}
}

// Reviewer P2-8: OnPointerUp-only node receives release.
func TestReviewPointerUpOnlyHandlerReceivesRelease(t *testing.T) {
	ups := 0
	tt := NewTester(func() {
		Column().Key("u").Width(80).Height(40).OnPointerUp(func(ev PointerEvent) bool {
			ups++
			return true
		})
	}, 200, 100)
	b := tt.FindKey("u").Bounds()
	tt.Engine().HandleMouseDown(b.X+10, b.Y+10, 0)
	tt.Engine().HandleMouseUp(b.X+10, b.Y+10, 0)
	// Also release outside after press inside.
	tt.Engine().HandleMouseDown(b.X+10, b.Y+10, 0)
	tt.Engine().HandleMouseUp(b.X+100, b.Y+10, 0)
	if ups != 2 {
		t.Fatalf("OnPointerUp-only handler expected 2 releases, got %d", ups)
	}
}
