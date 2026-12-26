package update

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Artifact describes one downloadable update package inside a signed manifest.
// OS must be "darwin" and Arch must be "universal2", "arm64", or "amd64".
type Artifact struct {
	OS     string `json:"os"`
	Arch   string `json:"arch"`
	URL    string `json:"url"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Manifest is the JSON appcast envelope published by release CI.
// Signature is the standard-base64 Ed25519 signature of CanonicalBytes(m).
type Manifest struct {
	Version     string     `json:"version"`
	MinOS       string     `json:"min_os"`
	NotesURL    string     `json:"notes_url"`
	Mandatory   bool       `json:"mandatory"`
	PublishedAt string     `json:"published_at"`
	Artifacts   []Artifact `json:"artifacts"`
	KeyID       string     `json:"key_id"`
	Signature   string     `json:"signature"`
}

// Release is a manifest whose signature, key_id, min_os and version freshness
// have been verified by Updater.Check.
type Release = Manifest

var (
	// ErrInsecureURL is returned when an appcast or artifact URL is not valid HTTPS.
	ErrInsecureURL = errors.New("update: HTTPS URL required")
	// ErrInvalidSignature is returned when manifest signature verification fails.
	ErrInvalidSignature = errors.New("update: invalid manifest signature")
	// ErrKeyIDMismatch is returned when manifest key_id differs from configured KeyID.
	ErrKeyIDMismatch = errors.New("update: manifest key_id mismatch")
	// ErrMinOSNotMet is returned when manifest min_os exceeds the host macOS version.
	ErrMinOSNotMet = errors.New("update: host macOS version below manifest min_os")
	// ErrDowngrade is returned when manifest version is older than the current version.
	ErrDowngrade = errors.New("update: downgrade rejected")
	// ErrUpToDate is returned when manifest version equals the current version.
	ErrUpToDate = errors.New("update: current version is up to date")
)

var sha256LowerHexRE = regexp.MustCompile(`^[0-9a-f]{64}$`)

func rejectControlChars(label, s string) error {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("update: field %s contains control character", label)
		}
	}
	return nil
}

func validateHTTPSURL(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return fmt.Errorf("%w: empty URL", ErrInsecureURL)
	}
	u, err := url.Parse(raw)
	if err != nil || u == nil {
		return fmt.Errorf("%w: invalid URL %q", ErrInsecureURL, raw)
	}
	if u.Scheme != "https" {
		return fmt.Errorf("%w: scheme %q in %q", ErrInsecureURL, u.Scheme, raw)
	}
	if u.Host == "" || u.User != nil {
		return fmt.Errorf("%w: missing host or embedded credentials in %q", ErrInsecureURL, raw)
	}
	return nil
}

// CanonicalBytes encodes m into the deterministic kite-update-v1 line format.
//
// Encoding (UTF-8, LF "\n" after every line, no CR, no trailing spaces):
//
//	line 0: "kite-update-v1"
//	line 1: version (strict semver 2.0.0 with optional leading "v" stripped)
//	line 2: key_id (non-empty)
//	line 3: min_os (empty or 1-3 dot-separated integers)
//	line 4: "1" when mandatory else "0"
//	line 5: published_at normalized to UTC RFC3339 (YYYY-MM-DDTHH:MM:SSZ)
//	line 6: notes_url (empty or https URL)
//	line 7: decimal artifact count N (>=1)
//	then for each artifact sorted by (os, arch) ascending UTF-8 bytes:
//	    arch + "\n" + decimal size + "\n" + lowercase hex sha256 + "\n" + url + "\n"
//
// Fields must not contain control characters (<0x20 or 0x7f), making line
// positions injective. Artifact permutations produce identical bytes.
func CanonicalBytes(m Manifest) ([]byte, error) {
	ver, err := parseSemver(m.Version)
	if err != nil {
		return nil, fmt.Errorf("update: invalid manifest version: %w", err)
	}
	for label, s := range map[string]string{
		"version": m.Version, "key_id": m.KeyID, "min_os": m.MinOS,
		"published_at": m.PublishedAt, "notes_url": m.NotesURL,
	} {
		if err := rejectControlChars(label, s); err != nil {
			return nil, err
		}
	}
	if m.KeyID == "" {
		return nil, errors.New("update: key_id must not be empty")
	}
	if m.MinOS != "" && !shortNumericVersion(m.MinOS) {
		return nil, fmt.Errorf("update: invalid min_os %q", m.MinOS)
	}
	t, err := time.Parse(time.RFC3339, m.PublishedAt)
	if err != nil {
		return nil, fmt.Errorf("update: published_at must be RFC3339: %w", err)
	}
	publishedUTC := t.UTC().Format(time.RFC3339)
	if m.NotesURL != "" {
		if err := validateHTTPSURL(m.NotesURL); err != nil {
			return nil, fmt.Errorf("update: notes_url: %w", err)
		}
	}
	if len(m.Artifacts) == 0 {
		return nil, errors.New("update: manifest must list at least one artifact")
	}
	arts := append([]Artifact(nil), m.Artifacts...)
	sort.Slice(arts, func(i, j int) bool {
		if arts[i].OS != arts[j].OS {
			return arts[i].OS < arts[j].OS
		}
		return arts[i].Arch < arts[j].Arch
	})
	seen := make(map[string]struct{}, len(arts))
	for _, a := range arts {
		if err := rejectControlChars("artifact.os", a.OS); err != nil {
			return nil, err
		}
		if err := rejectControlChars("artifact.url", a.URL); err != nil {
			return nil, err
		}
		if a.OS != "darwin" {
			return nil, fmt.Errorf("update: unsupported artifact os %q (only darwin)", a.OS)
		}
		switch a.Arch {
		case "universal2", "arm64", "amd64":
		default:
			return nil, fmt.Errorf("update: unsupported artifact arch %q", a.Arch)
		}
		key := a.OS + "\x00" + a.Arch
		if _, dup := seen[key]; dup {
			return nil, fmt.Errorf("update: duplicate artifact for %s/%s", a.OS, a.Arch)
		}
		seen[key] = struct{}{}
		if a.Size <= 0 {
			return nil, fmt.Errorf("update: artifact size must be positive, got %d", a.Size)
		}
		if !sha256LowerHexRE.MatchString(a.SHA256) {
			return nil, errors.New("update: artifact sha256 must be 64 lowercase hex digits")
		}
		if err := validateHTTPSURL(a.URL); err != nil {
			return nil, fmt.Errorf("update: artifact url: %w", err)
		}
	}
	mandatoryFlag := "0"
	if m.Mandatory {
		mandatoryFlag = "1"
	}
	var b strings.Builder
	b.WriteString("kite-update-v1\n")
	b.WriteString(ver.canonicalString() + "\n")
	b.WriteString(m.KeyID + "\n")
	b.WriteString(m.MinOS + "\n")
	b.WriteString(mandatoryFlag + "\n")
	b.WriteString(publishedUTC + "\n")
	b.WriteString(m.NotesURL + "\n")
	b.WriteString(strconv.Itoa(len(arts)) + "\n")
	for _, a := range arts {
		b.WriteString(a.Arch + "\n")
		b.WriteString(strconv.FormatInt(a.Size, 10) + "\n")
		b.WriteString(a.SHA256 + "\n")
		b.WriteString(a.URL + "\n")
	}
	return []byte(b.String()), nil
}

// SignManifest signs CanonicalBytes(m) with priv and returns the standard-base64
// signature suitable for Manifest.Signature. m.Signature is ignored while signing.
func SignManifest(priv ed25519.PrivateKey, m Manifest) (string, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return "", fmt.Errorf("update: Ed25519 private key must be %d bytes, got %d", ed25519.PrivateKeySize, len(priv))
	}
	canonical, err := CanonicalBytes(m)
	if err != nil {
		return "", err
	}
	sig := ed25519.Sign(priv, canonical)
	return base64.StdEncoding.EncodeToString(sig), nil
}

// VerifyManifest verifies Manifest.Signature against CanonicalBytes(m).
func VerifyManifest(pub ed25519.PublicKey, m Manifest) error {
	if len(pub) != ed25519.PublicKeySize {
		return fmt.Errorf("%w: public key must be %d bytes", ErrInvalidSignature, ed25519.PublicKeySize)
	}
	if strings.TrimSpace(m.Signature) == "" {
		return fmt.Errorf("%w: empty signature", ErrInvalidSignature)
	}
	sig, err := base64.StdEncoding.DecodeString(m.Signature)
	if err != nil {
		return fmt.Errorf("%w: invalid base64 signature", ErrInvalidSignature)
	}
	if len(sig) != ed25519.SignatureSize {
		return fmt.Errorf("%w: signature length %d", ErrInvalidSignature, len(sig))
	}
	canonical, err := CanonicalBytes(m)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidSignature, err)
	}
	if !ed25519.Verify(pub, canonical, sig) {
		return ErrInvalidSignature
	}
	return nil
}

// EncodeManifestJSON serializes m (including m.Signature, for writing appcast.json)
// as indented JSON (json.MarshalIndent with two-space indent) with a trailing
// newline. It is the file/transport format of a signed manifest, not the signing
// input: signatures are computed over CanonicalBytes via SignManifest/VerifyManifest.
func EncodeManifestJSON(m Manifest) ([]byte, error) {
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

func shortNumericVersion(s string) bool {
	if s == "" {
		return false
	}
	parts := strings.Split(s, ".")
	if len(parts) < 1 || len(parts) > 3 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		for i := 0; i < len(p); i++ {
			if p[i] < '0' || p[i] > '9' {
				return false
			}
		}
	}
	return true
}
