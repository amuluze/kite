package ui

import (
	"math"
	"testing"
)

func TestTextInputDoubleAndTripleClick(t *testing.T) {
	text := NewSignal("alpha beta gamma")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextInput(text).Key("in").Width(280).Height(40)
		})
	}, 320, 80)
	clip := &memoryClipboard{}
	tt.Engine().SetClipboard(clip)
	in := tt.FindKey("in")
	cr := in.contentRect()
	w := func(s string) float64 {
		return tt.e.measureText(s, in.st.FontSize, in.st.FontWeight).Width
	}
	y := cr.Y + cr.H/2

	// Clicking near the boundary after "alpha" biases to the word, not space.
	xBoundary := cr.X + w("alpha") + w(" ")*0.4
	tt.ClickCount(xBoundary, y, 2)
	tt.PressWithMods("c", ModCmd)
	if clip.text != "alpha" {
		t.Fatalf("double-click near right word edge copied %q, want alpha", clip.text)
	}

	xBeta := cr.X + w("alpha ") + w("beta")*0.5
	tt.ClickCount(xBeta, y, 2)
	tt.PressWithMods("c", ModCmd)
	if clip.text != "beta" {
		t.Fatalf("double-click copied %q, want beta", clip.text)
	}
	tt.Type("BETA")
	if got := text.Peek(); got != "alpha BETA gamma" {
		t.Fatalf("typing over double-click word = %q, want %q", got, "alpha BETA gamma")
	}

	xMidBeta := cr.X + w("alpha ") + w("BETA")*0.5
	tt.ClickCount(xMidBeta, y, 3)
	tt.PressWithMods("c", ModCmd)
	if clip.text != "alpha BETA gamma" {
		t.Fatalf("triple-click copied %q, want full line", clip.text)
	}
	// Counts above 3 continue to select the line.
	tt.ClickCount(xMidBeta, y, 4)
	tt.PressWithMods("c", ModCmd)
	if clip.text != "alpha BETA gamma" {
		t.Fatalf("4-click copied %q, want full line", clip.text)
	}
}

func TestTextAreaGranularWordAndLineDrag(t *testing.T) {
	text := NewSignal("one two\nthree four\nlast line")
	tt := NewTester(func() {
		Column().Fill().Pad(12).Children(func() {
			TextArea(text).Key("area").Width(260).Height(100)
		})
	}, 300, 140)
	clip := &memoryClipboard{}
	tt.Engine().SetClipboard(clip)
	area := tt.FindKey("area")
	cr := area.contentRect()
	m := tt.e.measureText("x", area.st.FontSize, area.st.FontWeight)
	lineH := math.Ceil(m.Ascent + m.Descent)
	w := func(s string) float64 {
		return tt.e.measureText(s, area.st.FontSize, area.st.FontWeight).Width
	}

	xThree := cr.X + w("three")*0.4
	yLine1 := cr.Y + lineH*1.5
	tt.ClickCount(xThree, yLine1, 2)
	tt.PressWithMods("c", ModCmd)
	if clip.text != "three" {
		t.Fatalf("area double-click copied %q, want three", clip.text)
	}
	tt.ClickCount(xThree, yLine1, 3)
	tt.PressWithMods("c", ModCmd)
	if clip.text != "three four\n" {
		t.Fatalf("area triple-click copied %q, want %q", clip.text, "three four\n")
	}

	// Dragging from a double-click extends whole words in both directions.
	xTwo := cr.X + w("one ") + w("two")*0.5
	yLine0 := cr.Y + lineH*0.5
	xFour := cr.X + w("three ") + w("four")*0.5
	tt.e.HandleMouseDownCount(xTwo, yLine0, 0, 2)
	tt.e.HandleMouseMove(xFour, yLine1)
	tt.e.HandleMouseUp(xFour, yLine1, 0)
	tt.Scene()
	tt.PressWithMods("c", ModCmd)
	if clip.text != "two\nthree four" {
		t.Fatalf("forward word drag copied %q, want %q", clip.text, "two\nthree four")
	}

	xOne := cr.X + w("one")*0.5
	tt.e.HandleMouseDownCount(xFour, yLine1, 0, 2)
	tt.e.HandleMouseMove(xOne, yLine0)
	tt.e.HandleMouseUp(xOne, yLine0, 0)
	tt.Scene()
	tt.PressWithMods("c", ModCmd)
	if clip.text != "one two\nthree four" {
		t.Fatalf("reverse word drag copied %q, want %q", clip.text, "one two\nthree four")
	}

	// Line-mode drag extends whole lines including their line breaks.
	yLine2 := cr.Y + lineH*2.5
	tt.e.HandleMouseDownCount(xThree, yLine1, 0, 3)
	tt.e.HandleMouseMove(cr.X+w("last")*0.5, yLine2)
	tt.e.HandleMouseUp(cr.X+w("last")*0.5, yLine2, 0)
	tt.Scene()
	tt.PressWithMods("c", ModCmd)
	if clip.text != "three four\nlast line" {
		t.Fatalf("line-mode drag copied %q, want %q", clip.text, "three four\nlast line")
	}
	if tt.e.textSelMode != 0 {
		t.Fatalf("selection drag mode not reset after mouse up: %d", tt.e.textSelMode)
	}
}
