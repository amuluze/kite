//go:build darwin && !ios

package kite

import "testing"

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
