package ui

import "testing"

func TestCursorKindAtTextLinksAndDisabled(t *testing.T) {
	tt := NewTester(func() {
		Column().Pad(10).Gap(10).Children(func() {
			TextInput(NewSignal("hello")).Key("in").Width(180)
			TextArea(NewSignal("multi\nline")).Key("area").Width(180).Height(60)
			TextInput(NewSignal("ro")).Key("ro").Disabled(true).Width(180)
			RichText(
				Span{Text: "See "},
				LinkSpan("docs", func() {}),
			).Key("links").Width(200).Pad(0)
			Button("Go").Key("btn")
		})
	}, 300, 320)

	center := func(k string) (float64, float64) {
		b := tt.FindKey(k).Bounds()
		return b.X + b.W/2, b.Y + b.H/2
	}
	eng := tt.Engine()
	tt.Scene()

	x, y := center("in")
	if got := eng.CursorKindAt(x, y); got != CursorIBeam {
		t.Fatalf("over TextInput = %v, want CursorIBeam", got)
	}
	x, y = center("area")
	if got := eng.CursorKindAt(x, y); got != CursorIBeam {
		t.Fatalf("over TextArea = %v, want CursorIBeam", got)
	}
	// Disabled TextInput is skipped by hitTest -> Arrow.
	x, y = center("ro")
	if got := eng.CursorKindAt(x, y); got != CursorArrow {
		t.Fatalf("over disabled TextInput = %v, want CursorArrow", got)
	}
	// Button shows standard arrow (macOS convention), not hand.
	x, y = center("btn")
	if got := eng.CursorKindAt(x, y); got != CursorArrow {
		t.Fatalf("over Button = %v, want CursorArrow", got)
	}
	// Blank area outside controls -> Arrow.
	if got := eng.CursorKindAt(290, 5); got != CursorArrow {
		t.Fatalf("over blank area = %v, want CursorArrow", got)
	}

	// Link span in RichText -> PointingHand; non-link text span -> Arrow.
	rt := tt.FindKey("links")
	lr := linkRectForSpan(eng, rt, 1)
	if got := eng.CursorKindAt(lr.X+lr.W/2, lr.Y+lr.H/2); got != CursorPointingHand {
		t.Fatalf("over RichText link = %v, want CursorPointingHand", got)
	}
	l0 := linkRectForSpan(eng, rt, 0)
	if got := eng.CursorKindAt(l0.X+l0.W/2, l0.Y+l0.H/2); got != CursorArrow {
		t.Fatalf("over RichText non-link span = %v, want CursorArrow", got)
	}
}

func TestCursorKindAtDuringTextDragOutsideInput(t *testing.T) {
	tt := NewTester(func() {
		TextInput(NewSignal("abcdef")).Key("in").Width(120)
	}, 300, 100)
	in := tt.FindKey("in")
	b := in.Bounds()
	eng := tt.Engine()
	// Start selecting inside TextInput then drag outside onto blank area: I-beam persists.
	eng.HandleMouseDown(b.X+10, b.Y+b.H/2, 0)
	outX, outY := b.X+b.W+80, b.Y+b.H/2
	if got := eng.CursorKindAt(outX, outY); got != CursorIBeam {
		t.Fatalf("during active text drag outside input = %v, want CursorIBeam", got)
	}
	eng.HandleMouseUp(outX, outY, 0)
	if got := eng.CursorKindAt(outX, outY); got != CursorArrow {
		t.Fatalf("after mouse up outside input = %v, want CursorArrow", got)
	}
}
