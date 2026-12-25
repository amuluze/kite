package kite

import "testing"

func TestSwipeDirectionFromDeltaAndString(t *testing.T) {
	cases := []struct {
		dx, dy float64
		want   SwipeDirection
		ok     bool
	}{
		{-50, 2, SwipeLeft, true},
		{60, -1, SwipeRight, true},
		{1, 30, SwipeUp, true},
		{-1, -40, SwipeDown, true},
		{0, 0, SwipeLeft, false},
	}
	for _, tc := range cases {
		got, ok := swipeDirectionFromDelta(tc.dx, tc.dy)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("swipeDirectionFromDelta(%v,%v) = (%v,%v), want (%v,%v)", tc.dx, tc.dy, got, ok, tc.want, tc.ok)
		}
	}
	for d, s := range map[SwipeDirection]string{SwipeLeft: "Left", SwipeRight: "Right", SwipeUp: "Up", SwipeDown: "Down", SwipeDirection(99): "Unknown"} {
		if d.String() != s {
			t.Fatalf("SwipeDirection(%d).String() = %q, want %q", d, d.String(), s)
		}
	}
}

func TestNotificationAuthStatusStringAndStatusItemNilSafe(t *testing.T) {
	for st, s := range map[NotificationAuthStatus]string{
		NotificationAuthNotDetermined: "notDetermined",
		NotificationAuthDenied:        "denied",
		NotificationAuthAuthorized:    "authorized",
		NotificationAuthProvisional:   "provisional",
		NotificationAuthStatus(42):    "unknown",
	} {
		if st.String() != s {
			t.Fatalf("NotificationAuthStatus(%d).String() = %q, want %q", st, st.String(), s)
		}
	}
	var nilSI *StatusItem
	nilSI.Close()
	nilSI.Close()
	nilSI.SetTitle("x")
	if nilSI.SetMenu() == nil {
		t.Fatal("nil StatusItem.SetMenu should return error")
	}
	emptySI := &StatusItem{}
	if emptySI.SetMenu() == nil {
		t.Fatal("zero StatusItem without closures SetMenu should return error")
	}
}
