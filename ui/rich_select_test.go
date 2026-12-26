package ui

import (
	"strconv"
	"strings"
	"testing"
)

// richTestSourceRunes flattens span text into plain source runes (incl '\n').
func richTestSourceRunes(n *Node) []rune {
	var sb strings.Builder
	for _, sp := range n.spans {
		sb.WriteString(sp.Text)
	}
	return []rune(sb.String())
}

// richTestPointForSource locates the on-screen view point for a source rune offset
// using span rune positions and measured glyph widths (does not call selection code).
func richTestPointForSource(e *Engine, n *Node, srcOff int) (float64, float64) {
	cr := n.contentRect()
	placed := e.richPlacedRuns(n, cr)
	spanRunes := make([][]rune, len(n.spans))
	spanBase := make([]int, len(n.spans))
	spanPos := make([]int, len(n.spans))
	base := 0
	for i, sp := range n.spans {
		spanBase[i] = base
		spanRunes[i] = []rune(sp.Text)
		base += len(spanRunes[i])
	}
	lastX, lastY := cr.X, cr.Y
	for _, pr := range placed {
		lastX, lastY = pr.x, pr.top+pr.h/2
		si := pr.run.spanIdx
		if si < 0 || si >= len(spanRunes) {
			continue
		}
		sr := spanRunes[si]
		rr := []rune(pr.run.text)
		if len(rr) == 0 {
			continue
		}
		p := spanPos[si]
		for p < len(sr) && sr[p] != rr[0] {
			p++
		}
		rs := spanBase[si] + p
		re := rs + len(rr)
		if srcOff >= rs && srcOff <= re {
			col := srcOff - rs
			prefixW := e.measureTextMode(string(rr[:col]), pr.run.size, pr.run.weight, n.st.Monospace).Width
			// Nudge slightly inside the target rune so exact boundary rounding never flips col.
			eps := 0.0
			if col < len(rr) {
				eps = 0.01
			}
			return pr.x + prefixW + eps, pr.top + pr.h/2
		}
		spanPos[si] = p + len(rr)
	}
	return lastX, lastY
}

func selectionRectsForTester(tt *Tester, n *Node) int {
	col := n.resolvedTheme().Accent.WithAlpha(0.25)
	s := tt.Scene()
	count := 0
	for _, op := range s.Ops {
		if op.Kind == OpRect && op.Color == col {
			count++
		}
	}
	return count
}

