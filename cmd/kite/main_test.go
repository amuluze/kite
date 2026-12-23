package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCLIParsingAndHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"help"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "kite build") {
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
	if code := run([]string{"build", "-h"}, &out, &errOut); code != 0 || !strings.Contains(errOut.String(), "-universal") {
		t.Fatalf("build -h should list -universal: code=%d err=%q", code, errOut.String())
	}
	// Preflight validation errors happen inside Build and exit with 1.
	errOut.Reset()
	if code := run([]string{"build", "-dir", t.TempDir(), "-version", "not-a-version"}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "kite build:") {
		t.Fatalf("validation failure exit = %d err=%q", code, errOut.String())
	}
}
