//go:build darwin && !ios

package macos

import "errors"

const (
	nsAlertStyleWarning       = 0
	nsAlertStyleInformational = 1
	nsAlertStyleCritical      = 2
	nsAlertFirstButtonReturn  = 1000
)

// AlertSpec configures an AppKit NSAlert. Style is the AppKit NSAlertStyle raw
// value (0 warning, 1 informational, 2 critical).
type AlertSpec struct {
	Title   string
	Message string
	Buttons []string
	Style   uintptr
}

func buildAlert(spec AlertSpec) (alert id, count int) {
	buttons := spec.Buttons
	if len(buttons) == 0 {
		buttons = []string{"OK"}
	}
	withPool(func() {
		alert = send(send(class("NSAlert"), "alloc"), "init")
		title := nsString(spec.Title)
		send(alert, "setMessageText:", uintptr(title))
		release(title)
		msg := nsString(spec.Message)
		send(alert, "setInformativeText:", uintptr(msg))
		release(msg)
		send(alert, "setAlertStyle:", spec.Style)
		for _, label := range buttons {
			btnTitle := nsString(label)
			send(alert, "addButtonWithTitle:", uintptr(btnTitle))
			release(btnTitle)
		}
		count = len(buttons)
	})
	return alert, count
}

func alertButtonIndex(response, count int) int {
	if count <= 0 {
		return -1
	}
	if response >= nsAlertFirstButtonReturn && response < nsAlertFirstButtonReturn+count {
		return response - nsAlertFirstButtonReturn
	}
	// Single-button alerts can also report NSModalResponseOK (1).
	if response == 1 && count == 1 {
		return 0
	}
	return -1
}

// Alert runs an application-modal NSAlert on the main thread and returns the
// selected button index, or -1 when the session was cancelled/aborted.
func (w *Window) Alert(spec AlertSpec) (int, error) {
	if w == nil || w.ns == 0 {
		return -1, errors.New("kite: window not available")
	}
	if w.closed.Load() {
		return -1, errors.New("kite: window is closed")
	}
	if !isMainThread() {
		return -1, errors.New("kite: Alert must be called on the main thread")
	}
	alert, count := buildAlert(spec)
	defer release(alert)
	response := sendInt(alert, "runModal")
	return alertButtonIndex(response, count), nil
}