func TestRichSelectCrossSpanDragCopyAndToggle(t *testing.T) {
	src := []rune("Hello docs world") // H0 e1 l2 l3 o4 ' '5 d6 o7 c8 s9 ' '10 w11 o12 r13 l14 d15
	tt := NewTester(func() {
		RichText(
			Span{Text: "Hello "},
			LinkSpan("docs", nil),
			Span{Text: " world"},
		).Selectable().Width(400).Pad(0).Key("rt")
	}, 420, 80)
	defer tt.Engine().Close()
	tt.Scene()
	n := tt.FindKey("rt")
	e := tt.Engine()

	x1, y1 := richTestPointForSource(e, n, 1)  // 'e' (1)
	x2, y2 := richTestPointForSource(e, n, 12) // 'o' of world (12) -> selects [1:12) = "ello docs w"
	e.HandleMouseDown(x1, y1, 0)
	e.HandleMouseMove(x2, y2)
	e.HandleMouseUp(x2, y2, 0)

	a, b := n.staticSelBounds(len(src))
	if a != 1 || b != 12 {
		t.Fatalf("drag selection bounds = [%d,%d), want [1,12)", a, b)
	}
	if got := selectionRectsForTester(tt, n); got == 0 {
		t.Fatal("expected selection highlight OpRect(s) in scene")
	}
	cb := &memoryClipboard{}
	e.SetClipboard(cb)
	e.HandleKey(KeyEvent{Text: "c", Mods: ModCmd})
	wantCopy := string(src[1:12])
	if cb.text != wantCopy {
		t.Fatalf("Cmd+C copied %q, want %q", cb.text, wantCopy)
	}

	// MenuActionCopy on focused RichText also copies its text selection.
	cb.text = ""
	if !e.CanPerformMenuAction(MenuActionCopy) || !e.PerformMenuAction(MenuActionCopy) || cb.text != wantCopy {
		t.Fatalf("MenuActionCopy on RichText failed: %q", cb.text)
	}

	// Double-click selects a word; triple-click selects all; Escape clears.
	e.HandleMouseDownCount(x1, y1, 0, 2)
	e.HandleMouseUp(x1, y1, 0)
	a, b = n.staticSelBounds(len(src))
	if string(src[a:b]) != "Hello" {
		t.Fatalf("double click selected %q, want Hello", string(src[a:b]))
	}
	e.HandleMouseDownCount(x1, y1, 0, 3)
	e.HandleMouseUp(x1, y1, 0)
	a, b = n.staticSelBounds(len(src))
	if a != 0 || b != len(src) {
		t.Fatalf("triple click bounds = [%d,%d), want [0,%d)", a, b, len(src))
	}
	e.HandleKey(KeyEvent{Text: "c", Mods: ModCmd})
	if cb.text != string(src) {
		t.Fatalf("full copy = %q, want %q", cb.text, string(src))
	}
	e.HandleKey(KeyEvent{Key: "Escape"})
	if n.roSelA != 0 || n.roSelB != 0 || e.Focused() != nil {
		t.Fatalf("Escape did not clear selection/focus: %d,%d focus=%v", n.roSelA, n.roSelB, e.Focused())
	}

	// Toggling Selectable(false) disables selection highlight.
	e.HandleMouseDown(x1, y1, 0)
	e.HandleMouseUp(x1, y1, 0)
	n.Selectable(false)
	if n.textSelectable || selectionRectsForTester(tt, n) != 0 {
		t.Fatal("Selectable(false) left textSelectable or highlight active")
	}
}

