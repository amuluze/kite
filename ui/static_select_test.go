package ui

import (
	"testing"
)

type memClipboard struct{ text string }

func (m *memClipboard) ReadText() string   { return m.text }
func (m *memClipboard) WriteText(s string) { m.text = s }

func roSelRange(n *Node) (int, int) {
	t := len([]rune(n.text))
	return n.staticSelBounds(t)
}

func TestSelectableTextDragWordTripleAndClipboard(t *testing.T) {
	cb := &memClipboard{}
	tt := NewTester(func() {
		Text("alpha beta gamma").Key("t").Selectable().Width(300).Height(30).Pad(0)
	}, 340, 80)
	tn := tt.FindKey("t")
	eng := tt.Engine()
	eng.SetClipboard(cb)
	tt.Scene()

	// Compute x offset of rune index in single line Text using measure widths.
	xOf := func(idx int) float64 {
		r := []rune(tn.text)
		prefix := string(r[:idx])
		return tn.contentRect().X + eng.measureText(prefix, tn.st.FontSize, tn.st.FontWeight).Width + 0.1
	}
	yMid := tn.contentRect().Y + tn.contentRect().H/2

	// Drag from start of "beta" (index 6) to end of "beta" (index 10).
	eng.HandleMouseDown(xOf(6), yMid, 0)
	eng.HandleMouseMove(xOf(10), yMid)
	eng.HandleMouseUp(xOf(10), yMid, 0)
	a, b := roSelRange(tn)
	if a != 6 || b != 10 {
		t.Fatalf("drag selection = [%d,%d], want [6,10]", a, b)
	}
	if tn.text != "alpha beta gamma" {
		t.Fatal("static selection modified source text")
	}
	// Scene has selection highlight rect (Accent 25%) before glyph text Op.
	selCol := tn.resolvedTheme().Accent.WithAlpha(0.25)
	rectIdx, textIdx := -1, -1
	for i, op := range tt.Scene().Ops {
		if op.Kind == OpRect && op.Color == selCol && rectIdx < 0 {
			rectIdx = i
		}
		if op.Kind == OpText && op.Text == tn.text {
			textIdx = i
		}
	}
	if rectIdx < 0 || textIdx < 0 || rectIdx > textIdx {
		t.Fatalf("selection highlight rect placement invalid: rectIdx=%d textIdx=%d", rectIdx, textIdx)
	}

	// Cmd+C copies selection.
	tt.PressWithMods("c", ModCmd)
	if cb.text != "beta" {
		t.Fatalf("Cmd+C clipboard = %q, want %q", cb.text, "beta")
	}

	// Double-click selects word at index 7 -> "beta" (or "gamma" at index 12).
	wx := xOf(12) + 2
	eng.HandleMouseDownCount(wx, yMid, 0, 2)
	eng.HandleMouseUp(wx, yMid, 0)
	a, b = roSelRange(tn)
	if a != 11 || b != 16 {
		t.Fatalf("double-click word = [%d,%d] (%q), want [11,16] gamma", a, b, string([]rune(tn.text)[a:b]))
	}
	tt.PressWithMods("c", ModCmd)
	if cb.text != "gamma" {
		t.Fatalf("double-click copy = %q, want gamma", cb.text)
	}

	// Triple-click selects entire string.
	eng.HandleMouseDownCount(xOf(3), yMid, 0, 3)
	eng.HandleMouseUp(xOf(3), yMid, 0)
	a, b = roSelRange(tn)
	if a != 0 || b != len([]rune(tn.text)) {
		t.Fatalf("triple-click selection = [%d,%d], want full [0,%d]", a, b, len([]rune(tn.text)))
	}

	// Cmd+A selects all and Cut never deletes nor writes clipboard.
	cb.text = "unchanged"
	tt.PressWithMods("x", ModCmd)
	if tn.text != "alpha beta gamma" || cb.text != "unchanged" {
		t.Fatal("read-only static text must ignore Cut")
	}
	tt.PressWithMods("a", ModCmd)
	a, b = roSelRange(tn)
	if a != 0 || b != 16 {
		t.Fatalf("Cmd+A = [%d,%d], want [0,16]", a, b)
	}
	tt.PressWithMods("p", ModCmd) // paste ignored
	tt.Type("Z")
	if tn.text != "alpha beta gamma" {
		t.Fatal("typing on static text must not modify it")
	}

	// CursorKindAt is IBeam over selectable text.
	if got := eng.CursorKindAt(xOf(5), yMid); got != CursorIBeam {
		t.Fatalf("cursor over selectable Text = %v, want IBeam", got)
	}
}

