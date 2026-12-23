package main

import (
	"strings"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestGalleryDropZoneReceivesFiles(t *testing.T) {
	s := newGalleryState()
	s.tab.Set("text")
	tt := ui.NewTester(galleryView(s, nil), 900, 700)
	eng := tt.Engine()
	tt.Scene()

	dz := tt.FindKey("dropzone")
	b := dz.Bounds()
	if !eng.HandleFilesDragMove(b.X+20, b.Y+30) {
		t.Fatal("expected gallery dropzone to accept file drag")
	}
	if !eng.HandleDropFiles(b.X+20, b.Y+30, []string{"/tmp/notes.md", "/tmp/pic.png"}) {
		t.Fatal("gallery dropzone HandleDropFiles returned false")
	}
	if !strings.Contains(s.dropped.Peek(), "notes.md") || !strings.Contains(s.dropped.Peek(), "pic.png") {
		t.Fatalf("gallery dropped signal = %q, want both paths", s.dropped.Peek())
	}
	found := false
	for _, txt := range tt.Texts() {
		if strings.Contains(txt, "notes.md") {
			found = true
		}
	}
	if !found {
		t.Fatalf("gallery drop label not updated in scene: %v", tt.Texts())
	}
}
