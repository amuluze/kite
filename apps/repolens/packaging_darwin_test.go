//go:build darwin

package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/amuluze/kite/apps/repolens/internal/appbundle"
	"github.com/amuluze/kite/apps/repolens/internal/appui"
)

func repoRootFromWD(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := wd
	for i := 0; i < 8; i++ {
		if st, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil && !st.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	t.Fatalf("could not locate go.mod above %s", wd)
	return ""
}

func runCmdTimeout(t *testing.T, timeout time.Duration, dir string, name string, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GIT_TERMINAL_PROMPT=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("%s %v timed out after %s:\n%s", name, args, timeout, stderr.String())
	}
	if err != nil {
		t.Fatalf("%s %v failed: %v\nstdout:\n%s\nstderr:\n%s", name, args, err, stdout.String(), stderr.String())
	}
	return stdout.String()
}

func TestRepoLensRealPackagingBuildApp(t *testing.T) {
	repoRoot := repoRootFromWD(t)
	tmp := t.TempDir()

	icnsPath := filepath.Join(tmp, "AppIcon.icns")
	if err := appbundle.WriteAppIconICNS(icnsPath); err != nil {
		t.Fatalf("WriteAppIconICNS: %v", err)
	}

	// Build the real kite CLI once, then use it to package RepoLens.
	kiteBin := filepath.Join(tmp, "kite-bin")
	runCmdTimeout(t, 3*time.Minute, repoRoot, "go", "build", "-o", kiteBin, "./cmd/kite")

	appPath := filepath.Join(tmp, appui.AppName+".app")
	const wantVersion = "1.0.0"
	runCmdTimeout(t, 5*time.Minute, repoRoot, kiteBin,
		"build",
		"-dir", repoRoot,
		"-o", appPath,
		"-name", appui.AppName,
		"-id", appui.DefaultBundleID,
		"-version", wantVersion,
		"-icon", icnsPath,
		"-sign", "-",
		"-ldflags=-X main.buildVersion="+wantVersion,
		"./apps/repolens",
	)

	plistPath := filepath.Join(appPath, "Contents", "Info.plist")
	if st, err := os.Stat(plistPath); err != nil || st.IsDir() {
		t.Fatalf("Info.plist missing at %s: %v", plistPath, err)
	}
	plistBuddy := "/usr/libexec/PlistBuddy"
	plistGet := func(key string) string {
		out := runCmdTimeout(t, 15*time.Second, "", plistBuddy, "-c", "Print :"+key, plistPath)
		return strings.TrimSpace(out)
	}

	if got := plistGet("CFBundleIdentifier"); got != appui.DefaultBundleID {
		t.Errorf("CFBundleIdentifier = %q, want %q", got, appui.DefaultBundleID)
	}
	iconFile := plistGet("CFBundleIconFile")
	if iconFile == "" {
		t.Error("CFBundleIconFile is empty")
	}
	if got := plistGet("CFBundleShortVersionString"); got != wantVersion {
		t.Errorf("CFBundleShortVersionString = %q, want %q", got, wantVersion)
	}

	resourcesDir := filepath.Join(appPath, "Contents", "Resources")
	icnsFound := false
	entries, err := os.ReadDir(resourcesDir)
	if err != nil {
		t.Fatalf("read Resources dir: %v", err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".icns") {
			icnsFound = true
			if iconFile != "" && e.Name() == iconFile {
				break
			}
		}
	}
	if !icnsFound {
		t.Errorf("no .icns icon found under %s", resourcesDir)
	}

	// Ad-hoc signature verification (also run by kite build, asserted here independently).
	runCmdTimeout(t, 60*time.Second, "", "codesign", "--verify", "--deep", "--strict", appPath)

	execName := plistGet("CFBundleExecutable")
	if execName == "" {
		execName = appui.AppName
	}
	exePath := filepath.Join(appPath, "Contents", "MacOS", execName)
	lipoOut := runCmdTimeout(t, 30*time.Second, "", "lipo", "-info", exePath)
	wantArch := "arm64"
	if runtime.GOARCH == "amd64" {
		wantArch = "x86_64"
	}
	if !strings.Contains(lipoOut, wantArch) {
		t.Errorf("lipo -info = %q, want architecture %q", lipoOut, wantArch)
	}

	// Running the bundled executable with -print-version must print ldflags version
	// without initializing AppKit.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, exePath, "-print-version").CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("bundled -print-version timed out: %v", err)
	}
	if err != nil {
		t.Fatalf("bundled -print-version failed: %v\n%s", err, out)
	}
	if string(out) != wantVersion+"\n" {
		t.Errorf("bundled -print-version stdout = %q, want %q", string(out), wantVersion+"\n")
	}
}
