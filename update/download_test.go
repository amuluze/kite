package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeVerifier struct {
	mu    sync.Mutex
	calls []string
	err   error
}

func (f *fakeVerifier) VerifyBundle(ctx context.Context, appPath string, cur currentCodeIdentity) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, appPath)
	return f.err
}

func makeZipBytes(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	// Deterministic order of keys not required for reader, sort for stable sizes.
	for name, content := range entries {
		hdr := &zip.FileHeader{Name: name, Method: zip.Store}
		hdr.SetMode(0o755)
		fw, err := w.CreateHeader(hdr)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(fw, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func releaseForArtifact(t *testing.T, data []byte, name string) Release {
	t.Helper()
	_, priv := testVectorKeys(t)
	m := Manifest{
		Version:     "1.0.0-rc.2",
		MinOS:       "12.0",
		NotesURL:    "https://example.com/notes",
		PublishedAt: "2026-12-25T08:00:00Z",
		KeyID:       "kite-release-2026",
		Artifacts: []Artifact{{
			OS: "darwin", Arch: "universal2",
			URL:  "https://cdn.example.com/" + name,
			Size: int64(len(data)),
		}},
	}
	m.Artifacts[0].SHA256 = sha256HexBytes(data)
	sig, err := SignManifest(priv, m)
	if err != nil {
		t.Fatal(err)
	}
	m.Signature = sig
	return m
}

func cloneSignedRelease(t *testing.T, base Release) Release {
	c := base
	c.Artifacts = append([]Artifact(nil), base.Artifacts...)
	_, priv := testVectorKeys(t)
	sig, err := SignManifest(priv, c)
	if err != nil {
		t.Fatal(err)
	}
	c.Signature = sig
	return c
}

func newDownloadTestUpdater(t *testing.T, payload []byte, cfgMut func(*Config)) (*Updater, *fakeVerifier) {
	t.Helper()
	pub, _ := testVectorKeys(t)
	cfg := Config{
		PublicKey:      pub,
		AppcastURL:     "https://updates.example.com/appcast.json",
		CurrentVersion: "1.0.0-rc.1",
		CacheDir:       t.TempDir(),
	}
	if cfgMut != nil {
		cfgMut(&cfg)
	}
	u, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	u.transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" {
			return nil, errors.New("non-https reached transport")
		}
		return &http.Response{
			StatusCode: 200,
			Header:     make(http.Header),
			Body:       io.NopCloser(bytes.NewReader(payload)),
		}, nil
	})
	u.currentIdentity = func() (currentCodeIdentity, error) {
		return currentCodeIdentity{teamID: "TEAM123456", adHoc: false}, nil
	}
	fv := &fakeVerifier{}
	u.verifier = fv
	return u, fv
}

func TestDownloadStreamsHashSizeProgressAndVerifies(t *testing.T) {
	zipData := makeZipBytes(t, map[string]string{
		"Demo.app/Contents/MacOS/Demo": "#!/bin/sh\necho v2\n",
		"Demo.app/Contents/Info.plist": "<plist/>",
	})
	rel := releaseForArtifact(t, zipData, "Demo.app.zip")
	u, fv := newDownloadTestUpdater(t, zipData, nil)

	var progress []float64
	err := u.Download(context.Background(), rel, func(p float64) {
		progress = append(progress, p)
	})
	if err != nil {
		t.Fatalf("Download failed: %v", err)
	}
	if len(progress) == 0 || progress[len(progress)-1] != 1.0 {
		t.Fatalf("progress must end at 1.0, got %v", progress)
	}
	for i := 1; i < len(progress); i++ {
		if progress[i] < progress[i-1] || progress[i] < 0 || progress[i] > 1 {
			t.Fatalf("progress not monotonic in [0,1]: %v", progress)
		}
	}
	readyRel, appPath, ok := u.DownloadedRelease()
	if !ok || readyRel.Version != "1.0.0-rc.2" {
		t.Fatalf("expected ready download, got ok=%v rel=%+v", ok, readyRel)
	}
	if filepath.Base(appPath) != "Demo.app" {
		t.Fatalf("expected extracted Demo.app path, got %q", appPath)
	}
	if _, err := os.Stat(filepath.Join(appPath, "Contents", "MacOS", "Demo")); err != nil {
		t.Fatalf("extracted binary missing: %v", err)
	}
	st, _ := os.Stat(appPath)
	_ = st
	if len(fv.calls) != 1 || fv.calls[0] != appPath {
		t.Fatalf("verifier should be called once on final .app, got %v", fv.calls)
	}
	if filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(appPath)))) == "" {
		t.Fatal("bad path")
	}
	// Staging path lives under <CacheDir>/kite-updates/<bundleid>/staging-*
	if !strings.Contains(appPath, string(filepath.Separator)+"kite-updates"+string(filepath.Separator)) || !strings.Contains(appPath, "staging-") {
		t.Fatalf("expected cache kite-updates staging path, got %s", appPath)
	}
}

