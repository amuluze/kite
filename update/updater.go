package update

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"runtime"
	"runtime/debug"
	"sync"
	"time"
)

// Config configures an Updater. All network endpoints must use HTTPS.
//
// Private signing keys are never held by Updater; only the Ed25519 PublicKey is
// embedded. Transport and verifier overrides for tests are unexported fields on
// Updater (same-package tests only).
type Config struct {
	// PublicKey is the 32-byte Ed25519 public key that appcast signatures must match.
	PublicKey ed25519.PublicKey
	// AppcastURL is the HTTPS URL of the static JSON manifest (no XML RSS).
	AppcastURL string
	// CurrentVersion is the running version (strict semver, optional leading "v").
	// When empty, debug.ReadBuildInfo main module version is used (must be semver).
	CurrentVersion string
	// KeyID optionally pins the manifest key_id to this exact string.
	KeyID string
	// MaxArtifactBytes caps downloadable artifact bytes (default 1 GiB).
	MaxArtifactBytes int64
	// RequestTimeout bounds an HTTP request including body read (default 120s).
	RequestTimeout time.Duration
	// CacheDir optionally overrides the base cache directory used in place of
	// os.UserCacheDir() for staging downloads. Staging still lives under
	// <CacheDir or UserCacheDir>/kite-updates/<bundleid>/staging-*.
	CacheDir string
	// BundleID names the per-app cache subdirectory. Defaults to the enclosing
	// .app bundle identifier when available, else "default".
	BundleID string
}

// Updater checks, downloads, verifies and installs updates.
type Updater struct {
	pub              ed25519.PublicKey
	appcastURL       string
	currentVersion   string
	keyID            string
	maxArtifactBytes int64
	timeout          time.Duration
	cacheDir         string
	bundleID         string

	// Unexported test injection hooks; never exposed on Config.
	transport       http.RoundTripper
	minOSProvider   func() (string, error)
	verifier        artifactVerifier
	execCommand     commandRunner
	currentIdentity func() (currentCodeIdentity, error)

	mu              sync.Mutex
	dl              downloadedState
	exePathOverride string
	pidOverride     int
	installTimings  installTimings
}

// New validates cfg and constructs an Updater. AppcastURL must be HTTPS.
func New(cfg Config) (*Updater, error) {
	if len(cfg.PublicKey) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("update: PublicKey must be %d bytes, got %d", ed25519.PublicKeySize, len(cfg.PublicKey))
	}
	if err := validateHTTPSURL(cfg.AppcastURL); err != nil {
		return nil, err
	}
	if cfg.MaxArtifactBytes < 0 {
		return nil, errors.New("update: MaxArtifactBytes must be >= 0")
	}
	maxBytes := cfg.MaxArtifactBytes
	if maxBytes == 0 {
		maxBytes = 1 << 30
	}
	timeout := cfg.RequestTimeout
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	u := &Updater{
		pub:              append(ed25519.PublicKey(nil), cfg.PublicKey...),
		appcastURL:       cfg.AppcastURL,
		currentVersion:   cfg.CurrentVersion,
		keyID:            cfg.KeyID,
		maxArtifactBytes: maxBytes,
		timeout:          timeout,
		cacheDir:         cfg.CacheDir,
		bundleID:         cfg.BundleID,
		verifier:         &macVerifier{runner: defaultCommandRunner(), gatekeeperMode: gatekeeperStaplerOrSPCTL},
		installTimings:   defaultInstallTimings(),
	}
	return u, nil
}

func (u *Updater) httpClient() *http.Client {
	tr := u.transport
	if tr == nil {
		tr = http.DefaultTransport
	}
	return &http.Client{
		Transport: tr,
		Timeout:   u.timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("update: too many redirects")
			}
			if req.URL.Scheme != "https" {
				return fmt.Errorf("%w: redirect to %s", ErrInsecureURL, req.URL.Scheme)
			}
			return nil
		},
	}
}

func (u *Updater) hostOSVersion() (string, error) {
	if u.minOSProvider != nil {
		return u.minOSProvider()
	}
	if runtime.GOOS != "darwin" {
		return "", nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "sw_vers", "-productVersion").Output()
	if err != nil {
		return "", fmt.Errorf("update: sw_vers failed: %w", err)
	}
	return string(bytes.TrimSpace(out)), nil
}

// Check fetches the HTTPS JSON manifest, verifies its Ed25519 signature,
// enforces key_id/min_os policy and rejects versions <= current version.
// Up to date returns ErrUpToDate; older returns ErrDowngrade.
func (u *Updater) Check(ctx context.Context) (Release, error) {
	cur := u.currentVersion
	if cur == "" {
		if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
			cur = bi.Main.Version
		} else {
			cur = "dev"
		}
	}
	if _, err := parseSemver(cur); err != nil {
		return Release{}, fmt.Errorf("update: CurrentVersion %q is not strict semver: %w", cur, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.appcastURL, nil)
	if err != nil {
		return Release{}, err
	}
	if req.URL.Scheme != "https" {
		return Release{}, ErrInsecureURL
	}
	req.Header.Set("Accept", "application/json")
	resp, err := u.httpClient().Do(req)
	if err != nil {
		return Release{}, fmt.Errorf("update: fetch appcast: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return Release{}, fmt.Errorf("update: appcast returned HTTP %d", resp.StatusCode)
	}
	const maxManifestBytes = 4 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxManifestBytes+1))
	if err != nil {
		return Release{}, fmt.Errorf("update: read appcast body: %w", err)
	}
	if int64(len(body)) > maxManifestBytes {
		return Release{}, errors.New("update: appcast exceeds 4 MiB limit")
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		return Release{}, fmt.Errorf("update: decode appcast JSON: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return Release{}, errors.New("update: unexpected trailing data after appcast JSON")
	}
	if err := VerifyManifest(u.pub, m); err != nil {
		return Release{}, err
	}
	if u.keyID != "" && m.KeyID != u.keyID {
		return Release{}, fmt.Errorf("%w: got %q want %q", ErrKeyIDMismatch, m.KeyID, u.keyID)
	}
	if m.MinOS != "" {
		if host, err := u.hostOSVersion(); err == nil && host != "" {
			if compareNumericVersions(host, m.MinOS) < 0 {
				return Release{}, fmt.Errorf("%w: host %s < min_os %s", ErrMinOSNotMet, host, m.MinOS)
			}
		}
	}
	cmp, err := compareSemver(m.Version, cur)
	if err != nil {
		return Release{}, err
	}
	if cmp < 0 {
		return Release{}, fmt.Errorf("%w: manifest %s < current %s", ErrDowngrade, m.Version, cur)
	}
	if cmp == 0 {
		return Release{}, fmt.Errorf("%w: version %s", ErrUpToDate, m.Version)
	}
	return m, nil
}
