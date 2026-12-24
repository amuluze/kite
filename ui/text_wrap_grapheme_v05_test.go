package ui

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func sceneVerticalCaretLine(ops []Op) (Op, bool) {
	for _, op := range ops {
		if op.Kind == OpLine && math.Abs(op.X-op.X2) < 1e-9 {
			return op, true
		}
	}
	return Op{}, false
}

func TestTextAreaDefaultSoftWrapAndExplicitNoWrap(t *testing.T) {
	long := strings.Repeat("abcdefghij", 6) // 60 chars > 100pt content width
	val := NewSignal(long)
	tt := NewTester(func() {
		Column().Fill().Pad(6).Children(func() {
			TextArea(val).Width(110).Height(90).Key("ta")
		})
	}, 240, 160)
	defer tt.Engine().Close()

	ta := tt.FindKey("ta")
	sWrapped := tt.Scene()
	if countSceneTextOps(sWrapped) <= 1 {
		t.Fatalf("default TextArea should soft-wrap long line into >1 visual lines, got %d OpText: %v", countSceneTextOps(sWrapped), sampleSceneTexts(sWrapped, 5))
	}
	if ta.scrollXMax != 0 || ta.ScrollXOffset() != 0 {
		t.Fatalf("soft-wrapped TextArea should not horizontally overflow: scrollXMax=%v", ta.scrollXMax)
	}

	ta.NoWrap()
	sNoWrap := tt.Scene()
	if countSceneTextOps(sNoWrap) != 1 {
		t.Fatalf("NoWrap single logical line should draw 1 OpText line, got %d", countSceneTextOps(sNoWrap))
	}
	if ta.scrollXMax <= 0 {
		t.Fatalf("NoWrap long line should have horizontal overflow: scrollXMax=%v", ta.scrollXMax)
	}
	// Also enable WrapLines explicitly.
	ta.WrapLines()
	if countSceneTextOps(tt.Scene()) <= 1 {
		t.Fatal("WrapLines() (default arg true) did not re-enable soft wrap")
	}
	ta.WrapLines(false)
	if countSceneTextOps(tt.Scene()) != 1 {
		t.Fatal("WrapLines(false) should disable soft wrap")
	}
}

