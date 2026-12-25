//go:build darwin

package appbundle

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWriteAppIconICNSRealIconutil(t *testing.T) {
	out := filepath.Join(t.TempDir(), "nested", "AppIcon.icns")
	if err := WriteAppIconICNS(out); err != nil {
		t.Fatalf("WriteAppIconICNS failed: %v", err)
	}
	if err := verifyICNSFile(out); err != nil {
		t.Fatalf("verifyICNSFile failed: %v", err)
	}
	st, err := os.Stat(out)
	if err != nil || st.Size() < 4096 {
		t.Fatalf("expected substantial icns file, size=%v err=%v", st, err)
	}
	// Round-trip with real iconutil proves the container structure is readable
	// by Apple's packaging tooling (the same consumer `kite build -icon` uses).
	rtDir := filepath.Join(t.TempDir(), "roundtrip.iconset")
	cmd := exec.Command("iconutil", "-c", "iconset", "-o", rtDir, out)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("iconutil roundtrip failed: %v: %s", err, b)
	}
	entries, err := os.ReadDir(rtDir)
	if err != nil || len(entries) != len(iconsetSpec) {
		t.Fatalf("roundtrip iconset entries = %d err=%v, want %d", len(entries), err, len(iconsetSpec))
	}

	// Non-darwin stub is not callable on darwin, but empty outPath must fail cleanly.
	if err := WriteAppIconICNS(""); err == nil {
		t.Fatal("expected error for empty outPath")
	}
}
