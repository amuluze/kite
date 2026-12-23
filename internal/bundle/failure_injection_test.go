//go:build darwin && !ios

package bundle

import (
	"context"
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestBuildExternalToolFailuresPreservePreviousBundle covers TEST.md's required
// failure paths: go build, codesign and lipo failures must never replace a valid
// previous bundle, must run the injected tool, and must clean staging dirs.
func TestBuildExternalToolFailuresPreservePreviousBundle(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("CGO_ENABLED", "1")

	srcDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(srcDir, "go.mod"), []byte("module example.com/kitefailinject\n\ngo 1.25\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "main.go"), []byte("package main\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(srcDir, "dist", "Keep.app")
	baseOpts := Options{
		Dir: srcDir, Package: ".", Output: out,
		Name: "Keep", BundleID: "com.example.keep", Version: "1.0.0", BuildVersion: "1",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	base, err := Build(ctx, baseOpts)
	if err != nil {
		t.Fatalf("baseline Build failed: %v", err)
	}
	execPath := base.Executable
	originalHash := sha256File(t, execPath)

	cases := []struct {
		name     string
		tool     string
		exitCode string
		mutate   func(o *Options)
		wantErr  string
	}{
		{
			name: "go build fails", tool: "go", exitCode: "23",
			mutate:  func(o *Options) { o.SignIdentity = "-" },
			wantErr: "go build failed",
		},
		{
			name: "codesign fails", tool: "codesign", exitCode: "17",
			mutate:  func(o *Options) { o.SignIdentity = "-" },
			wantErr: "codesign failed",
		},
		{
			name: "lipo create fails", tool: "lipo", exitCode: "19",
			mutate:  func(o *Options) { o.Universal = true },
			wantErr: "lipo create failed",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fakeDir := t.TempDir()
			traceFile := filepath.Join(fakeDir, tc.tool+".called")
			t.Setenv("KITE_FAKE_TRACE", traceFile)
			script := "#!/bin/sh\nprintf 'invoked %s\\n' \"$*\" > \"$KITE_FAKE_TRACE\"\nexit " + tc.exitCode + "\n"
			if err := os.WriteFile(filepath.Join(fakeDir, tc.tool), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			origPath := os.Getenv("PATH")
			t.Setenv("PATH", fakeDir+string(os.PathListSeparator)+origPath)

			opts := baseOpts
			opts.SignIdentity = ""
			opts.Universal = false
			tc.mutate(&opts)

			_, err := Build(ctx, opts)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Build error = %v, want containing %q", err, tc.wantErr)
			}
			trace, traceErr := os.ReadFile(traceFile)
			if traceErr != nil || len(trace) == 0 {
				t.Fatalf("injected %s tool was never executed (traceErr=%v)", tc.tool, traceErr)
			}
			if got := sha256File(t, execPath); got != originalHash {
				t.Fatalf("previous bundle executable changed after failed build: hash %x -> %x", originalHash, got)
			}
			entries, readErr := os.ReadDir(filepath.Dir(out))
			if readErr != nil {
				t.Fatal(readErr)
			}
			for _, e := range entries {
				if strings.HasPrefix(e.Name(), ".kite-bundle-") {
					t.Fatalf("staging directory leaked after failure: %s", e.Name())
				}
			}
		})
	}
}

func sha256File(t *testing.T, path string) [32]byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return sha256.Sum256(data)
}