func TestSoftWrapCaretClickKeysAndBaselineConsistency(t *testing.T) {
	// Build a paragraph that wraps into several visual lines at width 100.
	para := "alpha beta gamma delta epsilon zeta eta theta iota kappa"
	val := NewSignal(para + "\nsecond logical paragraph")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextArea(val).Width(100).Height(46).Pad(0).Key("ta")
		})
	}, 200, 120)
	defer tt.Engine().Close()
	eng := tt.Engine()
	eng.SetTextMeasurer(fractionalLineMeasurer{}) // lineH = ceil(13.4) = 14
	n := tt.FindKey("ta")
	tt.ClickKey("ta")
	tt.PressWithMods("Up", ModCmd) // doc start (key "Up" + ModCmd)
	_, c0, _, _, _ := eng.FocusedTextState()
	if c0 != 0 {
		t.Fatalf("Cmd+Up should put caret at 0, got %d", c0)
	}
	tt.Scene()

	assertConsistent := func(label string) {
		t.Helper()
		tt.Scene()
		s := tt.Scene()
		cr, ok := eng.FocusedCaretRect()
		if !ok {
			t.Fatalf("%s: FocusedCaretRect returned false", label)
		}
		opLine, hasLine := sceneVerticalCaretLine(s.Ops)
		if !hasLine {
			t.Fatalf("%s: painted caret vertical OpLine missing", label)
		}
		if math.Abs(cr.X-opLine.X) > 1e-6 || math.Abs(cr.Y-opLine.Y) > 1e-6 {
			t.Fatalf("%s: FocusedCaretRect %+v differs from painted caret line X=%v Y=%v", label, cr, opLine.X, opLine.Y)
		}
		// Find painted text line whose baseline matches this caret line height.
		m := (fractionalLineMeasurer{}).Measure("x", n.st.FontSize, n.st.FontWeight)
		foundBaseline := false
		for _, op := range s.Ops {
			if op.Kind == OpText && math.Abs(op.Y-m.Ascent-(opLine.Y-2)) < 1e-6 {
				foundBaseline = true
				break
			}
		}
		if !foundBaseline {
			t.Fatalf("%s: no painted OpText baseline aligns with caret line (caret Y=%v)", label, opLine.Y)
		}
		// Caret reveal must place caret inside content viewport.
		taCR := n.contentRect()
		if cr.Y < taCR.Y-1e-6 || cr.Y+cr.H > taCR.Y+taCR.H+1e-6 {
			t.Fatalf("%s: caret rect %+v outside viewport %+v after reveal", label, cr, taCR)
		}
	}

	assertConsistent("initial top")
	tt.Press("Down") // second visual line (same logical paragraph)
	_, c1, _, _, _ := eng.FocusedTextState()
	if c1 == 0 || c1 >= len([]rune(para)) {
		t.Fatalf("Down 1 should move into next visual line inside paragraph, caret=%d", c1)
	}
	assertConsistent("after Down 1 on wrapped line")
	tt.Press("Down")
	_, c2, _, _, _ := eng.FocusedTextState()
	if c2 <= c1 {
		t.Fatalf("Down 2 caret should advance: c1=%d c2=%d", c1, c2)
	}
	assertConsistent("after Down 2 on wrapped line")

	// Click on wrapped visual line 1 at a point and verify IME CharacterIndexForPoint agrees with caret.
	cr := n.contentRect()
	clickX, clickY := cr.X+20, cr.Y+n.ScrollOffset()+1.5*14
	tt.Click(clickX, clickY)
	_, clickCaret, _, _, _ := eng.FocusedTextState()
	u16 := eng.CharacterIndexForPoint(clickX, clickY)
	imeRune := RuneIndexFromUTF16Index(n.text, int(u16))
	if clickCaret != imeRune {
		t.Fatalf("click caret %d disagrees with IME CharacterIndexForPoint rune index %d at (%v,%v)", clickCaret, imeRune, clickX, clickY)
	}
	assertConsistent("after click inside soft-wrapped visual row")

	// Cmd+End (End key with ModCmd) moves to document end and reveals caret.
	tt.PressWithMods("End", ModCmd)
	_, endCaret, _, _, _ := eng.FocusedTextState()
	if endCaret != len([]rune(val.Peek())) {
		t.Fatalf("Cmd+End caret = %d, want %d", endCaret, len([]rune(val.Peek())))
	}
	assertConsistent("after Cmd+End at document end")

	// Up/Down across logical newline at wrapped paragraph end also matches painted line.
	tt.PressWithMods("Up", ModCmd)
	assertConsistent("after Cmd+Up back to top")
}

func TestSoftWrapIncrementalParagraphCache(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 40; i++ {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(fmt.Sprintf("paragraph %d word wrapping sample text here", i))
	}
	sig := NewSignal(sb.String())
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextArea(sig).Width(140).Height(80).Key("ta")
		})
	}, 220, 140)
	defer tt.Engine().Close()
	n := tt.FindKey("ta")
	c := n.textAreaLineCache()
	if c == nil {
		t.Fatal("TextArea line cache missing after build")
	}
	before := c.rebuiltParagraphs
	if before < 40 {
		t.Fatalf("expected >=40 wrapped paragraphs initially, got rebuilt=%d", before)
	}

	// Modify one middle paragraph only.
	s := strings.Split(sig.Peek(), "\n")
	s[20] = "paragraph 20 word wrapping CHANGED sample text extra words here"
	sig.Set(strings.Join(s, "\n"))
	tt.Scene()
	if delta := c.rebuiltParagraphs - before; delta != 1 {
		t.Fatalf("single paragraph edit rebuilt %d paragraphs, want incremental 1", delta)
	}
	// Identical set triggers zero rebuilds.
	sig.Set(sig.Peek())
	tt.Scene()
	if c.rebuiltParagraphs-before != 1 {
		t.Fatalf("no-op text Set triggered additional paragraph rebuilds: %d", c.rebuiltParagraphs-before)
	}

	// Width change invalidates cache and rewraps paragraphs.
	n.Width(180)
	tt.Scene()
	if delta := c.rebuiltParagraphs - before; delta < 40 {
		t.Fatalf("width change did not invalidate wrapped paragraph cache: delta=%d", delta)
	}
}

