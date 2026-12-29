package feedback

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestSkeletonStaticPlaceholderAndMetrics(t *testing.T) {
	var node *ui.Node
	tt := ui.NewTester(func() {
		node = Skeleton(SkeletonOptions{})
	}, 320, 120)
	m := ui.DefaultTheme.Metrics
	b := requireBounds(t, node)
	if !approx(b.W, m.SpaceLG*6) || !approx(b.H, m.SpaceMD) {
		t.Fatalf("default skeleton size = %+v, want %.1fx%.1f", b, m.SpaceLG*6, m.SpaceMD)
	}
	scene := tt.Scene()
	if !hasOp(scene, ui.OpRect, func(op ui.Op) bool {
		return op.Rect == b && op.Color == ui.DefaultTheme.SurfaceAlt && approx(op.Radius, m.RadiusSmall)
	}) {
		t.Fatalf("skeleton should paint SurfaceAlt rounded placeholder, ops=%+v", scene.Ops)
	}
	if texts := tt.Texts(); len(texts) != 0 {
		t.Fatalf("skeleton must be a static block with no text, got %v", texts)
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Loading")
	if len(ax) != 1 || !ax[0].Enabled || ax[0].Bounds != b {
		t.Fatalf("skeleton AX group mismatch: %+v bounds=%+v", ax, b)
	}
}

func TestSkeletonCustomSizeBoundaryAndDisabled(t *testing.T) {
	var node *ui.Node
	tt := ui.NewTester(func() {
		node = Skeleton(SkeletonOptions{
			Width:  120,
			Height: 18,
			Radius: 8,
			Label:  "Loading rows",
		})
	}, 320, 120)
	b := requireBounds(t, node)
	if !approx(b.W, 120) || !approx(b.H, 18) {
		t.Fatalf("custom skeleton size = %+v, want 120x18", b)
	}
	scene := tt.Scene()
	if !hasOp(scene, ui.OpRect, func(op ui.Op) bool {
		return op.Rect == b && approx(op.Radius, 8)
	}) {
		t.Fatalf("custom radius not painted, ops=%+v", scene.Ops)
	}
	if len(tt.FindAX(ui.AXRoleGroup, "Loading rows")) != 1 {
		t.Fatal("custom skeleton AX label missing")
	}

	var fallback *ui.Node
	tt2 := ui.NewTester(func() {
		fallback = Skeleton(SkeletonOptions{
			Width:    -4,
			Height:   math.NaN(),
			Radius:   -1,
			Label:    "Falling back",
			Disabled: true,
		})
	}, 320, 120)
	m := ui.DefaultTheme.Metrics
	fb := requireBounds(t, fallback)
	if !approx(fb.W, m.SpaceLG*6) || !approx(fb.H, m.SpaceMD) {
		t.Fatalf("invalid skeleton dimensions should fall back to metrics, got %+v", fb)
	}
	ax := tt2.FindAX(ui.AXRoleGroup, "Falling back")
	if len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled skeleton should be disabled in AX, got %+v", ax)
	}
}
