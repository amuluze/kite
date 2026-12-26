package ui

import (
	"fmt"
	"testing"
	"time"
)

func TestToastKindSemanticTokens(t *testing.T) {
	cases := []struct {
		kind ToastKind
		want ThemeColor
	}{
		{ToastInfo, ThemeAccent},
		{ToastSuccess, ThemeSuccess},
		{ToastWarning, ThemeWarning},
		{ToastError, ThemeError},
	}
	for _, tc := range cases {
		if got := toastKindToken(tc.kind); got != tc.want {
			t.Fatalf("toastKindToken(%d) = %v, want %v", tc.kind, got, tc.want)
		}
	}
}

func TestToasterPushDismissClearAndCap(t *testing.T) {
	tt := NewTester(func() {
		Column().Key("host")
	}, 600, 500)
	defer tt.Engine().Close()
	host := tt.FindKey("host")
	tr := NewToaster(host)
	eng := tt.Engine()

	if tr.Count() != 0 || len(eng.overlayLayer.children) != 0 {
		t.Fatal("fresh toaster must start idle with no overlay")
	}
	ids := make([]string, 0, 5)
	for i := range 5 {
		id := tr.Push(fmt.Sprintf("msg-%d", i))
		if id == "" {
			t.Fatal("Push returned empty id")
		}
		ids = append(ids, id)
	}
	if tr.Count() != 5 || len(eng.overlayLayer.children) != 1 {
		t.Fatalf("expected 5 toasts and 1 overlay panel: count=%d children=%d", tr.Count(), len(eng.overlayLayer.children))
	}
	// Sixth push evicts oldest (ids[0]) and caps at 5.
	extra := tr.Push("msg-5")
	if extra == "" || tr.Count() != 5 {
		t.Fatalf("stack cap failed: count=%d", tr.Count())
	}
	if tr.Dismiss(ids[0]) {
		t.Fatal("evicted oldest toast must no longer be dismissible by id")
	}
	if !tr.Dismiss(ids[1]) || tr.Dismiss(ids[1]) {
		t.Fatal("Dismiss must return true once then false for same id")
	}
	if tr.Count() != 4 {
		t.Fatalf("expected 4 after dismiss, got %d", tr.Count())
	}
	tr.Clear()
	tt.Pump()
	if tr.Count() != 0 || len(eng.overlayLayer.children) != 0 {
		t.Fatalf("Clear must empty toaster and overlay: count=%d children=%d", tr.Count(), len(eng.overlayLayer.children))
	}

	// Reuse after Clear, then Close is terminal and idempotent.
	idNew := tr.Push("again")
	if idNew == "" || tr.Count() != 1 {
		t.Fatal("Push after Clear should work")
	}
	tr.Close()
	tr.Close()
	if tr.Count() != 0 || len(eng.overlayLayer.children) != 0 || tr.Push("after-close") != "" || tr.Dismiss(idNew) {
		t.Fatal("Close must be terminal, clear overlays and make Push/Dismiss no-ops")
	}

	// Nil host / nil receiver safety.
	nilTr := NewToaster(nil)
	if nilTr.Push("x") != "" || nilTr.Count() != 0 || nilTr.Dismiss("x") {
		t.Fatal("nil host toaster must be an inert closed toaster")
	}
	nilTr.Clear()
	nilTr.Close()
	var zeroTr *Toaster
	if zeroTr.Push("x") != "" || zeroTr.Count() != 0 || zeroTr.Dismiss("x") {
		t.Fatal("nil *Toaster receiver must be safe")
	}
	zeroTr.Clear()
	zeroTr.Close()
}

