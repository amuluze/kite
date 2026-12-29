//go:build darwin && !ios

package app

import (
	"testing"

	"github.com/amuluze/kite/internal/macos"
	"github.com/amuluze/kite/ui"
)

func TestThemeForMode(t *testing.T) {
	cases := []struct {
		mode ThemeMode
		dark bool
		want ui.Theme
	}{
		{mode: ThemeSystem, dark: false, want: ui.DefaultTheme},
		{mode: ThemeSystem, dark: true, want: ui.DarkTheme},
		{mode: ThemeLight, dark: true, want: ui.DefaultTheme},
		{mode: ThemeDark, dark: false, want: ui.DarkTheme},
	}
	for _, tc := range cases {
		if got := themeForMode(tc.mode, tc.dark); got != tc.want {
			t.Fatalf("themeForMode(%d, %v) = %+v, want %+v", tc.mode, tc.dark, got, tc.want)
		}
	}
}

func TestWindowPinnedThemeModeSurvivesGlobalSetTheme(t *testing.T) {
	orig := ui.DefaultTheme
	defer ui.SetTheme(orig)
	eng := ui.NewEngine(func() {}, 120, 80)
	defer eng.Close()

	// Zero-value native Window skips native AppKit setters (ns == 0) while
	// exercising the real root Window.SetThemeMode -> Engine.SetTheme pin path.
	w := &Window{eng: eng, native: &macos.Window{}, mode: ThemeSystem}
	w.SetThemeMode(ThemeDark)

	lightCustom := orig
	lightCustom.Background = ui.Hex("#112233")
	ui.SetTheme(lightCustom)
	if w.ThemeMode() != ThemeDark {
		t.Fatalf("Window ThemeMode changed from pinned Dark to %v after global SetTheme", w.ThemeMode())
	}
	if !sceneHasRootBackground(eng.Scene(120, 80, 1), 120, 80, ui.DarkTheme.Background) {
		t.Fatalf("pinned ThemeDark engine background changed to %+v after global SetTheme", eng.LastScene().Ops[0].Color)
	}

	w.SetThemeMode(ThemeLight)
	darkCustom := ui.DarkTheme
	darkCustom.Background = ui.Hex("#445566")
	ui.SetTheme(darkCustom)
	// ThemeLight uses ui.DefaultTheme at switch time (now lightCustom), and then
	// pins it so a later global SetTheme(darkCustom) must not overwrite it.
	if w.ThemeMode() != ThemeLight || !sceneHasRootBackground(eng.Scene(120, 80, 1), 120, 80, lightCustom.Background) {
		t.Fatalf("pinned ThemeLight engine did not keep light default after later global SetTheme: mode=%v bg=%+v", w.ThemeMode(), eng.LastScene().Ops[0].Color)
	}
}

func sceneHasRootBackground(s ui.Scene, w, h float64, want ui.Color) bool {
	for _, op := range s.Ops {
		if op.Kind == ui.OpRect && op.Rect.W == w && op.Rect.H == h && op.Color == want {
			return true
		}
	}
	return false
}

func TestWindowThemeModeGetterAndClosedGuard(t *testing.T) {
	var nilW *Window
	if nilW.ThemeMode() != ThemeSystem {
		t.Fatal("nil Window ThemeMode should default to ThemeSystem")
	}
	nilW.SetThemeMode(ThemeDark) // must not panic

	w := &Window{mode: ThemeDark}
	if w.ThemeMode() != ThemeDark {
		t.Fatalf("Window ThemeMode = %v, want ThemeDark", w.ThemeMode())
	}
	w.closed.Store(true)
	w.SetThemeMode(ThemeLight) // closed window guard no-op
	if w.ThemeMode() != ThemeDark {
		t.Fatal("closed Window should not change ThemeMode")
	}
}
