package feedback

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestSpinnerDeterministicStaticDrawingAndAX(t *testing.T) {
	var node *ui.Node
	tt := ui.NewTester(func() {
		node = Spinner(SpinnerOptions{})
	}, 200, 120)
	m := ui.DefaultTheme.Metrics
	b := requireBounds(t, node)
	if !approx(b.W, m.ControlHeight) || !approx(b.H, m.ControlHeight) {
		t.Fatalf("default spinner size = %+v, want %+v", b, m.ControlHeight)
	}
	paths := pathOps(tt.Scene())
	if len(paths) != 2 {
		t.Fatalf("static spinner should draw track and arc paths, got %d", len(paths))
	}
	if paths[0].style.StrokeColor != ui.DefaultTheme.Track || !approx(paths[0].style.StrokeWidth, m.SpaceXS) {
		t.Fatalf("spinner track style mismatch: %+v", paths[0].style)
	}
	if paths[1].style.StrokeColor != ui.DefaultTheme.Accent || !approx(paths[1].style.StrokeWidth, m.SpaceXS) {
		t.Fatalf("spinner arc style mismatch: %+v", paths[1].style)
	}
	if paths[1].style.LineCap != ui.CapRound {
		t.Fatalf("spinner arc should use round caps, got %v", paths[1].style.LineCap)
	}
	if paths[0].path.Empty() || paths[1].path.Empty() {
		t.Fatal("spinner track and arc paths must contain geometry")
	}
	ax := tt.FindAX(ui.AXRoleProgress, "Loading")
	if len(ax) != 1 || !ax[0].Enabled {
		t.Fatalf("spinner AX progress node mismatch: %+v", ax)
	}

	// Repeated scene builds remain identical (no frame animation).
	h0 := paths[1].path.Hash()
	tt2 := ui.NewTester(func() {
		Spinner(SpinnerOptions{})
	}, 200, 120)
	h1 := pathOps(tt2.Scene())[1].path.Hash()
	if h0 != h1 {
		t.Fatal("static spinner geometry must be deterministic across builds")
	}
}

func TestSpinnerOptionsBoundaryAndDisabled(t *testing.T) {
	var node *ui.Node
	tt := ui.NewTester(func() {
		node = Spinner(SpinnerOptions{
			Size:      40,
			Thickness: 6,
			Phase:     0.5,
			Label:     "Busy",
			Disabled:  true,
		})
	}, 200, 120)
	b := requireBounds(t, node)
	if !approx(b.W, 40) || !approx(b.H, 40) {
		t.Fatalf("custom spinner size = %+v, want 40x40", b)
	}
	paths := pathOps(tt.Scene())
	if len(paths) != 2 || !approx(paths[0].style.StrokeWidth, 6) {
		t.Fatalf("custom spinner thickness not applied: %+v", paths)
	}
	if paths[0].style.StrokeColor != ui.DefaultTheme.SurfaceAlt || paths[1].style.StrokeColor != ui.DefaultTheme.Muted {
		t.Fatalf("disabled spinner should use muted tokens, track=%+v arc=%+v", paths[0].style, paths[1].style)
	}
	ax := tt.FindAX(ui.AXRoleProgress, "Busy")
	if len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled spinner should be disabled in AX, got %+v", ax)
	}

	// Phase wraps modulo 1: 0 and 1.0 produce the same deterministic arc.
	arcHash := func(opts SpinnerOptions) uint64 {
		var n *ui.Node
		tr := ui.NewTester(func() { n = Spinner(opts) }, 120, 120)
		_ = n
		p := pathOps(tr.Scene())
		if len(p) != 2 {
			return 0
		}
		return p[1].path.Hash()
	}
	if arcHash(SpinnerOptions{Phase: 0}) != arcHash(SpinnerOptions{Phase: 1}) {
		t.Fatal("spinner phase should wrap modulo 1")
	}
	if arcHash(SpinnerOptions{Phase: -0.25}) != arcHash(SpinnerOptions{Phase: 0.75}) {
		t.Fatal("negative spinner phase should wrap modulo 1")
	}

	// Invalid/large values fall back or clamp without producing invalid geometry.
	var tiny *ui.Node
	tt3 := ui.NewTester(func() {
		tiny = Spinner(SpinnerOptions{Size: -10, Thickness: 3, Phase: math.NaN()})
	}, 120, 120)
	tb := requireBounds(t, tiny)
	if !approx(tb.W, ui.DefaultTheme.Metrics.ControlHeight) {
		t.Fatalf("invalid spinner size should fall back to metrics, got %+v", tb)
	}
	if p := pathOps(tt3.Scene()); len(p) != 2 || p[1].path.Empty() {
		t.Fatalf("fallback spinner must still draw both paths: %+v", p)
	}
}
