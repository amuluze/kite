//go:build darwin && !ios

package kite

import "testing"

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
