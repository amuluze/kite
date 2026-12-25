//go:build darwin

package appbundle

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// WriteAppIconICNS generates a real macOS AppIcon.icns file at outPath using a
// temporary iconset directory (created with os.MkdirTemp and always removed)
// rendered in pure Go and compiled with the system iconutil tool. It returns an
// error on non-macOS platforms or if iconutil fails.
func WriteAppIconICNS(outPath string) error {
	if outPath == "" {
		return fmt.Errorf("appbundle: outPath must not be empty")
	}
	if _, err := exec.LookPath("iconutil"); err != nil {
		return fmt.Errorf("appbundle: iconutil not found: %w", err)
	}
	tmpDir, err := os.MkdirTemp("", "repolens-iconset-*")
	if err != nil {
		return fmt.Errorf("appbundle: create temp iconset root: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	iconsetDir := filepath.Join(tmpDir, "AppIcon.iconset")
	if err := writeIconset(iconsetDir); err != nil {
		return err
	}
	if dir := filepath.Dir(outPath); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("appbundle: create output dir: %w", err)
		}
	}
	cmd := exec.Command("iconutil", "-c", "icns", "-o", outPath, iconsetDir)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("appbundle: iconutil failed: %w: %s", err, bytes.TrimSpace(out))
	}
	return verifyICNSFile(outPath)
}

func verifyICNSFile(outPath string) error {
	f, err := os.Open(outPath)
	if err != nil {
		return fmt.Errorf("appbundle: open generated icns: %w", err)
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return fmt.Errorf("appbundle: stat generated icns: %w", err)
	}
	if st.Size() < 16 {
		return fmt.Errorf("appbundle: icns too small (%d bytes)", st.Size())
	}
	var magic [4]byte
	if _, err := f.Read(magic[:]); err != nil {
		return fmt.Errorf("appbundle: read icns magic: %w", err)
	}
	if string(magic[:]) != "icns" {
		return fmt.Errorf("appbundle: bad icns magic %q", magic[:])
	}
	return nil
}
