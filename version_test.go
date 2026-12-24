package kite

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
