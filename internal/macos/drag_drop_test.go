//go:build darwin && !ios

package macos

import "testing"

func TestFileURLStringToPath(t *testing.T) {
	cases := map[string]string{
		"file:///tmp/a%20b.md":   "/tmp/a b.md",
		"file:///Users/x/文档.txt": "/Users/x/文档.txt",
		"/tmp/plain.txt":         "/tmp/plain.txt",
		"https://example.com/f":  "",
		"":                       "",
	}
	for in, want := range cases {
		if got := fileURLStringToPath(in); got != want {
			t.Fatalf("fileURLStringToPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFilePathsFromPrivatePasteboard(t *testing.T) {
	load()
	if !sendBool(class("NSPasteboard"), "respondsToSelector:", uintptr(sel("pasteboardWithName:"))) {
		t.Fatal("NSPasteboard missing +pasteboardWithName:")
	}
	pb := send(class("NSPasteboard"), "pasteboardWithUniqueName")
	if pb == 0 {
		t.Fatal("pasteboardWithName returned nil")
	}
	retain(pb)
	defer release(pb)
	send(pb, "clearContents")

	// Legacy NSFilenamesPboardType property list of path strings.
	arr := send(class("NSMutableArray"), "array")
	for _, p := range []string{"/tmp/a.txt", "/tmp/b dir/c.png"} {
		s := nsString(p)
		send(arr, "addObject:", uintptr(s))
		release(s)
	}
	key := nsString(pboardTypeFilenames)
	send(pb, "setPropertyList:forType:", uintptr(arr), uintptr(key))
	release(key)

	got := filePathsFromPasteboard(pb)
	if len(got) != 2 || got[0] != "/tmp/a.txt" || got[1] != "/tmp/b dir/c.png" {
		t.Fatalf("filePathsFromPasteboard = %v, want [/tmp/a.txt /tmp/b dir/c.png]", got)
	}

	if !sendBool(pb, "respondsToSelector:", uintptr(sel("writeObjects:"))) || !sendBool(pb, "respondsToSelector:", uintptr(sel("readObjectsForClasses:options:"))) {
		t.Fatal("NSPasteboard missing writeObjects:/readObjectsForClasses:options:")
	}
	pb2 := send(class("NSPasteboard"), "pasteboardWithUniqueName")
	if pb2 == 0 {
		t.Fatal("pasteboardWithUniqueName returned nil")
	}
	retain(pb2)
	defer release(pb2)
	arr2 := send(send(class("NSMutableArray"), "alloc"), "init")
	defer release(arr2)
	nsA := nsString("file:///tmp/hello%20world.txt")
	uA := send(send(class("NSURL"), "alloc"), "initWithString:", uintptr(nsA))
	release(nsA)
	nsB := nsString("file:///tmp/%E6%96%87%E6%A1%A3%E4%BA%8C.md")
	uB := send(send(class("NSURL"), "alloc"), "initWithString:", uintptr(nsB))
	release(nsB)
	defer release(uA)
	defer release(uB)
	if uA != 0 {
		send(arr2, "addObject:", uintptr(uA))
	}
	if uB != 0 {
		send(arr2, "addObject:", uintptr(uB))
	}
	if !sendBool(pb2, "writeObjects:", uintptr(arr2)) {
		t.Fatalf("NSPasteboard writeObjects: returned NO (uA=%x uB=%x count=%d)", uA, uB, sendInt(arr2, "count"))
	}
	got2 := filePathsFromPasteboard(pb2)
	if len(got2) != 2 || got2[0] != "/tmp/hello world.txt" || got2[1] != "/tmp/文档二.md" {
		t.Fatalf("writeObjects NSURL extraction = %v, want [/tmp/hello world.txt /tmp/文档二.md]", got2)
	}
}

func TestKiteViewRegistersNSDraggingDestinationMethods(t *testing.T) {
	load()
	registerNativeClasses()
	cls := class("KiteView")
	for _, selName := range []string{"draggingEntered:", "draggingUpdated:", "draggingExited:", "performDragOperation:", "registerForDraggedTypes:"} {
		if !sendBool(cls, "instancesRespondToSelector:", uintptr(sel(selName))) {
			t.Fatalf("KiteView missing selector %s", selName)
		}
	}
}
