package navigation

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

func axByTarget(t *testing.T, tt *ui.Tester, target *ui.Node) ui.AXNode {
	t.Helper()
	for _, a := range tt.Engine().AccessibilitySnapshot() {
		if a.Target() == target {
			return a
		}
	}
	t.Fatalf("AX node for target %p not found", target)
	return ui.AXNode{}
}

func axIndexByTarget(t *testing.T, tt *ui.Tester, target *ui.Node) int {
	t.Helper()
	for i, a := range tt.Engine().AccessibilitySnapshot() {
		if a.Target() == target {
			return i
		}
	}
	t.Fatalf("AX node for target %p not found", target)
	return -1
}

func rectHasColor(tt *ui.Tester, n *ui.Node, want ui.Color) bool {
	b := n.Bounds()
	for _, op := range tt.Scene().Ops {
		if op.Kind != ui.OpRect {
			continue
		}
		if math.Abs(op.Rect.X-b.X) < 0.01 && math.Abs(op.Rect.Y-b.Y) < 0.01 &&
			math.Abs(op.Rect.W-b.W) < 0.01 && math.Abs(op.Rect.H-b.H) < 0.01 &&
			op.Color == want {
			return true
		}
	}
	return false
}

func textOp(tt *ui.Tester, text string) (ui.Op, bool) {
	for _, op := range tt.Scene().Ops {
		if (op.Kind == ui.OpText || op.Kind == ui.OpTextMono) && op.Text == text {
			return op, true
		}
	}
	return ui.Op{}, false
}
