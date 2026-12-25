package ui

import (
	"testing"
)

func TestPopoverPlacementsWithinWindow(t *testing.T) {
	placements := []struct {
		name string
		p    PopoverPlacement
	}{
		{"bottom", PopoverBottom},
		{"top", PopoverTop},
		{"left", PopoverLeft},
		{"right", PopoverRight},
	}
	for _, tc := range placements {
		t.Run(tc.name, func(t *testing.T) {
			open := NewSignal(false)
			var anchor *Node
			var reasons []PopoverCloseReason
			tt := NewTester(func() {
				c := Center().Fill()
				c.Children(func() {
					anchor = Button("Anchor").Width(100).Height(36).Key("anchor-btn")
					anchor.Popover(open, PopoverOptions{
						Placement: tc.p,
						Width:     200,
						Height:    80,
						Offset:    6,
						OnClose:   func(r PopoverCloseReason) { reasons = append(reasons, r) },
					}, func() {
						Text("popover content")
					})
				})
			}, 700, 600)
			defer tt.Engine().Close()

			open.Set(true)
			tt.Pump()
			eng := tt.Engine()
			if len(eng.overlayLayer.children) != 1 {
				t.Fatalf("expected one popover overlay, got %d", len(eng.overlayLayer.children))
			}
			panel := eng.overlayLayer.children[0]
			b := panel.Bounds()
			ab := anchor.Bounds()
			if b.X < 0 || b.Y < 0 || b.X+b.W > 700.5 || b.Y+b.H > 600.5 || b.W != 200 || b.H != 80 {
				t.Fatalf("panel bounds %+v outside window or wrong size", b)
			}
			switch tc.p {
			case PopoverBottom:
				if b.Y < ab.Y+ab.H {
					t.Fatalf("bottom placement overlaps anchor: panel=%+v anchor=%+v", b, ab)
				}
			case PopoverTop:
				if b.Y+b.H > ab.Y {
					t.Fatalf("top placement overlaps anchor: panel=%+v anchor=%+v", b, ab)
				}
			case PopoverLeft:
				if b.X+b.W > ab.X {
					t.Fatalf("left placement overlaps anchor: panel=%+v anchor=%+v", b, ab)
				}
			case PopoverRight:
				if b.X < ab.X+ab.W {
					t.Fatalf("right placement overlaps anchor: panel=%+v anchor=%+v", b, ab)
				}
			}
			if !tt.HasText("popover content") {
				t.Fatal("popover content text not drawn")
			}

			open.Set(false)
			tt.Pump()
			if len(reasons) != 1 || reasons[0] != PopoverClosedProgrammatic || len(eng.overlayLayer.children) != 0 {
				t.Fatalf("programmatic close: reasons=%v children=%d", reasons, len(eng.overlayLayer.children))
			}
		})
	}
}

func TestPopoverNaturalHeightAndContentOnce(t *testing.T) {
	open := NewSignal(false)
	lines := 1
	contentRuns := 0
	tt := NewTester(func() {
		host := Column()
		host.Popover(open, PopoverOptions{Width: 280}, func() {
			contentRuns++
			n := lines
			col := Column().Gap(4)
			col.Children(func() {
				for range n {
					Text("Line of popover body text").FontSize(14)
				}
			})
		})
	}, 700, 600)
	defer tt.Engine().Close()

	open.Set(true)
	tt.Pump()
	eng := tt.Engine()
	p1 := eng.overlayLayer.children[0]
	h1 := p1.Bounds().H
	if h1 <= 0 || p1.Bounds().W != 280 {
		t.Fatalf("unexpected natural popover frame: %+v", p1.Bounds())
	}
	// All inner text nodes must fit vertically inside panel bounds.
	var firstH, lastH float64
	traverse(p1, func(n *Node) {
		if n.kind == kindText {
			nb := n.Bounds()
			if firstH == 0 {
				firstH = nb.Y
			}
			lastH = nb.Y + nb.H
		}
	})
	if firstH < p1.Bounds().Y || lastH > p1.Bounds().Y+p1.Bounds().H+0.5 {
		t.Fatalf("content text vertically clipped: text=[%v,%v] panel=%+v", firstH, lastH, p1.Bounds())
	}
	if contentRuns != 1 {
		t.Fatalf("content must run once on mount, ran %d", contentRuns)
	}
	open.Set(false)
	tt.Pump()

	lines = 6
	open.Set(true)
	tt.Pump()
	p6 := eng.overlayLayer.children[0]
	h6 := p6.Bounds().H
	if h6 <= h1+60 {
		t.Fatalf("natural height should grow with line count: h1=%v h6=%v", h1, h6)
	}
	if contentRuns != 2 {
		t.Fatalf("content should run once per open instance: got %d", contentRuns)
	}
	open.Set(false)
	tt.Pump()

	// Fixed Height overrides natural measurement.
	openFixed := NewSignal(true)
	tt2 := NewTester(func() {
		host := Column()
		host.Popover(openFixed, PopoverOptions{Width: 220, Height: 150}, func() {
			Text("short")
		})
	}, 700, 600)
	defer tt2.Engine().Close()
	tt2.Pump()
	if got := tt2.Engine().overlayLayer.children[0].Bounds().H; got != 150 {
		t.Fatalf("fixed Height=150 expected, got %v", got)
	}
}

