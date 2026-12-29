package app

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersionPriorityAndFallbacks(t *testing.T) {
	cases := []struct {
		name     string
		override string
		bi       *debug.BuildInfo
		want     string
	}{
		{
			name:     "explicit override wins over BuildInfo",
			override: "  v1.2.3  ",
			bi:       &debug.BuildInfo{Main: debug.Module{Version: "v0.9.0"}},
			want:     "v1.2.3",
		},
		{
			name: "build info module version used when override empty",
			bi:   &debug.BuildInfo{Main: debug.Module{Version: "v0.8.0"}},
			want: "v0.8.0",
		},
		{
			name: "devel build info falls back to dev",
			bi:   &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}},
			want: "dev",
		},
		{
			name: "nil build info falls back to dev",
			bi:   nil,
			want: "dev",
		},
		{
			name: "empty build info version falls back to dev",
			bi:   &debug.BuildInfo{},
			want: "dev",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveVersion(tc.override, tc.bi); got != tc.want {
				t.Fatalf("resolveVersion(%q, ...) = %q, want %q", tc.override, got, tc.want)
			}
		})
	}
}

func TestExportedVersionDefaultAndResolveVersion(t *testing.T) {
	orig := Version
	defer func() { Version = orig }()
	Version = ""
	if got := ResolveVersion(); got == "" || got == " " {
		t.Fatalf("ResolveVersion() = %q, want non-empty fallback", got)
	}
	Version = "0.8.0-test"
	if got := ResolveVersion(); got != "0.8.0-test" {
		t.Fatalf("ResolveVersion() with override = %q, want 0.8.0-test", got)
	}
}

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
