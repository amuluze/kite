package ui

import "testing"

func testSceneTextColor(scene Scene, text string) (Color, bool) {
	for _, op := range scene.Ops {
		if (op.Kind == OpText || op.Kind == OpTextMono) && op.Text == text {
			return op.Color, true
		}
	}
	return Color{}, false
}

func TestSemanticThemeSuccessAndWarningFollowBackgroundLuminance(t *testing.T) {
	orig := DefaultTheme
	defer SetTheme(orig)
	SetTheme(DefaultTheme)

	tt := NewTester(func() {
		Column().Children(func() {
			Text("success").Foreground(ThemeSuccess).Key("success")
			Text("warning").Foreground(ThemeWarning).Key("warning")
		})
	}, 240, 120)

	assertColors := func(label string, wantSuccess, wantWarning Color) {
		t.Helper()
		scene := tt.Scene()
		gotSuccess, ok := testSceneTextColor(scene, "success")
		if !ok || gotSuccess != wantSuccess {
			t.Fatalf("%s ThemeSuccess op color = %+v (found=%v), want %+v", label, gotSuccess, ok, wantSuccess)
		}
		gotWarning, ok := testSceneTextColor(scene, "warning")
		if !ok || gotWarning != wantWarning {
			t.Fatalf("%s ThemeWarning op color = %+v (found=%v), want %+v", label, gotWarning, ok, wantWarning)
		}
	}

	assertColors("DefaultTheme", Hex("#1a7f37"), Hex("#9a6700"))

	SetTheme(DarkTheme)
	assertColors("DarkTheme", Hex("#3fb950"), Hex("#d29922"))
}