func TestRichSelectLinkClickCoexistsWithDragOnLink(t *testing.T) {
	clicks := 0
	urls := []string{}
	tt := NewTester(func() {
		RichText(
			Span{Text: "Go to "},
			LinkSpan("docs", func() { clicks++ }),
			URLLinkSpan("site", "https://example.com"),
			Span{Text: " now"},
		).Selectable().Width(500).Pad(0).Key("rt")
	}, 540, 80)
	defer tt.Engine().Close()
	tt.Scene()
	n := tt.FindKey("rt")
	e := tt.Engine()
	e.SetURLOpener(func(u string) { urls = append(urls, u) })

	_, cy := richTestPointForSource(e, n, 7)
	dx, _ := richTestPointForSource(e, n, 7) // inside "docs" (indices 6..10)

	// Plain click on link without drag still activates it (even with .Selectable()).
	e.HandleMouseDown(dx, cy, 0)
	e.HandleMouseUp(dx, cy, 0)
	if clicks != 1 {
		t.Fatalf("link click count = %d, want 1", clicks)
	}
	if n.roSelA != n.roSelB {
		t.Fatalf("plain link click left text selection [%d,%d)", n.roSelA, n.roSelB)
	}
	// Click second span (URL link) activates URL opener once.
	urx, ury := richTestPointForSource(e, n, 13) // 't' in site (s11 i12 t13)
	e.HandleMouseDown(urx, ury, 0)
	e.HandleMouseUp(urx, ury, 0)
	if len(urls) != 1 || urls[0] != "https://example.com" {
		t.Fatalf("URL link click opener calls = %v, want [https://example.com]", urls)
	}

	// Drag starting ON 'd' (index 6) into after "site" (index 15) selects text and does NOT fire link.
	src := richTestSourceRunes(n)
	d6x, _ := richTestPointForSource(e, n, 6)
	d15x, _ := richTestPointForSource(e, n, 15)
	e.HandleMouseDown(d6x, cy, 0)
	e.HandleMouseMove(d15x, cy)
	e.HandleMouseUp(urx, cy, 0)
	if clicks != 1 || len(urls) != 1 {
		t.Fatalf("drag from link fired link/url (%d clicks, %d urls)", clicks, len(urls))
	}
	a, b := n.staticSelBounds(len(src))
	if a >= b || !strings.Contains(string(src[a:b]), "docs") {
		t.Fatalf("drag from link selection = %q ([%d,%d)), want non-empty containing docs", string(src[a:b]), a, b)
	}

	// Keyboard link navigation still works when no text selection and no Shift.
	n.roSelA, n.roSelB = 0, 0
	e.HandleKey(KeyEvent{Key: "Home"})
	e.HandleKey(KeyEvent{Key: "Right"})
	li, ok := n.activeLinkSpan()
	if !ok || li != 2 {
		t.Fatalf("Right link focus moved to %d (ok=%v), want link span index 2", li, ok)
	}
	e.HandleKey(KeyEvent{Key: "Enter"})
	if len(urls) != 2 {
		t.Fatalf("Enter on focused URL link urls = %v, want 2 entries", urls)
	}

	// Link-less RichText stays out of Tab focus chain but is focusable by mouse click.
	tt2 := NewTester(func() {
		Column().Children(func() {
			RichText(Span{Text: "plain selectable"}).Selectable().Width(200).Height(24).Key("plain")
			Button("next").Key("btn")
		})
	}, 260, 120)
	defer tt2.Engine().Close()
	tt2.Scene()
	pn := tt2.FindKey("plain")
	btn := tt2.FindKey("btn")
	if pn.focusable() {
		t.Fatal("link-less selectable RichText should not be focusable() in Tab chain")
	}
	bb := btn.Bounds()
	tt2.Click(bb.X+2, bb.Y+2)
	pb := pn.Bounds()
	tt2.Click(pb.X+2, pb.Y+pb.H/2)
	if tt2.Engine().Focused() != pn {
		t.Fatal("clicking selectable RichText did not focus it")
	}
	tt2.Press("Tab")
	if tt2.Engine().Focused() != btn {
		t.Fatalf("Tab from selectable RichText went to %v, want Button", tt2.Engine().Focused())
	}
}

func TestRichSelectWrapNewlineSoftSpaceAndEllipsisMapping(t *testing.T) {
	srcStr := "alpha beta gamma delta\nepsilon zeta eta theta iota kappa"
	src := []rune(srcStr)
	var n *Node
	tt := NewTester(func() {
		n = RichText(Span{Text: srcStr}).Selectable().Width(115).MaxLines(3, true).Pad(0).Key("rt")
	}, 160, 160)
	defer tt.Engine().Close()
	tt.Scene()
	e := tt.Engine()
	lines := e.richLines(n, n.contentRect().W)
	if len(lines) != 3 {
		t.Fatalf("expected MaxLines=3 lines, got %d", len(lines))
	}
	x1, y1 := richTestPointForSource(e, n, 0)
	placed := e.richPlacedRuns(n, n.contentRect())
	thirdLineY := 0.0
	maxY := -1.0
	for _, pr := range placed {
		if pr.top > maxY {
			maxY = pr.top
			thirdLineY = pr.top + pr.h/2
		}
	}
	x2 := n.contentRect().X + n.contentRect().W*0.6
	e.HandleMouseDown(x1, y1, 0)
	e.HandleMouseMove(x2, thirdLineY)
	e.HandleMouseUp(x2, thirdLineY, 0)
	a, b := n.staticSelBounds(len(src))
	if a != 0 || b <= 0 || b > len(src) {
		t.Fatalf("soft-wrapped ellipsis drag bounds = [%d,%d)", a, b)
	}
	if selectionRectsForTester(tt, n) == 0 {
		t.Fatal("expected selection highlight on soft-wrapped RichText")
	}

	// Explicit newline across spans: copy across paragraph break preserves '\n' and spaces.
	var n2 *Node
	tt2 := NewTester(func() {
		n2 = RichText(Span{Text: "foo "}, Span{Text: "bar\nbaz"}).Selectable().Width(300).Pad(0)
	}, 340, 90)
	defer tt2.Engine().Close()
	tt2.Scene()
	e2 := tt2.Engine()
	fx, fy := richTestPointForSource(e2, n2, 4)  // 'b' in bar -> adjust below to space index 3
	fx, fy = richTestPointForSource(e2, n2, 3)   // space before bar
	bx, by := richTestPointForSource(e2, n2, 11) // end of "baz" (f0 o1 o2 ' '3 b4 a5 r6 \n7 b8 a9 z10, len=11)
	e2.HandleMouseDown(fx, fy, 0)
	e2.HandleMouseMove(bx, by)
	e2.HandleMouseUp(bx, by, 0)
	a, b = n2.staticSelBounds(len(richTestSourceRunes(n2)))
	cb := &memoryClipboard{}
	e2.SetClipboard(cb)
	e2.HandleKey(KeyEvent{Text: "c", Mods: ModCmd})
	if cb.text != " bar\nbaz" {
		t.Fatalf("cross-newline copy = %q (bounds [%d,%d)), want %q", cb.text, a, b, " bar\nbaz")
	}

	n2.SetSpans(Span{Text: "short"})
	if n2.roSelA != 0 || n2.roSelB != 0 {
		t.Fatalf("SetSpans did not reset selection: %d,%d", n2.roSelA, n2.roSelB)
	}
}

