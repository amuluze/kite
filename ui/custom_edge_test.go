package ui

import "testing"

func TestCustomOnKeyInterceptsTextInputAndBuiltInButtons(t *testing.T) {
	submits := 0
	interceptEnter := true
	sig := NewSignal("abc")
	tt := NewTester(func() {
		TextInput(sig).Key("ti").OnSubmit(func() { submits++ }).OnKey(func(ev KeyEvent) bool {
			if ev.Key == "Enter" && interceptEnter {
				return true // swallow Enter: no submit
			}
			return false
		})
	}, 300, 100)
	tt.ClickKey("ti")
	tt.Press("Enter")
	if submits != 0 || sig.Peek() != "abc" {
		t.Fatalf("consumed Enter in TextInput should not submit: submits=%d sig=%q", submits, sig.Peek())
	}
	interceptEnter = false
	tt.Press("Enter")
	if submits != 1 {
		t.Fatalf("unconsumed Enter in TextInput should reach OnSubmit: submits=%d", submits)
	}
	tt.Type("z")
	if sig.Peek() != "abcz" {
		t.Fatalf("unconsumed text should still edit TextInput: %q", sig.Peek())
	}
}

func TestCustomPointerDownUnconsumedLeavesInnerBuiltInButtonWorking(t *testing.T) {
	parentDown, innerClicks := 0, 0
	tt := NewTester(func() {
		Column().Key("outer").OnPointerDown(func(ev PointerEvent) bool {
			parentDown++
			return false // not consumed -> let inner button handle press
		}).Children(func() {
			Button("Inner").Key("inBtn").OnClick(func() { innerClicks++ })
		})
	}, 300, 100)
	tt.ClickKey("inBtn")
	if innerClicks != 1 || parentDown != 1 {
		t.Fatalf("unconsumed bubble on inner button: innerClicks=%d parentDown=%d (want 1/1)", innerClicks, parentDown)
	}
	if tt.FocusedKey() != "inBtn" {
		t.Fatalf("inner button should be focused, got %q", tt.FocusedKey())
	}
}

func TestStyleWhenInnerReactiveSignalChangesWhileOpenAndAfterClose(t *testing.T) {
	cond := NewSignal(false)
	wSig := NewSignal(120)
	bgSig := NewSignal(Hex("#101010"))
	condBg := NewSignal(Hex("#333333"))
	tt := NewTester(func() {
		Row().Children(func() {
			Column().Key("outer").Children(func() {
				Column().Key("box").Height(30).
					Style(Width(60), Background(bgSig)).
					Style(StyleWhen(cond, Width(wSig), Background(condBg)))
			})
		})
	}, 400, 100)
	b := tt.FindKey("box")
	if b.Bounds().W != 60 {
		t.Fatalf("initial width should be 60, got %v", b.Bounds().W)
	}
	cond.Set(true)
	tt.Scene()
	if b.Bounds().W != 120 || b.st.Background != Hex("#333333") {
		t.Fatalf("open StyleWhen did not apply inner Width/Background: W=%v bg=%+v", b.Bounds().W, b.st.Background)
	}
	// Inner reactive width & background change WHILE layer is open.
	wSig.Set(155)
	condBg.Set(Hex("#444444"))
	tt.Scene()
	if b.Bounds().W != 155 || b.st.Background != Hex("#444444") {
		t.Fatalf("inner signal change while open not synced to node: W=%v bg=%+v", b.Bounds().W, b.st.Background)
	}
	// Outer bg signal changes while overlay open.
	bgSig.Set(Hex("#202020"))
	tt.Scene()
	if b.st.Background != Hex("#444444") {
		t.Fatal("outer background should stay masked while overlay open")
	}
	// Close: width returns to 60, background returns to latest outer bg #202020.
	cond.Set(false)
	tt.Scene()
	if b.Bounds().W != 60 || b.st.Background != Hex("#202020") {
		t.Fatalf("close did not restore base width/latest outer bg: W=%v bg=%+v", b.Bounds().W, b.st.Background)
	}
	// Reopen: must reflect latest inner wSig/condBg values (155 and #444444).
	cond.Set(true)
	tt.Scene()
	if b.Bounds().W != 155 || b.st.Background != Hex("#444444") {
		t.Fatalf("reopen should use latest inner signal values: W=%v bg=%+v", b.Bounds().W, b.st.Background)
	}
}

