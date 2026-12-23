//go:build darwin && !ios

package bundle

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuildUniversal2BundleAndAdHocSign(t *testing.T) {
	t.Setenv("GOWORK", "off")
	// Deliberately set conflicting env values: universal build must override both.
	t.Setenv("CGO_ENABLED", "1")
	t.Setenv("GOARCH", "arm64")

	srcDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(srcDir, "go.mod"), []byte("module example.com/kiteuniversal\n\ngo 1.25\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "main.go"), []byte("package main\nimport \"fmt\"\nfunc main() { fmt.Println(\"kite-universal-ok\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	res, err := Build(ctx, Options{
		Dir:          srcDir,
		Package:      ".",
		Output:       "dist/Uni.app",
		Name:         "Uni",
		BundleID:     "com.example.kiteuni",
		Universal:    true,
		SignIdentity: "-",
	})
	if err != nil {
		t.Fatalf("Build universal signed failed: %v", err)
	}
	if !res.Universal || !res.Signed {
		t.Fatalf("Result flags = %+v, want Universal and Signed", res)
	}

	lipoOut, err := exec.Command("lipo", "-archs", res.Executable).CombinedOutput()
	if err != nil {
		t.Fatalf("lipo -archs failed: %v\n%s", err, lipoOut)
	}
	archs := strings.Fields(string(lipoOut))
	if len(archs) != 2 || !strings.Contains(string(lipoOut), "arm64") || !strings.Contains(string(lipoOut), "x86_64") {
		t.Fatalf("lipo -archs = %q, want arm64 and x86_64", lipoOut)
	}
	if out, err := exec.Command("codesign", "--verify", "--strict", res.AppPath).CombinedOutput(); err != nil {
		t.Fatalf("codesign verify on universal bundle failed: %v\n%s", err, out)
	}
	runOut, err := exec.Command(res.Executable).CombinedOutput()
	if err != nil || strings.TrimSpace(string(runOut)) != "kite-universal-ok" {
		t.Fatalf("running universal executable failed: %v out=%q", err, runOut)
	}
}
