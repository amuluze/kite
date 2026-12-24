package update

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

const testVectorSeedHex = "9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60"

func testVectorKeys(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	seed, err := hex.DecodeString(testVectorSeedHex)
	if err != nil {
		t.Fatal(err)
	}
	priv := ed25519.NewKeyFromSeed(seed)
	return priv.Public().(ed25519.PublicKey), priv
}

func TestCrossLanguageVectorExact(t *testing.T) {
	pub, priv := testVectorKeys(t)
	// Use vector manifest loaded from embedded JSON string so sha256 values cannot be mistyped.
	var m Manifest
	if err := json.Unmarshal([]byte(vectorManifestJSON), &m); err != nil {
		t.Fatal(err)
	}
	canonical, err := CanonicalBytes(m)
	if err != nil {
		t.Fatalf("CanonicalBytes failed: %v", err)
	}
	if hex.EncodeToString(canonical) != vectorCanonicalHex {
		t.Fatalf("canonical hex mismatch:\ngot:  %s\nwant: %s", hex.EncodeToString(canonical), vectorCanonicalHex)
	}
	sum := sha256.Sum256(canonical)
	if hex.EncodeToString(sum[:]) != "d006863f1fc6c9be16a93236967e3534b9b592f0a46217494c6a814d816044a2" {
		t.Fatalf("message sha256 mismatch: %x", sum)
	}
	m.Signature = vectorSigB64
	if err := VerifyManifest(pub, m); err != nil {
		t.Fatalf("VerifyManifest rejected Python-generated signature: %v", err)
	}
	sigStr, err := SignManifest(priv, m)
	if err != nil {
		t.Fatalf("SignManifest failed: %v", err)
	}
	if sigStr != vectorSigB64 {
		t.Fatalf("SignManifest signature = %s, want deterministic %s", sigStr, vectorSigB64)
	}
	signed := m
	signed.Signature = sigStr
	if err := VerifyManifest(pub, signed); err != nil {
		t.Fatalf("VerifyManifest failed on Go-signed manifest: %v", err)
	}
	// Tampered signature and tampered field rejected even with mandatory=true.
	tampered := signed
	tampered.Mandatory = true
	rawSig, _ := base64.StdEncoding.DecodeString(tampered.Signature)
	rawSig[0] ^= 1
	tampered.Signature = base64.StdEncoding.EncodeToString(rawSig)
	if err := VerifyManifest(pub, tampered); err == nil {
		t.Fatal("tampered signature with mandatory=true must be rejected")
	}
	forged := signed
	forged.Version = "1.0.0-rc.3"
	if err := VerifyManifest(pub, forged); err == nil {
		t.Fatal("forged version must fail signature verification")
	}
	if !bytes.Contains(canonical, []byte("\narm64\n")) {
		t.Fatal("expected sorted arm64 artifact before universal2")
	}
}

func TestCanonicalValidationAndPermutationInvariance(t *testing.T) {
	_, priv := testVectorKeys(t)
	var base Manifest
	if err := json.Unmarshal([]byte(vectorManifestJSON), &base); err != nil {
		t.Fatal(err)
	}
	c1, err := CanonicalBytes(base)
	if err != nil {
		t.Fatal(err)
	}
	shuffled := base
	shuffled.Artifacts = []Artifact{base.Artifacts[1], base.Artifacts[0]}
	c2, err := CanonicalBytes(shuffled)
	if err != nil || !bytes.Equal(c1, c2) {
		t.Fatalf("canonical bytes must be invariant under artifact permutation: %v", err)
	}
	tzVariant := base
	tzVariant.PublishedAt = "2026-12-25T16:00:00+08:00"
	c3, err := CanonicalBytes(tzVariant)
	if err != nil || !bytes.Equal(c1, c3) {
		t.Fatalf("equivalent RFC3339 timezone must normalize to UTC: %v", err)
	}

	mutate := func(f func(*Manifest)) Manifest {
		m := base
		m.Artifacts = append([]Artifact(nil), base.Artifacts...)
		f(&m)
		return m
	}
	badCases := []struct {
		name string
		m    Manifest
	}{
		{"newline in url", mutate(func(m *Manifest) { m.Artifacts[0].URL += "\n" })},
		{"cr in notes_url", mutate(func(m *Manifest) { m.NotesURL += "\r" })},
		{"nul in key_id", mutate(func(m *Manifest) { m.KeyID += "\x00" })},
		{"newline in version", mutate(func(m *Manifest) { m.Version = "1.0.0\nrc" })},
		{"duplicate os arch", mutate(func(m *Manifest) { m.Artifacts[1].Arch = m.Artifacts[0].Arch })},
		{"non-positive size", mutate(func(m *Manifest) { m.Artifacts[0].Size = 0 })},
		{"uppercase sha256", mutate(func(m *Manifest) { m.Artifacts[0].SHA256 = strings.ToUpper(m.Artifacts[0].SHA256) })},
		{"short sha256", mutate(func(m *Manifest) { m.Artifacts[0].SHA256 = "abcd" })},
		{"non-darwin os", mutate(func(m *Manifest) { m.Artifacts[0].OS = "linux" })},
		{"unknown arch", mutate(func(m *Manifest) { m.Artifacts[0].Arch = "ppc64" })},
		{"http artifact url", mutate(func(m *Manifest) { m.Artifacts[0].URL = "http://example.com/a.zip" })},
		{"invalid published_at", mutate(func(m *Manifest) { m.PublishedAt = "yesterday" })},
		{"invalid semver", mutate(func(m *Manifest) { m.Version = "1.0" })},
		{"no artifacts", mutate(func(m *Manifest) { m.Artifacts = nil })},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := CanonicalBytes(tc.m); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			if _, err := SignManifest(priv, tc.m); err == nil {
				t.Fatalf("SignManifest expected error for %s", tc.name)
			}
		})
	}
	if _, err := SignManifest(ed25519.PrivateKey(make([]byte, 10)), base); err == nil {
		t.Fatal("short private key must return error")
	}
}