func TestToasterVirtualClockAndDurations(t *testing.T) {
	tt := NewTester(func() { Column().Key("host") }, 600, 500)
	defer tt.Engine().Close()
	tt.SetClock(time.Unix(1000, 0))
	tr := NewToaster(tt.FindKey("host"))

	stickyID := tr.Push("sticky", ToastOptions{Duration: -1, Kind: ToastError})
	shortID := tr.Push("short", ToastOptions{Duration: 2 * time.Second}, ToastOptions{Duration: 99 * time.Second}) // opts[0] wins
	if tr.Count() != 2 {
		t.Fatalf("expected 2 toasts, got %d", tr.Count())
	}
	tt.Advance(1900 * time.Millisecond)
	if tr.Count() != 2 || !trHasID(tr, stickyID) || !trHasID(tr, shortID) {
		t.Fatalf("nothing should expire before 2s: count=%d", tr.Count())
	}
	tt.Advance(200 * time.Millisecond) // now +2.1s: 2s custom toast expired, sticky lives
	if tr.Count() != 1 || trHasID(tr, shortID) || !trHasID(tr, stickyID) {
		t.Fatalf("2s toast should have auto-expired by 2.1s: count=%d", tr.Count())
	}
	tt.Advance(10 * time.Second)
	if tr.Count() != 1 || !trHasID(tr, stickyID) {
		t.Fatal("sticky toast must never auto-expire")
	}

	// Default duration 4s: still present at 3900ms, gone after another 200ms.
	tr.Clear()
	defID := tr.Push("default-duration") // Duration 0 -> default 4s
	tt.Advance(3900 * time.Millisecond)
	if tr.Count() != 1 || !trHasID(tr, defID) {
		t.Fatalf("default toast should still exist at 3900ms: count=%d", tr.Count())
	}
	tt.Advance(200 * time.Millisecond)
	if tr.Count() != 0 || tr.Dismiss(defID) {
		t.Fatalf("default toast should expire after 4s: count=%d", tr.Count())
	}

	// Manual dismiss via close button cancels timer and unmounts overlay.
	tr.Push("manual", ToastOptions{Duration: time.Second})
	tt.Pump()
	if len(tt.Engine().overlayLayer.children) != 1 {
		t.Fatal("expected toast overlay panel while active")
	}
	tt.Advance(500 * time.Millisecond)
	if tr.Count() != 1 {
		t.Fatal("1s toast should still be active at 500ms")
	}
	panel := tt.Engine().overlayLayer.children[0]
	var dismissBtn *Node
	traverse(panel, func(n *Node) {
		if n.kind == kindButton && len(n.key) > len("ui-toast-dismiss-") && n.key[:len("ui-toast-dismiss-")] == "ui-toast-dismiss-" {
			dismissBtn = n
		}
	})
	p3ClickNode(t, tt, dismissBtn)
	tt.Pump()
	if tr.Count() != 0 || len(tt.Engine().overlayLayer.children) != 0 {
		t.Fatalf("manual close button click should dismiss toast and unmount overlay: count=%d children=%d", tr.Count(), len(tt.Engine().overlayLayer.children))
	}
	tt.Advance(5 * time.Second)
	if tr.Count() != 0 {
		t.Fatal("cancelled timer must not resurrect or affect stack")
	}
}

func trHasID(t *Toaster, id string) bool {
	for _, v := range t.viewsSig.Peek() {
		if v.id == id {
			return true
		}
	}
	return false
}

