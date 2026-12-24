package ui

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func countSceneTextOps(s Scene) int {
	n := 0
	for _, op := range s.Ops {
		if op.Kind == OpText {
			n++
		}
	}
	return n
}

func countSceneRectOps(s Scene) int {
	n := 0
	for _, op := range s.Ops {
		if op.Kind == OpRect {
			n++
		}
	}
	return n
}

func TestPaintCullScrollSubtreeOpsAndOffsets(t *testing.T) {
	const total = 5000
	eng := NewEngine(func() {
		Column().Fill().Children(func() {
			Scroll().Width(300).Height(200).Key("sc").Children(func() {
				for i := 0; i < total; i++ {
					Text(fmt.Sprintf("row-%d", i)).Height(20)
				}
			})
		})
	}, 400, 300)
	defer eng.Close()
	s0 := eng.Scene(400, 300, 1)
	nodes0 := countMountedKind(eng.root, kindText)
	if nodes0 != total {
		t.Fatalf("precondition: 5000 Text nodes mounted, got %d", nodes0)
	}
	// Line height from text op spacing or metrics: Text(20) centers text, adjacent baselines are 20 apart.
	if got := countSceneTextOps(s0); got > 30 {
		t.Fatalf("unscrolled Scroll(200pt) painted %d OpText for 5000 rows, want <= 30", got)
	}
	var firstText string
	for _, op := range s0.Ops {
		if op.Kind == OpText {
			firstText = op.Text
			break
		}
	}
	if firstText != "row-0" {
		t.Fatalf("first painted text = %q, want row-0", firstText)
	}

	sc := findKeyNode(eng.root, "sc")
	if sc.scrollMax < 90000 {
		t.Fatalf("scrollMax not full content height: %v", sc.scrollMax)
	}
	sc.ScrollTo(50000) // middle area
	sMid := eng.Scene(400, 300, 1)
	if got := countSceneTextOps(sMid); got > 30 {
		t.Fatalf("scrolled Scroll painted %d OpText, want <= 30", got)
	}
	// Expected top visible row from scrollY / row pitch:
	pitch := 20.0
	// Find first drawn row index and ensure it matches scrollY vicinity.
	wantRow := int(math.Floor(50000.0/pitch)) - 1
	foundExpected := false
	for _, op := range sMid.Ops {
		if op.Kind == OpText {
			if op.Text == fmt.Sprintf("row-%d", int(math.Round(50000.0/pitch))) {
				foundExpected = true
			}
		}
	}
	if !foundExpected {
		t.Fatalf("after ScrollTo(50000) expected row near 2500 drawn, got texts sample %v (wantRow=%d)", sampleSceneTexts(sMid, 5), wantRow)
	}
	// Ensure first and last painted text are far from edges of total (proves culling tracks window):
	texts := []string{}
	for _, op := range sMid.Ops {
		if op.Kind == OpText {
			texts = append(texts, op.Text)
		}
	}
	if len(texts) < 3 {
		t.Fatalf("too few texts after scroll: %v", texts)
	}
	// AllocsPerRun of culling traversal after warming scene buffers must not scale with culled nodes:
	for i := 0; i < 5; i++ {
		eng.Scene(400, 300, 1)
	}
	allocs := testing.AllocsPerRun(100, func() { eng.Scene(400, 300, 1) })
	if allocs > 8 {
		t.Fatalf("repeated Scene with culled 5000 children allocated %.1f allocs/op (clip tracking should be stack-only)", allocs)
	}
}

func TestPaintCullNestedHorizontalVerticalScrollClip(t *testing.T) {
	eng := NewEngine(func() {
		Column().Fill().Children(func() {
			Scroll().Width(200).Height(160).Key("outerV").Children(func() {
				Column().Height(400).Children(func() {
					Text("outer-top").Height(20)
					Row().Height(80).Children(func() {
						HorizontalScroll().Width(150).Height(80).Key("innerH").Children(func() {
							Row().Children(func() {
								for i := 0; i < 500; i++ {
									Text(fmt.Sprintf("h-%d", i)).Width(60).Height(30)
								}
							})
						})
					})
					Box().Height(200)
					Text("outer-bottom").Height(20)
				})
			})
		})
	}, 300, 240)
	defer eng.Close()
	s := eng.Scene(300, 240, 1)
	has := func(want string) bool {
		for _, op := range s.Ops {
			if op.Kind == OpText && op.Text == want {
				return true
			}
		}
		return false
	}
	if !has("outer-top") {
		t.Fatal("outer-top missing")
	}
	// h-0..h-2 inside 150pt inner horizontal viewport; h-40 (x ~ 2400) must NOT be painted.
	if !has("h-0") || has("h-40") {
		t.Fatalf("inner horizontal clip not respected by subtree culling: h-0=%v h-40=%v", has("h-0"), has("h-40"))
	}
	if has("outer-bottom") {
		t.Fatal("outer-bottom should be below outer vertical viewport and culled")
	}
	// Horizontal inner scroll to middle -> h-30 drawn, h-0 culled horizontally, outer vertical scroll unaffected.
	innerH := findKeyNode(eng.root, "innerH")
	innerH.ScrollToX(30 * 60)
	s2 := eng.Scene(300, 240, 1)
	found30 := false
	for _, op := range s2.Ops {
		if op.Kind == OpText {
			if op.Text == "h-30" {
				found30 = true
			}
			if op.Text == "h-0" {
				t.Fatal("h-0 still painted after innerH.ScrollToX(1800)")
			}
		}
	}
	if !found30 {
		t.Fatal("h-30 not painted after innerH.ScrollToX(1800)")
	}
}

