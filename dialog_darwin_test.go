//go:build darwin && !ios

package kite

import "testing"

func TestRootFileDialogWindowGuards(t *testing.T) {
	closedW := &Window{}
	closedW.closed.Store(true)
	for _, w := range []*Window{nil, {}, closedW} {
		if _, err := w.OpenFile(FileDialogOptions{}); err == nil {
			t.Fatal("unavailable window OpenFile should return error")
		}
		if _, err := w.SaveFile(FileDialogOptions{}); err == nil {
			t.Fatal("unavailable window SaveFile should return error")
		}
	}
}
