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

func TestBuildAppBundleEndToEndAndAdHocSigning(t *testing.T) {
	// Isolate from any enclosing go.work while building the temp module, and
	// deliberately set CGO_ENABLED=1 to prove Build forces it back to 0.
	t.Setenv("GOWORK", "off")
	t.Setenv("CGO_ENABLED", "1")

	srcDir := t.TempDir()
	writeFile := func(rel, content string) {
		t.Helper()
		p := filepath.Join(srcDir, rel)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeFile("go.mod", "module example.com/kitebundletest\n\ngo 1.25\n")
	writeFile("main.go", `package main
import "fmt"
func main() { fmt.Println("kite-bundle-ok") }
`)
	iconData := []byte("fake-icns-resource-for-bundle-seal-test")
	writeFile("Icon.icns", string(iconData))

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	opts := Options{
		Dir:          srcDir,
		Package:      ".",
		Output:       "dist/Demo.app", // relative to Dir, without .app handling tested below
		Name:         "Demo & Tool",
		BundleID:     "com.example.demotool",
		Version:      "1.2.3",
		BuildVersion: "4",
		MinMacOS:     "12.0",
		IconPath:     "Icon.icns",
	}
	res, err := Build(ctx, opts)
	if err != nil {
		t.Fatalf("Build unsigned failed: %v", err)
	}
	expectedApp := filepath.Join(srcDir, "dist", "Demo.app")
	if res.AppPath != expectedApp || res.Signed {
		t.Fatalf("Build result = %+v, want AppPath %q unsigned", res, expectedApp)
	}

	out, err := exec.Command(res.Executable).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "kite-bundle-ok" {
		t.Fatalf("built executable run failed: %v, output=%q", err, out)
	}
	modInfo, err := exec.Command("go", "version", "-m", res.Executable).CombinedOutput()
	if err != nil {
		t.Fatalf("go version -m failed: %v\n%s", err, modInfo)
	}
	if !strings.Contains(string(modInfo), "CGO_ENABLED=0") {
		t.Fatalf("binary was not built with CGO_ENABLED=0:\n%s", modInfo)
	}
	plistBytes, err := os.ReadFile(filepath.Join(res.AppPath, "Contents", "Info.plist"))
	if err != nil {
		t.Fatal(err)
	}
	m, b := parsePlistStringsAndBools(t, string(plistBytes))
	if m["CFBundleExecutable"] != "Demo-Tool" || m["CFBundleName"] != "Demo & Tool" || m["CFBundleIdentifier"] != "com.example.demotool" || m["CFBundleShortVersionString"] != "1.2.3" || m["CFBundleVersion"] != "4" || m["LSMinimumSystemVersion"] != "12.0" || m["CFBundleIconFile"] != "AppIcon.icns" || !b["NSHighResolutionCapable"] {
		t.Fatalf("published Info.plist mismatch: strings=%v bools=%v", m, b)
	}
	copiedIcon, err := os.ReadFile(filepath.Join(res.AppPath, "Contents", "Resources", "AppIcon.icns"))
	if err != nil || string(copiedIcon) != string(iconData) {
		t.Fatalf("copied icon mismatch: %q err=%v", copiedIcon, err)
	}

	// Stale files disappear on a clean rebuild.
	stale := filepath.Join(res.AppPath, "Contents", "Resources", "stale.txt")
	os.WriteFile(stale, []byte("old"), 0o644)
	opts.SignIdentity = "-"
	res, err = Build(ctx, opts)
	if err != nil {
		t.Fatalf("Build ad-hoc signed failed: %v", err)
	}
	if !res.Signed {
		t.Fatal("Result.Signed = false for ad-hoc build")
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale resource survived rebuild: err=%v", err)
	}
	// Build itself already ran codesign --verify --strict; also verify directly
	// and run the signed executable to prove a runnable signed bundle.
	if out, err := exec.Command("codesign", "--verify", "--strict", res.AppPath).CombinedOutput(); err != nil {
		t.Fatalf("independent codesign verify failed: %v\n%s", err, out)
	}
	out, err = exec.Command(res.Executable).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "kite-bundle-ok" {
		t.Fatalf("signed executable run failed: %v, output=%q", err, out)
	}
}