func TestStyleWhenTwoOverlayLayersAllToggleOrders(t *testing.T) {
	for _, tc := range []struct {
		name  string
		steps []string // ops like "L1+" "L2+" "L1-" "L2-"
		want  []string // expected colors after each step
	}{
		{"lifo", []string{"L1+", "L2+", "L2-", "L1-"}, []string{"A", "B", "A", "BASE"}},
		{"non-lifo-close-outer-first", []string{"L1+", "L2+", "L1-", "L2-"}, []string{"A", "B", "B", "BASE"}},
		// Declarative priority: L2 is declared after L1 in .Style(...), so whenever
		// both are open L2 wins regardless of signal toggle order.
		{"interleaved-decl-order", []string{"L2+", "L1+", "L2-", "L1-"}, []string{"B", "B", "A", "BASE"}},
		{"reopen-after-non-lifo", []string{"L1+", "L2+", "L1-", "L1+", "L2-"}, []string{"A", "B", "B", "B", "A"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cA, cB := NewSignal(false), NewSignal(false)
			colA, colB, baseC := Hex("#aa0000"), Hex("#00bb00"), Hex("#101010")
			tt := NewTester(func() {
				Column().Children(func() {
					Column().Key("box").Width(40).Height(20).
						Style(Background(baseC)).
						Style(StyleWhen(cA, Background(colA)), StyleWhen(cB, Background(colB)))
				})
			}, 200, 100)
			n := tt.FindKey("box")
			wantColor := func(tag string) Color {
				switch tag {
				case "A":
					return colA
				case "B":
					return colB
				default:
					return baseC
				}
			}
			for i, s := range tc.steps {
				switch s {
				case "L1+":
					cA.Set(true)
				case "L1-":
					cA.Set(false)
				case "L2+":
					cB.Set(true)
				case "L2-":
					cB.Set(false)
				}
				tt.Scene()
				if n.st.Background != wantColor(tc.want[i]) {
					t.Fatalf("step %d (%s): got bg %+v, want %+v (%s)", i, s, n.st.Background, wantColor(tc.want[i]), tc.want[i])
				}
			}
		})
	}
}

func TestStyleWhenMixedPlainStyleInterleavedPriority(t *testing.T) {
	// Declaration order: L1 StyleWhen < userMid plain Style < L2 StyleWhen.
	// Expected priority: L2 (when open) > userMid plain Style > L1 (when open).
	cA, cB := NewSignal(false), NewSignal(false)
	userSig := NewSignal(Hex("#bbbb00"))
	colA, colB := Hex("#aa0000"), Hex("#00bb00")
	tt := NewTester(func() {
		Column().Children(func() {
			Column().Key("box").Width(40).Height(20).
				Style(StyleWhen(cA, Background(colA))).
				Style(Background(userSig)).
				Style(StyleWhen(cB, Background(colB)))
		})
	}, 200, 100)
	n := tt.FindKey("box")
	check := func(label string, want Color) {
		tt.Scene()
		if n.st.Background != want {
			t.Fatalf("%s: got %+v, want %+v", label, n.st.Background, want)
		}
	}
	check("all closed -> userMid", Hex("#bbbb00"))
	cA.Set(true)
	check("only L1 open -> userMid declared after L1 wins", Hex("#bbbb00"))
	cB.Set(true)
	check("L2 open -> L2 declared after userMid wins", colB)
	cA.Set(false)
	check("L1 off, L2 on -> L2", colB)
	cB.Set(false)
	check("L1 off, L2 off -> userMid", Hex("#bbbb00"))
	cA.Set(true)
	check("L1 on again -> userMid still wins", Hex("#bbbb00"))
	// userMid is declared after L1 so userMid itself is the current winner even
	// while L1 is open: its reactive change applies immediately to n.st too.
	userSig.Set(Hex("#cc0000"))
	check("userMid signal change while userMid is winner applies immediately", Hex("#cc0000"))
	cA.Set(false)
	check("after L1 off -> latest userSig #cc0000", Hex("#cc0000"))
}
