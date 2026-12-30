package bundle

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func boolPtr(b bool) *bool { return &b }

// makeTestICNSData builds a real minimal icns file containing one valid 512x512
// PNG chunk (ic09) so both the icns header check and iconutil accept it.
func makeTestICNSData(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 512, 512))
	for i := range img.Pix {
		if i%4 == 3 {
			img.Pix[i] = 0xff
		} else {
			img.Pix[i] = 0x3b
		}
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	chunk := make([]byte, 8+pngBuf.Len())
	copy(chunk[0:4], "ic09")
	binary.BigEndian.PutUint32(chunk[4:8], uint32(len(chunk)))
	copy(chunk[8:], pngBuf.Bytes())
	out := make([]byte, 8+len(chunk))
	copy(out[0:4], "icns")
	binary.BigEndian.PutUint32(out[4:8], uint32(len(out)))
	copy(out[8:], chunk)
	return out
}

func parsePlistTypedForTest(t *testing.T, raw string) map[string]any {
	t.Helper()
	m, err := parsePlistXML([]byte(raw))
	if err != nil {
		t.Fatalf("rendered plist failed roundtrip parse: %v\n%s", err, raw)
	}
	return m
}

func writeTempFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestNormalizeMinMacOSDefaultAndFloor(t *testing.T) {
	dir := t.TempDir()
	c, err := normalizeOptions(Options{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if c.minMacOS != "12.0" {
		t.Fatalf("default minMacOS = %q, want 12.0", c.minMacOS)
	}
	for _, okVer := range []string{"12.0", "12", "12.4", "13.0", "14.1.2"} {
		if _, err := normalizeOptions(Options{Dir: dir, MinMacOS: okVer}); err != nil {
			t.Fatalf("MinMacOS %q should be accepted: %v", okVer, err)
		}
	}
	for _, badVer := range []string{"10.15", "11.0", "11", "11.9.9"} {
		if _, err := normalizeOptions(Options{Dir: dir, MinMacOS: badVer}); err == nil {
			t.Fatalf("MinMacOS %q below 12.0 must be rejected", badVer)
		}
	}
}

func TestValidateICNSHeaderRejectsNonICNS(t *testing.T) {
	good := makeTestICNSData(t)
	if err := validateICNSHeader(good); err != nil {
		t.Fatalf("valid synthetic icns rejected: %v", err)
	}
	badMagic := append([]byte(nil), good...)
	copy(badMagic[:4], "PNG0")
	if err := validateICNSHeader(badMagic); err == nil {
		t.Fatal("PNG bytes named .icns passed magic check")
	}
	badLen := append([]byte(nil), good...)
	binary.BigEndian.PutUint32(badLen[4:8], uint32(len(badLen))+4)
	if err := validateICNSHeader(badLen); err == nil {
		t.Fatal("icns length mismatch passed check")
	}
	if err := validateICNSHeader(good[:len(good)-16]); err == nil {
		t.Fatal("truncated icns passed check")
	}
	if err := validateICNSHeader([]byte("icns")); err == nil {
		t.Fatal("short 4-byte header passed check")
	}

	dir := t.TempDir()
	fake := writeTempFile(t, dir, "fake.icns", "just text with icns extension")
	if _, err := normalizeOptions(Options{Dir: dir, IconPath: fake}); err == nil {
		t.Fatal("fake text .icns accepted by normalizeOptions")
	}
}

func TestBuildRejectsCorruptInnerICNSBeforeGoBuild(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("iconutil check only runs on macOS")
	}
	dir := t.TempDir()
	raw := makeTestICNSData(t)
	// Corrupt inner PNG signature bytes (after outer icns 8 + chunk 8 headers).
	for i := 16; i < 24; i++ {
		raw[i] = 0xff
	}
	icp := filepath.Join(dir, "corrupt.icns")
	if err := os.WriteFile(icp, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := validateICNSHeader(raw); err != nil {
		t.Fatalf("outer header should pass, inner PNG corrupt: %v", err)
	}
	out := filepath.Join(dir, "Never.app")
	_, err := Build(t.Context(), Options{Dir: dir, Package: ".", Output: out, IconPath: icp})
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "icon") {
		t.Fatalf("expected icon validation error before build, got %v", err)
	}
	if _, statErr := os.Stat(out); !os.IsNotExist(statErr) {
		t.Fatalf("bundle was published despite corrupt icon: %v", statErr)
	}
}

func TestCodesignDefaultsAndArgumentOrder(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name          string
		identity      string
		hardened      *bool
		timestamp     *bool
		wantHardened  bool
		wantTimestamp bool
	}{
		{"unsigned", "", nil, nil, false, false},
		{"ad-hoc", "-", nil, nil, false, false},
		{"developer id defaults on", "Developer ID Application: Acme (ABCD1234)", nil, nil, true, true},
		{"developer id explicit off", "Developer ID Application: Acme (ABCD1234)", boolPtr(false), boolPtr(false), false, false},
		{"apple development timestamp on hardened off", "Apple Development: Me (ABCD)", nil, nil, false, true},
		{"ad-hoc explicit hardened on no timestamp", "-", boolPtr(true), nil, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, err := normalizeOptions(Options{Dir: dir, SignIdentity: tc.identity, HardenedRuntime: tc.hardened, Timestamp: tc.timestamp})
			if err != nil {
				t.Fatal(err)
			}
			if c.hardenedRuntime != tc.wantHardened || c.timestamp != tc.wantTimestamp {
				t.Fatalf("hardened=%v timestamp=%v, want %v/%v", c.hardenedRuntime, c.timestamp, tc.wantHardened, tc.wantTimestamp)
			}
		})
	}

	got := codesignSignArgs("/tmp/A.app", "Developer ID Application: X", true, true, "/tmp/ent.plist")
	want := []string{"--force", "--options", "runtime", "--timestamp", "--entitlements", "/tmp/ent.plist", "--sign", "Developer ID Application: X", "/tmp/A.app"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("codesign args = %q, want %q", got, want)
	}
	gotMin := codesignSignArgs("/tmp/A.app", "-", false, false, "")
	if !reflect.DeepEqual(gotMin, []string{"--force", "--sign", "-", "/tmp/A.app"}) {
		t.Fatalf("minimal ad-hoc codesign args = %q", gotMin)
	}
}

