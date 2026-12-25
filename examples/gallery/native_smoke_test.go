//go:build darwin && !ios

package main

import (
	"testing"

	"github.com/amuluze/kite/internal/macos"
	"github.com/amuluze/kite/ui"
)

func TestGalleryNativeCoreTextLayoutAcrossAllTabs(t *testing.T) {
	// Load CoreText/AppKit purego bindings without creating NSApplication or
	// reading the real system pasteboard.
	macos.EnsureLoaded()
	s := newGalleryState()
	tt := ui.NewTester(galleryView(s, nil), 820, 620)
	eng := tt.Engine()
	eng.SetTextMeasurer(macos.TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)

	for _, tab := range []string{"controls", "text", "layout", "tools"} {
		s.tab.Set(tab)
		scene := tt.Scene()
		if len(scene.Ops) < 20 {
			t.Fatalf("tab %q produced only %d scene ops under CoreText layout", tab, len(scene.Ops))
		}
		if len(tt.Texts()) == 0 {
			t.Fatalf("tab %q produced no text ops under CoreText layout", tab)
		}
	}
}
