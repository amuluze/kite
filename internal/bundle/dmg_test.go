package bundle

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeFakeAppBundle(t *testing.T, parent, name string) string {
	t.Helper()
	app := filepath.Join(parent, name)
	if err := os.MkdirAll(filepath.Join(app, "Contents", "MacOS"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte("<plist/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	execPath := filepath.Join(app, "Contents", "MacOS", strings.TrimSuffix(name, ".app"))
	if err := os.WriteFile(execPath, []byte("#!/bin/sh\necho ok\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(execPath, 0o755); err != nil {
		t.Fatal(err)
	}
	return app
}

func TestNormalizeDMGOptionsGuards(t *testing.T) {
	dir := t.TempDir()
	app := makeFakeAppBundle(t, dir, "MyApp.app")

	c, err := normalizeDMGOptions(DMGOptions{Dir: dir, Apps: []string{app}})
	if err != nil {
		t.Fatal(err)
	}
	if c.fsName != "HFS+" || c.format != "UDZO" || c.volumeName != "MyApp" || c.output != filepath.Join(dir, "MyApp.dmg") {
		t.Fatalf("default dmg config mismatch: %+v", c)
	}

	if _, err := normalizeDMGOptions(DMGOptions{Dir: dir, Apps: []string{app}, FS: "apfs", VolumeName: "Vol"}); err != nil {
		t.Fatalf("APFS fs should be accepted: %v", err)
	}

	badCases := []DMGOptions{
		{Dir: dir}, // no apps
		{Dir: dir, Apps: []string{filepath.Join(dir, "Missing.app")}},
		{Dir: dir, Apps: []string{app}, FS: "ext4"},
		{Dir: dir, Apps: []string{app}, FS: "UFS"},
		{Dir: dir, Apps: []string{app}, VolumeName: "bad/name"},
		{Dir: dir, Apps: []string{app}, VolumeName: "-leadingdash"},
		{Dir: dir, Apps: []string{app}, VolumeName: strings.Repeat("a", 256)},
		{Dir: dir, Apps: []string{app}, Format: "bad-format"},
	}
	notBundle := filepath.Join(dir, "Plain.app")
	os.MkdirAll(notBundle, 0o755)
	badCases = append(badCases, DMGOptions{Dir: dir, Apps: []string{notBundle}})

	linkApp := filepath.Join(dir, "Link.app")
	os.Symlink(app, linkApp)
	badCases = append(badCases, DMGOptions{Dir: dir, Apps: []string{linkApp}})

	// Applications.app collides with the /Applications symlink name in DMG root.
	appsDir := filepath.Join(dir, "apps")
	os.MkdirAll(appsDir, 0o755)
	appNamedApps := makeFakeAppBundle(t, appsDir, "Applications.app")
	badCases = append(badCases, DMGOptions{Dir: dir, Apps: []string{appNamedApps}})

	// Two apps with identical basename collide in staging root.
	dirA := filepath.Join(dir, "a")
	dirB := filepath.Join(dir, "b")
	dupA := makeFakeAppBundle(t, dirA, "Dup.app")
	dupB := makeFakeAppBundle(t, dirB, "Dup.app")
	badCases = append(badCases, DMGOptions{Dir: dir, Apps: []string{dupA, dupB}})

	for i, bc := range badCases {
		if _, err := normalizeDMGOptions(bc); err == nil {
			t.Fatalf("bad DMG case #%d should be rejected: %+v", i, bc)
		}
	}

	// Existing output directory or symlink named *.dmg must never be replaced.
	outDirExisting := filepath.Join(dir, "Existing.dmg")
	os.MkdirAll(outDirExisting, 0o755)
	if _, err := normalizeDMGOptions(DMGOptions{Dir: dir, Apps: []string{app}, Output: outDirExisting}); err == nil {
		t.Fatal("existing directory output .dmg was accepted")
	}
	outLink := filepath.Join(dir, "Link.dmg")
	os.Symlink(outDirExisting, outLink)
	if _, err := normalizeDMGOptions(DMGOptions{Dir: dir, Apps: []string{app}, Output: outLink}); err == nil {
		t.Fatal("symlink output .dmg was accepted")
	}

	// Output inside the source app would recursively copy itself during staging.
	if _, err := normalizeDMGOptions(DMGOptions{Dir: dir, Apps: []string{app}, Output: filepath.Join(app, "Inner.dmg")}); err == nil {
		t.Fatal("output inside source .app was accepted")
	}
}

// installFakeDMGTools places fake hdiutil and codesign scripts on PATH that log
// argv to a trace file and optionally fail on a chosen subcommand.
func installFakeDMGTools(t *testing.T) (traceFile string) {
	t.Helper()
	fakeBin := t.TempDir()
	traceFile = filepath.Join(fakeBin, "trace.log")
	hdiutilScript := `#!/bin/sh
printf 'hdiutil:' >> "$KITE_DMG_TRACE"
for a in "$@"; do printf ' <%s>' "$a" >> "$KITE_DMG_TRACE"; done
printf '\n' >> "$KITE_DMG_TRACE"
src=""
out=""
prev=""
for a in "$@"; do
  if [ "$prev" = "-srcfolder" ]; then src="$a"; fi
  if [ "$prev" = "-o" ]; then out="$a"; fi
  prev="$a"
done
if [ "$1" = "create" ]; then
  if [ "$KITE_FAKE_HDIUTIL_FAIL_ON" = "create" ]; then exit 9; fi
  if [ -n "$src" ]; then
    printf 'LINK=%s\n' "$(readlink "$src/Applications")" >> "$KITE_DMG_TRACE"
    printf 'LS=' >> "$KITE_DMG_TRACE"
    ls "$src" | tr '\n' ',' >> "$KITE_DMG_TRACE"
    printf '\n' >> "$KITE_DMG_TRACE"
  fi
  if [ -n "$out" ]; then printf 'fake-dmg-payload' > "$out"; fi
  exit 0
fi
if [ "$1" = "verify" ]; then
  if [ "$KITE_FAKE_HDIUTIL_FAIL_ON" = "verify" ]; then exit 8; fi
  exit 0
fi
exit 0
`
	codesignScript := `#!/bin/sh
printf 'codesign:' >> "$KITE_DMG_TRACE"
for a in "$@"; do printf ' <%s>' "$a" >> "$KITE_DMG_TRACE"; done
printf '\n' >> "$KITE_DMG_TRACE"
if [ "$KITE_FAKE_CODESIGN_EXIT" != "" ]; then exit "$KITE_FAKE_CODESIGN_EXIT"; fi
exit 0
`
	if err := os.WriteFile(filepath.Join(fakeBin, "hdiutil"), []byte(hdiutilScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fakeBin, "codesign"), []byte(codesignScript), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KITE_DMG_TRACE", traceFile)
	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return traceFile
}

func TestCreateDMGFakeToolOrderSymlinkAndFailureSafety(t *testing.T) {
	if testing.Short() {
		t.Skip("external tool contract test")
	}
	dir := t.TempDir()
	app := makeFakeAppBundle(t, dir, "MyApp.app")
	trace := installFakeDMGTools(t)

	out := filepath.Join(dir, "Out.dmg")
	res, err := CreateDMG(context.Background(), DMGOptions{
		Dir: dir, Output: out, Apps: []string{app}, VolumeName: "MyVol", SignIdentity: "Developer ID Application: X",
	})
	if err != nil {
		t.Fatalf("CreateDMG fake success failed: %v", err)
	}
	if res.DMGPath != out || !res.Signed {
		t.Fatalf("unexpected DMG result: %+v", res)
	}
	data, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "LINK=/Applications") || !strings.Contains(text, "MyApp.app") {
		t.Fatalf("staging did not contain app and /Applications symlink: %s", text)
	}
	if !strings.Contains(text, "<create>") || !strings.Contains(text, "<-format> <UDZO>") || !strings.Contains(text, "<-fs> <HFS+>") || !strings.Contains(text, "<-volname> <MyVol>") {
		t.Fatalf("hdiutil create flags mismatch:\n%s", text)
	}
	// Order: hdiutil create -> hdiutil verify -> codesign sign -> codesign verify.
	iCreate := strings.Index(text, "hdiutil: <create>")
	iVerifyDmg := strings.Index(text, "hdiutil: <verify>")
	iCodesignSign := strings.Index(text, "codesign: <")
	iCodesignVerify := strings.Index(text, "codesign: <--verify>")
	if !(iCreate >= 0 && iCreate < iVerifyDmg && iVerifyDmg < iCodesignSign && iCodesignSign < iCodesignVerify) {
		t.Fatalf("unexpected command order: create=%d verify=%d sign=%d verifySig=%d\n%s", iCreate, iVerifyDmg, iCodesignSign, iCodesignVerify, text)
	}
	if !strings.Contains(text, "<--timestamp>") {
		t.Fatalf("Developer ID DMG sign should include --timestamp by default:\n%s", text)
	}

	// Failure injections must leave pre-existing target DMG untouched and clean staging.
	original, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		envKey string
		envVal string
		sign   string
		want   string
	}{
		{"KITE_FAKE_HDIUTIL_FAIL_ON", "create", "", "hdiutil create failed"},
		{"KITE_FAKE_HDIUTIL_FAIL_ON", "verify", "", "hdiutil verify failed"},
		{"KITE_FAKE_CODESIGN_EXIT", "5", "Developer ID Application: X", "codesign"},
	} {
		t.Setenv(tc.envKey, tc.envVal)
		_, err := CreateDMG(context.Background(), DMGOptions{Dir: dir, Output: out, Apps: []string{app}, SignIdentity: tc.sign})
		t.Setenv(tc.envKey, "")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("failure %s=%s error = %v, want containing %q", tc.envKey, tc.envVal, err, tc.want)
		}
		now, _ := os.ReadFile(out)
		if string(now) != string(original) {
			t.Fatalf("old DMG modified after failed %s=%s", tc.envKey, tc.envVal)
		}
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".kite-dmg-") {
			t.Fatalf("staging directory leaked: %s", e.Name())
		}
	}
}

func TestCreateDMGAdHocTimestampDefault(t *testing.T) {
	dir := t.TempDir()
	app := makeFakeAppBundle(t, dir, "MyApp.app")
	trace := installFakeDMGTools(t)
	if _, err := CreateDMG(context.Background(), DMGOptions{Dir: dir, Apps: []string{app}, SignIdentity: "-"}); err != nil {
		t.Fatalf("ad-hoc DMG CreateDMG failed: %v", err)
	}
	b, _ := os.ReadFile(trace)
	if strings.Contains(string(b), "<--timestamp>") {
		t.Fatalf("ad-hoc DMG default should omit --timestamp: %s", string(b))
	}
	if !strings.Contains(string(b), "<- < ") && !strings.Contains(string(b), "<->") {
		t.Fatalf("ad-hoc identity '-' not passed: %s", string(b))
	}
}
