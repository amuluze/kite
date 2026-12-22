//go:build darwin && !ios

package macos

import "testing"

func TestAppearanceNameDark(t *testing.T) {
	tests := []struct {
		name string
		dark bool
	}{
		{name: "NSAppearanceNameAqua", dark: false},
		{name: "NSAppearanceNameDarkAqua", dark: true},
		{name: "NSAppearanceNameAccessibilityHighContrastAqua", dark: false},
		{name: "NSAppearanceNameAccessibilityHighContrastDarkAqua", dark: true},
		{name: "", dark: false},
	}
	for _, tc := range tests {
		if got := appearanceNameDark(tc.name); got != tc.dark {
			t.Fatalf("appearanceNameDark(%q) = %v, want %v", tc.name, got, tc.dark)
		}
	}
}
