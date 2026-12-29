package display

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestCard(t *testing.T) {
	tt := ui.NewTester(func() {
		Card(func() {
			ui.Text("Body copy")
		}, CardOptions{Key: "card", Title: "Title", Subtitle: "Subtitle"}).Width(260)
	}, 300, 180)

	s := tt.Scene()
	for _, text := range []string{"Title", "Subtitle", "Body copy"} {
		if !tt.HasText(text) {
			t.Fatalf("Card missing text %q: %v", text, tt.Texts())
		}
	}
	node := tt.FindKey("card")
	if node == nil || node.Bounds().W <= 0 || node.Bounds().H <= 0 {
		t.Fatalf("card not laid out")
	}
	if !hasFillColorInRect(s, node.Bounds(), ui.DefaultTheme.Surface) {
		t.Fatalf("card missing surface fill")
	}
	if len(strokesInRect(s, node.Bounds())) == 0 {
		t.Fatalf("card missing border stroke")
	}
	titleOp := mustTextOp(t, s, "Title")
	if titleOp.Y < node.Bounds().Y+ui.DefaultTheme.Metrics.SpaceMD-1 {
		t.Fatalf("card did not apply default padding: titleY=%v card=%+v", titleOp.Y, node.Bounds())
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Title")
	if len(ax) != 1 || !ax[0].Enabled {
		t.Fatalf("card AX group = %+v, want one enabled group", ax)
	}

	padded := ui.NewTester(func() {
		Card(func() { ui.Text("Inside").Key("inside") }, CardOptions{Key: "padded", Padding: 24}).Width(200)
	}, 240, 160)
	card := padded.FindKey("padded")
	inner := padded.FindKey("inside")
	if card == nil || inner == nil || inner.Bounds().Y < card.Bounds().Y+23 {
		t.Fatalf("custom padding not applied: inner=%+v card=%+v", inner, card)
	}

	disabled := ui.NewTester(func() {
		Card(func() { ui.Text("Locked body") }, CardOptions{Key: "locked", Title: "Locked", Disabled: true})
	}, 200, 140)
	lockedAX := disabled.FindAX(ui.AXRoleGroup, "Locked")
	if len(lockedAX) != 1 || lockedAX[0].Enabled {
		t.Fatalf("disabled card AX = %+v, want disabled group", lockedAX)
	}

	empty := ui.NewTester(func() {
		Card(nil, CardOptions{Key: "empty"})
	}, 200, 120)
	if n := empty.FindKey("empty"); n == nil || n.Bounds().W <= 0 || n.Bounds().H <= 0 {
		t.Fatalf("empty card not laid out: %+v", n)
	}
}

func TestMetricCard(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Width(280).Children(func() {
			MetricCard(MetricCardOptions{
				Key:            "metric",
				Title:          "Revenue",
				Value:          "42.5",
				Prefix:         "$",
				Suffix:         "k",
				Subtitle:       "vs last month",
				Trend:          "+12%",
				TrendDirection: TrendUp,
				Footer:         "Updated now",
			})
		})
	}, 320, 260)

	s := tt.Scene()
	for _, text := range []string{"Revenue", "$", "42.5", "k", "vs last month", "+12%", "▲", "Updated now"} {
		if !tt.HasText(text) {
			t.Fatalf("MetricCard missing text %q: %v", text, tt.Texts())
		}
	}
	node := tt.FindKey("metric")
	if node == nil || node.Bounds().W <= 0 || node.Bounds().H <= 0 {
		t.Fatalf("metric card not laid out")
	}
	if !hasFillColorInRect(s, node.Bounds(), ui.DefaultTheme.Surface) {
		t.Fatalf("metric card missing surface fill")
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Revenue")
	found := false
	for _, a := range ax {
		if a.Value == "$42.5k" && a.Enabled {
			found = true
		}
	}
	if !found {
		t.Fatalf("MetricCard statistic AX value missing: %+v", ax)
	}

	edge := ui.NewTester(func() {
		MetricCard(MetricCardOptions{Key: "bare"})
	}, 200, 140)
	if n := edge.FindKey("bare"); n == nil || n.Bounds().W <= 0 || n.Bounds().H <= 0 {
		t.Fatalf("empty metric card not laid out: %+v", n)
	}
	if edge.HasText("Updated now") || edge.HasText("▲") {
		t.Fatalf("empty metric card rendered optional data: %v", edge.Texts())
	}
	down := ui.NewTester(func() {
		MetricCard(MetricCardOptions{Key: "down", Title: "Churn", Value: "3", Trend: "-1%", TrendDirection: TrendDown})
	}, 240, 180)
	if !down.HasText("▼") {
		t.Fatalf("down metric card missing ▼: %v", down.Texts())
	}
}
