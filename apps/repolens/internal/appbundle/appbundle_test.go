package appbundle

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteIconsetProducesValidPNGs(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "AppIcon.iconset")
	if err := writeIconset(dir); err != nil {
		t.Fatalf("writeIconset failed: %v", err)
	}
	for _, spec := range iconsetSpec {
		f, err := os.Open(filepath.Join(dir, spec.name))
		if err != nil {
			t.Fatalf("missing iconset file %s: %v", spec.name, err)
		}
		cfg, err := png.DecodeConfig(f)
		f.Close()
		if err != nil {
			t.Fatalf("decode config %s: %v", spec.name, err)
		}
		if cfg.Width != spec.size || cfg.Height != spec.size {
			t.Fatalf("%s dimensions = %dx%d, want %dx%d", spec.name, cfg.Width, cfg.Height, spec.size, spec.size)
		}
	}
}
