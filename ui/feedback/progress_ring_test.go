package feedback

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestProgressRingBindUpdateAndDrawOps(t *testing.T) {
	value := ui.NewSignal(25.0)
	var node *ui.Node
	tt := ui.NewTester(func() {
		node = ProgressRing(value, ProgressRingOptions{Label: "Sync"})
	}, 240, 160)
	m := ui.DefaultTheme.Metrics
	b := requireBounds(t, node)
	if !approx(b.W, m.ControlHeight*2) || !approx(b.H, m.ControlHeight*2) {
		t.Fatalf("default progress ring size = %+v, want %.1f", b, m.ControlHeight*2)
	}

	paths := pathOps(tt.Scene())
	if len(paths) != 2 {
		t.Fatalf("progress ring should draw track and arc paths, got %d", len(paths))
	}
	if paths[0].style.StrokeColor != ui.DefaultTheme.Track || paths[1].style.StrokeColor != ui.DefaultTheme.Accent {
		t.Fatalf("progress ring colors mismatch: track=%+v arc=%+v", paths[0].style, paths[1].style)
	}
	if !approx(paths[0].style.StrokeWidth, m.SpaceXS) {
		t.Fatalf("default thickness = %v, want %v", paths[0].style.StrokeWidth, m.SpaceXS)
	}
	ax := tt.FindAX(ui.AXRoleProgress, "Sync")
	if len(ax) != 1 || ax[0].Value != "25" || !ax[0].Enabled {
		t.Fatalf("initial progress AX mismatch: %+v", ax)
	}

	initialArcHash := paths[1].path.Hash()
	value.Set(75)
	paths2 := pathOps(tt.Scene())
	if len(paths2) != 2 {
		t.Fatalf("updated progress ring should still draw two paths, got %d", len(paths2))
	}
	if paths2[1].path.Hash() == initialArcHash {
		t.Fatal("progress arc geometry must change when bound signal changes")
	}
	ax = tt.FindAX(ui.AXRoleProgress, "Sync")
	if len(ax) != 1 || ax[0].Value != "75" {
		t.Fatalf("updated progress AX mismatch: %+v", ax)
	}

	// Zero progress draws only the track.
	value.Set(-10)
	paths3 := pathOps(tt.Scene())
	if len(paths3) != 1 {
		t.Fatalf("zero progress should draw only track path, got %d paths", len(paths3))
	}
	ax = tt.FindAX(ui.AXRoleProgress, "Sync")
	if len(ax) != 1 || ax[0].Value != "0" {
		t.Fatalf("clamped-zero progress AX mismatch: %+v", ax)
	}

	// Full progress clamps and draws a full ring.
	value.Set(1000)
	paths4 := pathOps(tt.Scene())
	if len(paths4) != 2 {
		t.Fatalf("full progress should draw track and arc, got %d", len(paths4))
	}
	ax = tt.FindAX(ui.AXRoleProgress, "Sync")
	if len(ax) != 1 || ax[0].Value != "100" {
		t.Fatalf("clamped-full progress AX mismatch: %+v", ax)
	}
}

func TestProgressRingRangeClampAndSources(t *testing.T) {
	t.Run("custom min max and swap", func(t *testing.T) {
		value := ui.NewSignal(30.0)
		tt := ui.NewTester(func() {
			ProgressRing(value, ProgressRingOptions{Min: 50, Max: 10, Label: "Range"})
		}, 200, 200)
		check := func(want string) {
			t.Helper()
			ax := tt.FindAX(ui.AXRoleProgress, "Range")
			if len(ax) != 1 || ax[0].Value != want {
				t.Fatalf("AX value = %+v, want %q", ax, want)
			}
		}
		tt.Scene()
		check("30")
		value.Set(5)
		tt.Scene()
		check("10")
		value.Set(80)
		tt.Scene()
		check("50")
		value.Set(math.NaN())
		tt.Scene()
		check("10")
	})

	t.Run("int signal and func source", func(t *testing.T) {
		sig := ui.NewSignal(40)
		tt := ui.NewTester(func() {
			ProgressRing(sig, ProgressRingOptions{Label: "Count"})
		}, 200, 200)
		ax := tt.FindAX(ui.AXRoleProgress, "Count")
		if len(ax) != 1 || ax[0].Value != "40" {
			t.Fatalf("int signal progress AX mismatch: %+v", ax)
		}
		sig.Set(120)
		ax = tt.FindAX(ui.AXRoleProgress, "Count")
		if len(ax) != 1 || ax[0].Value != "100" {
			t.Fatalf("int signal clamp mismatch: %+v", ax)
		}

		base := ui.NewSignal(25.0)
		tt2 := ui.NewTester(func() {
			ProgressRing(func() float64 { return base.Get() * 2 }, ProgressRingOptions{Label: "Derived"})
		}, 200, 200)
		ax = tt2.FindAX(ui.AXRoleProgress, "Derived")
		if len(ax) != 1 || ax[0].Value != "50" {
			t.Fatalf("func source progress AX mismatch: %+v", ax)
		}
		base.Set(30)
		ax = tt2.FindAX(ui.AXRoleProgress, "Derived")
		if len(ax) != 1 || ax[0].Value != "60" {
			t.Fatalf("func source update mismatch: %+v", ax)
		}
	})

	t.Run("equal range and static literal", func(t *testing.T) {
		tt := ui.NewTester(func() {
			ProgressRing(0, ProgressRingOptions{Min: 20, Max: 20, Label: "Equal"})
		}, 200, 200)
		ax := tt.FindAX(ui.AXRoleProgress, "Equal")
		if len(ax) != 1 || ax[0].Value != "20" {
			t.Fatalf("equal range should clamp to the single bound, got %+v", ax)
		}
		if paths := pathOps(tt.Scene()); len(paths) != 1 {
			t.Fatalf("equal range should draw track only, got %d", len(paths))
		}
	})
}

func TestProgressRingOptionsDisabledAndGeometry(t *testing.T) {
	value := ui.NewSignal(50.0)
	var node *ui.Node
	tt := ui.NewTester(func() {
		node = ProgressRing(value, ProgressRingOptions{
			Size:      80,
			Thickness: 6,
			Label:     "Sync",
			Disabled:  true,
		})
	}, 240, 200)
	b := requireBounds(t, node)
	if !approx(b.W, 80) || !approx(b.H, 80) {
		t.Fatalf("custom progress ring size = %+v, want 80x80", b)
	}
	paths := pathOps(tt.Scene())
	if len(paths) != 2 {
		t.Fatalf("expected track and arc, got %d", len(paths))
	}
	if !approx(paths[0].style.StrokeWidth, 6) {
		t.Fatalf("custom thickness = %v, want 6", paths[0].style.StrokeWidth)
	}
	if paths[0].style.StrokeColor != ui.DefaultTheme.SurfaceAlt || paths[1].style.StrokeColor != ui.DefaultTheme.Muted {
		t.Fatalf("disabled ring colors mismatch: track=%+v arc=%+v", paths[0].style, paths[1].style)
	}
	ax := tt.FindAX(ui.AXRoleProgress, "Sync")
	if len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled ring should be disabled in AX, got %+v", ax)
	}
	if ax[0].Value != "50" {
		t.Fatalf("disabled ring should keep showing value, got %+v", ax)
	}
}
