package media

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestImagePreviewOpenZoomCloseAndEscape(t *testing.T) {
	img := makeTestImage(t, 40, 20)
	open := ui.NewSignal(false)
	zoom := ui.NewSignal(1.0)
	var reasons []ui.DialogCloseReason
	tt := ui.NewTester(func() {
		ImagePreview(ImagePreviewOptions{
			Image:   img,
			Open:    open,
			Title:   "Photo",
			Zoom:    zoom,
			Key:     "pv",
			OnClose: func(r ui.DialogCloseReason) { reasons = append(reasons, r) },
		})
	}, 700, 600)
	defer tt.Engine().Close()
	tt.Scene()
	if tt.HasText("Photo") {
		t.Fatal("preview visible before open")
	}

	open.Set(true)
	tt.Pump()
	if !tt.HasText("Photo") || !tt.HasText("100%") {
		t.Fatalf("preview did not open: texts=%v", tt.Texts())
	}
	if vp := tt.FindKey("pv-viewport"); vp == nil {
		t.Fatal("missing preview viewport key")
	}
	// Zoom in/out buttons update the percentage and clamp.
	tt.ClickKey("pv-zoom-in")
	if !tt.HasText("125%") {
		t.Fatalf("zoom in text missing: %v", tt.Texts())
	}
	tt.ClickKey("pv-zoom-out")
	if !tt.HasText("100%") {
		t.Fatalf("zoom out text missing: %v", tt.Texts())
	}
	// Slider adjusts zoom; click center selects the midpoint.
	tt.ClickKey("pv-zoom")
	if zoom.Peek() <= 1 {
		t.Fatalf("slider did not increase zoom: %v", zoom.Peek())
	}
	if !tt.HasTextContaining("%") {
		t.Fatal("missing zoom percentage")
	}
	// External zoom is clamped to [min, max].
	zoom.Set(100)
	tt.Pump()
	if !tt.HasText("400%") {
		t.Fatalf("max zoom clamp text missing: %v", tt.Texts())
	}
	zoom.Set(-5)
	tt.Pump()
	if !tt.HasText("50%") {
		t.Fatalf("min zoom clamp text missing: %v", tt.Texts())
	}

	// Close button writes open false and reports a programmatic reason.
	tt.ClickKey("pv-close")
	tt.Pump()
	if open.Peek() || len(reasons) != 1 || reasons[0] != ui.DialogClosedProgrammatic {
		t.Fatalf("close button: open=%v reasons=%v", open.Peek(), reasons)
	}
	if tt.HasText("Photo") {
		t.Fatal("preview remained visible after close")
	}

	// Reopen and close with Escape through the core Dialog.
	open.Set(true)
	tt.Pump()
	if !tt.HasText("Photo") {
		t.Fatal("preview failed to reopen")
	}
	tt.Press("Escape")
	tt.Pump()
	if open.Peek() || len(reasons) != 2 || reasons[1] != ui.DialogClosedEscape {
		t.Fatalf("escape close: open=%v reasons=%v", open.Peek(), reasons)
	}

	// Header close button works too.
	open.Set(true)
	tt.Pump()
	tt.ClickKey("ui-dialog-close")
	tt.Pump()
	if open.Peek() || len(reasons) != 3 || reasons[2] != ui.DialogClosedProgrammatic {
		t.Fatalf("header close: open=%v reasons=%v", open.Peek(), reasons)
	}
}

func TestImagePreviewDisabledAndNilImage(t *testing.T) {
	open := ui.NewSignal(false)
	closed := 0
	tt := ui.NewTester(func() {
		ImagePreview(ImagePreviewOptions{
			Open:     open,
			Title:    "Blocked",
			Disabled: true,
			Key:      "pvd",
			OnClose:  func(ui.DialogCloseReason) { closed++ },
		})
	}, 500, 400)
	defer tt.Engine().Close()
	open.Set(true)
	tt.Pump()
	if tt.HasText("Blocked") || closed != 0 {
		t.Fatalf("disabled preview opened: texts=%v closed=%d", tt.Texts(), closed)
	}

	// Nil image is safe when opened.
	open2 := ui.NewSignal(false)
	ttNil := ui.NewTester(func() {
		ImagePreview(ImagePreviewOptions{Open: open2, Title: "Empty", Key: "pvn"})
	}, 500, 400)
	defer ttNil.Engine().Close()
	open2.Set(true)
	ttNil.Pump()
	if !ttNil.HasText("Empty") || !ttNil.HasText("100%") {
		t.Fatalf("nil-image preview failed: %v", ttNil.Texts())
	}
	ttNil.Press("Escape")
	ttNil.Pump()
	if open2.Peek() {
		t.Fatal("nil-image preview did not close on Escape")
	}
}
