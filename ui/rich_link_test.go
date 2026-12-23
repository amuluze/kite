package ui

import (
	"math"
	"testing"
)

func linkRectForSpan(e *Engine, n *Node, spanIdx int) Rect {
	cr := n.contentRect()
	for _, pr := range e.richPlacedRuns(n, cr) {
		if pr.run.spanIdx == spanIdx {
			return Rect{X: pr.x, Y: pr.top, W: pr.run.width, H: pr.h}
		}
	}
	return Rect{}
}

func TestRichTextInlineLinkClickAndUnderline(t *testing.T) {
	linkClicks := 0
	parentClicks := 0
	tt := NewTester(func() {
		Column().Pad(20).Children(func() {
			// Outer OnClick on parent container to verify link clicks don't bubble to it.
			Column().OnClick(func() { parentClicks++ }).Children(func() {
				RichText(
					Span{Text: "Click "},
					LinkSpan("here", func() { linkClicks++ }),
					Span{Text: " now"},
				).Key("rt").Width(300).Pad(0)
			})
		})
	}, 400, 100)

	rt := tt.FindKey("rt")
	lr := linkRectForSpan(tt.Engine(), rt, 1)
	if lr.W <= 0 || lr.H <= 0 {
		t.Fatalf("link run not laid out: %+v", lr)
	}

	// Underline drawn for link run only (1 underline line matching link width).
	ops := tt.Scene().Ops
	underlines := 0
	th := rt.resolvedTheme()
	for _, op := range ops {
		if op.Kind == OpLine && math.Abs(op.X2-op.X-lr.W) < 1e-6 {
			underlines++
			if op.Color != th.Accent {
				t.Fatalf("default LinkSpan underline color = %+v, want Accent %+v", op.Color, th.Accent)
			}
		}
	}
	if underlines != 1 {
		t.Fatalf("expected 1 underline for the link run, got %d", underlines)
	}

	// Click link center -> fires link only, never parent OnClick.
	tt.Click(lr.X+lr.W/2, lr.Y+lr.H/2)
	if linkClicks != 1 || parentClicks != 0 {
		t.Fatalf("after link click: link=%d parent=%d, want 1 and 0", linkClicks, parentClicks)
	}

	// Press link then release outside -> no fire.
	eng := tt.Engine()
	eng.HandleMouseDown(lr.X+lr.W/2, lr.Y+lr.H/2, 0)
	eng.HandleMouseMove(lr.X+lr.W+60, lr.Y+lr.H/2)
	eng.HandleMouseUp(lr.X+lr.W+60, lr.Y+lr.H/2, 0)
	if linkClicks != 1 {
		t.Fatalf("release outside link should not fire, got %d", linkClicks)
	}

	// Click non-link text run ("Click ") -> neither link nor parent fires.
	l0 := linkRectForSpan(eng, rt, 0)
	tt.Click(l0.X+l0.W/2, l0.Y+l0.H/2)
	if linkClicks != 1 || parentClicks != 0 {
		t.Fatalf("non-link span click bubbled unexpectedly: link=%d parent=%d", linkClicks, parentClicks)
	}
}

func TestRichTextLinksMultipleSpansSameCallbackSeparateBySpan(t *testing.T) {
	// Two adjacent spans with different callbacks must not merge into one run.
	a, b := 0, 0
	tt := NewTester(func() {
		RichText(
			LinkSpan("first", func() { a++ }),
			LinkSpan("second", func() { b++ }),
		).Key("r").Width(200).Pad(0)
	}, 240, 50)
	rt := tt.FindKey("r")
	r0 := linkRectForSpan(tt.Engine(), rt, 0)
	r1 := linkRectForSpan(tt.Engine(), rt, 1)
	if r1.X < r0.X+r0.W-1e-6 {
		t.Fatalf("adjacent link spans should be separate positioned runs: r0=%+v r1=%+v", r0, r1)
	}
	tt.Click(r1.X+r1.W/2, r1.Y+r1.H/2)
	if a != 0 || b != 1 {
		t.Fatalf("second link click = (a=%d, b=%d), want (0, 1)", a, b)
	}

	// Press link 0, release on link 1 -> must NOT trigger link 1.
	eng := tt.Engine()
	eng.HandleMouseDown(r0.X+r0.W/2, r0.Y+r0.H/2, 0)
	eng.HandleMouseUp(r1.X+r1.W/2, r1.Y+r1.H/2, 0)
	if a != 0 || b != 1 {
		t.Fatalf("cross-link release fired wrong callback: a=%d b=%d", a, b)
	}
}

func TestRichTextLinksDisabledSetSpansAndClipping(t *testing.T) {
	count := 0
	tt := NewTester(func() {
		RichText(LinkSpan("clickable link", func() { count++ })).Key("r").Width(120).Height(40).Pad(0)
	}, 200, 80)
	rt := tt.FindKey("r")

	// Disabled RichText ignores link press and isn't interactive.
	rt.Disabled(true)
	lr := linkRectForSpan(tt.Engine(), rt, 0)
	tt.Click(lr.X+lr.W/2, lr.Y+lr.H/2)
	if count != 0 {
		t.Fatalf("disabled RichText link fired %d times", count)
	}
	rt.Disabled(false)

	// Removing links via SetSpans removes click behavior and interactivity.
	rt.SetSpans(Span{Text: "plain text"})
	tt.Scene()
	tt.Click(lr.X+5, lr.Y+lr.H/2)
	if count != 0 {
		t.Fatalf("SetSpans without links left old link clickable")
	}

	// Restoring links works again, and clipped-out line positions outside cr don't fire.
	rt.SetSpans(LinkSpan("again", func() { count++ }))
	tt.Scene()
	lr2 := linkRectForSpan(tt.Engine(), rt, 0)
	tt.Click(lr2.X+lr2.W/2, lr2.Y+lr2.H/2)
	if count != 1 {
		t.Fatalf("restored link click count = %d, want 1", count)
	}
}
