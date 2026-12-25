package ui

import (
	"testing"
)

func p3FindKey(root *Node, key string) *Node {
	if root == nil {
		return nil
	}
	if root.key == key {
		return root
	}
	for _, c := range root.children {
		if n := p3FindKey(c, key); n != nil {
			return n
		}
	}
	return nil
}

func p3FindText(root *Node, text string) *Node {
	if root == nil {
		return nil
	}
	if root.text == text && (root.kind == kindText || root.kind == kindButton) {
		return root
	}
	for _, c := range root.children {
		if n := p3FindText(c, text); n != nil {
			return n
		}
	}
	return nil
}

func p3ClickNode(t *testing.T, tt *Tester, n *Node) {
	t.Helper()
	if n == nil {
		t.Fatal("cannot click nil node")
	}
	b := n.Bounds()
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("node %q has empty bounds %+v", n.key, b)
	}
	tt.Click(b.X+b.W/2, b.Y+b.H/2)
}

func TestDialogClosePathsReasonsAndScrim(t *testing.T) {
	t.Run("external and close button", func(t *testing.T) {
		open := NewSignal(false)
		var reasons []DialogCloseReason
		tt := NewTester(func() {
			host := Column()
			host.Dialog(open, DialogOptions{
				Title: "Settings",
				OnClose: func(r DialogCloseReason) {
					if open.Peek() {
						t.Errorf("open must be false before OnClose runs")
					}
					reasons = append(reasons, r)
				},
			}, func() {
				Text("body-content")
			})
		}, 600, 500)
		defer tt.Engine().Close()

		open.Set(true)
		tt.Pump()
		if len(tt.Engine().overlayLayer.children) != 1 || !tt.HasText("Settings") || !tt.HasText("body-content") {
			t.Fatalf("dialog did not mount/visible: overlays=%d texts=%v", len(tt.Engine().overlayLayer.children), tt.Texts())
		}
		open.Set(false)
		tt.Pump()
		if len(tt.Engine().overlayLayer.children) != 0 || len(reasons) != 1 || reasons[0] != DialogClosedProgrammatic {
			t.Fatalf("external close: overlays=%d reasons=%v", len(tt.Engine().overlayLayer.children), reasons)
		}

		// Close button via stable key inside overlay panel.
		open.Set(true)
		tt.Pump()
		closeBtn := p3FindKey(tt.Engine().overlayLayer.children[0], "ui-dialog-close")
		if closeBtn == nil {
			t.Fatal("missing ui-dialog-close key")
		}
		p3ClickNode(t, tt, closeBtn)
		tt.Pump()
		if open.Peek() || len(reasons) != 2 || reasons[1] != DialogClosedProgrammatic || len(tt.Engine().overlayLayer.children) != 0 {
			t.Fatalf("close button close: open=%v reasons=%v", open.Peek(), reasons)
		}
	})

	t.Run("escape and disable escape", func(t *testing.T) {
		open := NewSignal(false)
		var reasons []DialogCloseReason
		tt := NewTester(func() {
			host := Column()
			host.Dialog(open, DialogOptions{Title: "Confirm", DisableEscape: true, OnClose: func(r DialogCloseReason) {
				reasons = append(reasons, r)
			}}, func() { Button("OK") })
		}, 600, 500)
		defer tt.Engine().Close()

		open.Set(true)
		tt.Pump()
		tt.Press("Escape")
		tt.Pump()
		if !open.Peek() || len(reasons) != 0 || len(tt.Engine().overlayLayer.children) != 1 {
			t.Fatalf("DisableEscape must keep dialog open: open=%v reasons=%v", open.Peek(), reasons)
		}
		open.Set(false)
		tt.Pump()

		open2 := NewSignal(false)
		var reasons2 []DialogCloseReason
		tt2 := NewTester(func() {
			Column().Dialog(open2, DialogOptions{Title: "Confirm", OnClose: func(r DialogCloseReason) {
				reasons2 = append(reasons2, r)
			}}, func() { Button("OK") })
		}, 600, 500)
		defer tt2.Engine().Close()
		open2.Set(true)
		tt2.Pump()
		tt2.Press("Escape")
		tt2.Pump()
		if open2.Peek() || len(reasons2) != 1 || reasons2[0] != DialogClosedEscape {
			t.Fatalf("Escape close: open=%v reasons=%v", open2.Peek(), reasons2)
		}
	})

	for _, closeOnScrim := range []bool{false, true} {
		t.Run(map[bool]string{false: "scrim blocked", true: "scrim closes"}[closeOnScrim], func(t *testing.T) {
			open := NewSignal(true)
			bgClicks := 0
			var bgBtn *Node
			var reasons []DialogCloseReason
			tt := NewTester(func() {
				bgBtn = Button("Background").Width(120).Height(40)
				bgBtn.OnClick(func() { bgClicks++ })
				host := Column()
				host.Dialog(open, DialogOptions{
					Title:        "Scrim",
					CloseOnScrim: closeOnScrim,
					OnClose:      func(r DialogCloseReason) { reasons = append(reasons, r) },
				}, func() { Button("Inside") })
			}, 600, 500)
			defer tt.Engine().Close()
			tt.Pump()

			card := p3FindKey(tt.Engine().overlayLayer.children[0], "ui-dialog-card")
			cb := card.Bounds()
			bb := bgBtn.Bounds()
			sx, sy := bb.X+bb.W/2, bb.Y+bb.H/2
			if e := tt.Engine(); e.nodeContainsViewPoint(card, sx, sy) {
				t.Fatalf("chosen scrim point (%v,%v) is inside card %+v", sx, sy, cb)
			}
			tt.Click(sx, sy)
			tt.Pump()
			if bgClicks != 0 {
				t.Fatal("scrim press must not reach background button")
			}
			if !closeOnScrim {
				if !open.Peek() || len(reasons) != 0 {
					t.Fatalf("CloseOnScrim=false should stay open: open=%v reasons=%v", open.Peek(), reasons)
				}
			} else {
				if open.Peek() || len(reasons) != 1 || reasons[0] != DialogClosedScrim || len(tt.Engine().overlayLayer.children) != 0 {
					t.Fatalf("CloseOnScrim=true should close with Scrim reason: open=%v reasons=%v", open.Peek(), reasons)
				}
			}

			// Press inside card (padding area) never closes via scrim.
			open.Set(true)
			tt.Pump()
			card = p3FindKey(tt.Engine().overlayLayer.children[0], "ui-dialog-card")
			cb = card.Bounds()
			tt.Click(cb.X+cb.W/2, cb.Y+cb.H-3)
			tt.Pump()
			if !open.Peek() || bgClicks != 0 {
				t.Fatalf("click inside card dismissed or leaked: open=%v bgClicks=%d", open.Peek(), bgClicks)
			}
		})
	}
}

