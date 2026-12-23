//go:build darwin && !ios

package macos

import (
	"runtime"
	"testing"
	"unsafe"
)

func TestMsgSendForStructResultMatchesObjCABI(t *testing.T) {
	load()
	if msgSendAddr == 0 {
		t.Fatal("msgSendAddr not initialized after load")
	}
	for _, size := range []uintptr{unsafe.Sizeof(NSPoint{}), unsafe.Sizeof(NSSize{})} {
		if got := msgSendForStructResult(size); got != msgSendAddr {
			t.Fatalf("16-byte struct result must use objc_msgSend on %s, got %x", runtime.GOARCH, got)
		}
	}
	got32 := msgSendForStructResult(unsafe.Sizeof(NSRect{}))
	if runtime.GOARCH == "amd64" {
		if msgSendStretAddr == 0 || msgSendStretAddr == msgSendAddr || got32 != msgSendStretAddr {
			t.Fatalf("amd64 32-byte NSRect must use objc_msgSend_stret (%x vs msgSend %x), got %x", msgSendStretAddr, msgSendAddr, got32)
		}
	} else if got32 != msgSendAddr {
		t.Fatalf("non-amd64 NSRect must use objc_msgSend (%x), got %x", msgSendAddr, got32)
	}
}
