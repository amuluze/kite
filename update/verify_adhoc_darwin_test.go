//go:build darwin

package update

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRealMacVerifierAdHocBundleNeedsNoShim(t *testing.T) {
	if _, err := exec.LookPath("codesign"); err != nil {
		t.Skip("codesign unavailable")
	}
	dir := t.TempDir()
	app := filepath.Join(dir, "AdHocDemo.app")
	macDir := filepath.Join(app, "Contents", "MacOS")
	if err := os.MkdirAll(macDir, 0o755); err != nil {
		t.Fatal(err)
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>com.kite.verify.adhoc.demo</string>
<key>CFBundleExecutable</key><string>AdHocDemo</string>
<key>CFBundlePackageType</key><string>APPL</string>
</dict></plist>
`
	if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(macDir, "AdHocDemo")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("codesign", "--force", "--sign", "-", app).CombinedOutput(); err != nil {
		t.Fatalf("ad-hoc codesign failed: %v\n%s", err, out)
	}
	// Production default verifier mode (gatekeeperStaplerOrSPCTL), no transport or PATH shims.
	v := &macVerifier{runner: defaultCommandRunner(), gatekeeperMode: gatekeeperStaplerOrSPCTL}
	if err := v.VerifyBundle(context.Background(), app, currentCodeIdentity{adHoc: true}); err != nil {
		t.Fatalf("default macVerifier must accept valid ad-hoc bundle for ad-hoc current without stapler/spctl: %v", err)
	}
}
