package ui

import (
	"math"
	"testing"
	"time"
)

func tooltipPanels(e *Engine) []*Node {
	if e.overlayLayer == nil {
		return nil
	}
	return e.overlayLayer.children
}

func TestTooltipHoverDelayPositionAndLeave(t *testing.T) {
	hoverEvents := []bool{}
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Row().Key("anchor").Width(140).Height(40).MarginLTRB(120, 130, 0, 0).
				OnHover(func(in bool) { hoverEvents = append(hoverEvents, in) }).
				Tooltip("Helpful hint").
				Children(func() {
					Text("Inside")
				})
		})
	}, 420, 300)
	defer tt.Engine().Close()
	tt.SetClock(time.Unix(1000, 0))

	anchor := tt.FindKey("anchor")
	b := anchor.Bounds()
	tt.Move(b.X+20, b.Y+20)
	tt.Advance(499 * time.Millisecond)
	if tt.HasText("Helpful hint") {
		t.Fatal("tooltip shown before 500ms default delay")
	}
	// Moving inside the anchor's own subtree must not reset the pending timer.
	tt.Move(b.X+b.W-15, b.Y+20)
	tt.Advance(1 * time.Millisecond)
	if !tt.HasText("Helpful hint") {
		t.Fatalf("tooltip not shown at 500ms; texts=%v", tt.Texts())
	}
	panels := tooltipPanels(tt.Engine())
	if len(panels) != 1 {
		t.Fatalf("expected 1 overlay panel, got %d", len(panels))
	}
	pb := panels[0].Bounds()
	if pb.Y+pb.H > b.Y {
		t.Fatalf("tooltip should be above anchor: panel=%+v anchor=%+v", pb, b)
	}
	centerDelta := math.Abs((pb.X + pb.W/2) - (b.X + b.W/2))
	if centerDelta > 2 {
		t.Fatalf("tooltip not horizontally centered: panel center=%v anchor center=%v", pb.X+pb.W/2, b.X+b.W/2)
	}

	tt.Move(5, 5)
	if tt.HasText("Helpful hint") || len(tooltipPanels(tt.Engine())) != 0 {
		t.Fatalf("tooltip did not hide immediately on leave: texts=%v panels=%d", tt.Texts(), len(tooltipPanels(tt.Engine())))
	}
	tt.Advance(time.Second)
	if tt.HasText("Helpful hint") {
		t.Fatal("tooltip reappeared after leave")
	}
	if len(hoverEvents) < 2 || hoverEvents[0] != true || hoverEvents[len(hoverEvents)-1] != false {
		t.Fatalf("original OnHover callback not preserved: %v", hoverEvents)
	}
}

func TestTooltipCustomDelayAndOnlyOneBubble(t *testing.T) {
	tt := NewTester(func() {
		Column().Fill().Pad(20).Gap(20).Children(func() {
			Button("First").Key("b1").Tooltip("Bubble one")
			Button("Second").Key("b2").TooltipDelay(100 * time.Millisecond).Tooltip("Bubble two")
			Button("Third").Key("b3").Tooltip("Bubble three").TooltipDelay(-10 * time.Millisecond)
		})
	}, 400, 300)
	defer tt.Engine().Close()
	tt.SetClock(time.Unix(2000, 0))

	r1 := tt.FindKey("b1").Bounds()
	tt.Move(r1.X+5, r1.Y+5)
	tt.Advance(499 * time.Millisecond)
	if tt.HasText("Bubble one") {
		t.Fatal("default delay should still be 500ms")
	}
	tt.Advance(time.Millisecond)
	if !tt.HasText("Bubble one") {
		t.Fatal("default 500ms tooltip did not appear")
	}

	r2 := tt.FindKey("b2").Bounds()
	tt.Move(r2.X+5, r2.Y+5)
	tt.Advance(99 * time.Millisecond)
	if tt.HasText("Bubble two") {
		t.Fatal("custom 100ms tooltip appeared early")
	}
	tt.Advance(time.Millisecond)
	if !tt.HasText("Bubble two") {
		t.Fatal("custom 100ms tooltip did not appear")
	}

	r3 := tt.FindKey("b3").Bounds()
	tt.Move(r3.X+5, r3.Y+5)
	tt.Advance(time.Millisecond)
	if !tt.HasText("Bubble three") {
		t.Fatal("negative clamped-to-zero tooltip delay did not show promptly")
	}
}