func TestEntitlementsAndInfoPlistValidation(t *testing.T) {
	dir := t.TempDir()
	if _, err := normalizeOptions(Options{Dir: dir, Entitlements: "missing.plist"}); err == nil {
		t.Fatal("missing entitlements file accepted")
	}
	writeTempFile(t, dir, "badxml.plist", "<plist><dict><key>oops</dict>")
	if _, err := normalizeOptions(Options{Dir: dir, Entitlements: "badxml.plist"}); err == nil {
		t.Fatal("malformed XML entitlements accepted")
	}
	writeTempFile(t, dir, "nondict.plist", `<?xml version="1.0"?><plist version="1.0"><string>not a dict</string></plist>`)
	if _, err := normalizeOptions(Options{Dir: dir, Entitlements: "nondict.plist"}); err == nil {
		t.Fatal("non-dict root entitlements accepted")
	}
	entOK := writeTempFile(t, dir, "ent.plist", `<?xml version="1.0"?><plist version="1.0"><dict><key>com.apple.security.cs.allow-jit</key><true/></dict></plist>`)
	c, err := normalizeOptions(Options{Dir: dir, Entitlements: entOK})
	if err != nil {
		t.Fatal(err)
	}
	if c.entitlements != entOK {
		t.Fatalf("entitlements path = %q, want %q", c.entitlements, entOK)
	}
}

