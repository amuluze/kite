//go:build darwin && !ios

package macos

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func TestPuregoNSRangeRoundTrip(t *testing.T) {
	cb := purego.NewCallback(func(a, b, text uintptr, selected, replacement NSRange) NSRange {
		return selected
	})
	var fn func(a, b, text uintptr, selected, replacement NSRange) NSRange
	purego.RegisterFunc(&fn, cb)
	got := fn(11, 22, 33, NSRange{Location: 2, Length: 5}, NSRange{Location: 99, Length: 8})
	if got.Location != 2 || got.Length != 5 {
		t.Fatalf("purego NSRange callback roundtrip got %+v, want {2 5}", got)
	}

	// Also test the exact self/SEL/id/NSRange/NSRange parameter mix and replacement value.
	cb2 := purego.NewCallback(func(self id, _ objc.SEL, text id, selected, replacement NSRange) NSRange {
		if uintptr(self) != 11 || uintptr(text) != 33 {
			return NSRange{Location: 777}
		}
		return NSRange{Location: selected.Location, Length: selected.Length + replacement.Length}
	})
	var fn2 func(obj id, s objc.SEL, text id, selected, replacement NSRange) NSRange
	purego.RegisterFunc(&fn2, cb2)
	got2 := fn2(id(11), objc.SEL(22), id(33), NSRange{Location: 2, Length: 5}, NSRange{Location: 99, Length: 8})
	if got2.Location != 2 || got2.Length != 13 {
		t.Fatalf("purego self/SEL/id/NSRange callback roundtrip got %+v, want {2 13}", got2)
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