func TestDialogOwnerDisposeAndShow(t *testing.T) {
	show := NewSignal(true)
	open := NewSignal(true)
	var reasons []DialogCloseReason
	cleanups := 0
	tt := NewTester(func() {
		Show(show, func() {
			host := Column()
			host.Dialog(open, DialogOptions{
				Title: "Scoped",
				OnClose: func(r DialogCloseReason) {
					reasons = append(reasons, r)
				},
			}, func() {
				OnCleanup(func() { cleanups++ })
				Button("Scoped content")
			})
		})
	}, 600, 500)
	defer tt.Engine().Close()
	tt.Pump()
	if len(tt.Engine().overlayLayer.children) != 1 {
		t.Fatal("expected dialog open initially")
	}
	show.Set(false)
	tt.Pump()
	if len(reasons) != 1 || reasons[0] != DialogClosedOwnerDisposed || cleanups != 1 {
		t.Fatalf("owner dispose close: reasons=%v cleanups=%d", reasons, cleanups)
	}
	if !open.Peek() {
		t.Fatal("owner disposal must not write open signal to false")
	}
	if len(tt.Engine().overlayLayer.children) != 0 {
		t.Fatal("owner dispose left overlay panel mounted")
	}
	// Re-show branch: new host owner mounts fresh dialog because open is still true.
	show.Set(true)
	tt.Pump()
	if len(tt.Engine().overlayLayer.children) != 1 || len(reasons) != 1 {
		t.Fatalf("expected fresh dialog after re-showing host: children=%d reasons=%v", len(tt.Engine().overlayLayer.children), reasons)
	}
	open.Set(false)
	tt.Pump()
	if len(reasons) != 2 || reasons[1] != DialogClosedProgrammatic || cleanups != 2 {
		t.Fatalf("second lifecycle callbacks: reasons=%v cleanups=%d", reasons, cleanups)
	}
}

