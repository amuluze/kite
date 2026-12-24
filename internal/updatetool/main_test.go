package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/amuluze/kite/update"
)

func TestKeygenSelftestAndPermissions(t *testing.T) {
	dir := t.TempDir()
	privPath := filepath.Join(dir, "ed25519.key")
	pubPath := filepath.Join(dir, "ed25519.pub")

	errBuf := &bytes.Buffer{}
	if code := run([]string{"keygen", "-key-out", privPath, "-pub-out", pubPath}, &bytes.Buffer{}, errBuf); code != 0 {
		t.Fatalf("keygen failed: %s", errBuf.String())
	}
	st, err := os.Stat(privPath)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("private key mode = %v (err=%v), want 0600", st, err)
	}

	// selftest with matching pair passes
	if code := run([]string{"selftest", "-private", privPath, "-public", pubPath}, &bytes.Buffer{}, errBuf); code != 0 {
		t.Fatalf("selftest failed for matching pair: %s", errBuf.String())
	}

	// 0644 private key rejected
	widePriv := filepath.Join(dir, "wide.key")
	privBytes, _ := os.ReadFile(privPath)
	if werr := os.WriteFile(widePriv, privBytes, 0o644); werr != nil {
		t.Fatal(werr)
	}
	if err := os.Chmod(widePriv, 0o644); err != nil {
		t.Fatal(err)
	}
	errBuf.Reset()
	if code := run([]string{"selftest", "-private", widePriv, "-public", pubPath}, &bytes.Buffer{}, errBuf); code == 0 {
		t.Fatal("0644 private key file must be rejected")
	}
	if !strings.Contains(errBuf.String(), "0600") {
		t.Fatalf("error message should mention 0600 permissions, got %q", errBuf.String())
	}

	// Mismatched public key fails selftest
	otherDir := t.TempDir()
	if code := run([]string{"keygen", "-key-out", filepath.Join(otherDir, "k"), "-pub-out", filepath.Join(otherDir, "p")}, &bytes.Buffer{}, errBuf); code != 0 {
		t.Fatal(err)
	}
	if code := run([]string{"selftest", "-private", privPath, "-public", filepath.Join(otherDir, "p")}, &bytes.Buffer{}, errBuf); code == 0 {
		t.Fatal("mismatched public key must fail selftest")
	}
}

func TestManifestCommandComputesSizeHashAndSignature(t *testing.T) {
	dir := t.TempDir()
	privPath := filepath.Join(dir, "priv.key")
	pubPath := filepath.Join(dir, "pub.key")
	errBuf := &bytes.Buffer{}
	if code := run([]string{"keygen", "-key-out", privPath, "-pub-out", pubPath}, &bytes.Buffer{}, errBuf); code != 0 {
		t.Fatal(errBuf.String())
	}
	payload := bytes.Repeat([]byte("kite-artifact-payload"), 1234)
	zipFile := filepath.Join(dir, "MyApp.app.zip")
	if err := os.WriteFile(zipFile, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	outJSON := filepath.Join(dir, "appcast.json")
	artSpec := "darwin:universal2:" + zipFile + ":https://github.com/amuluze/kite/releases/download/v1.0.0-rc.1/MyApp.app.zip"
	code := run([]string{
		"manifest",
		"-version", "1.0.0-rc.1",
		"-min-os", "12.0",
		"-notes-url", "https://github.com/amuluze/kite/releases/tag/v1.0.0-rc.1",
		"-published-at", "2026-12-24T10:00:00Z",
		"-key-id", "release-2026",
		"-private", privPath,
		"-artifact", artSpec,
		"-out", outJSON,
	}, &bytes.Buffer{}, errBuf)
	if code != 0 {
		t.Fatalf("manifest command failed (%d):\n%s", code, errBuf.String())
	}
	raw, err := os.ReadFile(outJSON)
	if err != nil {
		t.Fatal(err)
	}
	var m update.Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("output is not valid update.Manifest JSON: %v", err)
	}
	if m.Version != "1.0.0-rc.1" || len(m.Artifacts) != 1 || m.Artifacts[0].Size != int64(len(payload)) || m.Signature == "" {
		t.Fatalf("unexpected manifest values: %+v", m)
	}
	pubRaw, _ := os.ReadFile(pubPath)
	// Parse public key via update helper expectation: read raw bytes or base64/hex via exported VerifyManifest with ed25519 key.
	pubKey, err := parseTestPub(pubRaw)
	if err != nil {
		t.Fatal(err)
	}
	if err := update.VerifyManifest(pubKey, m); err != nil {
		t.Fatalf("generated appcast signature failed VerifyManifest: %v", err)
	}

	// Non-HTTPS artifact URL must fail
	code = run([]string{
		"manifest", "-version", "1.0.0-rc.1", "-private", privPath,
		"-artifact", "darwin:universal2:" + zipFile + ":http://insecure.local/a.zip",
	}, &bytes.Buffer{}, errBuf)
	if code == 0 {
		t.Fatal("manifest command must reject non-https artifact URL")
	}
}

func parseTestPub(raw []byte) (ed25519.PublicKey, error) {
	if b, err := hex.DecodeString(strings.TrimSpace(string(raw))); err == nil && len(b) == ed25519.PublicKeySize {
		return ed25519.PublicKey(b), nil
	}
	if b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw))); err == nil && len(b) == ed25519.PublicKeySize {
		return ed25519.PublicKey(b), nil
	}
	if len(raw) == ed25519.PublicKeySize {
		return ed25519.PublicKey(raw), nil
	}
	return nil, errInvalidKey
}

var errInvalidKey = &os.PathError{Op: "parse", Path: "public key", Err: os.ErrInvalid}
