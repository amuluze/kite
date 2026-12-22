//go:build darwin && !ios

package kite

import (
	"testing"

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