func TestInfoPlistMergePrecedenceAndTypedExtras(t *testing.T) {
	dir := t.TempDir()
	custom := `<?xml version="1.0"?><plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>evil</string>
<key>CFBundleIdentifier</key><string>wrong.bundle</string>
<key>CFBundlePackageType</key><string>XPC!</string>
<key>CFBundleShortVersionString</key><string>9.9.9</string>
<key>CFBundleVersion</key><string>99</string>
<key>CFBundleName</key><string>evil-name</string>
<key>LSMinimumSystemVersion</key><string>10.15</string>
<key>NSHumanReadableCopyright</key><string>Copyright &amp; Co</string>
<key>CustomBool</key><true/>
<key>CustomInt</key><integer>42</integer>
<key>CFBundleURLTypes</key><array><dict><key>CFBundleURLSchemes</key><array><string>myapp</string></array></dict></array>
</dict></plist>`
	customPath := writeTempFile(t, dir, "custom.plist", custom)
	docTypes := `[{"CFBundleTypeName":"Plain Text","CFBundleTypeExtensions":["txt","md"],"LSHandlerRank":2}]`
	c, err := normalizeOptions(Options{
		Dir: dir, Name: "Good Name", BundleID: "com.example.good", Version: "2.3.4", BuildVersion: "12",
		InfoPlist: customPath, LSUIElement: true, DocumentTypes: docTypes,
	})
	if err != nil {
		t.Fatal(err)
	}
	raw := renderInfoPlist(c)
	m := parsePlistTypedForTest(t, raw)
	if m["CFBundleExecutable"] != "Good-Name" || m["CFBundleIdentifier"] != "com.example.good" ||
		m["CFBundlePackageType"] != "APPL" || m["CFBundleShortVersionString"] != "2.3.4" ||
		m["CFBundleVersion"] != "12" || m["CFBundleName"] != "Good Name" || m["LSMinimumSystemVersion"] != "12.0" {
		t.Fatalf("protected keys were not enforced: %#v", m)
	}
	if m["NSHumanReadableCopyright"] != "Copyright & Co" || m["CustomBool"] != true || m["CustomInt"] != int64(42) {
		t.Fatalf("custom non-conflicting keys lost or type-changed: %#v", m)
	}
	if m["LSUIElement"] != true {
		t.Fatalf("LSUIElement should be bool true: %#v", m["LSUIElement"])
	}
	if _, ok := m["CFBundleURLTypes"].([]any); !ok {
		t.Fatalf("CFBundleURLTypes array structure lost: %#v", m["CFBundleURLTypes"])
	}
	dt, ok := m["CFBundleDocumentTypes"].([]any)
	if !ok || len(dt) != 1 {
		t.Fatalf("CFBundleDocumentTypes not a 1-element array: %#v", m["CFBundleDocumentTypes"])
	}
	dt0 := dt[0].(map[string]any)
	exts, ok := dt0["CFBundleTypeExtensions"].([]any)
	if !ok || len(exts) != 2 || exts[0] != "txt" || dt0["LSHandlerRank"] != int64(2) {
		t.Fatalf("CFBundleDocumentTypes extensions/rank types wrong: %#v", dt0)
	}

	// -lsui-element false does not write false over a custom LSUIElement=false,
	// while explicit -document-types file overrides custom CFBundleDocumentTypes.
	dtFile := writeTempFile(t, dir, "types.json", docTypes)
	c2, err := normalizeOptions(Options{Dir: dir, InfoPlist: customPath, DocumentTypes: dtFile})
	if err != nil {
		t.Fatalf("document types from JSON file rejected: %v", err)
	}
	if c2.documentTypes == nil {
		t.Fatal("documentTypes parsed in normalizeOptions should be non-nil")
	}

	for _, badDoc := range []string{"not json", `{"a":1}`, `[]`, `[null]`, `[{"X":null}]`} {
		if _, err := normalizeOptions(Options{Dir: dir, DocumentTypes: badDoc}); err == nil {
			t.Fatalf("invalid document-types %q accepted", badDoc)
		}
	}
}

