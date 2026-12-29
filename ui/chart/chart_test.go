package chart

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestChartAreaBarRenderAndInteract(t *testing.T) {
	data := ChartData{
		Labels: []string{"Mon", "Tue", "Wed"},
		Series: []Series{{Name: "Sales", Values: []float64{2, 4, 3}}},
	}
	makers := []struct {
		name string
		fn   func(ChartData, ...ChartOptions) *ui.Node
	}{
		{"Chart", Chart},
		{"ChartArea", ChartArea},
		{"ChartBar", ChartBar},
	}
	for _, tc := range makers {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				tc.fn(data, ChartOptions{Title: "Weekly " + tc.name, Label: "Sales chart", Width: 360, Height: 220})
			}, 480, 320)
			defer tt.Engine().Close()
			sc := tt.Scene()
			if len(sc.Ops) < 5 {
				t.Fatalf("scene has %d ops, want populated canvas output", len(sc.Ops))
			}
			node := tt.FindKey("")
			_ = node
			if !tt.HasText("Weekly "+tc.name) || !tt.HasText("Mon") || !tt.HasText("Wed") || !tt.HasText("Sales") {
				t.Fatalf("chart text missing: %v", tt.Texts())
			}
			axList := tt.FindAX(ui.AXRoleGroup, "Sales chart")
			if len(axList) == 0 {
				t.Fatalf("chart accessibility node missing: %+v", tt.Engine().AccessibilitySnapshot())
			}
			ax := axList[0]
			if ax.Value == "" {
				t.Fatal("chart accessibility value empty")
			}
			eng := tt.Engine()
			if !eng.AccessibilityNodeAction(ax.Target(), "focus") {
				t.Fatal("could not focus chart")
			}
			tt.Press("Right")
			tt.Scene()
			after := tt.FindAX(ui.AXRoleGroup, "Sales chart")[0]
			if after.Value == ax.Value {
				t.Fatalf("keyboard inspection did not update value: %q", after.Value)
			}
			tt.Press("Escape")
			tt.Scene()
			if got := tt.FindAX(ui.AXRoleGroup, "Sales chart")[0].Value; got != ax.Value {
				t.Fatalf("Escape did not clear active point: %q", got)
			}
		})
	}

	tt := ui.NewTester(func() {
		Chart(ChartData{}, ChartOptions{Title: "Empty chart", Width: 240, Height: 140})
	}, 360, 240)
	defer tt.Engine().Close()
	if !tt.HasText("No data") {
		t.Fatalf("empty chart missing No data: %v", tt.Texts())
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Empty chart")
	if len(ax) == 0 || ax[0].Value != "No data" {
		t.Fatalf("empty chart accessibility = %+v", ax)
	}

	// Size clamping below the documented minimum.
	small := ui.NewTester(func() {
		Chart(data, ChartOptions{Width: 10, Height: 10})
	}, 360, 240)
	defer small.Engine().Close()
	small.Scene()
	var chartNode *ui.Node
	if len(small.FindAX(ui.AXRoleGroup, "Chart")) == 0 {
		t.Fatal("small chart accessibility node missing")
	}
	chartNode = small.FindAX(ui.AXRoleGroup, "Chart")[0].Target()
	if chartNode.Bounds().W != chartMinWidth || chartNode.Bounds().H != chartMinHeight {
		t.Fatalf("clamped chart bounds = %+v, want %vx%v", chartNode.Bounds(), chartMinWidth, chartMinHeight)
	}
}

func TestChartDownsampleProperties(t *testing.T) {
	values := []float64{0, 5, -4, 12, 3, 9, -8, 7, 1, 20}
	out := ChartDownsample(values, 6)
	if len(out) > 6 || len(out) < 4 {
		t.Fatalf("downsample length = %d, want <= 6", len(out))
	}
	if out[0] != values[0] || out[len(out)-1] != values[len(values)-1] {
		t.Fatalf("downsample endpoints = %v .. %v", out[0], out[len(out)-1])
	}
	hasMax, hasMin := false, false
	for _, v := range out {
		if v == 20 {
			hasMax = true
		}
		if v == -8 {
			hasMin = true
		}
	}
	if !hasMax || !hasMin {
		t.Fatalf("downsample lost extrema: %v", out)
	}
	again := ChartDownsample(values, 6)
	for i := range out {
		if out[i] != again[i] {
			t.Fatal("ChartDownsample is not deterministic")
		}
	}
	if got := ChartDownsample(values, 1); len(got) != 1 || got[0] != values[0] {
		t.Fatalf("target 1 got %v", got)
	}
	if ChartDownsample(values, 0) != nil {
		t.Fatal("target 0 must return nil")
	}
	copyIn := append([]float64(nil), values...)
	same := ChartDownsample(copyIn, len(copyIn)+2)
	same[0] = 999
	if copyIn[0] == 999 {
		t.Fatal("ChartDownsample aliased input slice")
	}
	withNaN := ChartDownsample([]float64{math.NaN(), 1, math.Inf(1), 2}, 4)
	if len(withNaN) == 0 {
		t.Fatal("NaN input produced empty result")
	}
}

func TestGraphRenderSelectAndEmpty(t *testing.T) {
	selected := ui.NewSignal("")
	var picked GraphNode
	tt := ui.NewTester(func() {
		Graph(
			[]GraphNode{
				{ID: "a", Label: "Alpha", X: 0.2, Y: 0.3},
				{ID: "b", Label: "Beta", X: 0.7, Y: 0.6},
			},
			[]GraphEdge{{From: "a", To: "b"}},
			GraphOptions{Title: "Dependency graph", Label: "Deps", Selected: selected, OnSelect: func(n GraphNode) { picked = n }},
		)
	}, 440, 300)
	defer tt.Engine().Close()
	if !tt.HasText("Dependency graph") || !tt.HasText("Alpha") || !tt.HasText("Beta") {
		t.Fatalf("graph text missing: %v", tt.Texts())
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Deps")
	if len(ax) == 0 || ax[0].Value != "No selection" {
		t.Fatalf("graph accessibility = %+v", ax)
	}
	eng := tt.Engine()
	if !eng.AccessibilityNodeAction(ax[0].Target(), "focus") {
		t.Fatal("could not focus graph")
	}
	tt.Press("Right")
	tt.Scene()
	if selected.Peek() != "a" || picked.ID != "a" {
		t.Fatalf("first Right selection = %q / %+v", selected.Peek(), picked)
	}
	tt.Press("End")
	tt.Scene()
	if selected.Peek() != "b" || picked.ID != "b" {
		t.Fatalf("End selection = %q / %+v", selected.Peek(), picked)
	}
	if got := tt.FindAX(ui.AXRoleGroup, "Deps")[0].Value; got != "Beta" {
		t.Fatalf("graph accessibility selected label = %q", got)
	}

	empty := ui.NewTester(func() {
		Graph(nil, nil, GraphOptions{Title: "No graph", Label: "Empty deps"})
	}, 360, 260)
	defer empty.Engine().Close()
	if len(empty.Scene().Ops) < 1 || empty.FindAX(ui.AXRoleGroup, "Empty deps")[0].Value != "No nodes" {
		t.Fatalf("empty graph scene/accessibility mismatch: ops=%d", len(empty.Scene().Ops))
	}
	if !empty.HasText("No nodes") {
		t.Fatalf("empty graph text missing: %v", empty.Texts())
	}
}