func TestToasterNonModalOverlayOutsideClickAndKeys(t *testing.T) {
	bgClicks := 0
	tt := NewTester(func() {
		b := Button("Background action").Width(160).Height(44).Key("bg-btn")
		b.OnClick(func() { bgClicks++ })
		Column().Key("host")
	}, 640, 480)
	defer tt.Engine().Close()
	tr := NewToaster(tt.FindKey("host"))

	id1 := tr.Push("first toast", ToastOptions{Kind: ToastInfo, Duration: -1})
	id2 := tr.Push("second toast", ToastOptions{Kind: ToastSuccess, Duration: -1})
	tt.Pump()
	eng := tt.Engine()
	if len(eng.overlayLayer.children) != 1 {
		t.Fatal("expected single toaster overlay panel")
	}
	panel := eng.overlayLayer.children[0]
	b := panel.Bounds()
	if b.X+b.W > 640.5 || b.Y+b.H > 480.5 || b.X < 640-b.W-32 || b.Y < 200 {
		t.Fatalf("toaster panel should sit bottom-right: %+v", b)
	}
	if p3FindKey(panel, "ui-toast-dismiss-"+id1) == nil || p3FindKey(panel, "ui-toast-dismiss-"+id2) == nil {
		t.Fatal("toast dismiss buttons must carry ui-toast-dismiss-<id> keys")
	}
	if p3FindText(panel, "first toast") == nil || p3FindText(panel, "second toast") == nil {
		t.Fatal("toast texts must be rendered")
	}

	// Clicking far outside the toast stack neither closes toasts nor gets blocked.
	tt.Click(20, 200)
	tt.Pump()
	if tr.Count() != 2 {
		t.Fatalf("outside click must not dismiss toasts: count=%d", tr.Count())
	}
	// Click on background button itself (outside toast panel) reaches it.
	p3ClickNode(t, tt, tt.FindKey("bg-btn"))
	tt.Pump()
	if bgClicks != 1 || tr.Count() != 2 {
		t.Fatalf("background button outside toast panel must still be clickable: clicks=%d count=%d", bgClicks, tr.Count())
	}

	// Dismiss specific toast by clicking its close key node.
	btn2 := p3FindKey(panel, "ui-toast-dismiss-"+id2)
	p3ClickNode(t, tt, btn2)
	tt.Pump()
	if tr.Count() != 1 {
		t.Fatalf("expected 1 toast after dismissing id2, got %d", tr.Count())
	}
	btn1 := p3FindKey(eng.overlayLayer.children[0], "ui-toast-dismiss-"+id1)
	p3ClickNode(t, tt, btn1)
	tt.Pump()
	if tr.Count() != 0 || len(eng.overlayLayer.children) != 0 {
		t.Fatalf("after last toast dismissed overlay must unmount: count=%d children=%d", tr.Count(), len(eng.overlayLayer.children))
	}
}

func TestToasterHostOwnerCleanupAndDiagnostics(t *testing.T) {
	show := NewSignal(true)
	tt := NewTester(func() {
		Show(show, func() {
			Column().Key("toast-host")
		})
	}, 640, 480)
	defer tt.Engine().Close()
	host := tt.FindKey("toast-host")
	tr := NewToaster(host)
	eng := tt.Engine()

	base := eng.Diagnostics()
	idA := tr.Push("a", ToastOptions{Duration: -1})
	tr.Push("b", ToastOptions{Duration: 30 * time.Second})
	if tr.Count() != 2 {
		t.Fatal("expected 2 toasts")
	}
	if !tr.Dismiss(idA) || tr.Count() != 1 {
		t.Fatal("expected dismiss of first toast")
	}
	tr.Clear()
	if tr.Count() != 0 || len(eng.overlayLayer.children) != 0 || eng.Diagnostics() != base {
		t.Fatalf("after Clear diagnostics must return to baseline: diag=%+v base=%+v", eng.Diagnostics(), base)
	}

	// Push again then dispose host owner via Show branch removal.
	tr.Push("c", ToastOptions{Duration: -1})
	tt.Pump()
	if len(eng.overlayLayer.children) != 1 {
		t.Fatal("expected active toast overlay before Show removal")
	}
	show.Set(false)
	tt.Pump()
	if tr.Count() != 0 || len(eng.overlayLayer.children) != 0 {
		t.Fatalf("host owner disposal must auto-close toaster: count=%d children=%d", tr.Count(), len(eng.overlayLayer.children))
	}
	if tr.Push("after") != "" {
		t.Fatal("Push on owner-disposed toaster must return empty id")
	}
	tr.Close() // idempotent after auto close
	if u, w, s := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(); len(u) != 0 || len(w) != 0 || len(s) != 0 {
		t.Fatalf("toaster tester diagnostics non-empty: Untracked=%v OwnedWrites=%v StaticEffects=%v", u, w, s)
	}
}