func TestGraphemeEditingNavigationDeleteAndDoubleClick(t *testing.T) {
	runCase := func(name string, build func(*Signal[string]) *Node) {
		t.Run(name, func(t *testing.T) {
			val := NewSignal("")
			tt := NewTester(func() {
				Column().Children(func() { build(val).Key("fld").Width(300) })
			}, 360, 120)
			defer tt.Engine().Close()
			n := tt.FindKey("fld")
			tt.ClickKey("fld")

			// Family ZWJ: single Backspace deletes whole cluster; Left/Right jump over whole cluster.
			tt.Engine().CommitText("👨‍👩‍👧‍👦")
			if _, c, _, _, _ := tt.Engine().FocusedTextState(); c != 7 {
				t.Fatalf("after CommitText family caret=%d, want 7 runes", c)
			}
			tt.Press("Left")
			if _, c, _, _, _ := tt.Engine().FocusedTextState(); c != 0 {
				t.Fatalf("Left over family ZWJ should jump to 0, got caret %d", c)
			}
			tt.Press("Right")
			if _, c, _, _, _ := tt.Engine().FocusedTextState(); c != 7 {
				t.Fatalf("Right over family ZWJ should jump to 7, got caret %d", c)
			}
			tt.Press("Backspace")
			if val.Peek() != "" {
				t.Fatalf("one Backspace should delete entire family ZWJ cluster, got %q", val.Peek())
			}

			// Regional indicator flag (2 runes): one Backspace deletes both.
			tt.Engine().CommitText("🇨🇳")
			tt.Press("Backspace")
			if val.Peek() != "" {
				t.Fatalf("one Backspace should delete whole flag, got %q", val.Peek())
			}

			// Combining sequence "xe\u0301y": Left from end lands before y (3), next Left lands at cluster start (1) not 2.
			val.Set("xe\u0301y")
			n.caret, n.selAnchor = len([]rune(val.Peek())), len([]rune(val.Peek()))
			tt.Press("Left")
			tt.Press("Left")
			if _, c, _, _, _ := tt.Engine().FocusedTextState(); c != 1 {
				t.Fatalf("Left from after y then before should land at cluster start 1, got %d", c)
			}
			tt.Press("Backspace") // deletes x at [0,1)
			if val.Peek() != "e\u0301y" {
				t.Fatalf("Backspace after cluster left deleted wrong text: %q", val.Peek())
			}

			// Fresh combining Delete forward: text "e\u0301z", caret 0 -> Delete removes "e\u0301" entirely.
			val.Set("e\u0301z")
			n.caret, n.selAnchor = 0, 0
			tt.Press("Delete")
			if val.Peek() != "z" {
				t.Fatalf("forward Delete at 0 should remove whole combining cluster, got %q", val.Peek())
			}
		})
	}
	runCase("TextInput", func(v *Signal[string]) *Node { return TextInput(v) })
	runCase("TextAreaNoWrap", func(v *Signal[string]) *Node { return TextArea(v).Height(80).NoWrap() })

	// Double-click on combining grapheme selects whole cluster (never half of e + U+0301).
	val := NewSignal("e\u0301")
	tt := NewTester(func() {
		Column().Children(func() { TextInput(val).Key("ti").Width(240) })
	}, 300, 80)
	defer tt.Engine().Close()
	n := tt.FindKey("ti")
	cr := n.contentRect()
	tt.ClickCount(cr.X+4, cr.Y+cr.H/2, 2)
	_, c, a, _, _ := tt.Engine().FocusedTextState()
	lo, hi := min(a, c), max(a, c)
	runes := []rune(val.Peek())
	if string(runes[lo:hi]) != "e\u0301" {
		t.Fatalf("double-click selected %q ([%d,%d)), want whole cluster e\\u0301", string(runes[lo:hi]), lo, hi)
	}
}