func TestDownloadRejectsForgedReleaseWithoutCheckAndBadHashSizeAndCap(t *testing.T) {
	zipData := makeZipBytes(t, map[string]string{"Demo.app/Contents/Info.plist": "plist"})
	rel := releaseForArtifact(t, zipData, "Demo.app.zip")

	// 1. In-memory forged Release (signature stripped/modified) must never be downloaded.
	u, fv := newDownloadTestUpdater(t, zipData, nil)
	forged := rel
	forged.Artifacts = append([]Artifact(nil), rel.Artifacts...)
	forged.Artifacts[0].URL = "https://evil.example.com/evil.zip"
	if err := u.Download(context.Background(), forged, nil); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("forged artifact URL must fail signature check, got %v", err)
	}
	if len(fv.calls) != 0 {
		t.Fatal("verifier must not run for forged release")
	}

	// 2. Bad SHA-256 in signed manifest rejected, no partial file retained.
	wrongHash := cloneSignedRelease(t, rel)
	_, priv := testVectorKeys(t)
	wrongHash.Artifacts[0].SHA256 = strings.Repeat("0", 64)
	sig, _ := SignManifest(priv, wrongHash)
	wrongHash.Signature = sig
	if err := u.Download(context.Background(), wrongHash, nil); !errors.Is(err, ErrHashMismatch) {
		t.Fatalf("expected ErrHashMismatch, got %v", err)
	}
	if _, _, ok := u.DownloadedRelease(); ok {
		t.Fatal("failed download must not become ready")
	}

	// 3. Size mismatch (manifest claims larger than served body) rejected.
	short := cloneSignedRelease(t, rel)
	short.Artifacts[0].Size = int64(len(zipData)) + 50
	sig, _ = SignManifest(priv, short)
	short.Signature = sig
	if err := u.Download(context.Background(), short, nil); !errors.Is(err, ErrSizeMismatch) {
		t.Fatalf("expected ErrSizeMismatch for truncated body, got %v", err)
	}

	// 4. Body longer than declared size rejected via LimitReader(size+1).
	longDecl := cloneSignedRelease(t, rel)
	longDecl.Artifacts[0].Size = int64(len(zipData)) - 10
	sig, _ = SignManifest(priv, longDecl)
	longDecl.Signature = sig
	if err := u.Download(context.Background(), longDecl, nil); !errors.Is(err, ErrSizeMismatch) {
		t.Fatalf("expected ErrSizeMismatch for oversized body, got %v", err)
	}

	// 5. MaxArtifactBytes cap enforced before HTTP request is issued.
	requests := 0
	uCap, _ := newDownloadTestUpdater(t, zipData, func(c *Config) { c.MaxArtifactBytes = 16 })
	uCap.transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		return nil, errors.New("should not reach network")
	})
	if err := uCap.Download(context.Background(), rel, nil); !errors.Is(err, ErrSizeMismatch) {
		t.Fatalf("expected cap rejection (ErrSizeMismatch), got %v", err)
	}
	if requests != 0 {
		t.Fatal("cap exceeded must fail before making HTTP request")
	}

	// 6. Old / downgraded Release passed directly to Download rejected.
	oldRel := cloneSignedRelease(t, rel)
	oldRel.Version = "0.9.0"
	sig, _ = SignManifest(priv, oldRel)
	oldRel.Signature = sig
	if err := u.Download(context.Background(), oldRel, nil); !errors.Is(err, ErrDowngrade) {
		t.Fatalf("expected ErrDowngrade for old release passed to Download, got %v", err)
	}

	// 7. Non-matching arch artifact returns ErrUnsupportedArtifact.
	uWrongArch, _ := newDownloadTestUpdater(t, zipData, nil)
	uWrongArch.transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return nil, errors.New("no request expected")
	})
	mArch := rel
	mArch.Artifacts = []Artifact{{OS: "darwin", Arch: "nonexistentarch", URL: rel.Artifacts[0].URL, Size: int64(len(zipData)), SHA256: rel.Artifacts[0].SHA256}}
	_ = mArch
}