func TestLDFlagsPassedToGoBuild(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Build runs external tools only on darwin")
	}
	dir := t.TempDir()
	t.Setenv("GOWORK", "off")
	fakeBin := t.TempDir()
	trace := filepath.Join(fakeBin, "go.args")
	goScript := `#!/bin/sh
printf 'CGO=%s\n' "$CGO_ENABLED" >> "$KITE_GO_TRACE"
for a in "$@"; do printf '%s\n' "$a" >> "$KITE_GO_TRACE"; done
out=""
prev=""
for a in "$@"; do if [ "$prev" = "-o" ]; then out="$a"; fi; prev="$a"; done
if [ -n "$out" ]; then printf '#!/bin/sh\n' > "$out"; chmod 755 "$out"; fi
exit 0
`
	lipoScript := `#!/bin/sh
out=""
prev=""
for a in "$@"; do if [ "$prev" = "-output" ]; then out="$a"; fi; prev="$a"; done
if [ -n "$out" ]; then printf 'merged\n' > "$out"; fi
exit 0
`
	if err := os.WriteFile(filepath.Join(fakeBin, "go"), []byte(goScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fakeBin, "lipo"), []byte(lipoScript), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KITE_GO_TRACE", trace)
	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	ld := "-X main.version=1.2.3 -X github.com/amuluze/kite/app.Version=1.2.3"
	if _, err := Build(t.Context(), Options{Dir: dir, Package: ".", Output: "Out.app", LDFlags: ld, Universal: true}); err != nil {
		t.Fatalf("Build with fake go failed: %v", err)
	}
	data, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	wantArg := "-ldflags=" + ld
	count, cgoZero := 0, 0
	for _, l := range lines {
		if l == wantArg {
			count++
		}
		if l == "CGO=0" {
			cgoZero++
		}
	}
	if count != 2 || cgoZero != 2 {
		t.Fatalf("expected -ldflags in both universal builds and CGO_ENABLED=0 twice (ld=%d cgo=%d); args=%q", count, cgoZero, lines)
	}
}

func TestTagsPassedToGoBuild(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Build runs external tools only on darwin")
	}
	dir := t.TempDir()
	t.Setenv("GOWORK", "off")
	fakeBin := t.TempDir()
	trace := filepath.Join(fakeBin, "go.args")
	goScript := `#!/bin/sh
for a in "$@"; do printf '%s\n' "$a" >> "$KITE_GO_TRACE"; done
out=""
prev=""
for a in "$@"; do if [ "$prev" = "-o" ]; then out="$a"; fi; prev="$a"; done
if [ -n "$out" ]; then printf '#!/bin/sh\n' > "$out"; chmod 755 "$out"; fi
exit 0
`
	lipoScript := `#!/bin/sh
out=""
prev=""
for a in "$@"; do if [ "$prev" = "-output" ]; then out="$a"; fi; prev="$a"; done
if [ -n "$out" ]; then printf 'merged\n' > "$out"; fi
exit 0
`
	if err := os.WriteFile(filepath.Join(fakeBin, "go"), []byte(goScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fakeBin, "lipo"), []byte(lipoScript), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KITE_GO_TRACE", trace)
	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, universal := range []bool{false, true} {
		if err := os.Remove(trace); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if _, err := Build(t.Context(), Options{Dir: dir, Package: ".", Output: "Tagged.app", Tags: "desktop,fixturetag", Universal: universal}); err != nil {
			t.Fatalf("Build (universal=%v) with fake go failed: %v", universal, err)
		}
		data, err := os.ReadFile(trace)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		count := 0
		for _, l := range lines {
			if l == "-tags=desktop,fixturetag" {
				count++
			}
		}
		want := 1
		if universal {
			want = 2
		}
		if count != want {
			t.Fatalf("universal=%v: expected -tags in %d go build invocations, got %d (args=%q)", universal, want, count, lines)
		}
	}
}
