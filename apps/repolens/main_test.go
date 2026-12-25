package main

import (
	"testing"

	"github.com/amuluze/kite"
)

func TestParseMainArgs(t *testing.T) {
	def, err := parseMainArgs(nil)
	if err != nil {
		t.Fatalf("default parseMainArgs(nil): %v", err)
	}
	if def.printVersion || def.repoPath != "" {
		t.Fatalf("unexpected defaults: %+v", def)
	}

	opts, err := parseMainArgs([]string{"-repo", "/tmp/some repo", "-print-version"})
	if err != nil {
		t.Fatalf("parseMainArgs flags: %v", err)
	}
	if !opts.printVersion || opts.repoPath != "/tmp/some repo" {
		t.Fatalf("unexpected parsed options: %+v", opts)
	}

	repoOnly, err := parseMainArgs([]string{"-repo=/workspace/repo"})
	if err != nil || repoOnly.repoPath != "/workspace/repo" || repoOnly.printVersion {
		t.Fatalf("repo= form: opts=%+v err=%v", repoOnly, err)
	}

	if _, err := parseMainArgs([]string{"-definitely-unknown-flag"}); err == nil {
		t.Fatal("expected error for unknown flag")
	}
	if _, err := parseMainArgs([]string{"extra-positional"}); err == nil {
		t.Fatal("expected error for positional argument")
	}

	if buildVersion == "" {
		t.Fatal("buildVersion default must be non-empty")
	}
}

func TestThemeModeMappingRoundTrip(t *testing.T) {
	cases := []struct {
		mode string
		want kite.ThemeMode
	}{
		{"system", kite.ThemeSystem},
		{"light", kite.ThemeLight},
		{"dark", kite.ThemeDark},
		{"", kite.ThemeSystem},
		{"bogus-mode", kite.ThemeSystem},
	}
	for _, tc := range cases {
		got := themeModeFromString(tc.mode)
		if got != tc.want {
			t.Errorf("themeModeFromString(%q) = %v, want %v", tc.mode, got, tc.want)
		}
		wantStr := tc.mode
		if tc.mode != "light" && tc.mode != "dark" {
			wantStr = "system"
		}
		if s := themeModeString(got); s != wantStr {
			t.Errorf("themeModeString(%v) = %q, want %q", got, s, wantStr)
		}
	}
	for _, tm := range []kite.ThemeMode{kite.ThemeSystem, kite.ThemeLight, kite.ThemeDark} {
		if back := themeModeFromString(themeModeString(tm)); back != tm {
			t.Errorf("round trip for %v produced %v", tm, back)
		}
	}
}
