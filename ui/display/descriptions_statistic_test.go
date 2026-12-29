package display

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestDescriptions(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Width(320).Children(func() {
			Descriptions([]DescriptionItem{
				{Label: "Name", Value: "Kite"},
				{Label: "Version", Value: "1.0"},
				{Label: "Missing", Value: ""},
				{Label: "Engine", Value: "Pure Go"},
			}, DescriptionsOptions{Key: "desc", Columns: 2, Bordered: true, Title: "Details"})
		})
	}, 360, 240)

	s := tt.Scene()
	for _, text := range []string{"Details", "Name", "Kite", "Version", "1.0", "Missing", "—", "Engine", "Pure Go"} {
		if !tt.HasText(text) {
			t.Fatalf("Descriptions missing text %q: %v", text, tt.Texts())
		}
	}
	nameOp := mustTextOp(t, s, "Name")
	versionOp := mustTextOp(t, s, "Version")
	missingOp := mustTextOp(t, s, "Missing")
	if versionOp.X <= nameOp.X {
		t.Fatalf("two-column descriptions did not place Version beside Name: name=%v version=%v", nameOp.X, versionOp.X)
	}
	if missingOp.Y <= nameOp.Y {
		t.Fatalf("third item should wrap to a new row: nameY=%v missingY=%v", nameOp.Y, missingOp.Y)
	}
	node := tt.FindKey("desc")
	if node == nil || node.Bounds().W <= 0 || node.Bounds().H <= 0 {
		t.Fatalf("Descriptions not laid out")
	}
	surface := 0
	strokes := 0
	for _, op := range fillsInRect(s, node.Bounds()) {
		if op.Color == ui.DefaultTheme.Surface {
			surface++
		}
	}
	for _, op := range strokesInRect(s, node.Bounds()) {
		if op.Color == ui.DefaultTheme.Border {
			strokes++
		}
	}
	if surface < 3 || strokes < 3 {
		t.Fatalf("bordered descriptions cells: surface=%d strokes=%d, want >= 3 each", surface, strokes)
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Details")
	if len(ax) != 1 || !ax[0].Enabled {
		t.Fatalf("Descriptions AX = %+v", ax)
	}

	// Columns <= 0 falls back to a single column.
	single := ui.NewTester(func() {
		ui.Column().Width(240).Children(func() {
			Descriptions([]DescriptionItem{
				{Label: "First", Value: "A"},
				{Label: "Second", Value: "B"},
			}, DescriptionsOptions{Columns: 0, Key: "single"})
		})
	}, 280, 180)
	s1 := single.Scene()
	first := mustTextOp(t, s1, "First")
	second := mustTextOp(t, s1, "Second")
	if second.Y <= first.Y {
		t.Fatalf("single column descriptions did not stack: firstY=%v secondY=%v", first.Y, second.Y)
	}
	if len(single.FindAX(ui.AXRoleGroup, "Descriptions")) != 1 {
		t.Fatalf("default descriptions AX label missing")
	}

	empty := ui.NewTester(func() {
		Descriptions(nil, DescriptionsOptions{Key: "empty", Title: "Nothing"})
	}, 200, 100)
	if !empty.HasText("Nothing") {
		t.Fatalf("empty descriptions title missing")
	}
	if n := empty.FindKey("empty"); n == nil {
		t.Fatalf("empty descriptions missing")
	}
}

func TestStatistic(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Width(260).Gap(10).Children(func() {
			Statistic("128", StatisticOptions{
				Key: "users", Title: "Users", Prefix: "#", Suffix: " active",
				Trend: "+12%", TrendDirection: TrendUp,
			})
			Statistic("9", StatisticOptions{
				Key: "errors", Title: "Errors", Trend: "-4%", TrendDirection: TrendDown,
			})
			Statistic("7", StatisticOptions{
				Key: "docs", Title: "Docs", Trend: "0%", TrendDirection: TrendNeutral,
			})
			Statistic("5", StatisticOptions{Key: "plain"})
		})
	}, 300, 320)

	s := tt.Scene()
	for _, text := range []string{"Users", "#", "128", " active", "+12%", "▲", "Errors", "▼", "Docs", "–"} {
		if !tt.HasText(text) {
			t.Fatalf("Statistic missing text %q: %v", text, tt.Texts())
		}
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Users")
	if len(ax) != 1 || ax[0].Value != "#128 active" || !ax[0].Enabled {
		t.Fatalf("Statistic AX = %+v", ax)
	}
	plainAX := tt.FindAX(ui.AXRoleGroup, "Statistic")
	if len(plainAX) != 1 || plainAX[0].Value != "5" {
		t.Fatalf("default Statistic AX = %+v", plainAX)
	}
	users := tt.FindKey("users")
	errors := tt.FindKey("errors")
	if users == nil || errors == nil || users.Bounds().Y >= errors.Bounds().Y {
		t.Fatalf("Statistic nodes not laid out vertically: users=%+v errors=%+v", users, errors)
	}
	valueOp := mustTextOp(t, s, "128")
	if valueOp.FontSize != ui.DefaultTheme.Metrics.FontSizeTitle || valueOp.FontWeight != ui.WeightBold {
		t.Fatalf("Statistic value style = %+v", valueOp)
	}
	titleOp := mustTextOp(t, s, "Users")
	if titleOp.Color != ui.DefaultTheme.Muted || titleOp.FontSize != ui.DefaultTheme.Metrics.FontSizeCaption {
		t.Fatalf("Statistic title style = %+v", titleOp)
	}
}
