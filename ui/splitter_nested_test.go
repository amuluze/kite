package ui

import (
	"math"
	"testing"
)

func TestNestedSplitterResizablePanes(t *testing.T) {
	outerRatio := NewSignal(0.4)
	innerRatio := NewSignal(0.5)
	var outer, inner, top, bottom, right, outerDiv, innerDiv *Node
	tt := NewTester(func() {
		Column().Children(func() {
			top = Box().Key("nested-top")
			bottom = Box().Key("nested-bottom")
			inner = Splitter(Vertical, top, bottom, innerRatio).MinPane(30, 30)
			right = Box().Key("nested-right")
			outer = Splitter(Horizontal, inner, right, outerRatio).Width(609).Height(209).MinPane(100, 120)
			outerDiv = outer.children[len(outer.children)-1]
			innerDiv = inner.children[len(inner.children)-1]
		})
	}, 640, 240)
	defer tt.Engine().Close()

	outerDiv.RequestFocus()
	if !outerDiv.IsFocused() {
		t.Fatal("outer divider did not take focus")
	}
	tt.Press("Right")
	if math.Abs(outerRatio.Peek()-0.42) > 1e-9 {
		t.Fatalf("outer Right ratio = %v, want 0.42", outerRatio.Peek())
	}
	if got := inner.Bounds(); math.Abs(got.W-252) > 1e-6 || got.H != 209 {
		t.Fatalf("nested pane width after outer Right = %+v, want W=252 H=209", got)
	}

	innerDiv.RequestFocus()
	if !innerDiv.IsFocused() {
		t.Fatal("inner divider did not take focus")
	}
	tt.Press("Down")
	if math.Abs(innerRatio.Peek()-0.52) > 1e-9 {
		t.Fatalf("inner Down ratio = %v, want 0.52", innerRatio.Peek())
	}
	if got := top.Bounds(); math.Abs(got.H-104) > 1e-6 || math.Abs(got.W-252) > 1e-6 {
		t.Fatalf("nested top bounds after inner Down = %+v, want H=104 W=252", got)
	}
	if got := bottom.Bounds(); math.Abs(got.H-96) > 1e-6 {
		t.Fatalf("nested bottom bounds after inner Down = %+v, want H=96", got)
	}

	// Dragging the inner divider far past the end must clamp to the minimum
	// second-pane height without disturbing the outer ratio.
	outerBefore := outerRatio.Peek()
	ib := innerDiv.Bounds()
	tt.Drag(ib.X+4, ib.Y+4, ib.X+4, ib.Y+205)
	if maxRatio := (209.0 - 9 - 30) / (209.0 - 9); innerRatio.Peek() > maxRatio+1e-9 {
		t.Fatalf("inner drag ratio = %v, want <= %v", innerRatio.Peek(), maxRatio)
	}
	if bottom.Bounds().H < 30 {
		t.Fatalf("inner minimum pane violated: bottom H=%v", bottom.Bounds().H)
	}
	if outerRatio.Peek() != outerBefore {
		t.Fatalf("inner drag changed outer ratio: %v -> %v", outerBefore, outerRatio.Peek())
	}

	// Disabled inner splitter ignores keyboard and drag; outer remains usable.
	before := innerRatio.Peek()
	inner.Disabled(true)
	innerDiv.RequestFocus()
	tt.Press("Up")
	ib = innerDiv.Bounds()
	tt.Drag(ib.X+4, ib.Y+4, ib.X+4, ib.Y+2)
	if innerRatio.Peek() != before {
		t.Fatalf("disabled inner splitter changed ratio: %v -> %v", before, innerRatio.Peek())
	}
	if math.Abs(top.Bounds().W-252) > 1e-6 || math.Abs(right.Bounds().X-261) > 1e-6 {
		t.Fatalf("nested layout metadata broke: top=%+v right=%+v", top.Bounds(), right.Bounds())
	}
}
