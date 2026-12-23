package ui

import "testing"

func hasDropRing(n *Node, scene Scene) bool {
	th := n.resolvedTheme()
	for _, op := range scene.Ops {
		if op.Kind == OpStrokeRect && op.Color == th.Accent && op.Width == 2.5 && op.Rect == n.Bounds().Inset(1.5) {
			return true
		}
	}
	return false
}

func TestFileDropInnermostTargetHighlightCopyAndLifecycle(t *testing.T) {
	var outerGot []string
	var innerCalls [][]string
	var engRef *Engine

	tt := NewTester(func() {
		Column().Children(func() {
			Column().Key("outer").OnDropFiles(func(p []string) { outerGot = p }).Width(300).Height(200).Children(func() {
				Text("Plain label inside outer").Key("lbl")
				Column().Key("inner").OnDropFiles(func(p []string) {
					innerCalls = append(innerCalls, p)
					engRef.HandleDropFiles(0, 0, []string{"/tmp/reentrant"}) // must be ignored by reentrancy guard
				}).Width(120).Height(60)
			})
			Column().Key("plain").Width(200).Height(40)
		})
	}, 400, 300)
	eng := tt.Engine()
	engRef = eng
	tt.Scene()

	outer := tt.FindKey("outer")
	inner := tt.FindKey("inner")
	plain := tt.FindKey("plain")
	lb := tt.FindKey("lbl").Bounds()
	ib := inner.Bounds()
	pb := plain.Bounds()

	if !eng.HandleFilesDragMove(lb.X+10, lb.Y+5) {
		t.Fatal("expected outer drop target under label point")
	}
	if !hasDropRing(outer, tt.Scene()) || hasDropRing(inner, tt.Scene()) {
		t.Fatal("drop highlight ring should be on outer target only")
	}

	if !eng.HandleFilesDragMove(ib.X+20, ib.Y+20) {
		t.Fatal("expected inner drop target under inner point")
	}
	sc := tt.Scene()
	if hasDropRing(outer, sc) || !hasDropRing(inner, sc) {
		t.Fatal("innermost drop target should replace outer ring")
	}

	input := []string{"/tmp/a.txt", "/tmp/b.png"}
	if !eng.HandleDropFiles(ib.X+20, ib.Y+20, input) {
		t.Fatal("HandleDropFiles on inner target returned false")
	}
	input[0] = "/tmp/MUTATED"
	if len(innerCalls) != 1 {
		t.Fatalf("inner handler calls = %d, want 1 (reentrant drop leaked)", len(innerCalls))
	}
	innerGot := innerCalls[0]
	if len(innerGot) != 2 || innerGot[0] != "/tmp/a.txt" {
		t.Fatalf("inner handler paths = %v (input mutated after call)", innerGot)
	}
	if len(outerGot) != 0 {
		t.Fatal("inner drop bubbled to outer drop handler")
	}
	if eng.fileDropTarget != nil || hasDropRing(inner, tt.Scene()) {
		t.Fatal("drop target highlight not cleared after HandleDropFiles")
	}

	if eng.HandleDropFiles(pb.X+10, pb.Y+10, []string{"/tmp/c"}) {
		t.Fatal("drop on non-target should return false")
	}
	if eng.HandleDropFiles(lb.X+5, lb.Y+5, nil) {
		t.Fatal("drop with empty paths should return false")
	}

	eng.HandleFilesDragMove(ib.X+10, ib.Y+10)
	eng.HandleFilesDragExit()
	if eng.fileDropTarget != nil {
		t.Fatal("HandleFilesDragExit did not clear fileDropTarget")
	}

	outer.Disabled(true)
	if eng.HandleFilesDragMove(lb.X+10, lb.Y+5) {
		t.Fatal("disabled drop container should not accept file drag")
	}
	outer.Disabled(false)

	inner.OnDropFiles(nil)
	if inner.onDropFiles != nil || hasDropRing(inner, tt.Scene()) {
		t.Fatal("OnDropFiles(nil) should disable drop target and clear inner ring")
	}
	// Outer drop target behind inner now takes over drops over that area.
	if !eng.HandleFilesDragMove(ib.X+10, ib.Y+10) || eng.fileDropTarget != outer {
		t.Fatal("removing inner handler should fall back to outer drop target")
	}

	tt2 := NewTester(func() {
		Scroll().Key("sc").Width(120).Height(40).Children(func() {
			Column().OnDropFiles(func([]string) {}).Width(100).Height(120)
		})
	}, 200, 100)
	eng2 := tt2.Engine()
	tt2.Scene()
	sb := tt2.FindKey("sc").Bounds()
	if eng2.HandleFilesDragMove(sb.X+10, sb.Y+sb.H+30) {
		t.Fatal("clipped drop target below Scroll viewport accepted drop")
	}
	if eng2.HandleDropFiles(sb.X+10, sb.Y+sb.H+30, []string{"/tmp/x"}) {
		t.Fatal("clipped drop target below Scroll viewport accepted HandleDropFiles")
	}

	eng.Close()
	if eng.HandleDropFiles(lb.X+5, lb.Y+5, []string{"/tmp/x"}) || eng.HandleFilesDragMove(lb.X+5, lb.Y+5) {
		t.Fatal("closed engine handled file drop or drag move")
	}
}