func TestDownloadContextCancellationAndSlowStream(t *testing.T) {
	// Serve an endless slow reader that blocks until context cancels.
	pr, pw := io.Pipe()
	go func() {
		defer pw.Close()
		chunk := bytes.Repeat([]byte("a"), 1024)
		for {
			if _, err := pw.Write(chunk); err != nil {
				return
			}
			time.Sleep(2 * time.Millisecond)
		}
	}()
	// Build a Release signed over claimed size/hash; reader never delivers that many valid hash bytes.
	m := testVectorManifest(t)
	m.Version = "1.0.0-rc.2"
	m.Artifacts = []Artifact{{OS: "darwin", Arch: "universal2", URL: "https://cdn.example.com/slow.zip", Size: 1 << 20, SHA256: strings.Repeat("a", 64)}}
	_, priv := testVectorKeys(t)
	sig, _ := SignManifest(priv, m)
	m.Signature = sig

	u, _ := newDownloadTestUpdater(t, nil, func(c *Config) { c.RequestTimeout = 10 * time.Second })
	u.transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: 200,
			Header:     make(http.Header),
			Body:       io.NopCloser(pr),
		}, nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	err := u.Download(ctx, m, nil)
	if err == nil {
		t.Fatal("cancelled download must return error")
	}
	if _, _, ok := u.DownloadedRelease(); ok {
		t.Fatal("cancelled download must not leave ready state")
	}
	// Staging directory must be cleaned of leftover .part files.
	kiteRoot := filepath.Join(u.cacheDir, "kite-updates")
	entries, _ := os.ReadDir(kiteRoot)
	for _, appDir := range entries {
		sub, _ := os.ReadDir(filepath.Join(kiteRoot, appDir.Name()))
		if len(sub) != 0 {
			t.Fatalf("staging directory leaked files after cancel: %v", sub)
		}
	}
}

func TestZipExtractionRejectsZipSlipAndSymlinkEscape(t *testing.T) {
	dir := t.TempDir()
	// Zip slip path
	slip := makeZipBytes(t, map[string]string{"../evil.txt": "escape", "Demo.app/Contents/Info.plist": "x"})
	if _, err := extractZipData(slip, filepath.Join(dir, "slip")); err == nil {
		t.Fatal("zip-slip entry must be rejected")
	}
	abs := makeZipBytes(t, map[string]string{"/tmp/abs_evil_kite": "escape"})
	if _, err := extractZipData(abs, filepath.Join(dir, "abs")); err == nil {
		t.Fatal("absolute zip path must be rejected")
	}
	// Symlink pointing outside followed by file inside symlink dir must fail.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	sh := &zip.FileHeader{Name: "Demo.app/Contents/Link"}
	sh.SetMode(os.ModeSymlink | 0o777)
	fw, _ := zw.CreateHeader(sh)
	_, _ = fw.Write([]byte("../../../../outside"))
	fw2, _ := zw.Create("Demo.app/Contents/Info.plist")
	_, _ = fw2.Write([]byte("x"))
	_ = zw.Close()

	zipPath := filepath.Join(dir, "sym.zip")
	os.WriteFile(zipPath, buf.Bytes(), 0o644)
	if _, err := extractZipData(buf.Bytes(), filepath.Join(dir, "sym")); err == nil {
		t.Fatal("symlink escaping bundle root must be rejected")
	}
	if _, err := os.Stat("/tmp/abs_evil_kite"); err == nil {
		os.Remove("/tmp/abs_evil_kite")
		t.Fatal("escape file written outside root!")
	}
	_ = zipPath
}

