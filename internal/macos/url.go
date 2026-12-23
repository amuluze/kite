//go:build darwin && !ios

package macos

import "strings"

// OpenURL opens an absolute URL (with a scheme) via NSWorkspace.openURL:.
// Empty strings, relative URLs without a scheme, and non-main-thread calls are
// rejected with false and never launch an application.
func OpenURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" || !isMainThread() {
		return false
	}
	var ok bool
	withPool(func() {
		s := nsString(raw)
		url := send(class("NSURL"), "URLWithString:", uintptr(s))
		release(s)
		if url == 0 {
			return
		}
		scheme := send(url, "scheme")
		if scheme == 0 || goString(scheme) == "" {
			return
		}
		ws := send(class("NSWorkspace"), "sharedWorkspace")
		if ws == 0 {
			return
		}
		ok = sendBool(ws, "openURL:", uintptr(url))
	})
	return ok
}
