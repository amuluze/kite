//go:build darwin && !ios

package macos

import (
	"errors"
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestNotificationBundleSupportGuardPure(t *testing.T) {
	cases := []struct {
		bid, path string
		fw, cls   bool
		wantOK    bool
	}{
		{"", "/tmp/foo.app", true, true, false},
		{"com.example.kite", "/tmp/macos.test", true, true, false},
		{"", "/var/folders/x/go-build123/b001/exe", true, true, false},
		{"com.example.kite", "/Applications/Kite.app", false, true, false},
		{"com.example.kite", "/Applications/Kite.app", true, false, false},
		{"com.example.kite", "/Applications/Kite.app", true, true, true},
	}
	for i, tc := range cases {
		err := NotificationBundleSupportError(tc.bid, tc.path, tc.fw, tc.cls)
		if tc.wantOK && err != nil {
			t.Fatalf("case %d expected OK, got %v", i, err)
		}
		if !tc.wantOK && !errors.Is(err, ErrNotificationUnavailable) {
			t.Fatalf("case %d expected ErrNotificationUnavailable, got %v", i, err)
		}
	}
}

func TestNotificationUnbundledBinaryReturnsErrorWithoutException(t *testing.T) {
	// go test binary lives outside a .app bundle with no bundle identifier.
	// Calling Notify must return ErrNotificationUnavailable cleanly rather than
	// raising NSInternalInconsistencyException from UNUserNotificationCenter.
	load()
	a := &App{}
	if err := a.Notify(NotifySpec{Title: "T", Body: "B"}); !errors.Is(err, ErrNotificationUnavailable) {
		t.Fatalf("Notify on unbundled binary err = %v, want ErrNotificationUnavailable", err)
	}
	if ch, err := a.NotificationAuthorizationStatus(); !errors.Is(err, ErrNotificationUnavailable) || ch != nil {
		t.Fatalf("NotificationAuthorizationStatus unbundled = (ch=%v, err=%v)", ch != nil, err)
	}
	if ch, err := a.RequestNotificationAuthorization(); !errors.Is(err, ErrNotificationUnavailable) || ch != nil {
		t.Fatalf("RequestNotificationAuthorization unbundled = (ch=%v, err=%v)", ch != nil, err)
	}
}

func TestValidateDragOutPathsAndDragItemBuilders(t *testing.T) {
	if err := ValidateDragOutPaths(nil); err == nil {
		t.Fatal("empty paths must be rejected")
	}
	if err := ValidateDragOutPaths([]string{"/tmp/ok.txt", ""}); err == nil {
		t.Fatal("empty path entry must be rejected")
	}
	if err := ValidateDragOutPaths([]string{"/tmp/a.txt", "/tmp/b.txt"}); err != nil {
		t.Fatalf("valid paths rejected: %v", err)
	}

	// Native item array construction (AppKit data objects, no modal session started).
	load()
	items, err := buildFileDragItems([]string{"/tmp/v07-drag-a.txt", "/tmp/v07-drag-b.txt"}, "")
	if err != nil {
		t.Fatalf("buildFileDragItems default preview error: %v", err)
	}
	if sendInt(items, "count") != 2 {
		t.Fatalf("drag items count = %d, want 2", sendInt(items, "count"))
	}
	release(items)

	items2, err := buildFileDragItems([]string{"/tmp/v07-drag-a.txt"}, "1 file dragged")
	if err != nil {
		t.Fatalf("buildFileDragItems custom preview error: %v", err)
	}
	it0 := send(items2, "objectAtIndex:", 0)
	if it0 == 0 || send(it0, "item") == 0 {
		t.Fatal("NSDraggingItem missing pasteboardWriter item")
	}
	if send(it0, "imageComponentsProvider") == 0 {
		t.Fatal("custom preview item missing imageComponentsProvider")
	}
	release(items2)
}

func TestKiteViewHandlersTrackpadCtrlClickAndSelectorPresence(t *testing.T) {
	load()
	registerViewClass()
	view := msgInitRect(send(class("KiteView"), "alloc"), sel("initWithFrame:"), NSRect{Size: NSSize{Width: 300, Height: 200}})
	if view == 0 {
		t.Fatal("KiteView init failed")
	}
	defer release(view)

	// ObjC class exposes magnifyWithEvent:, swipeWithEvent: and drag source selectors.
	for _, selName := range []string{"magnifyWithEvent:", "swipeWithEvent:", "draggingSession:sourceOperationMaskForDraggingContext:"} {
		if !sendBool(view, "respondsToSelector:", uintptr(sel(selName))) {
			t.Fatalf("KiteView does not respond to %s", selName)
		}
	}
	// nil event / nil handler safe no-ops on ObjC method entry.
	send(view, "magnifyWithEvent:", 0)
	send(view, "swipeWithEvent:", 0)

	var (
		magCalls      int
		lastMag       float64
		lastMagX      float64
		swipeCalls    int
		lastSDX       float64
		scrollPhCalls int
		lastMPhase    uint
		legacyScroll  int
		rightClicks   int
		leftClicks    int
	)
	st := &viewState{}
	st.callbacks.OnMagnify = func(x, y, mag float64) { magCalls++; lastMag = mag; lastMagX = x }
	st.callbacks.OnSwipe = func(dx, dy float64) { swipeCalls++; lastSDX = dx }
	st.callbacks.OnScrollPhase = func(x, y, dx, dy float64, mp uint) { scrollPhCalls++; lastMPhase = mp }
	st.callbacks.OnRightMouseDown = func(x, y float64, ev uintptr) { rightClicks++ }
	st.callbacks.OnMouseDown = func(x, y float64, cc int, m ui.Modifiers) { leftClicks++ }

	viewHandleMagnify(st, 10, 20, 0.25)
	if magCalls != 1 || lastMag != 0.25 || lastMagX != 10 {
		t.Fatalf("magnify handler: calls=%d mag=%v x=%v", magCalls, lastMag, lastMagX)
	}
	viewHandleMagnify(st, 0, 0, math.NaN()) // NaN guard ignored
	if magCalls != 1 {
		t.Fatal("NaN magnification should not fire OnMagnify")
	}

	viewHandleSwipe(st, -40, 3)
	if swipeCalls != 1 || lastSDX != -40 {
		t.Fatalf("swipe handler wrong: %d %v", swipeCalls, lastSDX)
	}
	st.callbacks.OnSwipe = nil
	viewHandleSwipe(st, -40, 3) // nil handler -> safe no-op, not hijacked

	// Momentum phase routes to OnScrollPhase and not legacy OnScroll.
	st.callbacks.OnScroll = func(x, y, dx, dy float64) { legacyScroll++ }
	viewHandleScroll(st, 40, 60, 0, 25, true, 4)
	if scrollPhCalls != 1 || lastMPhase != 4 || legacyScroll != 0 {
		t.Fatalf("momentum scroll phase not routed to OnScrollPhase: ph=%d mp=%d legacy=%d", scrollPhCalls, lastMPhase, legacyScroll)
	}
	// Fallback to legacy OnScroll when OnScrollPhase nil.
	st.callbacks.OnScrollPhase = nil
	viewHandleScroll(st, 40, 60, 0, 10, true, 0)
	if legacyScroll != 1 {
		t.Fatal("legacy OnScroll fallback did not run when OnScrollPhase nil")
	}

	// Ctrl+click -> right click, plain click -> left click (0 event ptr used in pure handler).
	viewHandleMouseDown(st, view, 10, 20, 1, ui.ModCtrl, nil)
	if rightClicks != 1 || leftClicks != 0 {
		t.Fatalf("Ctrl+click handler did not route to right-click: right=%d left=%d", rightClicks, leftClicks)
	}
	viewHandleMouseDown(st, view, 10, 20, 1, 0, nil)
	if leftClicks != 1 || rightClicks != 1 {
		t.Fatalf("plain click handler wrong: left=%d right=%d", leftClicks, rightClicks)
	}

	// NSDraggingSource copy-only operation mask (selector accepts integer params via ObjC dispatch).
	mask := send(view, "draggingSession:sourceOperationMaskForDraggingContext:", 0, 0)
	if uint(mask) != nsDragOperationCopy {
		t.Fatalf("drag source operation mask = %v, want %v", mask, nsDragOperationCopy)
	}
}
