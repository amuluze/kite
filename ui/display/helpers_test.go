package display

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

func textOpsOf(s ui.Scene) []ui.Op {
	out := make([]ui.Op, 0, len(s.Ops))
	for _, op := range s.Ops {
		if op.Kind == ui.OpText || op.Kind == ui.OpTextMono {
			out = append(out, op)
		}
	}
	return out
}

func findTextOp(s ui.Scene, text string) (ui.Op, bool) {
	for _, op := range textOpsOf(s) {
		if op.Text == text {
			return op, true
		}
	}
	return ui.Op{}, false
}

func countTextOp(s ui.Scene, text string) int {
	n := 0
	for _, op := range textOpsOf(s) {
		if op.Text == text {
			n++
		}
	}
	return n
}

func hasTextContainingOp(s ui.Scene, sub string) bool {
	for _, op := range textOpsOf(s) {
		if len(op.Text) >= len(sub) && contains(op.Text, sub) {
			return true
		}
	}
	return false
}

func contains(s, sub string) bool {
	if len(sub) == 0 {
		return true
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func rectInside(outer, inner ui.Rect) bool {
	const eps = 1.0
	return inner.X >= outer.X-eps && inner.Y >= outer.Y-eps &&
		inner.X+inner.W <= outer.X+outer.W+eps &&
		inner.Y+inner.H <= outer.Y+outer.H+eps
}

func fillsInRect(s ui.Scene, bounds ui.Rect) []ui.Op {
	out := make([]ui.Op, 0)
	for _, op := range s.Ops {
		if op.Kind == ui.OpRect && rectInside(bounds, op.Rect) {
			out = append(out, op)
		}
	}
	return out
}

func strokesInRect(s ui.Scene, bounds ui.Rect) []ui.Op {
	out := make([]ui.Op, 0)
	for _, op := range s.Ops {
		if op.Kind == ui.OpStrokeRect && rectInside(bounds, op.Rect) {
			out = append(out, op)
		}
	}
	return out
}

func hasFillColorInRect(s ui.Scene, bounds ui.Rect, c ui.Color) bool {
	for _, op := range fillsInRect(s, bounds) {
		if op.Color == c {
			return true
		}
	}
	return false
}

func hasStroke(s ui.Scene, bounds ui.Rect, width float64, c ui.Color) bool {
	for _, op := range strokesInRect(s, bounds) {
		if op.Width == width && op.Color == c {
			return true
		}
	}
	return false
}

func approx(a, b float64) bool {
	return math.Abs(a-b) < 0.01
}

func mustTextOp(t *testing.T, s ui.Scene, text string) ui.Op {
	t.Helper()
	op, ok := findTextOp(s, text)
	if !ok {
		t.Fatalf("missing text op %q; texts=%v", text, textStrings(s))
	}
	return op
}

func textStrings(s ui.Scene) []string {
	ops := textOpsOf(s)
	out := make([]string, len(ops))
	for i, op := range ops {
		out[i] = op.Text
	}
	return out
}