func TestDialogStackingAndComboboxInsideDialog(t *testing.T) {
	t.Run("two dialogs escape LIFO", func(t *testing.T) {
		open1, open2 := NewSignal(false), NewSignal(false)
		var r1, r2 []DialogCloseReason
		tt := NewTester(func() {
			host := Column()
			host.Dialog(open1, DialogOptions{Title: "First", OnClose: func(r DialogCloseReason) { r1 = append(r1, r) }}, func() {
				Button("B1").Key("dlg1-btn")
			})
			host.Dialog(open2, DialogOptions{Title: "Second", OnClose: func(r DialogCloseReason) { r2 = append(r2, r) }}, func() {
				Button("B2")
			})
		}, 600, 500)
		defer tt.Engine().Close()
		open1.Set(true)
		tt.Pump()
		open2.Set(true)
		tt.Pump()
		if len(tt.Engine().overlayLayer.children) != 2 {
			t.Fatal("expected two stacked dialogs")
		}
		tt.Press("Escape")
		tt.Pump()
		if open2.Peek() || !open1.Peek() || len(r1) != 0 || len(r2) != 1 || r2[0] != DialogClosedEscape {
			t.Fatalf("first Escape should close only top dialog: open1=%v open2=%v r1=%v r2=%v", open1.Peek(), open2.Peek(), r1, r2)
		}
		// Tab while dialog1 remains open must land inside dialog1.
		tt.Press("Tab")
		eng := tt.Engine()
		if eng.focused == nil || !nodeWithinSubtree(eng.overlayLayer.children[0], eng.focused) {
			t.Fatalf("Tab after closing top dialog must focus inside remaining modal, got %+v", eng.focused)
		}
		tt.Press("Escape")
		tt.Pump()
		if open1.Peek() || len(r1) != 1 || r1[0] != DialogClosedEscape || len(eng.overlayLayer.children) != 0 {
			t.Fatalf("second Escape should close dialog1: open1=%v r1=%v", open1.Peek(), r1)
		}
	})

	t.Run("non-overlapping overlay stacking and modal outside barrier", func(t *testing.T) {
		tt := NewTester(func() { Column() }, 600, 500)
		defer tt.Engine().Close()
		eng := tt.Engine()
		closedA, closedB, closedC := 0, 0, 0
		mountAt := func(x, y, w, h float64, modal, outside bool, onClose func(overlayDismissReason)) *Node {
			p := eng.mountOverlay(nil, nil, func(_ Rect, _, _ float64, _ *Node) Rect {
				return Rect{X: x, Y: y, W: w, H: h}
			}, onClose, func() {
				Column().Width(w).Height(h).Background(ThemeSurface)
			})
			entry := p.inter.overlayEntry
			entry.modal = modal
			entry.dismissOnOutside = outside
			return p
		}
		pa := mountAt(40, 40, 120, 80, false, true, func(r overlayDismissReason) {
			if r == overlayDismissOutsidePress {
				closedA++
			}
		})
		pb := mountAt(300, 260, 120, 80, false, true, func(r overlayDismissReason) {
			if r == overlayDismissOutsidePress {
				closedB++
			}
		})
		tt.Pump()
		// Click inside upper non-overlapping panel B: A must NOT close.
		tt.Click(320, 280)
		eng.ensureLayout()
		if !eng.isOverlayOpen(pa) || !eng.isOverlayOpen(pb) || closedA != 0 {
			t.Fatalf("clicking top overlay must not close lower overlay: openA=%v openB=%v closedA=%d", eng.isOverlayOpen(pa), eng.isOverlayOpen(pb), closedA)
		}
		// Click outside all: both close.
		tt.Click(590, 10)
		if eng.isOverlayOpen(pa) || eng.isOverlayOpen(pb) || closedA != 1 || closedB != 1 {
			t.Fatalf("outside press should close both non-modal overlays: closedA=%d closedB=%d", closedA, closedB)
		}

		// Modal barrier with dismissOnOutside=false stops propagation to entries below.
		pc := mountAt(40, 300, 120, 80, false, true, func(overlayDismissReason) { closedC++ })
		pm := mountAt(200, 150, 150, 100, true, false, nil)
		tt.Pump()
		tt.Click(590, 490)
		if !eng.isOverlayOpen(pm) || !eng.isOverlayOpen(pc) || closedC != 0 {
			t.Fatalf("modal with dismissOnOutside=false must shield lower overlays: pm=%v pc=%v closedC=%d", eng.isOverlayOpen(pm), eng.isOverlayOpen(pc), closedC)
		}
		pm.inter.overlayEntry.dismissOnOutside = true
		tt.Click(590, 490)
		if eng.isOverlayOpen(pm) || eng.isOverlayOpen(pc) || closedC != 1 {
			t.Fatalf("modal with dismissOnOutside=true should close and continue: pm=%v pc=%v closedC=%d", eng.isOverlayOpen(pm), eng.isOverlayOpen(pc), closedC)
		}
		_ = pc
	})

	t.Run("Combobox inside Dialog dropdown clicks do not close Dialog", func(t *testing.T) {
		open := NewSignal(true)
		sel := NewSignal("apple")
		var combo *Node
		dlgCloseCount := 0
		tt := NewTester(func() {
			host := Column()
			host.Dialog(open, DialogOptions{Title: "Repo", OnClose: func(DialogCloseReason) { dlgCloseCount++ }}, func() {
				combo = Combobox([]string{"apple", "banana", "cherry"}, sel).Width(200).Key("dlg-combo")
			})
		}, 700, 600)
		defer tt.Engine().Close()
		tt.Pump()
		eng := tt.Engine()
		dialogPanel := eng.overlayLayer.children[0]
		c := comboCtrlOf(combo)

		// Open dropdown via its arrow hit zone.
		cb := combo.Bounds()
		tt.Click(cb.X+cb.W-6, cb.Y+cb.H/2)
		tt.Pump()
		if !c.open || len(eng.overlayLayer.children) != 2 {
			t.Fatalf("combobox dropdown should be open: c.open=%v children=%d", c.open, len(eng.overlayLayer.children))
		}
		// Click dropdown row "banana": selects option, closes dropdown, keeps Dialog.
		banana := p3FindText(eng.overlayLayer.children[1], "banana")
		p3ClickNode(t, tt, banana)
		tt.Pump()
		if c.open || sel.Peek() != "banana" {
			t.Fatalf("dropdown row selection failed: c.open=%v sel=%q", c.open, sel.Peek())
		}
		if !open.Peek() || dlgCloseCount != 0 || !eng.isOverlayOpen(dialogPanel) {
			t.Fatalf("selecting combobox item must keep Dialog open: open=%v closes=%d", open.Peek(), dlgCloseCount)
		}

		// Reopen dropdown, then click on Dialog card title area (outside dropdown panel
		// and outside combobox anchor): dropdown closes, Dialog stays open.
		cb = combo.Bounds()
		tt.Click(cb.X+cb.W-6, cb.Y+cb.H/2)
		tt.Pump()
		if !c.open || len(eng.overlayLayer.children) != 2 {
			t.Fatal("expected dropdown reopened")
		}
		title := p3FindText(dialogPanel, "Repo")
		p3ClickNode(t, tt, title)
		tt.Pump()
		if c.open {
			t.Fatal("clicking Dialog outside combobox panel/anchor should close dropdown")
		}
		if !open.Peek() || dlgCloseCount != 0 || !eng.isOverlayOpen(dialogPanel) {
			t.Fatalf("clicking Dialog title closed Dialog (regression): open=%v closes=%d", open.Peek(), dlgCloseCount)
		}
	})
}