func TestPopoverDismissPathsAndAnchorToggle(t *testing.T) {
	t.Run("anchor click toggles without outside close race", func(t *testing.T) {
		open := NewSignal(false)
		var reasons []PopoverCloseReason
		var anchor *Node
		tt := NewTester(func() {
			host := Row().Pad(20)
			host.Children(func() {
				anchor = Button("Toggle").Width(100).Height(32).OnClick(func() {
					open.Set(!open.Peek())
				})
				anchor.Popover(open, PopoverOptions{Width: 220, OnClose: func(r PopoverCloseReason) {
					reasons = append(reasons, r)
				}}, func() { Text("tip body") })
			})
		}, 600, 400)
		defer tt.Engine().Close()

		p3ClickNode(t, tt, anchor)
		tt.Pump()
		if !open.Peek() || len(tt.Engine().overlayLayer.children) != 1 {
			t.Fatalf("anchor click should open popover: open=%v children=%d", open.Peek(), len(tt.Engine().overlayLayer.children))
		}
		// Second click on anchor: outside-press logic must not close it before onClick toggle.
		p3ClickNode(t, tt, anchor)
		tt.Pump()
		if open.Peek() || len(reasons) != 1 || reasons[0] != PopoverClosedProgrammatic || len(tt.Engine().overlayLayer.children) != 0 {
			t.Fatalf("second anchor click should toggle closed once: open=%v reasons=%v children=%d pressed=%v", open.Peek(), reasons, len(tt.Engine().overlayLayer.children), tt.Engine().pressed != nil)
		}

		// Outside press closes with PopoverClosedOutsidePress and writes open=false.
		open.Set(true)
		tt.Pump()
		tt.Click(590, 390)
		tt.Pump()
		if open.Peek() || len(reasons) != 2 || reasons[1] != PopoverClosedOutsidePress {
			t.Fatalf("outside press close: open=%v reasons=%v", open.Peek(), reasons)
		}

		// DisableOutsideClose keeps popover open on outside press.
		open2 := NewSignal(true)
		var reasons2 []PopoverCloseReason
		tt2 := NewTester(func() {
			a := Button("A").Width(80).Height(30)
			a.Popover(open2, PopoverOptions{DisableOutsideClose: true, DisableEscapeClose: true, OnClose: func(r PopoverCloseReason) {
				reasons2 = append(reasons2, r)
			}}, func() { Text("pinned") })
		}, 600, 400)
		defer tt2.Engine().Close()
		tt2.Pump()
		tt2.Click(590, 390)
		tt2.Pump()
		if !open2.Peek() || len(reasons2) != 0 {
			t.Fatalf("DisableOutsideClose should keep open: open=%v reasons=%v", open2.Peek(), reasons2)
		}
		tt2.Press("Escape")
		tt2.Pump()
		if !open2.Peek() || len(reasons2) != 0 {
			t.Fatalf("DisableEscapeClose should keep open: open=%v reasons=%v", open2.Peek(), reasons2)
		}
		open2.Set(false)
		tt2.Pump()

		// Escape closes by default with PopoverClosedEscape.
		open3 := NewSignal(true)
		var reasons3 []PopoverCloseReason
		tt3 := NewTester(func() {
			a := Button("A").Width(80).Height(30)
			a.Popover(open3, PopoverOptions{OnClose: func(r PopoverCloseReason) { reasons3 = append(reasons3, r) }},
				func() { Text("esc") })
		}, 600, 400)
		defer tt3.Engine().Close()
		tt3.Pump()
		tt3.Press("Escape")
		tt3.Pump()
		if open3.Peek() || len(reasons3) != 1 || reasons3[0] != PopoverClosedEscape {
			t.Fatalf("Escape popover close: open=%v reasons=%v", open3.Peek(), reasons3)
		}
	})

	t.Run("anchor removal closes with AnchorGone and once", func(t *testing.T) {
		show := NewSignal(true)
		open := NewSignal(true)
		var reasons []PopoverCloseReason
		cleanups := 0
		tt := NewTester(func() {
			Show(show, func() {
				a := Button("Anchor").Width(100).Height(30)
				a.Popover(open, PopoverOptions{OnClose: func(r PopoverCloseReason) { reasons = append(reasons, r) }},
					func() {
						OnCleanup(func() { cleanups++ })
						Text("anchored")
					})
			})
		}, 600, 400)
		defer tt.Engine().Close()
		tt.Pump()
		if len(tt.Engine().overlayLayer.children) != 1 {
			t.Fatal("popover should be open")
		}
		show.Set(false)
		tt.Pump()
		if len(reasons) != 1 || reasons[0] != PopoverClosedAnchorGone || cleanups != 1 {
			t.Fatalf("anchor removal: reasons=%v cleanups=%d", reasons, cleanups)
		}
		if !open.Peek() {
			t.Fatal("AnchorGone close must not write open")
		}
		if len(tt.Engine().overlayLayer.children) != 0 {
			t.Fatal("anchor removal left overlay panel")
		}
	})
}

