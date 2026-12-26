package ui

import (
	"math"
	"strings"
	"testing"
)

func monoNear(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func monoOpByText(s Scene, text string) (Op, bool) {
	for _, op := range s.Ops {
		if (op.Kind == OpText || op.Kind == OpTextMono) && op.Text == text {
			return op, true
		}
	}
	return Op{}, false
}

func monoOpsByKind(s Scene, kind OpKind) []Op {
	var out []Op
	for _, op := range s.Ops {
		if op.Kind == kind {
			out = append(out, op)
		}
	}
	return out
}

func TestMonospaceHeuristicWidthsAndToggle(t *testing.T) {
	tt := NewTester(func() {
		Column().Children(func() {
			Text("1111").Key("propNum").Pad(0)
			Text("iiii").Key("propAlpha").Pad(0)
			Text("1111").Key("monoNum").Pad(0).Monospace()
			Text("iiii").Key("monoAlpha").Pad(0).Monospace()
		})
	}, 300, 200)

	width := func(key string) float64 { return tt.FindKey(key).Bounds().W }
	if monoNear(width("propNum"), width("propAlpha")) {
		t.Fatalf("proportional widths for 1111 and iiii should differ: %v vs %v", width("propNum"), width("propAlpha"))
	}
	if !monoNear(width("monoNum"), width("monoAlpha")) {
		t.Fatalf("monospace widths for 1111 and iiii should match: %v vs %v", width("monoNum"), width("monoAlpha"))
	}
	// Heuristic monospace advance: every non-CJK rune is size*0.6.
	n := tt.FindKey("monoNum")
	want := 4 * n.st.FontSize * 0.6
	if !monoNear(width("monoNum"), want) {
		t.Fatalf("monospace heuristic width = %v, want %v", width("monoNum"), want)
	}

	// Monospace(false) restores proportional measurement and relayouts.
	n.Monospace(false)
	tt.Scene()
	if !monoNear(width("monoNum"), width("propNum")) {
		t.Fatalf("Monospace(false) width = %v, want proportional %v", width("monoNum"), width("propNum"))
	}
	n.Monospace()
	tt.Scene()
	if !monoNear(width("monoNum"), want) {
		t.Fatalf("Monospace() re-enabled width = %v, want %v", width("monoNum"), want)
	}
}

func TestMonospaceEmitsOpTextMonoAndTesterSeesText(t *testing.T) {
	if int(OpTextMono) != 14 {
		t.Fatalf("OpTextMono = %d, want appended value 14", int(OpTextMono))
	}
	tt := NewTester(func() {
		Column().Children(func() {
			Text("plain").Key("plain")
			Text("mono").Key("mono").Monospace()
		})
	}, 200, 100)
	scene := tt.Scene()
	plain, ok := monoOpByText(scene, "plain")
	if !ok || plain.Kind != OpText {
		t.Fatalf("plain text op = %+v (found=%v), want OpText", plain, ok)
	}
	mono, ok := monoOpByText(scene, "mono")
	if !ok || mono.Kind != OpTextMono {
		t.Fatalf("monospace text op = %+v (found=%v), want OpTextMono", mono, ok)
	}
	if !tt.HasText("mono") || !tt.HasText("plain") {
		t.Fatalf("Tester Texts() = %v, want both monospace and plain text", tt.Texts())
	}

	tt.FindKey("mono").Monospace(false)
	scene = tt.Scene()
	mono, ok = monoOpByText(scene, "mono")
	if !ok || mono.Kind != OpText {
		t.Fatalf("Monospace(false) op = %+v (found=%v), want OpText", mono, ok)
	}
}

func TestMonospaceWrapEllipsisAndLayoutPaintConsistency(t *testing.T) {
	tt := NewTester(func() {
		Column().Children(func() {
			Wrap("iiiiii").Key("prop").Width(48).Pad(0)
			Wrap("iiiiii").Key("mono").Width(48).Pad(0).Monospace()
		})
	}, 200, 140)

	prop, mono := tt.FindKey("prop"), tt.FindKey("mono")
	if mono.Bounds().H <= prop.Bounds().H {
		t.Fatalf("monospace Wrap height = %v, want more lines than proportional %v", mono.Bounds().H, prop.Bounds().H)
	}
	lineH, _ := tt.Engine().multiLineHeight(mono)
	if !monoNear(mono.Bounds().H, 2*lineH) {
		t.Fatalf("monospace Wrap natural height = %v, want 2*lineH = %v", mono.Bounds().H, 2*lineH)
	}

	mb := mono.Bounds()
	var monoLines []Op
	for _, op := range tt.Scene().Ops {
		if op.Kind != OpTextMono {
			continue
		}
		if op.Y >= mb.Y && op.Y <= mb.Y+mb.H {
			monoLines = append(monoLines, op)
		}
	}
	if len(monoLines) != 2 {
		t.Fatalf("monospace Wrap painted %d OpTextMono lines, want 2: %+v", len(monoLines), monoLines)
	}
	for _, op := range monoLines {
		if w := tt.Engine().measureNodeText(mono, op.Text).Width; w > mono.contentRect().W+1e-6 {
			t.Fatalf("monospace line %q width %v exceeds content width %v", op.Text, w, mono.contentRect().W)
		}
	}

	// Ellipsis uses the same monospace measurement, so fewer glyphs fit than in
	// the proportional font.
	tt2 := NewTester(func() {
		Column().Children(func() {
			Wrap("iiiiiiiiii").Key("w").Width(48).Pad(0).MaxLines(1, true).Monospace()
		})
	}, 200, 80)
	wn := tt2.FindKey("w")
	ops := monoOpsByKind(tt2.Scene(), OpTextMono)
	if len(ops) != 1 || !strings.HasSuffix(ops[0].Text, "…") {
		t.Fatalf("monospace ellipsis ops = %+v, want one OpTextMono ending in ellipsis", ops)
	}
	if got, want := ops[0].Text, "iiii…"; got != want {
		t.Fatalf("monospace ellipsis text = %q, want %q", got, want)
	}
	if w := tt2.Engine().measureNodeText(wn, ops[0].Text).Width; w > wn.contentRect().W+1e-6 {
		t.Fatalf("ellipsized monospace line width %v exceeds content width %v", w, wn.contentRect().W)
	}
}

func TestMonospaceTextInputAndTextAreaCaretGeometry(t *testing.T) {
	// TextInput: caret and click hit-testing follow the monospace advance.
	inSig := NewSignal("iiiiii")
	tt := NewTester(func() {
		Column().Fill().Pad(0).Children(func() {
			TextInput(inSig).Key("in").Width(200).Height(36).Pad(0).Monospace()
		})
	}, 260, 80)
	in := tt.FindKey("in")
	tt.ClickKey("in")
	tt.Press("End")
	scene := tt.Scene()
	if _, ok := monoOpByText(scene, "iiiiii"); !ok {
		t.Fatalf("TextInput did not paint monospace value: %v", tt.Texts())
	}
	cr := in.contentRect()
	wantCaretX := cr.X - in.scrollX + tt.Engine().measureTextMode("iiiiii", in.st.FontSize, in.st.FontWeight, true).Width
	var caretX float64 = math.NaN()
	for _, op := range scene.Ops {
		if op.Kind == OpLine && op.X == op.X2 && op.Y >= cr.Y-1e-6 && op.Y2 <= cr.Y+cr.H+1e-6 {
			caretX = op.X
		}
	}
	if math.IsNaN(caretX) || !monoNear(caretX, wantCaretX) {
		t.Fatalf("TextInput monospace caret X = %v, want %v", caretX, wantCaretX)
	}
	// Click mapping: monospace places the caret after 3 i's at 27.5pt, whereas
	// proportional metrics would land on index 4.
	tt.Click(cr.X+27.5, cr.Y+cr.H/2)
	if in.caret != 3 {
		t.Fatalf("TextInput monospace click caret = %d, want 3", in.caret)
	}

	// TextArea: caret follows the monospace advance at the end of the line.
	areaSig := NewSignal("iiiiii")
	tt2 := NewTester(func() {
		Column().Fill().Pad(0).Children(func() {
			TextArea(areaSig).Key("ta").Width(200).Height(80).Pad(0).Monospace().NoWrap()
		})
	}, 260, 100)
	ta := tt2.FindKey("ta")
	tt2.ClickKey("ta")
	tt2.Press("End")
	taScene := tt2.Scene()
	taCr := ta.contentRect()
	wantTA := taCr.X - ta.scrollX + tt2.Engine().measureNodeText(ta, "iiiiii").Width
	var taCaretX float64 = math.NaN()
	for _, op := range taScene.Ops {
		if op.Kind == OpLine && op.X == op.X2 && op.Y >= taCr.Y-1e-6 && op.Y2 <= taCr.Y+taCr.H+1e-6 {
			taCaretX = op.X
		}
	}
	if math.IsNaN(taCaretX) || !monoNear(taCaretX, wantTA) {
		t.Fatalf("TextArea monospace caret X = %v, want %v", taCaretX, wantTA)
	}
	if ops := monoOpsByKind(taScene, OpTextMono); len(ops) == 0 {
		t.Fatalf("TextArea did not paint OpTextMono: %v", tt2.Texts())
	}

	// TextArea soft wrap uses the monospace width for layout as well.
	tt3 := NewTester(func() {
		Column().Fill().Pad(0).Children(func() {
			TextArea(NewSignal("iiiiii")).Key("wrap").Width(48).Height(80).Pad(0).Monospace()
		})
	}, 200, 120)
	wrapArea := tt3.FindKey("wrap")
	lines, _ := tt3.Engine().textAreaVisualLinesWidth(wrapArea, "iiiiii", wrapArea.contentRect().W)
	if len(lines) != 2 {
		t.Fatalf("monospace TextArea soft wrap lines = %d, want 2", len(lines))
	}
	if ops := monoOpsByKind(tt3.Scene(), OpTextMono); len(ops) != 2 {
		t.Fatalf("monospace TextArea painted %d OpTextMono lines, want 2", len(ops))
	}
	// Toggling monospace off invalidates the wrapped line cache and falls back
	// to proportional metrics, where 6 i's fit on one line.
	wrapArea.Monospace(false)
	tt3.Scene()
	lines, _ = tt3.Engine().textAreaVisualLinesWidth(wrapArea, "iiiiii", wrapArea.contentRect().W)
	if len(lines) != 1 {
		t.Fatalf("TextArea Monospace(false) soft wrap lines = %d, want 1", len(lines))
	}
}