func TestSelectableWrapCrossLineCopyAndKeyboardNavigation(t *testing.T) {
	text := "one two three four five six"
	cb := &memClipboard{}
	tt := NewTester(func() {
		Column().Pad(10).Children(func() {
			Wrap(text).Key("w").Selectable().Width(90).Pad(0).FontSize(14)
			Button("B1").Key("b1")
			Button("B2").Key("b2")
		})
	}, 200, 200)
	wn := tt.FindKey("w")
	eng := tt.Engine()
	eng.SetClipboard(cb)
	tt.Scene()

	infos := eng.staticLineInfos(wn)
	if len(infos) < 2 {
		t.Fatalf("expected Wrap to wrap into >=2 lines at width 90, got %d", len(infos))
	}
	// Drag from start of first line to middle of second line.
	x1 := infos[0].x + 1
	y1 := infos[0].baseline - 2
	x2 := infos[1].x + infos[1].w/2
	y2 := infos[1].baseline - 2
	eng.HandleMouseDown(x1, y1, 0)
	eng.HandleMouseMove(x2, y2)
	eng.HandleMouseUp(x2, y2, 0)
	a, b := roSelRange(wn)
	if b <= a {
		t.Fatalf("cross-line drag produced empty selection [%d,%d]", a, b)
	}
	tt.PressWithMods("c", ModCmd)
	got := cb.text
	if len([]rune(got)) != b-a || string([]rune(text)[a:b]) != got {
		t.Fatalf("cross-line copy = %q, want %q", got, string([]rune(text)[a:b]))
	}

	// Shift+Right and non-Shift arrow collapse work via keyboard focus on static node.
	eng.setFocused(wn)
	wn.clearStaticSelection()
	tt.Press("End") // moves selection caret/focus to end -> [total,total]
	_, fb := roSelRange(wn)
	total := len([]rune(text))
	if fb != total {
		t.Fatalf("End on collapsed caret = %v, want %d", fb, total)
	}
	tt.PressWithMods("Left", ModShift) // Shift+Left from end -> selects last char
	a, b = roSelRange(wn)
	if a != total-1 || b != total {
		t.Fatalf("Shift+Left = [%d,%d], want [%d,%d]", a, b, total-1, total)
	}

	// Tab skips selectable static text in focus chain (goes between buttons).
	tt.Press("Tab")
	if tt.FocusedKey() == "w" {
		t.Fatal("selectable static Wrap must not join Tab focus chain")
	}
}

func TestSelectableOptOutAndDisabledAndClickThrough(t *testing.T) {
	cb := &memClipboard{}
	parentClicks := 0
	tt := NewTester(func() {
		Column().OnClick(func() { parentClicks++ }).Children(func() {
			Text("plain label").Key("p").Width(150)
			Text("opt selectable").Key("s").Selectable(true).Width(150)
		}).Pad(10)
	}, 240, 120)
	eng := tt.Engine()
	eng.SetClipboard(cb)
	tt.Scene()

	// Non-selectable Text inside clickable parent: clicking bubbles to parent OnClick.
	p := tt.FindKey("p")
	pb := p.Bounds()
	tt.Click(pb.X+pb.W/2, pb.Y+pb.H/2)
	if parentClicks != 1 {
		t.Fatalf("clicking non-selectable Text should reach parent OnClick, got %d", parentClicks)
	}
	if eng.CursorKindAt(pb.X+10, pb.Y+pb.H/2) != CursorArrow {
		t.Fatal("non-selectable Text should use Arrow cursor")
	}

	// Toggle Selectable on then off clears selection and focus.
	s := tt.FindKey("s")
	sb := s.Bounds()
	s.Selectable(false)
	tt.Click(sb.X+5, sb.Y+sb.H/2)
	s.Selectable(true)
	eng.HandleMouseDownCount(sb.X+20, sb.Y+sb.H/2, 0, 2)
	eng.HandleMouseUp(sb.X+20, sb.Y+sb.H/2, 0)
	s.Selectable(false)
	a, b := roSelRange(s)
	if a != b || tt.FocusedKey() == "s" {
		t.Fatalf("Selectable(false) should clear selection and focus: range=[%d,%d] focused=%q", a, b, tt.FocusedKey())
	}

	// Disabled selectable Text ignores selection and keyboard copy.
	s.Selectable(true).Disabled(true)
	s.roSelA, s.roSelB = 0, 3
	cb.text = "keep"
	eng.setFocused(s)
	tt.PressWithMods("c", ModCmd)
	// Disabled node: HandleKey checks effectiveDisabled at top -> ignores Cmd+C -> keep stays.
	if cb.text != "keep" {
		t.Fatal("disabled selectable Text should not write clipboard")
	}
	s.Disabled(false)
}
