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

func TestCreateDMGRealHdiutilMountAndRun(t *testing.T) {
	t.Setenv("GOWORK", "off")
	srcDir := t.TempDir()
	os.WriteFile(filepath.Join(srcDir, "go.mod"), []byte("module example.com/kitedmgreal\n\ngo 1.25\n"), 0o644)
	os.WriteFile(filepath.Join(srcDir, "main.go"), []byte("package main\nimport \"fmt\"\nfunc main() { fmt.Println(\"kite-dmg-ok\") }\n"), 0o644)

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	res, err := Build(ctx, Options{Dir: srcDir, Package: ".", Output: "dist/DMGDemo.app", Name: "DMGDemo", BundleID: "com.example.dmgdemo", SignIdentity: "-"})
	if err != nil {
		t.Fatalf("baseline Build failed: %v", err)
	}

	dmgPath := filepath.Join(srcDir, "dist", "DMGDemo.dmg")
	dres, err := CreateDMG(ctx, DMGOptions{Dir: srcDir, Output: dmgPath, Apps: []string{res.AppPath}, VolumeName: "DMGDemo Vol"})
	if err != nil {
		t.Fatalf("real CreateDMG failed: %v", err)
	}
	if dres.Signed || dres.DMGPath != dmgPath {
		t.Fatalf("unexpected real DMG result: %+v", dres)
	}
	if out, err := exec.Command("hdiutil", "verify", dmgPath).CombinedOutput(); err != nil {
		t.Fatalf("independent hdiutil verify failed: %v\n%s", err, out)
	}

	mountDir := filepath.Join(srcDir, "mnt")
	if err := os.MkdirAll(mountDir, 0o755); err != nil {
		t.Fatal(err)
	}
	mountOut, err := exec.Command("hdiutil", "attach", "-readonly", "-nobrowse", "-mountpoint", mountDir, dmgPath).CombinedOutput()
	if err != nil {
		t.Fatalf("hdiutil attach failed: %v\n%s", err, mountOut)
	}
	defer func() {
		_ = exec.Command("hdiutil", "detach", "-force", mountDir).Run()
	}()

	appsLink := filepath.Join(mountDir, "Applications")
	st, err := os.Lstat(appsLink)
	if err != nil || st.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("/Applications in DMG is not a symlink: st=%v err=%v", st, err)
	}
	if target, _ := os.Readlink(appsLink); target != "/Applications" {
		t.Fatalf("DMG Applications symlink points to %q, want /Applications", target)
	}
	execInDMG := filepath.Join(mountDir, "DMGDemo.app", "Contents", "MacOS", "DMGDemo")
	runOut, err := exec.Command(execInDMG).CombinedOutput()
	if err != nil || strings.TrimSpace(string(runOut)) != "kite-dmg-ok" {
		t.Fatalf("running executable from mounted DMG failed: %v out=%q", err, runOut)
	}

	if err := exec.Command("hdiutil", "detach", mountDir).Run(); err != nil {
		t.Fatalf("hdiutil detach failed: %v", err)
	}
	// Second CreateDMG over existing regular .dmg succeeds cleanly with no staging leftovers.
	if _, err := CreateDMG(ctx, DMGOptions{Dir: srcDir, Output: dmgPath, Apps: []string{res.AppPath}}); err != nil {
		t.Fatalf("second CreateDMG overwrite failed: %v", err)
	}
	entries, _ := os.ReadDir(filepath.Dir(dmgPath))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".kite-dmg-") {
			t.Fatalf("staging directory leaked after real CreateDMG: %s", e.Name())
		}
	}
}