func TestDialogFocusTrapRestoreAndWindowBlur(t *testing.T) {
	open := NewSignal(false)
	bgSig := NewSignal("")
	in1Sig := NewSignal("")
	in2Sig := NewSignal("")
	tt := NewTester(func() {
		TextInput(bgSig).Key("bg-input").Width(200)
		host := Column()
		host.Dialog(open, DialogOptions{Title: "Form"}, func() {
			TextInput(in1Sig).Key("dlg-in-1").Width(240)
			TextInput(in2Sig).Key("dlg-in-2").Width(240)
		})
	}, 600, 500)
	defer tt.Engine().Close()

	if !tt.ClickKey("bg-input") || tt.FocusedKey() != "bg-input" {
		t.Fatalf("expected bg-input focused initially, got %q", tt.FocusedKey())
	}
	open.Set(true)
	tt.Pump()
	eng := tt.Engine()
	panel := eng.overlayLayer.children[0]
	if eng.focused == nil || !nodeWithinSubtree(panel, eng.focused) || tt.FocusedKey() == "bg-input" {
		t.Fatalf("dialog should focus inside itself on open, focused=%v key=%q", eng.focused, tt.FocusedKey())
	}
	seen := map[string]bool{}
	for i := 0; i < 24; i++ {
		tt.Press("Tab")
		if eng.focused == nil || !nodeWithinSubtree(panel, eng.focused) {
			t.Fatalf("Tab #%d escaped modal dialog to %+v (key %q)", i, eng.focused, tt.FocusedKey())
		}
		seen[tt.FocusedKey()] = true
	}
	for i := 0; i < 24; i++ {
		tt.PressWithMods("Tab", ModShift)
		if eng.focused == nil || !nodeWithinSubtree(panel, eng.focused) {
			t.Fatalf("Shift+Tab #%d escaped modal dialog", i)
		}
	}
	if !seen["dlg-in-1"] || !seen["dlg-in-2"] {
		t.Fatalf("Tab cycle inside dialog did not visit dialog inputs: seen=%v", seen)
	}

	// Typing goes into dialog input, not background input.
	in1Node := p3FindKey(panel, "dlg-in-1")
	if in1Node == nil {
		t.Fatal("missing dlg-in-1")
	}
	in1Node.RequestFocus()
	tt.Type("hello")
	if in1Sig.Peek() != "hello" || bgSig.Peek() != "" {
		t.Fatalf("typed text routing wrong: in1=%q bg=%q", in1Sig.Peek(), bgSig.Peek())
	}

	// Window focus loss must not dismiss modal dialog.
	tt.Engine().HandleFocusLoss()
	tt.Pump()
	if !open.Peek() || !eng.isOverlayOpen(panel) {
		t.Fatal("HandleFocusLoss must not dismiss modal Dialog")
	}

	// Escape closes and restores focus to the original background input.
	tt.Press("Escape")
	tt.Pump()
	if open.Peek() || tt.FocusedKey() != "bg-input" {
		t.Fatalf("Escape should close and restore bg-input focus: open=%v key=%q", open.Peek(), tt.FocusedKey())
	}
	tt.Type("!")
	if bgSig.Peek() != "!" {
		t.Fatalf("restored bg input did not receive typed text: %q", bgSig.Peek())
	}
}

