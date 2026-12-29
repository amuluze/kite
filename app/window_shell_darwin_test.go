//go:build darwin && !ios

package app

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

func TestWindowTitleBarStyleGetterAndClosedGuard(t *testing.T) {
	var nilW *Window
	if nilW.TitleBarStyle() != TitleBarDefault {
		t.Fatal("nil Window TitleBarStyle should default to TitleBarDefault")
	}
	nilW.SetTitleBarStyle(TitleBarHidden)
	w := &Window{titleBarMode: TitleBarHidden}
	if w.TitleBarStyle() != TitleBarHidden {
		t.Fatalf("TitleBarStyle = %v, want TitleBarHidden", w.TitleBarStyle())
	}
	w.closed.Store(true)
	w.SetTitleBarStyle(TitleBarDefault)
	if w.TitleBarStyle() != TitleBarHidden {
		t.Fatal("closed Window should not change TitleBarStyle")
	}
}

func TestAlertStyleMappingAndUnavailableWindow(t *testing.T) {
	if alertStyleValue(AlertInfo) != 1 || alertStyleValue(AlertWarning) != 0 || alertStyleValue(AlertCritical) != 2 {
		t.Fatalf("alert style mapping mismatch: %d/%d/%d", alertStyleValue(AlertInfo), alertStyleValue(AlertWarning), alertStyleValue(AlertCritical))
	}
	if idx, err := (*Window)(nil).Alert(AlertOptions{}); err == nil || idx != -1 {
		t.Fatalf("nil Window.Alert = %d, %v, want -1 and error", idx, err)
	}
	if idx, err := (&Window{}).Alert(AlertOptions{}); err == nil || idx != -1 {
		t.Fatalf("uninitialized Window.Alert = %d, %v, want -1 and error", idx, err)
	}
}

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