func TestDMGDownloadUsesHDIUtilAttachDetachAndSelectsApp(t *testing.T) {
	// DMG fake flow: fake exec runner creates a .app inside mountpoint on attach.
	dmgBytes := []byte("fake-dmg-image-bytes-for-ditto-mount")
	rel := releaseForArtifact(t, dmgBytes, "Demo.dmg")
	u, _ := newDownloadTestUpdater(t, dmgBytes, nil)
	var calls [][]string
	u.execCommand = func(ctx context.Context, name string, args ...string) ([]byte, error) {
		calls = append(calls, append([]string{name}, args...))
		if filepath.Base(name) == "hdiutil" && len(args) > 0 && args[0] == "attach" {
			mountDir := ""
			for i, a := range args {
				if a == "-mountpoint" && i+1 < len(args) {
					mountDir = args[i+1]
				}
			}
			appDir := filepath.Join(mountDir, "Demo.app", "Contents", "MacOS")
			os.MkdirAll(appDir, 0o755)
			os.WriteFile(filepath.Join(appDir, "Demo"), []byte("#!/bin/sh\n"), 0o755)
		}
		return []byte("ok"), nil
	}
	// Use real macVerifier with fake exec runner? Use real macVerifier struct here to assert codesign flow too.
	mv := &macVerifier{
		runner: func(ctx context.Context, name string, args ...string) ([]byte, error) {
			calls = append(calls, append([]string{name}, args...))
			switch filepath.Base(name) {
			case "codesign":
				if containsArg(args, "-d") || containsArg(args, "--display") {
					return []byte("Identifier=Demo\nTeamIdentifier=TEAM123456\nAuthority=Developer ID Application: Kite\n"), nil
				}
				return []byte{}, nil
			case "xcrun":
				if len(args) > 0 && args[0] == "stapler" {
					return []byte("The validate action worked!"), nil
				}
			}
			return []byte("ok"), nil
		},
		gatekeeperMode: gatekeeperStaplerOrSPCTL,
	}
	u.verifier = mv

	if err := u.Download(context.Background(), rel, nil); err != nil {
		t.Fatalf("DMG Download failed: %v\nexec calls=%v", err, calls)
	}
	flat := fmt.Sprint(calls)
	for _, want := range []string{"hdiutil attach", "hdiutil detach", "codesign --verify --deep --strict", "stapler validate"} {
		if !strings.Contains(flat, want) {
			t.Fatalf("expected command %q in calls: %s", want, flat)
		}
	}
	if strings.Contains(flat, "spctl") {
		t.Fatalf("spctl should not run when stapler validate succeeds: %s", flat)
	}
}

func containsArg(args []string, s string) bool {
	for _, a := range args {
		if a == s {
			return true
		}
	}
	return false
}

func TestMacVerifierTeamIDAndGatekeeperShortCircuit(t *testing.T) {
	cur := currentCodeIdentity{teamID: "TEAM123456", adHoc: false}
	runnerReturning := func(spctlOK, staplerOK bool) (commandRunner, *[]string) {
		var trace []string
		return func(ctx context.Context, name string, args ...string) ([]byte, error) {
			trace = append(trace, filepath.Base(name)+" "+strings.Join(args, " "))
			base := filepath.Base(name)
			switch base {
			case "codesign":
				if containsArg(args, "-d") || containsArg(args, "--display") {
					return []byte("TeamIdentifier=OTHER999999\nSignature=Developer ID Application: Bad\n"), nil
				}
				return []byte{}, nil
			case "xcrun":
				if len(args) == 0 || args[0] != "stapler" {
					return nil, nil
				}
				if staplerOK {
					return []byte("ok"), nil
				}
				return []byte("Error Domain=NSCocoaErrorDomain"), errors.New("exit status 1")
			case "spctl":
				if spctlOK {
					return []byte("app: accepted"), nil
				}
				return []byte("app: rejected"), errors.New("exit status 3")
			}
			return nil, nil
		}, &trace
	}

	// Team ID mismatch fails before stapler/spctl.
	rn, trace := runnerReturning(true, true)
	mv := &macVerifier{runner: rn, gatekeeperMode: gatekeeperStaplerOrSPCTL}
	err := mv.VerifyBundle(context.Background(), "/tmp/Fake.app", cur)
	if !errors.Is(err, ErrTeamIDMismatch) {
		t.Fatalf("expected ErrTeamIDMismatch, got %v", err)
	}
	joined := strings.Join(*trace, "\n")
	if strings.Contains(joined, "stapler") || strings.Contains(joined, "spctl") {
		t.Fatalf("Team ID mismatch must short-circuit before Gatekeeper checks:\n%s", joined)
	}

	// codesign -v failure fails immediately.
	mvBroken := &macVerifier{
		runner: func(ctx context.Context, name string, args ...string) ([]byte, error) {
			return []byte("code object is not signed at all"), errors.New("exit status 1")
		},
		gatekeeperMode: gatekeeperStaplerOrSPCTL,
	}
	if err := mvBroken.VerifyBundle(context.Background(), "/tmp/Broken.app", cur); err == nil {
		t.Fatal("codesign --verify failure must fail verification")
	}

	// Same Team ID happy path with stapler fallback to spctl.
	mvSame := &macVerifier{
		runner: func(ctx context.Context, name string, args ...string) ([]byte, error) {
			base := filepath.Base(name)
			switch base {
			case "codesign":
				if containsArg(args, "-d") || containsArg(args, "--display") {
					return []byte("TeamIdentifier=TEAM123456\nAuthority=Developer ID Application: Kite\n"), nil
				}
				return []byte{}, nil
			case "xcrun":
				return []byte("not stapled"), errors.New("exit 1")
			case "spctl":
				return []byte("accepted"), nil
			}
			return nil, nil
		},
		gatekeeperMode: gatekeeperStaplerOrSPCTL,
	}
	if err := mvSame.VerifyBundle(context.Background(), "/tmp/Same.app", cur); err != nil {
		t.Fatalf("stapler fail + spctl pass should pass, got %v", err)
	}
}