func TestDialogFocusLossKeepsDialogClosesCombobox(t *testing.T) {
	dlgOpen := NewSignal(true)
	sel := NewSignal("x")
	var innerCombo *Node
	tt := NewTester(func() {
		Column().Dialog(dlgOpen, DialogOptions{Title: "Modal"}, func() {
			innerCombo = Combobox([]string{"x", "y"}, sel).Width(200)
		})
	}, 600, 500)
	defer tt.Engine().Close()
	tt.Pump()

	eng := tt.Engine()
	ccb := innerCombo.Bounds()
	tt.Click(ccb.X+ccb.W-6, ccb.Y+ccb.H/2)
	tt.Pump()
	if !comboCtrlOf(innerCombo).open || len(eng.overlayLayer.children) != 2 {
		t.Fatalf("expected combobox dropdown above dialog, got %d overlays", len(eng.overlayLayer.children))
	}
	eng.HandleFocusLoss()
	tt.Pump()
	if !dlgOpen.Peek() || len(eng.overlayLayer.children) != 1 || comboCtrlOf(innerCombo).open {
		t.Fatalf("focus loss with dropdown open: dlgOpen=%v children=%d (want 1 modal only)", dlgOpen.Peek(), len(eng.overlayLayer.children))
	}

	// Combobox on a page without any dialog still closes on window blur.
	pageSel := NewSignal("a")
	var pageCombo *Node
	tt2 := NewTester(func() {
		pageCombo = Combobox([]string{"a", "b"}, pageSel).Width(200)
	}, 400, 300)
	defer tt2.Engine().Close()
	tt2.Pump()
	pcb := pageCombo.Bounds()
	tt2.Click(pcb.X+pcb.W-6, pcb.Y+pcb.H/2)
	tt2.Pump()
	if !comboCtrlOf(pageCombo).open {
		t.Fatal("expected standalone combobox dropdown open")
	}
	tt2.Engine().HandleFocusLoss()
	tt2.Pump()
	if comboCtrlOf(pageCombo).open || len(tt2.Engine().overlayLayer.children) != 0 {
		t.Fatal("standalone combobox dropdown must close on focus loss")
	}
}