func TestRichSelectYieldsOverDataListRowAndKeyboardArrows(t *testing.T) {
	rows := []string{"r1", "r2"}
	cb := &memoryClipboard{}
	tt := NewTester(func() {
		List(rows, func(s string) string { return s }, func(lr ListRow[string]) {
			RichText(Span{Text: "rich row " + lr.Item()}).Selectable().Height(24).Key("rrow-" + lr.Item())
		}).Height(120).Width(240)
	}, 280, 160)
	defer tt.Engine().Close()
	tt.Engine().SetClipboard(cb)
	tt.Scene()
	e := tt.Engine()
	rt := tt.FindKey("rrow-r2")
	if rt == nil {
		t.Fatalf("row RichText not mounted: %v", tt.FindKey("rrow-r1") != nil)
	}
	cr := rt.contentRect()
	e.HandleMouseDown(cr.X+1, cr.Y+cr.H/2, 0)
	e.HandleMouseMove(cr.X+cr.W-10, cr.Y+cr.H/2)
	e.HandleMouseUp(cr.X+cr.W-10, cr.Y+cr.H/2, 0)
	cb.text = ""
	e.HandleKey(KeyEvent{Text: "c", Mods: ModCmd})
	if !strings.Contains(cb.text, "rich row r2") || strings.Contains(cb.text, "\n") {
		t.Fatalf("RichText inside List row copied %q, want selected substring of 'rich row r2'", cb.text)
	}

	// Keyboard Home / Shift+End / Shift+Left selection adjustments on link-less RichText.
	e.HandleKey(KeyEvent{Key: "Home"})
	e.HandleKey(KeyEvent{Key: "End", Mods: ModShift})
	a, b := rt.staticSelBounds(len([]rune("rich row r2")))
	if a != 0 || b != len([]rune("rich row r2")) {
		t.Fatalf("Home then Shift+End bounds = [%d,%d), want [0,11)", a, b)
	}
	e.HandleKey(KeyEvent{Key: "Left", Mods: ModShift})
	a, b = rt.staticSelBounds(len([]rune("rich row r2")))
	if a != 0 || b != len([]rune("rich row r2"))-1 {
		t.Fatalf("Shift+Left bounds = [%d,%d), want [0,10)", a, b)
	}
	// MenuActionSelectAll on RichText still false (not a multi-select list).
	if e.PerformMenuAction(MenuActionSelectAll) {
		t.Fatal("MenuActionSelectAll must not route on RichText")
	}
	_ = strconv.Itoa
}