func TestPopoverOnNonModalOverlayOverDialogAndLeakFree(t *testing.T) {
	dlgOpen := NewSignal(true)
	popOpen := NewSignal(false)
	popCloseCount := 0
	cleanupCount := 0
	contentCount := 0
	tt := NewTester(func() {
		host := Column()
		host.Dialog(dlgOpen, DialogOptions{Title: "Host dialog"}, func() {
			b := Button("Info anchor").Width(140)
			b.Popover(popOpen, PopoverOptions{Width: 200, OnClose: func(r PopoverCloseReason) {
				popCloseCount++
			}}, func() {
				contentCount++
				OnCleanup(func() { cleanupCount++ })
				Button("Popover action")
			})
		})
	}, 700, 550)
	defer tt.Engine().Close()
	tt.Pump()
	eng := tt.Engine()

	// Open popover anchored inside the Dialog; clicking inside popover keeps both open.
	popOpen.Set(true)
	tt.Pump()
	if len(eng.overlayLayer.children) != 2 || !eng.isOverlayOpen(eng.overlayLayer.children[0]) {
		t.Fatalf("popover over dialog should be second overlay, children=%d", len(eng.overlayLayer.children))
	}
	popPanel := eng.overlayLayer.children[1]
	p3ClickNode(t, tt, p3FindText(popPanel, "Popover action"))
	tt.Pump()
	if !dlgOpen.Peek() || !popOpen.Peek() {
		t.Fatalf("clicking popover action should not close popover or dialog: dlg=%v pop=%v", dlgOpen.Peek(), popOpen.Peek())
	}
	// Clicking Dialog title area outside Popover panel/anchor closes Popover only.
	p3ClickNode(t, tt, p3FindText(eng.overlayLayer.children[0], "Host dialog"))
	tt.Pump()
	if popOpen.Peek() || popCloseCount != 1 || !dlgOpen.Peek() {
		t.Fatalf("clicking dialog should close only popover: popOpen=%v popCloseCount=%d dlgOpen=%v", popOpen.Peek(), popCloseCount, dlgOpen.Peek())
	}

	// Leak check for Popover open/close 20 cycles + OnCleanup counts + no rebuild on noise.
	noise := NewSignal(0)
	open2 := NewSignal(false)
	runs, cleans := 0, 0
	tt2 := NewTester(func() {
		host := Column()
		host.Popover(open2, PopoverOptions{Width: 200}, func() {
			runs++
			OnCleanup(func() { cleans++ })
			Text("cycle content")
		})
	}, 600, 400)
	defer tt2.Engine().Close()
	open2.Set(true)
	tt2.Pump()
	open2.Set(false)
	tt2.Pump()
	base := tt2.Engine().Diagnostics()
	baseRuns, baseCleans := runs, cleans

	for i := 0; i < 20; i++ {
		open2.Set(true)
		tt2.Pump()
		noise.Set(i)
		tt2.Pump()
		if runs != baseRuns+i+1 {
			t.Fatalf("popover content rebuilt unexpectedly: runs=%d", runs)
		}
		open2.Set(false)
		tt2.Pump()
	}
	if got := tt2.Engine().Diagnostics(); got != base {
		t.Fatalf("popover Diagnostics leaked: got %+v want %+v", got, base)
	}
	if cleans-baseCleans != 20 {
		t.Fatalf("popover OnCleanup count: got %d want 20", cleans-baseCleans)
	}
	if u, w, s := tt2.Untracked(), tt2.OwnedWrites(), tt2.StaticEffects(); len(u) != 0 || len(w) != 0 || len(s) != 0 {
		t.Fatalf("popover tester diagnostics: Untracked=%v OwnedWrites=%v StaticEffects=%v", u, w, s)
	}
}
