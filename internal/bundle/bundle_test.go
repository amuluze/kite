package bundle

import (
	"context"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func parsePlistStringsAndBools(t *testing.T, data string) (map[string]string, map[string]bool) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(data))
	m := map[string]string{}
	b := map[string]bool{}
	curTag, curKey := "", ""
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		switch el := tok.(type) {
		case xml.StartElement:
			curTag = el.Name.Local
			if (curTag == "true" || curTag == "false") && curKey != "" {
				b[curKey] = curTag == "true"
				curKey = ""
			}
		case xml.EndElement:
			curTag = ""
		case xml.CharData:
			raw := string(el)
			if curTag == "key" {
				curKey = strings.TrimSpace(raw)
			} else if curTag == "string" && curKey != "" {
				m[curKey] = raw
				curKey = ""
			}
		}
	}
	return m, b
}

func TestRenderInfoPlistEscapesAndDefaults(t *testing.T) {
	c := config{
		execName:     "My-App",
		bundleID:     "com.example.myapp",
		name:         "My & <App>",
		version:      "1.2.3",
		buildVersion: "7",
		minMacOS:     "12.0",
		iconPath:     "/tmp/AppIcon.icns",
	}
	raw := renderInfoPlist(c)
	if strings.Contains(raw, "My & <App>") {
		t.Fatal("plist contains unescaped XML special characters")
	}
	m, b := parsePlistStringsAndBools(t, raw)
	if m["CFBundleName"] != c.name || m["CFBundleExecutable"] != "My-App" || m["CFBundleShortVersionString"] != "1.2.3" || m["LSMinimumSystemVersion"] != "12.0" || m["CFBundleIconFile"] != "AppIcon.icns" {
		t.Fatalf("parsed plist strings mismatch: %v", m)
	}
	if !b["NSHighResolutionCapable"] {
		t.Fatal("NSHighResolutionCapable must be true for Retina rendering")
	}

	c.minMacOS, c.iconPath = "", ""
	m, _ = parsePlistStringsAndBools(t, renderInfoPlist(c))
	if _, ok := m["LSMinimumSystemVersion"]; ok {
		t.Fatal("empty MinMacOS should omit LSMinimumSystemVersion")
	}
	if _, ok := m["CFBundleIconFile"]; ok {
		t.Fatal("empty icon should omit CFBundleIconFile")
	}
}

func TestNormalizeOptionsAndGuards(t *testing.T) {
	dir := t.TempDir()
	c, err := normalizeOptions(Options{Dir: dir, Package: "./examples/counter"})
	if err != nil {
		t.Fatal(err)
	}
	if c.execName != "counter" || c.name != "counter" || c.bundleID != "com.kite.counter" || c.version != "0.1.0" || c.buildVersion != "1" {
		t.Fatalf("default config mismatch: %+v", c)
	}
	if c.output != filepath.Join(dir, "counter.app") {
		t.Fatalf("default output = %q", c.output)
	}

	for _, opts := range []Options{
		{Dir: dir, BundleID: "bad id"},
		{Dir: dir, BundleID: "nodot"},
		{Dir: dir, Version: "v1"},
		{Dir: dir, BuildVersion: "1..2"},
		{Dir: dir, Version: "1.2.3.4"},
	} {
		if _, err := normalizeOptions(opts); err == nil {
			t.Fatalf("expected validation error for %+v", opts)
		}
	}
	badIcon := filepath.Join(dir, "icon.png")
	if err := os.WriteFile(badIcon, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := normalizeOptions(Options{Dir: dir, IconPath: "icon.png"}); err == nil {
		t.Fatal("non-.icns icon should be rejected")
	}

	// Existing non-bundle directory is protected before any build runs.
	protected := filepath.Join(dir, "Keep.app")
	if err := os.MkdirAll(protected, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(protected, "user-data.txt")
	if err := os.WriteFile(marker, []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = Build(context.Background(), Options{Dir: dir, Package: ".", Output: protected})
	if err == nil || !strings.Contains(err.Error(), "without Contents/Info.plist") {
		t.Fatalf("expected bundle marker protection error, got %v", err)
	}
	if data, err := os.ReadFile(marker); err != nil || string(data) != "keep me" {
		t.Fatal("protected directory contents were modified")
	}

	env := buildEnv([]string{"PATH=/bin", "CGO_ENABLED=1", "HOME=/tmp"})
	joined := strings.Join(env, ";")
	if strings.Contains(joined, "CGO_ENABLED=1") || !strings.Contains(joined, "CGO_ENABLED=0") {
		t.Fatalf("buildEnv did not force CGO_ENABLED=0: %v", env)
	}
}