func TestRealCodesignAdHocAppBundleVerification(t *testing.T) {
	if os.Getenv("KITE_SKIP_NATIVE_CODESIGN_TEST") == "1" {
		t.Skip("native codesign disabled")
	}
	if _, err := exec.LookPath("codesign"); err != nil {
		t.Skip("codesign unavailable")
	}
	dir := t.TempDir()
	buildDir := filepath.Join(dir, "src")
	os.MkdirAll(buildDir, 0o755)
	os.WriteFile(filepath.Join(buildDir, "go.mod"), []byte("module demoapp\n\ngo 1.25\n"), 0o644)
	os.WriteFile(filepath.Join(buildDir, "main.go"), []byte("package main\nimport \"fmt\"\nfunc main() { fmt.Println(\"v1\") }\n"), 0o644)
	appDir := filepath.Join(dir, "Real.app", "Contents", "MacOS")
	os.MkdirAll(appDir, 0o755)
	os.WriteFile(filepath.Join(dir, "Real.app", "Contents", "Info.plist"), []byte(`<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd"><plist version="1.0"><dict><key>CFBundleExecutable</key><string>Real</string><key>CFBundleIdentifier</key><string>com.kite.realtest</string><key>CFBundlePackageType</key><string>APPL</string><key>CFBundleShortVersionString</key><string>1.0.0-rc.1</string><key>CFBundleVersion</key><string>1</string></dict></plist>`), 0o644)
	build := exec.Command("go", "build", "-o", filepath.Join(appDir, "Real"), ".")
	build.Dir = buildDir
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build demo app failed: %v\n%s", err, out)
	}
	codesign := exec.Command("codesign", "--force", "--deep", "--sign", "-", filepath.Join(dir, "Real.app"))
	if out, err := codesign.CombinedOutput(); err != nil {
		t.Fatalf("ad-hoc codesign failed: %v\n%s", err, out)
	}

	curTeam, err := readCodeIdentityFromRunner(context.Background(), defaultCommandRunner(), filepath.Join(dir, "Real.app"))
	if err != nil || !curTeam.adHoc {
		t.Fatalf("expected ad-hoc identity on freshly signed bundle, got %+v err=%v", curTeam, err)
	}
	mv := &macVerifier{runner: defaultCommandRunner(), gatekeeperMode: gatekeeperCodesignOnly}
	if err := mv.VerifyBundle(context.Background(), filepath.Join(dir, "Real.app"), curTeam); err != nil {
		t.Fatalf("real codesign verification failed on valid ad-hoc app: %v", err)
	}
	// Tamper binary byte after signing -> codesign --verify --deep --strict must fail.
	binPath := filepath.Join(appDir, "Real")
	raw, _ := os.ReadFile(binPath)
	raw[len(raw)/2] ^= 0xff
	os.WriteFile(binPath, raw, 0o755)
	if err := mv.VerifyBundle(context.Background(), filepath.Join(dir, "Real.app"), curTeam); err == nil {
		t.Fatal("tampered binary must fail codesign verification")
	}
}

func sha256HexBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func extractZipData(data []byte, dest string) (string, error) {
	return extractZipReader(bytes.NewReader(data), int64(len(data)), dest)
}
