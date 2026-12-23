//go:build darwin && !ios

package kite

import "testing"

func TestRootWindowClosedGuards(t *testing.T) {
	w := &Window{}
	w.closed.Store(true)
	if idx, err := w.Alert(AlertOptions{}); err == nil || idx != -1 {
		t.Fatalf("closed window Alert = (%d, %v), want error", idx, err)
	}
	// Closed guards must return without touching nil native pointers.
	w.Resize(100, 100)
	w.SetMinSize(100, 100)
	w.SetTitle("closed")
	w.Close()
}
