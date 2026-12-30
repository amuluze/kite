package app

import "testing"

func TestSetMetalRendererNilWindowSafe(t *testing.T) {
	var w *Window
	if w.SetMetalRenderer(true) {
		t.Fatal("nil Window must not enable Metal renderer")
	}
	if w.SetMetalRenderer(false) {
		t.Fatal("nil Window must return false for SetMetalRenderer(false)")
	}
}
