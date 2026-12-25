//go:build darwin && !ios

package macos

import (
	"fmt"
	"testing"
)

func TestBuildAlertConfigurationAndButtonMapping(t *testing.T) {
	// -[NSAlert init] loads an AppKit NIB containing an NSPanel; macOS enforces
	// main-thread NSWindow instantiation (throws on macOS 15 Intel CI off-main).
	runMainThreadUnitChild(t, "alert-config")
	load()

	for _, tc := range []struct {
		resp, count, want int
	}{
		{nsAlertFirstButtonReturn, 2, 0},
		{nsAlertFirstButtonReturn + 1, 2, 1},
		{1, 1, 0}, // NSModalResponseOK single-button fallback
		{0, 1, -1},
		{-1000, 3, -1},
		{nsAlertFirstButtonReturn + 2, 2, -1},
	} {
		if got := alertButtonIndex(tc.resp, tc.count); got != tc.want {
			t.Fatalf("alertButtonIndex(%d, %d) = %d, want %d", tc.resp, tc.count, got, tc.want)
		}
	}

	var nilW *Window
	if _, err := nilW.Alert(AlertSpec{}); err == nil {
		t.Fatal("nil window Alert should fail")
	}
	if _, err := (&Window{}).Alert(AlertSpec{}); err == nil {
		t.Fatal("zero window Alert should fail")
	}
	if !isMainThread() {
		fake := &Window{ns: 1}
		if _, err := fake.Alert(AlertSpec{}); err == nil {
			t.Fatal("non-main Alert should fail before touching AppKit")
		}
	}
}

// checkAlertConfiguration runs on the initial OS thread via runMainThreadUnitChild.
func checkAlertConfiguration() error {
	a, count := buildAlert(AlertSpec{
		Title:   "Delete File?",
		Message: "This action cannot be undone.",
		Buttons: []string{"Delete", "Cancel"},
		Style:   nsAlertStyleWarning,
	})
	defer release(a)
	if a == 0 || count != 2 {
		return fmt.Errorf("buildAlert = %v count %d, want 2 buttons", a, count)
	}
	if got := goString(send(a, "messageText")); got != "Delete File?" {
		return fmt.Errorf("messageText = %q, want Delete File?", got)
	}
	if got := goString(send(a, "informativeText")); got != "This action cannot be undone." {
		return fmt.Errorf("informativeText = %q", got)
	}
	if got := sendInt(a, "alertStyle"); got != nsAlertStyleWarning {
		return fmt.Errorf("alertStyle = %d, want %d", got, nsAlertStyleWarning)
	}
	btns := send(a, "buttons")
	if btns == 0 || sendInt(btns, "count") != 2 {
		return fmt.Errorf("NSAlert buttons array has wrong count")
	}
	b0 := send(btns, "objectAtIndex:", 0)
	b1 := send(btns, "objectAtIndex:", 1)
	if goString(send(b0, "title")) != "Delete" || goString(send(b1, "title")) != "Cancel" {
		return fmt.Errorf("button titles = %q / %q", goString(send(b0, "title")), goString(send(b1, "title")))
	}

	// Empty Buttons defaults to a single OK button.
	okAlert, okCount := buildAlert(AlertSpec{Title: "Done"})
	defer release(okAlert)
	if okCount != 1 {
		return fmt.Errorf("default button count = %d, want 1", okCount)
	}
	okBtns := send(okAlert, "buttons")
	ok0 := send(okBtns, "objectAtIndex:", 0)
	if goString(send(ok0, "title")) != "OK" {
		return fmt.Errorf("default button title = %q, want OK", goString(send(ok0, "title")))
	}
	return nil
}
