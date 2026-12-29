package feedback

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestAlertKindsMapThemeTokensAndRenderContent(t *testing.T) {
	successToken := ui.Hex("#1a7f37")
	warningToken := ui.Hex("#9a6700")
	cases := []struct {
		name  string
		kind  Kind
		label string
		token ui.Color
	}{
		{"info", KindInfo, "Info", ui.DefaultTheme.Accent},
		{"success", KindSuccess, "Success", successToken},
		{"warning", KindWarning, "Warning", warningToken},
		{"error", KindError, "Error", ui.DefaultTheme.Error},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var node *ui.Node
			tt := ui.NewTester(func() {
				node = Alert(AlertOptions{
					Kind:        tc.kind,
					Title:       "Disk space low",
					Description: "Free at least 2 GB before retrying.",
				})
			}, 360, 200)
			b := requireBounds(t, node)
			if b.W <= 100 {
				t.Fatalf("alert should fill available width, got %+v", b)
			}
			if !tt.HasTextContaining(tc.label) {
				t.Fatalf("missing semantic kind label %q in texts %v", tc.label, tt.Texts())
			}
			if !tt.HasTextContaining("Disk space low") {
				t.Fatalf("missing alert title in texts %v", tt.Texts())
			}
			if !tt.HasTextContaining("Free at least 2 GB") {
				t.Fatalf("missing alert description in texts %v", tt.Texts())
			}

			scene := tt.Scene()
			if !hasOp(scene, ui.OpRect, func(op ui.Op) bool { return op.Color == ui.DefaultTheme.Surface }) {
				t.Fatal("alert background should use the Surface theme token")
			}
			if !hasOp(scene, ui.OpStrokeRect, func(op ui.Op) bool {
				return op.Color == tc.token && op.Width == 1
			}) {
				t.Fatalf("alert border should use semantic token %+v, ops=%+v", tc.token, scene.Ops)
			}
			if !hasOp(scene, ui.OpText, func(op ui.Op) bool {
				return op.Text == tc.label && op.Color == tc.token
			}) {
				t.Fatalf("kind label text should use semantic token %+v", tc.token)
			}

			ax := tt.FindAX(ui.AXRoleStaticText, tc.label)
			if len(ax) != 1 || !ax[0].Enabled {
				t.Fatalf("expected enabled static text AX node for %q, got %+v", tc.label, ax)
			}
			if buttons := tt.FindAX(ui.AXRoleButton, ""); len(buttons) != 0 {
				t.Fatalf("alert must not render fake buttons, got %+v", buttons)
			}
		})
	}
}

func TestAlertBoundaryAndDarkTheme(t *testing.T) {
	var node *ui.Node
	tt := ui.NewTester(func() {
		node = Alert(AlertOptions{Kind: Kind(42)})
	}, 240, 120)
	requireBounds(t, node)
	if !tt.HasText("Info") {
		t.Fatalf("unknown kind should fall back to Info, texts=%v", tt.Texts())
	}
	if texts := tt.Texts(); len(texts) != 1 {
		t.Fatalf("empty title/description should render only semantic label, got %v", texts)
	}

	tt.Engine().SetTheme(ui.DarkTheme)
	tt.Scene()
	scene := tt.Scene()
	if !hasOp(scene, ui.OpStrokeRect, func(op ui.Op) bool { return op.Color == ui.DarkTheme.Accent }) {
		t.Fatalf("dark theme alert border should resolve to DarkTheme accent, ops=%+v", scene.Ops)
	}
	if !hasOp(scene, ui.OpRect, func(op ui.Op) bool { return op.Color == ui.DarkTheme.Surface }) {
		t.Fatal("dark theme alert background should resolve to DarkTheme surface")
	}
}
