package ui

import (
	"testing"
	"time"
)

func TestOverlayLayerOrderOutsidePressAndEscape(t *testing.T) {
	clicked := 0
	sel := NewSignal("a")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Button("Under").Key("under").Width(200).Height(40).OnClick(func() { clicked++ })
			Button("FocusTarget").Key("focus").Width(100).Height(30)
		})
	}, 400, 300)
	defer tt.Engine().Close()

	tt.ClickKey("focus")
	focusBefore := tt.Engine().focused
	if focusBefore == nil {
		t.Fatal("expected initial focus on FocusTarget")
	}
	_ = sel

	eng := tt.Engine()
	dismissed := 0
	var lastReason overlayDismissReason
	var panel *Node
	panel = eng.mountOverlay(tt.FindKey("under"), tt.FindKey("under").owner, func(anchor Rect, winW, winH float64, panel *Node) Rect {
		return Rect{X: anchor.X, Y: anchor.Y, W: 180, H: 50}
	}, func(r overlayDismissReason) {
		dismissed++
		lastReason = r
	}, func() {
		Column().Width(180).Height(50).Background(DefaultTheme.Accent)
	})
	_ = panel
	tt.Pump()

	// Find panel root (last child of overlayLayer).
	panel = eng.overlayLayer.children[len(eng.overlayLayer.children)-1]
	b := panel.Bounds()
	if b.W != 180 || b.H != 50 {
		t.Fatalf("overlay panel bounds = %+v, want 180x50", b)
	}

	// Press inside overlay must block underlying button and keep overlay open.
	tt.Click(b.X+b.W/2, b.Y+b.H/2)
	if clicked != 0 || dismissed != 0 {
		t.Fatalf("inside overlay press reached underlying UI or dismissed: clicked=%d dismissed=%d", clicked, dismissed)
	}

	// Escape closes overlay without stealing page focus.
	tt.Press("Escape")
	if dismissed != 1 || lastReason != overlayDismissEscape || eng.isOverlayOpen(panel) {
		t.Fatalf("Escape overlay state dismissed=%d reason=%d open=%v", dismissed, lastReason, eng.isOverlayOpen(panel))
	}
	if eng.focused != focusBefore {
		t.Fatal("Escape dismissing overlay must not clear page keyboard focus")
	}

	// Reopen and click outside: dismisses via outside press; underlying button still receives click.
	panel = eng.mountOverlay(tt.FindKey("under"), tt.FindKey("under").owner, func(anchor Rect, winW, winH float64, panel *Node) Rect {
		return Rect{X: 0, Y: 0, W: 180, H: 50}
	}, func(r overlayDismissReason) {
		dismissed++
		lastReason = r
	}, func() {
		Column().Width(180).Height(50)
	})
	tt.Pump()
	ub := tt.FindKey("under").Bounds()
	// Click point outside panel and outside anchor so it lands on window empty area.
	_ = ub
	tt.Click(390, 290)
	if dismissed != 2 || lastReason != overlayDismissOutsidePress {
		t.Fatalf("outside press dismissed=%d reason=%d (want 2, outside)", dismissed, lastReason)
	}
	// Press inside anchor area does NOT dismiss via outside dismissal.
	panel2 := eng.mountOverlay(tt.FindKey("under"), tt.FindKey("under").owner, func(anchor Rect, winW, winH float64, panel *Node) Rect {
		return Rect{X: 0, Y: anchor.Y + anchor.H + 4, W: 180, H: 50}
	}, func(r overlayDismissReason) { dismissed++; lastReason = r }, func() {
		Column().Width(180).Height(50)
	})
	tt.Pump()
	_ = panel2
	tt.Click(b.X+5, ub.Y+ub.H/2) // inside anchor ("under"), outside popup panel
	if eng.isOverlayOpen(panel2) == false && lastReason == overlayDismissOutsidePress {
		t.Fatal("press inside anchor must not dismiss as outside press")
	}
	// Window focus loss closes open overlay.
	eng.HandleFocusLoss()
	if len(eng.overlayLayer.children) != 0 {
		t.Fatalf("focus loss left %d overlays open", len(eng.overlayLayer.children))
	}
}

