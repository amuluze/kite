//go:build darwin && !ios

package kite

import "testing"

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