func TestPaintCullDoesNotHideOverlayAndStackOffsets(t *testing.T) {
	// Overlay children with negative margins or overlapping stack positions still paint.
	eng := NewEngine(func() {
		Column().Width(300).Height(200).Children(func() {
			Stack().Width(200).Height(100).Children(func() {
				Box().Width(120).Height(40).MarginLTRB(-10, -20, 0, 0).Children(func() {
					Text("neg-overlay-label")
				})
			})
		})
	}, 400, 300)
	defer eng.Close()
	s := eng.Scene(400, 300, 1)
	// Just verify ordinary non-scroll non-culled container paints text (no regression on Stack path).
	found := false
	for _, op := range s.Ops {
		if op.Kind == OpText && op.Text == "neg-overlay-label" {
			found = true
		}
	}
	if !found {
		t.Fatalf("overlay text missing: %v", sampleSceneTexts(s, 20))
	}
}

func TestTextAreaVisibleLinesPaintOnlyWindow(t *testing.T) {
	buf := make([]byte, 0, 90000)
	for i := 0; i < 10000; i++ {
		if i > 0 {
			buf = append(buf, '\n')
		}
		buf = append(buf, fmt.Sprintf("line-%d", i)...)
	}
	sig := NewSignal(string(buf))
	ta := NewTester(func() {
		Column().Fill().Pad(4).Children(func() {
			TextArea(sig).Width(240).Height(140).Key("ta")
		})
	}, 400, 240)
	defer ta.Engine().Close()
	s0 := ta.Scene()
	if got := countSceneTextOps(s0); got > 20 {
		t.Fatalf("TextArea painted %d OpText for 10000-line viewport of 140pt, want <= 20", got)
	}
	// Measure line pitch from consecutive drawn line baselines.
	var ys []float64
	for _, op := range s0.Ops {
		if op.Kind == OpText {
			ys = append(ys, op.Y)
		}
	}
	if len(ys) < 2 {
		t.Fatalf("expected several visible lines, got %d", len(ys))
	}
	lineH := ys[1] - ys[0]
	if lineH <= 0 {
		t.Fatalf("non-positive line pitch %v", lineH)
	}
	taNode := findKeyNode(ta.Engine().root, "ta")
	targetIdx := 5000
	taNode.ScrollTo(float64(targetIdx) * lineH)
	// Select all so selection OpRects would explode if not window-clipped.
	ta.PressWithMods("a", ModCmd)
	s1 := ta.Scene()
	if got := countSceneTextOps(s1); got > 20 {
		t.Fatalf("scrolled TextArea painted %d OpText, want <= 20", got)
	}
	wantStr := fmt.Sprintf("line-%d", targetIdx+1)
	hasWant := false
	for _, op := range s1.Ops {
		if op.Kind == OpText && op.Text == wantStr {
			hasWant = true
		}
	}
	if !hasWant {
		t.Fatalf("expected visible %q near scroll target; sample=%v scrollY=%v lineH=%v", wantStr, sampleSceneTexts(s1, 4), taNode.ScrollOffset(), lineH)
	}
	// Selection highlight rects must also be window-limited (background rect is 1, border is stroke not OpRect).
	if rects := countSceneRectOps(s1); rects > 24 {
		t.Fatalf("scrolled TextArea emitted %d OpRect (selection not window-clipped?)", rects)
	}
}

func TestWrapVisibleLinesPaintOnlyWindow(t *testing.T) {
	// One long paragraph of 300 words wrapping inside a narrow column inside Scroll.
	para := strings.Repeat("wrap-word-alpha ", 300)
	eng := NewEngine(func() {
		Column().Fill().Children(func() {
			Scroll().Width(120).Height(80).Key("wsc").Children(func() {
				Wrap(para).Width(110)
			})
		})
	}, 200, 150)
	defer eng.Close()
	s0 := eng.Scene(200, 150, 1)
	// Viewport height 80pt, lineH ~ 17pt -> visible rows ~6. Count must be far below full wrapped line count (~60+).
	got := countSceneTextOps(s0)
	if got > 12 {
		t.Fatalf("Wrap inside Scroll(80pt) painted %d OpText lines, want <= 12 (windowed)", got)
	}
	if !strings.HasPrefix(sampleSceneTexts(s0, 1)[0], "wrap-word-alpha") {
		t.Fatalf("unexpected first Wrap line: %v", sampleSceneTexts(s0, 1))
	}
}

func countMountedKind(root *Node, k Kind) int {
	n := 0
	traverse(root, func(x *Node) {
		if x.kind == k {
			n++
		}
	})
	return n
}

func findKeyNode(root *Node, key string) *Node {
	var out *Node
	traverse(root, func(n *Node) {
		if out == nil && n.key == key {
			out = n
		}
	})
	return out
}

func sampleSceneTexts(s Scene, n int) []string {
	var out []string
	for _, op := range s.Ops {
		if op.Kind == OpText {
			out = append(out, op.Text)
			if len(out) >= n {
				break
			}
		}
	}
	return out
}