func TestTooltipPressCancelAndReenter(t *testing.T) {
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Button("PressMe").Key("p").Width(120).Height(36).MarginLTRB(60, 120, 0, 0).Tooltip("TipPress")
		})
	}, 360, 300)
	defer tt.Engine().Close()
	tt.SetClock(time.Unix(3000, 0))

	b := tt.FindKey("p").Bounds()
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	// Early leave before delay expires never shows.
	tt.Move(cx, cy)
	tt.Advance(200 * time.Millisecond)
	tt.Move(5, 5)
	tt.Advance(time.Second)
	if tt.HasText("TipPress") {
		t.Fatal("tooltip appeared after leaving during delay")
	}

	// Press before delay expires cancels the pending show; release does not restart it.
	tt.Move(cx, cy)
	tt.Advance(100 * time.Millisecond)
	eng := tt.Engine()
	eng.HandleMouseDown(cx, cy, 0)
	eng.HandleMouseUp(cx, cy, 0)
	tt.Advance(time.Second)
	if tt.HasText("TipPress") {
		t.Fatal("tooltip appeared after mouse press cancelled pending timer")
	}

	// Leaving and re-entering schedules a fresh show.
	tt.Move(5, 5)
	tt.Move(cx, cy)
	tt.Advance(500 * time.Millisecond)
	if !tt.HasText("TipPress") {
		t.Fatal("tooltip did not appear after re-entering anchor")
	}
	// Pressing while visible closes the bubble.
	eng.HandleMouseDown(cx, cy, 0)
	eng.HandleMouseUp(cx, cy, 0)
	if tt.HasText("TipPress") {
		t.Fatal("visible tooltip not dismissed on mouse down")
	}
}

func TestTooltipSingleBubbleAcrossAnchors(t *testing.T) {
	tt := NewTester(func() {
		Column().Fill().Pad(20).Gap(20).Children(func() {
			Button("A").Key("a").Tooltip("Bubble A")
			Button("B").Key("b").Tooltip("Bubble B").TooltipDelay(80 * time.Millisecond)
		})
	}, 400, 300)
	defer tt.Engine().Close()
	tt.SetClock(time.Unix(2500, 0))

	ra := tt.FindKey("a").Bounds()
	rb := tt.FindKey("b").Bounds()
	tt.Move(ra.X+10, ra.Y+10)
	tt.Advance(500 * time.Millisecond)
	if !tt.HasText("Bubble A") {
		t.Fatal("Bubble A expected")
	}
	tt.Move(rb.X+10, rb.Y+10)
	tt.Advance(79 * time.Millisecond)
	if tt.HasText("Bubble B") || tt.HasText("Bubble A") {
		t.Fatalf("unexpected bubble before custom delay: %v", tt.Texts())
	}
	tt.Advance(1 * time.Millisecond)
	if !tt.HasText("Bubble B") || tt.HasText("Bubble A") {
		t.Fatalf("expected only Bubble B, got %v", tt.Texts())
	}
	if n := len(tooltipPanels(tt.Engine())); n != 1 {
		t.Fatalf("expected exactly 1 tooltip panel, got %d", n)
	}
}

func TestTooltipPassthroughFlipAndHorizontalClamp(t *testing.T) {
	clicked := 0
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Button("TopAnchor").Key("top").Width(110).Height(28).MarginLTRB(40, 8, 0, 0).
				Tooltip("A very long tooltip caption that needs clamping within the narrow window bounds")
			Button("UnderButton").Key("under").Width(150).Height(60).MarginLTRB(30, 6, 0, 0).
				OnClick(func() { clicked++ })
			Button("RightAnchor").Key("right").Width(60).Height(30).MarginLTRB(320, 60, 0, 0).
				Tooltip("Right edge tooltip bubble text that is quite wide")
		})
	}, 400, 300)
	defer tt.Engine().Close()
	tt.SetClock(time.Unix(4000, 0))
	eng := tt.Engine()

	rt := tt.FindKey("top").Bounds()
	tt.Move(rt.X+rt.W/2, rt.Y+rt.H/2)
	tt.Advance(500 * time.Millisecond)
	panels := tooltipPanels(eng)
	if len(panels) != 1 {
		t.Fatal("expected visible tooltip on top anchor")
	}
	pb := panels[0].Bounds()
	if pb.Y < rt.Y+rt.H {
		t.Fatalf("expected tooltip to flip below top anchor: panel=%+v anchor=%+v", pb, rt)
	}
	ru := tt.FindKey("under").Bounds()
	// Click a point covered by the tooltip bubble but inside UnderButton.
	cx := ru.X + 30
	cy := math.Max(pb.Y+2, ru.Y+5)
	if cy > pb.Y+pb.H || cy > ru.Y+ru.H {
		cx, cy = ru.X+ru.W/2, pb.Y+pb.H/2
	}
	tt.Click(cx, cy)
	if clicked != 1 {
		t.Fatalf("passthrough bubble intercepted click: clicked=%d (point %.0f,%.0f panel=%+v)", clicked, cx, cy, pb)
	}

	rr := tt.FindKey("right").Bounds()
	tt.Move(rr.X+rr.W/2, rr.Y+rr.H/2)
	tt.Advance(500 * time.Millisecond)
	panels = tooltipPanels(eng)
	if len(panels) != 1 {
		t.Fatal("expected visible tooltip on right anchor")
	}
	rb := panels[0].Bounds()
	if rb.X < 0 || rb.X+rb.W > 400 || rb.X < 8 {
		t.Fatalf("right-edge tooltip out of horizontal bounds: %+v", rb)
	}
}

