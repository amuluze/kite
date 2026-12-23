package ui

import (
	"strings"
	"testing"
)

func TestCustomEllipsisOnTextWrapAndRichText(t *testing.T) {
	// Wrap with custom "..." marker
	wrapText := "abcdefghij klmnopqrst uvwxyz 中文测试文本"
	tt := NewTester(func() {
		Column().Children(func() {
			Text("0123456789abcdefghij").Key("t").Width(90).Pad(0).MaxLines(1, true).Ellipsis(">>")
			Wrap(wrapText).Key("w").Width(100).Pad(0).MaxLines(1, true).Ellipsis("...")
			RichText(Span{Text: wrapText}).Key("r").Width(100).Pad(0).MaxLines(1, true).Ellipsis("~~")
		})
	}, 300, 120)
	eng := tt.Engine()
	tt.Scene()

	tn := tt.FindKey("t")
	tops := sceneTextOps(tt.Scene().Ops)
	// Find line for each node by Y / bounds containment.
	findInside := func(n *Node) []string {
		b := n.Bounds()
		var out []string
		for _, op := range tops {
			if op.Y >= b.Y-2 && op.Y <= b.Y+b.H+10 {
				out = append(out, op.Text)
			}
		}
		return out
	}
	tTexts := findInside(tn)
	if len(tTexts) == 0 || !strings.HasSuffix(tTexts[0], ">>") {
		t.Fatalf("Text custom ellipsis lines = %v, want suffix >>", tTexts)
	}
	if mw := eng.measureText(tTexts[0], 14, WeightRegular).Width; mw > tn.contentRect().W+1 {
		t.Fatalf("Text custom ellipsis line width %v exceeds content W %v", mw, tn.contentRect().W)
	}

	wn := tt.FindKey("w")
	// Wrap may place its text Op at Y inside its bounds.
	wLines := eng.wrapLines(wn.text, wn.st.FontSize, wn.st.FontWeight, wn.contentRect().W, wn.maxLines, wn.ellipsis, wn.ellipsisMarker())
	if len(wLines) != 1 || !strings.HasSuffix(wLines[0], "...") || strings.Contains(wLines[0], "…") {
		t.Fatalf("Wrap custom ellipsis = %v, want single line ending in ...", wLines)
	}
	if mw := eng.measureText(wLines[0], wn.st.FontSize, wn.st.FontWeight).Width; mw > wn.contentRect().W+0.5 {
		t.Fatalf("Wrap custom ellipsis width %v exceeds cr.W %v", mw, wn.contentRect().W)
	}

	rn := tt.FindKey("r")
	rLines := eng.richLines(rn, rn.contentRect().W)
	if len(rLines) != 1 || len(rLines[0].runs) == 0 || rLines[0].runs[len(rLines[0].runs)-1].text != "~~" {
		t.Fatalf("RichText custom ellipsis last run = %+v, want ~~", rLines[0].runs)
	}

	// Reset marker with empty string restores default "…".
	wn.Ellipsis("")
	wl2 := eng.wrapLines(wn.text, wn.st.FontSize, wn.st.FontWeight, wn.contentRect().W, wn.maxLines, wn.ellipsis, wn.ellipsisMarker())
	if len(wl2) != 1 || !strings.HasSuffix(wl2[0], "…") {
		t.Fatalf("Ellipsis(\"\") did not reset default marker: %v", wl2)
	}
	// Marker does not alter text when line already fits or maxLines == 0.
	shortW := Wrap("short").Key("sw").Width(200).MaxLines(2, true).Ellipsis("***")
	if got := eng.wrapLines(shortW.text, 14, WeightRegular, 200, 2, true, shortW.ellipsisMarker()); len(got) != 1 || got[0] != "short" {
		t.Fatalf("short line should not get custom marker: %v", got)
	}
}

func TestCustomEllipsisSelectableWrapStillMapsSourceRunes(t *testing.T) {
	txt := "alpha beta gamma delta epsilon zeta"
	cb := &memClipboard{}
	tt := NewTester(func() {
		Wrap(txt).Key("w").Width(110).Pad(0).MaxLines(2, true).Selectable().Ellipsis("...")
	}, 200, 80)
	eng := tt.Engine()
	eng.SetClipboard(cb)
	tt.Scene()
	wn := tt.FindKey("w")

	infos := eng.staticLineInfos(wn)
	if len(infos) != 2 || infos[0].srcStart != 0 {
		t.Fatalf("staticLineInfos with custom ellipsis = %+v", infos)
	}
	// Triple-click selects all text (copy source full string, not truncated display).
	b := wn.Bounds()
	eng.HandleMouseDownCount(b.X+20, b.Y+8, 0, 3)
	eng.HandleMouseUp(b.X+20, b.Y+8, 0)
	tt.PressWithMods("c", ModCmd)
	if cb.text != txt {
		t.Fatalf("triple-click copy on custom-ellipsis Wrap = %q, want full source %q", cb.text, txt)
	}
}

func TestRichTextSpanUnderlineAndStrikethroughGeometry(t *testing.T) {
	tt := NewTester(func() {
		RichText(
			Span{Text: "under", Underline: true},
			Span{Text: "strike", Strikethrough: true},
			Span{Text: "plain"},
		).Key("r").Width(300).Pad(0)
	}, 340, 60)
	scene := tt.Scene()
	tops := sceneTextOps(scene.Ops)
	if len(tops) != 3 {
		t.Fatalf("expected 3 separate span runs, got %d", len(tops))
	}

	var lines []Op
	for _, op := range scene.Ops {
		if op.Kind == OpLine {
			lines = append(lines, op)
		}
	}
	if len(lines) != 2 {
		t.Fatalf("expected 2 decoration lines (1 underline + 1 strike), got %d: %+v", len(lines), lines)
	}
	uLine, sLine := lines[0], lines[1]
	// First line belongs to run 0 (underline), second to run 1 (strike).
	if uLine.X != tops[0].X || uLine.X2-uLine.X < 10 || uLine.Y <= tops[0].Y {
		t.Fatalf("underline line %+v not below run 0 (X=%v Y=%v)", uLine, tops[0].X, tops[0].Y)
	}
	if sLine.X != tops[1].X || sLine.X2-sLine.X < 10 || sLine.Y >= tops[1].Y {
		t.Fatalf("strike line %+v not above baseline of run 1 (X=%v Y=%v)", sLine, tops[1].X, tops[1].Y)
	}

}