func TestDialogLeakFreeAndTesterDisciplines(t *testing.T) {
	open := NewSignal(false)
	noise := NewSignal(0)
	contentRuns := 0
	cleanupRuns := 0
	closeCount := 0
	tt := NewTester(func() {
		host := Column()
		host.Dialog(open, DialogOptions{Title: "Loop", OnClose: func(DialogCloseReason) { closeCount++ }}, func() {
			contentRuns++
			OnCleanup(func() { cleanupRuns++ })
			TextInput(NewSignal("")).Width(200)
			Button("Action")
		})
	}, 640, 520)
	defer tt.Engine().Close()

	// Warm cycle initializes overlayLayer and settles owner registrations.
	open.Set(true)
	tt.Pump()
	open.Set(false)
	tt.Pump()
	base := tt.Engine().Diagnostics()
	baseViewRuns := tt.ViewRuns()
	baseRemakes := len(tt.Remakes())
	baseContent := contentRuns
	baseCleanup := cleanupRuns
	baseClose := closeCount

	for i := 0; i < 20; i++ {
		open.Set(true)
		tt.Pump()
		if !open.Peek() || contentRuns != baseContent+i+1 {
			t.Fatalf("open #%d: open=%v contentRuns=%d", i, open.Peek(), contentRuns)
		}
		noise.Set(i + 1)
		tt.Pump()
		if contentRuns != baseContent+i+1 || tt.ViewRuns() != baseViewRuns || len(tt.Remakes()) != baseRemakes {
			t.Fatalf("unrelated signal rebuilt content/view: contentRuns=%d viewRuns=%d remakes=%d", contentRuns, tt.ViewRuns(), len(tt.Remakes()))
		}
		if i%2 == 0 {
			open.Set(false)
		} else {
			tt.Press("Escape")
		}
		tt.Pump()
		if open.Peek() || len(tt.Engine().overlayLayer.children) != 0 {
			t.Fatalf("close #%d failed: open=%v overlays=%d", i, open.Peek(), len(tt.Engine().overlayLayer.children))
		}
	}
	got := tt.Engine().Diagnostics()
	if got != base {
		t.Fatalf("Diagnostics leaked after 20 cycles: got %+v want %+v", got, base)
	}
	if cleanupRuns-baseCleanup != 20 || closeCount-baseClose != 20 {
		t.Fatalf("cleanup/OnClose counts mismatch: cleanups=%d closes=%d", cleanupRuns-baseCleanup, closeCount-baseClose)
	}
	if u, w, s := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(); len(u) != 0 || len(w) != 0 || len(s) != 0 {
		t.Fatalf("tester diagnostics non-empty: Untracked=%v OwnedWrites=%v StaticEffects=%v", u, w, s)
	}

	// Nil-safety of Dialog binding.
	var nilNode *Node
	if nilNode.Dialog(open, DialogOptions{}, func() {}) != nil { //nolint:staticcheck // intentional nil receiver check
		t.Fatal("nil receiver Dialog must return nil")
	}
}
