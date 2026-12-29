package navigation

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestTimelineContentStatusGlyphsAndThemeMapping(t *testing.T) {
	tt := ui.NewTester(func() {
		Timeline(TimelineOptions{
			Key: "tl",
			Events: []TimelineEvent{
				{Time: "09:00", Title: "Queued", Description: "Build requested", Status: TimelineAccent},
				{Time: "09:05", Title: "Built", Description: "Artifacts ready", Status: TimelineSuccess},
				{Time: "09:10", Title: "Warning", Description: "Cache missed", Status: TimelineWarning},
				{Time: "09:15", Title: "Failed", Description: "Upload failed", Status: TimelineError},
				{Time: "09:20", Title: "Unknown", Description: "Fallback status", Status: TimelineStatus(99)},
			},
		})
	}, 420, 560)
	defer tt.Engine().Close()

	for _, want := range []string{
		"09:00", "Queued", "Build requested", "Active",
		"09:05", "Built", "Artifacts ready", "Completed",
		"09:10", "Warning", "Cache missed",
		"09:15", "Failed", "Upload failed",
		"09:20", "Unknown", "Fallback status",
		"•", "✓", "!", "×",
	} {
		if !tt.HasText(want) {
			t.Fatalf("timeline text %q missing: %v", want, tt.Texts())
		}
	}
	if ax := axByTarget(t, tt, tt.FindKey("tl")); ax.Role != ui.AXRoleGroup || ax.Label != "Timeline" {
		t.Fatalf("timeline root AX = %+v", ax)
	}

	// Light theme semantic colors for each status dot.
	wantLight := []ui.Color{
		ui.DefaultTheme.Accent,
		ui.Hex("#1a7f37"),
		ui.Hex("#9a6700"),
		ui.DefaultTheme.Error,
		ui.DefaultTheme.Accent,
	}
	for i, want := range wantLight {
		dot := tt.FindKey(indexedKey("tl", "dot", i))
		if !rectHasColor(tt, dot, want) {
			t.Fatalf("light dot %d color mismatch, want %v", i, want)
		}
	}

	// Switching the engine theme resolves the same tokens to dark variants.
	tt.Engine().SetTheme(ui.DarkTheme)
	tt.Scene()
	wantDark := []ui.Color{
		ui.DarkTheme.Accent,
		ui.Hex("#3fb950"),
		ui.Hex("#d29922"),
		ui.DarkTheme.Error,
		ui.DarkTheme.Accent,
	}
	for i, want := range wantDark {
		dot := tt.FindKey(indexedKey("tl", "dot", i))
		if !rectHasColor(tt, dot, want) {
			t.Fatalf("dark dot %d color mismatch, want %v", i, want)
		}
	}

	// Per-event keys carry the event text; background glyph stays visible.
	if op, ok := textOp(tt, "✓"); !ok || op.Color != ui.DefaultTheme.OnAccent {
		t.Fatalf("status glyph color/size mismatch: %+v", op)
	}
}

func TestTimelineEmptyAndLabels(t *testing.T) {
	tt := ui.NewTester(func() {
		Timeline(TimelineOptions{Key: "empty-tl", Label: "Activity"})
	}, 320, 200)
	defer tt.Engine().Close()

	if !tt.HasText("No events") {
		t.Fatalf("empty timeline should render No events: %v", tt.Texts())
	}
	if ax := axByTarget(t, tt, tt.FindKey("empty-tl")); ax.Label != "Activity" || ax.Role != ui.AXRoleGroup {
		t.Fatalf("empty timeline AX = %+v", ax)
	}
}
