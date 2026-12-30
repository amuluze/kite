package ui

import "testing"

type fakeIMESurface struct {
	st      IMESurfaceState
	commits []string
	unmarks int
}

func (f *fakeIMESurface) IMESurfaceState() IMESurfaceState { return f.st }

func (f *fakeIMESurface) SetMarkedText(text string, selected, replacement TextRange) {
	f.st.Marked = text
}

func (f *fakeIMESurface) UnmarkText() {
	f.unmarks++
	f.st.Marked = ""
}

func (f *fakeIMESurface) CommitText(text string, replacement TextRange) {
	f.st.Marked = ""
	if text != "" {
		f.commits = append(f.commits, text)
	}
}

func TestCanvasDrawMonoLineEmitsMonoOpsAndBG(t *testing.T) {
	fg := Color{R: 1, G: 2, B: 3, A: 255}
	bg := Color{R: 4, G: 5, B: 6, A: 255}
	tester := NewTester(func() {
		Box().Width(400).Height(40).Draw(func(c *Canvas, r Rect) {
			c.DrawMonoLine(10, 20, 24, 8, 13, []MonoSpan{
				{Col: 0, Text: "ab", Color: fg},
				{Col: 2, Cells: 4, Text: "中", Color: fg, BG: bg, HasBG: true, Bold: true},
				{Col: 8, Text: "", Color: fg},
			})
			c.DrawText("proportional", 10, 38, 12, fg, false)
		})
	}, 400, 40)
	s := tester.Scene()
	var monoOps []Op
	var bgRects []Op
	var propOps []Op
	for _, op := range s.Ops {
		switch op.Kind {
		case OpTextMono:
			monoOps = append(monoOps, op)
		case OpText:
			propOps = append(propOps, op)
		case OpRect:
			if op.Color == bg {
				bgRects = append(bgRects, op)
			}
		}
	}
	if len(monoOps) != 2 {
		t.Fatalf("mono ops = %d, want 2 (%+v)", len(monoOps), monoOps)
	}
	if monoOps[0].X != 10 || monoOps[1].X != 10+2*8 || monoOps[1].Y != 20 {
		t.Fatalf("unexpected mono positions: %+v", monoOps)
	}
	if monoOps[1].FontWeight != WeightBold || monoOps[1].Text != "中" {
		t.Fatalf("unexpected second mono span: %+v", monoOps[1])
	}
	if len(bgRects) != 1 || bgRects[0].Rect.W != 4*8 {
		t.Fatalf("bg rect mismatch: %+v", bgRects)
	}
	if len(propOps) != 1 || propOps[0].Text != "proportional" {
		t.Fatalf("proportional ops: %+v", propOps)
	}
}

func TestCustomIMESurfaceReceivesCompositionAndRoutesEnter(t *testing.T) {
	surf := &fakeIMESurface{st: IMESurfaceState{HasCaret: true, Caret: Rect{X: 24, Y: 10, W: 2, H: 18}}}
	var keyEvents []KeyEvent
	tester := NewTester(func() {
		Column().Width(300).Height(100).Gap(4).Children(func() {
			Box().Width(200).Height(20).Key("other").Focusable()
			Box().Width(200).Height(20).Key("term").IMESurface(surf).OnKey(func(ev KeyEvent) bool {
				keyEvents = append(keyEvents, ev)
				return true
			})
		})
	}, 320, 120)
	eng := tester.Engine()
	node := tester.FindKey("term")
	if node == nil {
		t.Fatal("term node not found")
	}
	node.Focus()
	if eng.Focused() != node {
		t.Fatal("term node not focused after Focus()")
	}

	eng.SetMarkedText("nihao")
	if surf.st.Marked != "nihao" || len(surf.commits) != 0 || len(keyEvents) != 0 {
		t.Fatalf("after SetMarkedText: marked=%q commits=%v keys=%v", surf.st.Marked, surf.commits, keyEvents)
	}
	imeText, ok := eng.FocusedIMEText()
	if !ok || imeText != "nihao" {
		t.Fatalf("FocusedIMEText = %q, %v", imeText, ok)
	}
	marked, selected, ok := eng.FocusedIMERanges()
	if !ok || marked.Location != 0 || marked.Length != 5 {
		t.Fatalf("FocusedIMERanges marked = %+v ok=%v", marked, ok)
	}
	_ = selected

	// Native AppKit path while marked sends keys to interpretKeyEvents, which
	// confirms via insertText -> CommitTextRange; verify engine-level commit.
	eng.CommitText("你好")
	if surf.st.Marked != "" || len(surf.commits) != 1 || surf.commits[0] != "你好" {
		t.Fatalf("after CommitText: marked=%q commits=%v", surf.st.Marked, surf.commits)
	}
	if len(keyEvents) != 0 {
		t.Fatalf("IME commit must not fire OnKey, got %v", keyEvents)
	}

	eng.HandleKey(KeyEvent{Key: "Enter"})
	if len(keyEvents) != 1 || keyEvents[0].Key != "Enter" {
		t.Fatalf("unmarked Enter keys = %+v", keyEvents)
	}

	eng.SetMarkedText("un")
	other := tester.FindKey("other")
	other.Focus()
	if surf.st.Marked != "" || surf.unmarks < 1 {
		t.Fatalf("focus loss must unmark surface: marked=%q unmarks=%d", surf.st.Marked, surf.unmarks)
	}
	if _, ok := eng.FocusedIMEText(); ok {
		t.Fatal("FocusedIMEText must be false when non-surface node focused")
	}
}

func TestReadClipboardTextForCustomPasteHandlers(t *testing.T) {
	eng := NewEngine(func() {}, 100, 100)
	if eng.ReadClipboardText() != "" {
		t.Fatal("nil clipboard must return empty")
	}
	eng.SetClipboard(&memClipboardForTest{s: "paste me"})
	if got := eng.ReadClipboardText(); got != "paste me" {
		t.Fatalf("ReadClipboardText = %q", got)
	}
}

type memClipboardForTest struct{ s string }

func (m *memClipboardForTest) ReadText() string   { return m.s }
func (m *memClipboardForTest) WriteText(s string) { m.s = s }