func TestTooltipDisabledEmptyShowEscapeFocusLossAndTheme(t *testing.T) {
	show := NewSignal(true)
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Button("Dis").Key("dis").Disabled(true).Width(90).Height(30).MarginLTRB(0, 60, 0, 0).Tooltip("DisTip")
			Button("Empty").Key("empty").Width(90).Height(30).Tooltip("")
			Show(show, func() {
				Button("Branch").Key("branch").Width(120).Height(34).MarginLTRB(0, 40, 0, 0).Tooltip("BranchTip")
			})
		})
	}, 400, 320)
	defer tt.Engine().Close()
	tt.SetClock(time.Unix(5000, 0))
	eng := tt.Engine()

	rd := tt.FindKey("dis").Bounds()
	tt.Move(rd.X+10, rd.Y+10)
	tt.Advance(time.Second)
	if tt.HasText("DisTip") {
		t.Fatal("disabled node showed tooltip")
	}
	re := tt.FindKey("empty").Bounds()
	tt.Move(re.X+10, re.Y+10)
	tt.Advance(time.Second)
	if len(tooltipPanels(eng)) != 0 {
		t.Fatal("empty tooltip text created overlay")
	}

	// Pending timer on a node disabled mid-hover is cancelled.
	rdis := tt.FindKey("branch")
	rb := rdis.Bounds()
	tt.Move(rb.X+10, rb.Y+10)
	tt.Advance(500 * time.Millisecond)
	if !tt.HasText("BranchTip") {
		t.Fatal("branch tooltip not shown")
	}
	tt.Press("Escape")
	if tt.HasText("BranchTip") || len(tooltipPanels(eng)) != 0 {
		t.Fatalf("Escape did not dismiss tooltip: panels=%d", len(tooltipPanels(eng)))
	}

	tt.Move(5, 5)
	tt.Move(rb.X+10, rb.Y+10)
	tt.Advance(500 * time.Millisecond)
	if !tt.HasText("BranchTip") {
		t.Fatal("branch tooltip not shown second time")
	}
	eng.HandleFocusLoss()
	if tt.HasText("BranchTip") || len(tooltipPanels(eng)) != 0 {
		t.Fatal("focus loss did not dismiss tooltip")
	}

	// Pending timer cancelled on focus loss via hover chain reset.
	tt.Move(5, 5)
	tt.Move(rb.X+10, rb.Y+10)
	tt.Advance(200 * time.Millisecond)
	eng.HandleFocusLoss()
	tt.Advance(time.Second)
	if tt.HasText("BranchTip") {
		t.Fatal("tooltip appeared after focus loss cancelled pending timer")
	}

	// Disabling mid-pending-timer cancels the pending bubble.
	tt.Move(rb.X+10, rb.Y+10)
	tt.Advance(100 * time.Millisecond)
	rdis.Disabled(true)
	tt.Advance(time.Second)
	if tt.HasText("BranchTip") {
		t.Fatal("tooltip appeared after anchor became disabled mid-hover")
	}
	rdis.Disabled(false)
	tt.Move(5, 5)
	// Show branch removal removes visible bubble and leaves no overlay nodes.
	tt.Move(rb.X+10, rb.Y+10)
	tt.Advance(500 * time.Millisecond)
	if !tt.HasText("BranchTip") {
		t.Fatal("branch tooltip not shown third time")
	}
	show.Set(false)
	if len(tooltipPanels(eng)) != 0 || tt.HasText("BranchTip") {
		t.Fatalf("Show removal left overlay: panels=%d texts=%v", len(tooltipPanels(eng)), tt.Texts())
	}
}

func TestTooltipFontSizeFollowsTheme(t *testing.T) {
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Button("ThemeBtn").Key("tb").Width(120).Height(36).MarginLTRB(0, 100, 0, 0).Tooltip("FontTip")
		})
	}, 400, 300)
	defer tt.Engine().Close()
	tt.SetClock(time.Unix(6000, 0))
	eng := tt.Engine()

	th := DefaultTheme
	th.Metrics.FontSizeCaption = 18
	eng.SetTheme(th)
	b := tt.FindKey("tb").Bounds()
	tt.Move(b.X+10, b.Y+10)
	tt.Advance(500 * time.Millisecond)
	found := false
	for _, op := range tt.Scene().Ops {
		if op.Kind == OpText && op.Text == "FontTip" {
			found = true
			if op.FontSize != 18 {
				t.Fatalf("expected caption font 18, got %v", op.FontSize)
			}
		}
	}
	if !found {
		t.Fatal("FontTip OpText missing from scene")
	}
	th.Metrics.FontSizeCaption = 21
	eng.SetTheme(th)
	found = false
	for _, op := range tt.Scene().Ops {
		if op.Kind == OpText && op.Text == "FontTip" {
			found = true
			if op.FontSize != 21 {
				t.Fatalf("expected updated caption font 21, got %v", op.FontSize)
			}
		}
	}
	if !found {
		t.Fatal("FontTip OpText missing after SetTheme")
	}
}
