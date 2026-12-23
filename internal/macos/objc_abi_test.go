//go:build darwin && !ios

package macos

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func TestSetMarkedTextSysVArgsRoundTrip(t *testing.T) {
	var gotSelf, gotText uintptr
	var gotSel, gotRepl NSRange
	called := false
	cb := purego.NewCallback(func(self id, _ objc.SEL, text id, selected, replacement NSRange) {
		called = true
		gotSelf, gotText = uintptr(self), uintptr(text)
		gotSel, gotRepl = selected, replacement
	})
	callSetMarkedTextSysV(cb, id(11), objc.SEL(22), id(33), NSRange{Location: 2, Length: 1}, NSRange{Location: nsNotFound, Length: 0})
	wantSel := NSRange{Location: 2, Length: 1}
	wantRepl := NSRange{Location: nsNotFound, Length: 0}
	if !called || gotSelf != 11 || gotText != 33 || gotSel != wantSel || gotRepl != wantRepl {
		t.Fatalf("SysV setMarked roundtrip got self=%d text=%d sel=%+v repl=%+v called=%v, want 11/33/%+v/%+v/true", gotSelf, gotText, gotSel, gotRepl, called, wantSel, wantRepl)
	}
}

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
