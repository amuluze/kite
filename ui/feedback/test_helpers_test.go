package feedback

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

type pathOp struct {
	op    ui.Op
	path  ui.Path
	style ui.PathStyle
}

func pathOps(scene ui.Scene) []pathOp {
	var out []pathOp
	for _, op := range scene.Ops {
		if op.Kind != ui.OpPath {
			continue
		}
		if op.Ref < 0 || op.Ref >= len(scene.Paths) || op.Ref >= len(scene.PathStyles) {
			continue
		}
		out = append(out, pathOp{op: op, path: scene.Paths[op.Ref], style: scene.PathStyles[op.Ref]})
	}
	return out
}

func hasOp(scene ui.Scene, kind ui.OpKind, match func(ui.Op) bool) bool {
	for _, op := range scene.Ops {
		if op.Kind == kind && match(op) {
			return true
		}
	}
	return false
}

func textOp(scene ui.Scene, text string) (ui.Op, bool) {
	for _, op := range scene.Ops {
		if op.Kind == ui.OpText && op.Text == text {
			return op, true
		}
	}
	return ui.Op{}, false
}

func approx(a, b float64) bool {
	const eps = 1e-6
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= eps
}

func requireBounds(t *testing.T, node *ui.Node) ui.Rect {
	t.Helper()
	if node == nil {
		t.Fatal("expected non-nil node")
	}
	b := node.Bounds()
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("node bounds must be measurable, got %+v", b)
	}
	return b
}