func TestOverlayPassthroughAllowsClickThroughAndOwnerScopeCleanup(t *testing.T) {
	clicked := 0
	show := NewSignal(true)
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Show(show, func() {
				Button("AnchorBtn").Key("anchor").Width(200).Height(40).OnClick(func() { clicked++ })
			}, func() {
				Text("Fallback")
			})
		})
	}, 400, 300)
	defer tt.Engine().Close()
	eng := tt.Engine()
	tt.Scene()

	baseDiag := eng.Diagnostics()
	dismissCalls := 0
	anchor := tt.FindKey("anchor")
	scope := anchor.owner
	panel := eng.mountOverlay(anchor, scope, func(a Rect, w, h float64, p *Node) Rect {
		return Rect{X: a.X, Y: a.Y, W: 200, H: 40}
	}, func(overlayDismissReason) { dismissCalls++ }, func() {
		Column().Width(200).Height(40).Background(DefaultTheme.Surface)
	})
	panel.ensureInter().overlayPassthrough = true
	tt.Pump()

	// Passthrough bubble overlaps button, click passes through to button; a
	// press also dismisses tooltip-style bubbles (standard tooltip behavior).
	tt.ClickKey("anchor")
	if clicked != 1 {
		t.Fatalf("passthrough overlay blocked click to anchor: clicked=%d", clicked)
	}
	if eng.isOverlayOpen(panel) {
		t.Fatal("passthrough tooltip bubble should hide on pointer press")
	}

	// Re-mount, then Show branch removal disposes scope -> overlay removed and
	// onDismiss runs once without leaking cleanups on the scope owner.
	panel = eng.mountOverlay(anchor, scope, func(a Rect, w, h float64, p *Node) Rect {
		return Rect{X: a.X, Y: a.Y, W: 200, H: 40}
	}, func(overlayDismissReason) { dismissCalls++ }, func() {
		Column().Width(200).Height(40).Background(DefaultTheme.Surface)
	})
	panel.ensureInter().overlayPassthrough = true
	tt.Pump()
	beforeDismiss := dismissCalls
	show.Set(false)
	tt.Pump()
	if dismissCalls != beforeDismiss+1 {
		t.Fatalf("anchor owner teardown onDismiss calls delta = %d, want 1", dismissCalls-did(dismissCalls, beforeDismiss))
	}
	if len(eng.overlayLayer.children) != 0 || !panel.detached {
		t.Fatalf("overlay not removed after scope disposal: children=%d detached=%v", len(eng.overlayLayer.children), panel.detached)
	}
	after := eng.Diagnostics()
	if after.Owners != baseDiag.Owners || after.Computations != baseDiag.Computations || after.Cleanups != baseDiag.Cleanups {
		t.Fatalf("owner leaks after overlay scope teardown: before=%+v after=%+v", baseDiag, after)
	}
}

func did(a, b int) int { return a - b }

func TestOverlayRealAndVirtualDelayAndPlacement(t *testing.T) {
	fired := 0
	tt := NewTester(func() { Column().Fill() }, 300, 200)
	defer tt.Engine().Close()
	eng := tt.Engine()
	tt.SetClock(time.Unix(1000, 0))
	cancel := eng.scheduleUIDelay(50*time.Millisecond, func() { fired++ })
	tt.Advance(40 * time.Millisecond)
	if fired != 0 {
		t.Fatalf("timer fired early at 40ms: %d", fired)
	}
	cancel()
	tt.Advance(20 * time.Millisecond)
	if fired != 0 {
		t.Fatalf("cancelled timer fired: %d", fired)
	}
	eng.scheduleUIDelay(10*time.Millisecond, func() { fired++ })
	tt.Advance(10 * time.Millisecond)
	if fired != 1 {
		t.Fatalf("timer did not fire at 10ms: %d", fired)
	}

	// Below placement flips above near window bottom.
	r := placeBelowAnchor(Rect{X: 20, Y: 260, W: 120, H: 30}, 200, 100, 4, 400, 300)
	if r.Y+r.H > 260 {
		t.Fatalf("expected popup above anchor near bottom, got %+v", r)
	}
	// Clamps horizontally inside window.
	r2 := placeBelowAnchor(Rect{X: 350, Y: 10, W: 40, H: 20}, 120, 80, 4, 400, 300)
	if r2.X+r2.W > 400 || r2.X < 0 {
		t.Fatalf("popup not clamped horizontally: %+v", r2)
	}
}

func TestRowHeightForwardingThroughInnerList(t *testing.T) {
	tt := NewTester(func() {
		w := Column().Fill()
		w.Children(func() {
			List([]string{"a", "b"}, func(s string) string { return s }, func(r ListRow[string]) {
				Text(r.Item())
			}).Fill()
		})
		w.ensureInter().innerList = w.children[0]
	}, 300, 200)
	defer tt.Engine().Close()
	tt.Scene()
	w := tt.Engine().root.children[0]
	w.RowHeight(44)
	tt.Pump()
	if got := w.inter.innerList.listData().rowHeightValue(); got != 44 {
		t.Fatalf("forwarded RowHeight = %v, want 44", got)
	}
}
