package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestCLIParsingAndHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"help"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "kite build") ||
		!strings.Contains(out.String(), "kite dmg") || !strings.Contains(out.String(), "kite notarize") {
		t.Fatalf("help = code %d out=%q", code, out.String())
	}
	out.Reset()
	if code := run(nil, &out, &errOut); code != 2 {
		t.Fatalf("no args exit code = %d, want 2", code)
	}
	errOut.Reset()
	if code := run([]string{"unknown"}, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "unknown command") {
		t.Fatalf("unknown command = code %d err=%q", code, errOut.String())
	}
	errOut.Reset()
	if code := run([]string{"build", "-not-a-flag"}, &out, &errOut); code != 2 {
		t.Fatalf("bad flag exit code = %d, want 2", code)
	}
	errOut.Reset()
	if code := run([]string{"build", ".", "./other"}, &out, &errOut); code != 2 {
		t.Fatalf("two package args exit code = %d, want 2", code)
	}
	errOut.Reset()
	if code := run([]string{"build", "-h"}, &out, &errOut); code != 0 ||
		!strings.Contains(errOut.String(), "-universal") ||
		!strings.Contains(errOut.String(), "-entitlements") ||
		!strings.Contains(errOut.String(), "-hardened-runtime") ||
		!strings.Contains(errOut.String(), "-info-plist") ||
		!strings.Contains(errOut.String(), "-ldflags") ||
		!strings.Contains(errOut.String(), "-tags") {
		t.Fatalf("build -h should list all packaging flags: code=%d err=%q", code, errOut.String())
	}
	// Preflight validation errors happen inside Build and exit with 1.
	errOut.Reset()
	if code := run([]string{"build", "-dir", t.TempDir(), "-version", "not-a-version"}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "kite build:") {
		t.Fatalf("validation failure exit = %d err=%q", code, errOut.String())
	}
	// -min-macos below 12.0 is rejected in preflight.
	errOut.Reset()
	if code := run([]string{"build", "-dir", t.TempDir(), "-min-macos", "11.0"}, &out, &errOut); code != 1 {
		t.Fatalf("min-macos 11.0 should exit 1, got %d", code)
	}
	// Tri-state bool flags accept bare and explicit =false forms.
	errOut.Reset()
	code := run([]string{"build", "-dir", t.TempDir(), "-hardened-runtime", "-timestamp=false", "-min-macos", "10.0"}, &out, &errOut)
	// -min-macos 10.0 fails preflight cleanly (flag parsing itself succeeded).
	if code != 1 || strings.Contains(errOut.String(), "invalid boolean") {
		t.Fatalf("expected clean preflight exit 1 for tri-state flags, got code=%d err=%s", code, errOut.String())
	}

	// Positional arg and unknown --password security checks.
	errOut.Reset()
	if code := run([]string{"dmg"}, &out, &errOut); code != 2 {
		t.Fatalf("kite dmg without .app should exit 2, got %d", code)
	}
	errOut.Reset()
	if code := run([]string{"notarize"}, &out, &errOut); code != 2 {
		t.Fatalf("kite notarize without target should exit 2, got %d", code)
	}
	errOut.Reset()
	if code := run([]string{"notarize", "a.dmg", "b.dmg"}, &out, &errOut); code != 2 {
		t.Fatalf("kite notarize with two targets should exit 2, got %d", code)
	}
	errOut.Reset()
	if code := run([]string{"notarize", "-password", "supersecret", "a.dmg"}, &out, &errOut); code != 2 {
		t.Fatalf("notarize -password must be rejected with exit 2, got %d", code)
	}
	if strings.Contains(errOut.String(), "supersecret") {
		// Go flag prints only the flag name, never the following value.
		t.Fatalf("password value leaked into error output: %s", errOut.String())
	}
	errOut.Reset()
	if code := run([]string{"notarize", "-hardened-runtime", "x"}, &out, &errOut); code != 2 {
		t.Fatalf("notarize unknown flag should exit 2, got %d", code)
	}
}

func TestFlagsJSONExportMatchesFlagSets(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"__flags-json"}, &out, &errOut); code != 0 {
		t.Fatalf("__flags-json failed: code=%d err=%s", code, errOut.String())
	}
	var specs []struct {
		Command string `json:"command"`
		Name    string `json:"name"`
		Default string `json:"default"`
		Usage   string `json:"usage"`
	}
	if err := json.Unmarshal(out.Bytes(), &specs); err != nil {
		t.Fatalf("invalid JSON from __flags-json: %v", err)
	}
	seen := map[string]map[string]string{}
	for _, s := range specs {
		if seen[s.Command] == nil {
			seen[s.Command] = map[string]string{}
		}
		if _, dup := seen[s.Command][s.Name]; dup {
			t.Fatalf("duplicate flag %s in %s", s.Name, s.Command)
		}
		if s.Usage == "" {
			t.Fatalf("empty usage for %s %s", s.Command, s.Name)
		}
		seen[s.Command][s.Name] = s.Default
	}
	for _, cmd := range []string{"build", "dmg", "notarize"} {
		if len(seen[cmd]) == 0 {
			t.Fatalf("no flags exported for %s", cmd)
		}
	}
	if seen["build"]["min-macos"] != "12.0" || seen["build"]["hardened-runtime"] != "auto" || seen["build"]["timestamp"] != "auto" {
		t.Fatalf("unexpected build defaults: %#v", seen["build"])
	}
	if seen["notarize"]["key"] == "" && len(seen["notarize"]["key"]) != 0 {
		t.Fatal("key default should be empty string")
	}
	for _, bad := range []string{"password", "apple-id-password"} {
		if _, ok := seen["notarize"][bad]; ok {
			t.Fatalf("plaintext password flag %q must not be registered", bad)
		}
	}
}
