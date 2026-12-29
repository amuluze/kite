package feedback

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestIndicatorCountMaxAndClickThrough(t *testing.T) {
	clicks := 0
	var btn *ui.Node
	var indicator *ui.Node
	tt := ui.NewTester(func() {
		indicator = Indicator(IndicatorOptions{Count: 5}, func() {
			btn = ui.Button("Inbox").Key("inbox").Width(100).OnClick(func() { clicks++ })
		})
	}, 240, 120)
	bb := requireBounds(t, btn)
	ib := requireBounds(t, indicator)
	if ib.W < bb.W || ib.H < bb.H {
		t.Fatalf("indicator wrapper %+v should cover child %+v", ib, bb)
	}
	if !tt.HasText("5") || !tt.HasText("Inbox") {
		t.Fatalf("indicator should render count and child text, texts=%v", tt.Texts())
	}
	axText := tt.FindAX(ui.AXRoleStaticText, "5")
	if len(axText) != 1 {
		t.Fatalf("count badge should expose static text AX node, got %+v", axText)
	}
	axBtn := tt.FindAX(ui.AXRoleButton, "Inbox")
	if len(axBtn) != 1 || !axBtn[0].Enabled {
		t.Fatalf("underlying button AX node mismatch: %+v", axBtn)
	}

	scene := tt.Scene()
	text, ok := textOp(scene, "5")
	if !ok {
		t.Fatal("count text draw op missing")
	}
	// The count badge sits over the top-right of the child; clicking it must hit the button below.
	cx, cy := text.X+1, text.Y-2
	if !bb.Contains(cx, cy) {
		t.Fatalf("badge point (%v,%v) should lie over child bounds %+v", cx, cy, bb)
	}
	tt.Click(cx, cy)
	if clicks != 1 {
		t.Fatalf("click through indicator badge should hit underlying button, clicks=%d", clicks)
	}
	if tt.FocusedKey() != "inbox" {
		t.Fatalf("underlying button should receive focus on click, focused=%q", tt.FocusedKey())
	}
	tt.Press("Enter")
	if clicks != 2 {
		t.Fatalf("keyboard activation of underlying button failed, clicks=%d", clicks)
	}
	if !hasOp(scene, ui.OpRect, func(op ui.Op) bool { return op.Color == ui.DefaultTheme.Accent }) {
		t.Fatal("count badge should use ThemeAccent background")
	}
}

func TestIndicatorDotClickThroughAndAX(t *testing.T) {
	clicks := 0
	var btn *ui.Node
	tt := ui.NewTester(func() {
		Indicator(IndicatorOptions{Dot: true, Kind: KindSuccess, Label: "Online"}, func() {
			btn = ui.Button("Profile").Key("profile").Width(100).OnClick(func() { clicks++ })
		})
	}, 240, 120)
	bb := requireBounds(t, btn)
	ax := tt.FindAX(ui.AXRoleGroup, "Online")
	if len(ax) != 1 || !ax[0].Enabled {
		t.Fatalf("dot should expose labeled enabled AX group, got %+v", ax)
	}
	dot := ax[0].Bounds
	if dot.W <= 0 || dot.H <= 0 || !bb.Contains(dot.X+dot.W/2, dot.Y+dot.H/2) {
		t.Fatalf("dot bounds %+v should overlap child bounds %+v", dot, bb)
	}
	successToken := ui.Hex("#1a7f37")
	if !hasOp(tt.Scene(), ui.OpRect, func(op ui.Op) bool {
		return op.Rect == dot && op.Color == successToken && approx(op.Radius, dot.W/2)
	}) {
		t.Fatalf("status dot should paint round ThemeSuccess token, dot=%+v ops=%+v", dot, tt.Scene().Ops)
	}
	// Click directly on the dot: it must reach the child, not be swallowed.
	tt.Click(dot.X+dot.W/2, dot.Y+dot.H/2)
	if clicks != 1 {
		t.Fatalf("click on status dot should hit underlying button, clicks=%d", clicks)
	}
	tt.Press("Tab")
	if tt.FocusedKey() != "profile" {
		t.Fatalf("indicator overlay must not add Tab stops, focused=%q", tt.FocusedKey())
	}
}

func TestIndicatorCountFormattingBoundaries(t *testing.T) {
	cases := []struct {
		name string
		opts IndicatorOptions
		want string
		no   string
	}{
		{"capped", IndicatorOptions{Count: 120, Max: 99}, "99+", "120"},
		{"default max", IndicatorOptions{Count: 150}, "99+", "150"},
		{"exact max", IndicatorOptions{Count: 99, Max: 99}, "99", "99+"},
		{"single", IndicatorOptions{Count: 1, Max: 1}, "1", "1+"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var node *ui.Node
			tt := ui.NewTester(func() {
				node = Indicator(tc.opts, func() { ui.Button("Inbox").Width(100) })
			}, 240, 120)
			requireBounds(t, node)
			if !tt.HasText(tc.want) {
				t.Fatalf("expected count text %q, texts=%v", tc.want, tt.Texts())
			}
			if tc.no != "" && tt.HasText(tc.no) {
				t.Fatalf("unexpected raw count text %q, texts=%v", tc.no, tt.Texts())
			}
			if len(tt.FindAX(ui.AXRoleStaticText, tc.want)) != 1 {
				t.Fatalf("count badge AX text %q missing", tc.want)
			}
		})
	}

	t.Run("zero and negative count render no badge", func(t *testing.T) {
		for _, count := range []int{0, -3} {
			var node *ui.Node
			tt := ui.NewTester(func() {
				node = Indicator(IndicatorOptions{Count: count}, func() { ui.Button("Inbox").Width(100) })
			}, 240, 120)
			requireBounds(t, node)
			if tt.HasText("0") || tt.HasText("-3") || len(tt.FindAX(ui.AXRoleGroup, "Status")) != 0 {
				t.Fatalf("count %d should not render a badge, texts=%v", count, tt.Texts())
			}
		}
	})

	t.Run("nil child still measurable", func(t *testing.T) {
		var node *ui.Node
		tt := ui.NewTester(func() {
			node = Indicator(IndicatorOptions{Count: 7}, nil)
		}, 240, 120)
		requireBounds(t, node)
		if !tt.HasText("7") {
			t.Fatalf("indicator with nil child should still draw badge, texts=%v", tt.Texts())
		}
	})
}
