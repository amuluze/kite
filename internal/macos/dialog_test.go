//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego"
)

// runOnGCDWorker executes fn on a libdispatch global queue worker thread,
// which is guaranteed not to be AppKit's main thread.
func runOnGCDWorker(t *testing.T, fn func()) {
	t.Helper()
	load()
	dqSym, err := purego.Dlsym(purego.RTLD_DEFAULT, "dispatch_get_global_queue")
	if err != nil {
		t.Fatalf("dlsym dispatch_get_global_queue: %v", err)
	}
	daSym, err := purego.Dlsym(purego.RTLD_DEFAULT, "dispatch_async_f")
	if err != nil {
		t.Fatalf("dlsym dispatch_async_f: %v", err)
	}
	q, _, _ := purego.SyscallN(dqSym, 0, 0)
	ch := make(chan struct{}, 1)
	cb := purego.NewCallback(func(ctx uintptr) {
		defer func() { ch <- struct{}{} }()
		fn()
	})
	purego.SyscallN(daSym, q, 0, cb)
	<-ch
}

func TestNormalizeDialogExts(t *testing.T) {
	got := normalizeDialogExts([]string{" .PNG ", "md", ".png", "...", "", "  .JPG"})
	want := []string{"png", "md", "jpg"}
	if len(got) != len(want) {
		t.Fatalf("normalizeDialogExts = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("normalizeDialogExts = %v, want %v", got, want)
		}
	}
	if normalizeDialogExts(nil) != nil || normalizeDialogExts([]string{".", "  "}) != nil {
		t.Fatal("empty-only extensions should yield nil (no filter)")
	}
}

func TestDialogPathsFromRealNSURLArray(t *testing.T) {
	load()
	withPool(func() {
		arr := send(class("NSArray"), "array")
		for _, p := range []string{"/tmp/alpha.txt", "/Users/test/beta.md"} {
			s := nsString(p)
			u := send(class("NSURL"), "fileURLWithPath:", uintptr(s))
			release(s)
			arr = send(arr, "arrayByAddingObject:", uintptr(u))
		}
		paths := dialogPathsFromArray(arr)
		if len(paths) != 2 || paths[0] != "/tmp/alpha.txt" || paths[1] != "/Users/test/beta.md" {
			t.Fatalf("dialogPathsFromArray = %v", paths)
		}
	})
	if dialogPathsFromArray(0) != nil {
		t.Fatal("nil array should yield nil paths")
	}
}

func TestOpenSavePanelSelectorsExist(t *testing.T) {
	load()
	openCls := class("NSOpenPanel")
	saveCls := class("NSSavePanel")
	if openCls == 0 || saveCls == 0 {
		t.Fatal("NSOpenPanel or NSSavePanel class missing")
	}
	for _, selName := range []string{"setAllowedFileTypes:", "setDirectoryURL:", "setCanChooseFiles:", "setCanChooseDirectories:", "setAllowsMultipleSelection:", "setNameFieldStringValue:", "URLs", "runModal"} {
		if !sendBool(openCls, "instancesRespondToSelector:", uintptr(sel(selName))) {
			t.Fatalf("NSOpenPanel missing selector %s", selName)
		}
	}
	for _, selName := range []string{"setCanCreateDirectories:", "URL", "runModal", "setNameFieldStringValue:"} {
		if !sendBool(saveCls, "instancesRespondToSelector:", uintptr(sel(selName))) {
			t.Fatalf("NSSavePanel missing selector %s", selName)
		}
	}
	if !sendBool(openCls, "respondsToSelector:", uintptr(sel("openPanel"))) {
		t.Fatal("NSOpenPanel missing +openPanel class method")
	}
	if !sendBool(saveCls, "respondsToSelector:", uintptr(sel("savePanel"))) {
		t.Fatal("NSSavePanel missing +savePanel class method")
	}
}

func TestDialogsRejectOffMainThreadAndClosedWindows(t *testing.T) {
	load()
	var nilW *Window
	if _, _, err := nilW.OpenDialog(DialogSpec{}); err == nil {
		t.Fatal("nil native window OpenDialog should error")
	}
	if _, _, err := nilW.SaveDialog(DialogSpec{}); err == nil {
		t.Fatal("nil native window SaveDialog should error")
	}
	w := &Window{ns: 1}
	w.closed.Store(true)
	if _, _, err := w.OpenDialog(DialogSpec{}); err == nil {
		t.Fatal("closed window OpenDialog should error")
	}
	if _, _, err := w.SaveDialog(DialogSpec{}); err == nil {
		t.Fatal("closed window SaveDialog should error")
	}

	runOnGCDWorker(t, func() {
		if isMainThread() {
			t.Error("GCD worker unexpectedly identified as main thread")
			return
		}
		live := &Window{ns: 1}
		_, _, oerr := live.OpenDialog(DialogSpec{})
		_, _, serr := live.SaveDialog(DialogSpec{})
		if oerr == nil || serr == nil {
			t.Errorf("off-main-thread dialog calls must return errors before touching AppKit panels: open=%v save=%v", oerr, serr)
		}
	})
}
