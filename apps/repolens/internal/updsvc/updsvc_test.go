package updsvc_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"net/http"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/amuluze/kite/apps/repolens/internal/updsvc"
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/update"
)

type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func withFixtureTransport(t *testing.T, handler func(*http.Request) (*http.Response, error)) {
	t.Helper()
	orig := http.DefaultTransport
	http.DefaultTransport = rtFunc(handler)
	t.Cleanup(func() {
		http.DefaultTransport = orig
		ui.DrainPosted()
	})
}

func httpResponse(req *http.Request, status int, contentType string, body []byte) *http.Response {
	return &http.Response{
		StatusCode:    status,
		Status:        http.StatusText(status),
		Header:        http.Header{"Content-Type": []string{contentType}},
		Body:          io.NopCloser(bytes.NewReader(body)),
		ContentLength: int64(len(body)),
		Request:       req,
	}
}

func signedTestAppcast(t *testing.T, priv ed25519.PrivateKey, version string) []byte {
	t.Helper()
	m := update.Manifest{
		Version:     version,
		MinOS:       "12.0",
		PublishedAt: "2026-12-25T08:00:00Z",
		KeyID:       "repolens-test-key",
		Artifacts: []update.Artifact{{
			OS:     "darwin",
			Arch:   runtime.GOARCH,
			URL:    "https://updates.example.test/RepoLensTest.zip",
			Size:   128,
			SHA256: strings.Repeat("ab", 32),
		}},
	}
	sig, err := update.SignManifest(priv, m)
	if err != nil {
		t.Fatalf("SignManifest: %v", err)
	}
	m.Signature = sig
	raw, err := update.EncodeManifestJSON(m)
	if err != nil {
		t.Fatalf("EncodeManifestJSON: %v", err)
	}
	return raw
}

func TestUnconfiguredServiceBehavior(t *testing.T) {
	validPub := strings.Repeat("01", 32)
	cases := []struct {
		name string
		cfg  updsvc.Config
	}{
		{"empty", updsvc.Config{}},
		{"whitespace", updsvc.Config{AppcastURL: "  \n ", PublicKeyHex: " \t "}},
		{"appcast only", updsvc.Config{AppcastURL: "https://updates.example.test/appcast.json"}},
		{"pubkey only", updsvc.Config{PublicKeyHex: validPub}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := updsvc.New(tc.cfg)
			if err != nil || s == nil {
				t.Fatalf("New unconfigured = (%v, %v), want non-nil service and nil error", s, err)
			}
			if s.Available() {
				t.Fatal("Available() should be false when unconfigured")
			}
			if s.UnavailableReason() == "" {
				t.Fatal("UnavailableReason() should explain missing configuration")
			}
			if s.Updater() != nil || s.Model() != nil {
				t.Fatalf("expected nil Updater and Model, got %v %v", s.Updater(), s.Model())
			}
			if s.StartCheck(context.Background()) || s.StartDownload(context.Background()) {
				t.Fatal("StartCheck/StartDownload must return false when unavailable")
			}
			s.Cancel() // must be a safe no-op

			if _, err := s.Check(context.Background()); err == nil {
				t.Fatal("Check must return non-nil error when unavailable")
			}
			if err := s.Download(context.Background(), update.Release{}, nil); err == nil {
				t.Fatal("Download must return non-nil error when unavailable")
			}
			if err := s.InstallAndRelaunch(); err == nil {
				t.Fatal("InstallAndRelaunch must return non-nil error when unavailable")
			}
			if p, ok := s.StagedAppPath(); ok || p != "" {
				t.Fatalf("StagedAppPath = (%q, %v), want (\"\", false)", p, ok)
			}
		})
	}
}

func TestInvalidPublicKeyConfigReturnsError(t *testing.T) {
	appcast := "https://updates.example.test/appcast.json"
	for _, bad := range []string{
		"not-hex",
		"abcd",                   // valid hex but 2 bytes
		strings.Repeat("a", 62),  // 31 bytes
		strings.Repeat("a", 66),  // 33 bytes
		strings.Repeat("a", 63),  // odd hex length
		strings.Repeat("zz", 32), // non-hex runes
	} {
		s, err := updsvc.New(updsvc.Config{AppcastURL: appcast, PublicKeyHex: bad})
		if err == nil || s != nil {
			t.Fatalf("New with bad pubkey %q = (%v, %v), want nil, error", bad, s, err)
		}
	}

	// Non-HTTPS AppcastURL is rejected by update.New when fully configured.
	validHex := strings.Repeat("01", 32)
	if s, err := updsvc.New(updsvc.Config{AppcastURL: "http://updates.example.test/appcast.json", PublicKeyHex: validHex, CurrentVersion: "1.0.0"}); err == nil || s != nil {
		t.Fatalf("expected non-HTTPS AppcastURL to fail New, got (%v, %v)", s, err)
	}
}

func TestPureDisplayAndPermissionFunctions(t *testing.T) {
	statusCases := []struct {
		st      update.State
		version string
		want    string
	}{
		{update.StateIdle, "", "尚未检查更新"},
		{update.StateChecking, "", "正在检查更新…"},
		{update.StateAvailable, "1.2.0", "发现新版本 1.2.0"},
		{update.StateAvailable, "", "发现新版本"},
		{update.StateDownloading, "", "正在下载更新…"},
		{update.StateVerifying, "", "正在校验更新包…"},
		{update.StateReady, "1.2.0", "更新已就绪，重启后生效"},
		{update.StateError, "", "更新检查或下载失败"},
		{update.State("Bogus"), "1.0.0", "未知状态"},
	}
	for _, tc := range statusCases {
		if got := updsvc.StatusText(tc.st, tc.version); got != tc.want {
			t.Fatalf("StatusText(%q, %q) = %q, want %q", tc.st, tc.version, got, tc.want)
		}
	}

	states := []update.State{update.StateIdle, update.StateChecking, update.StateAvailable, update.StateDownloading, update.StateVerifying, update.StateReady, update.StateError, update.State("Other")}
	wantCheck := map[update.State]bool{update.StateIdle: true, update.StateAvailable: true, update.StateError: true}
	wantDownload := map[update.State]bool{update.StateAvailable: true}
	wantInstall := map[update.State]bool{update.StateReady: true}
	for _, st := range states {
		if got := updsvc.CanCheck(st); got != wantCheck[st] {
			t.Fatalf("CanCheck(%s) = %v, want %v", st, got, wantCheck[st])
		}
		if got := updsvc.CanDownload(st); got != wantDownload[st] {
			t.Fatalf("CanDownload(%s) = %v, want %v", st, got, wantDownload[st])
		}
		if got := updsvc.CanInstall(st); got != wantInstall[st] {
			t.Fatalf("CanInstall(%s) = %v, want %v", st, got, wantInstall[st])
		}
	}

	progressCases := []struct {
		in   float64
		want int
	}{
		{math.NaN(), 0}, {-0.5, 0}, {0, 0}, {0.004, 0}, {0.124, 12}, {0.125, 13}, {0.5, 50}, {0.996, 100}, {1, 100}, {3.2, 100},
	}
	for _, tc := range progressCases {
		if got := updsvc.ProgressPercent(tc.in); got != tc.want {
			t.Fatalf("ProgressPercent(%v) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestConfiguredServiceModelAndSyncCheck(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	appcast := "https://updates.example.test/appcast.json"
	manifestJSON := signedTestAppcast(t, priv, "1.2.0")

	t.Run("model StartCheck success", func(t *testing.T) {
		withFixtureTransport(t, func(req *http.Request) (*http.Response, error) {
			if req.URL.Host != "updates.example.test" || req.URL.Path != "/appcast.json" || req.URL.Scheme != "https" {
				return nil, errors.New("unexpected fixture URL: " + req.URL.String())
			}
			return httpResponse(req, http.StatusOK, "application/json", manifestJSON), nil
		})
		s, err := updsvc.New(updsvc.Config{
			AppcastURL: appcast, PublicKeyHex: hex.EncodeToString(pub),
			CurrentVersion: "1.0.0", BundleID: "com.kite.repolens.test",
			CacheDir: filepath.Join(t.TempDir(), "cache"), RequestTimeout: 5 * time.Second,
		})
		if err != nil || !s.Available() || s.UnavailableReason() != "" {
			t.Fatalf("New configured = (%v, %v) available=%v reason=%q", s, err, s.Available(), s.UnavailableReason())
		}
		m := s.Model()
		if m == nil || s.Updater() == nil || m.State.Peek() != update.StateIdle {
			t.Fatalf("expected configured model in Idle, got %+v", m)
		}
		if !s.StartCheck(context.Background()) {
			t.Fatal("StartCheck returned false on configured service")
		}
		waitForModelState(t, m, update.StateAvailable)
		if m.Version.Peek() != "1.2.0" {
			t.Fatalf("Model.Version = %q, want 1.2.0", m.Version.Peek())
		}
		rel, err := s.Check(context.Background())
		if err != nil || rel.Version != "1.2.0" {
			t.Fatalf("synchronous Check = (%+v, %v), want 1.2.0", rel, err)
		}
		s.Cancel()
		if m.State.Peek() != update.StateIdle {
			t.Fatalf("after Cancel state = %s, want Idle", m.State.Peek())
		}
		ui.DrainPosted()
	})

	t.Run("404 enters StateError", func(t *testing.T) {
		withFixtureTransport(t, func(req *http.Request) (*http.Response, error) {
			return httpResponse(req, http.StatusNotFound, "text/plain", []byte("not found")), nil
		})
		s, err := updsvc.New(updsvc.Config{
			AppcastURL: appcast, PublicKeyHex: hex.EncodeToString(pub),
			CurrentVersion: "1.0.0", CacheDir: t.TempDir(), RequestTimeout: 5 * time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		m := s.Model()
		if !s.StartCheck(context.Background()) {
			t.Fatal("StartCheck returned false")
		}
		waitForModelState(t, m, update.StateError)
		if m.ErrorMessage.Peek() == "" || !strings.Contains(m.ErrorMessage.Peek(), "404") {
			t.Fatalf("expected HTTP 404 error message, got %q", m.ErrorMessage.Peek())
		}
		s.Cancel()
		ui.DrainPosted()
	})

	t.Run("bad signature rejected in Check and model", func(t *testing.T) {
		tampered := append([]byte(nil), manifestJSON...)
		// Tamper the version field in the encoded JSON without re-signing.
		tampered = bytes.Replace(tampered, []byte(`"version": "1.2.0"`), []byte(`"version": "1.3.0"`), 1)
		withFixtureTransport(t, func(req *http.Request) (*http.Response, error) {
			return httpResponse(req, http.StatusOK, "application/json", tampered), nil
		})
		s, err := updsvc.New(updsvc.Config{
			AppcastURL: appcast, PublicKeyHex: hex.EncodeToString(pub),
			CurrentVersion: "1.0.0", CacheDir: t.TempDir(), RequestTimeout: 5 * time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Check(context.Background()); !errors.Is(err, update.ErrInvalidSignature) {
			t.Fatalf("sync Check err = %v, want ErrInvalidSignature", err)
		}
		m := s.Model()
		if !s.StartCheck(context.Background()) {
			t.Fatal("StartCheck returned false")
		}
		waitForModelState(t, m, update.StateError)
		if m.ErrorMessage.Peek() == "" {
			t.Fatal("expected non-empty ErrorMessage for bad signature")
		}
		s.Cancel()
		ui.DrainPosted()
	})

	t.Run("StartDownload with no prior release surfaces model error", func(t *testing.T) {
		s, err := updsvc.New(updsvc.Config{
			AppcastURL: appcast, PublicKeyHex: hex.EncodeToString(pub),
			CurrentVersion: "1.0.0", CacheDir: t.TempDir(),
		})
		if err != nil {
			t.Fatal(err)
		}
		m := s.Model()
		if !s.StartDownload(context.Background()) {
			t.Fatal("StartDownload on available service should return true")
		}
		if m.State.Peek() != update.StateError {
			t.Fatalf("StartDownload without release state = %s, want Error", m.State.Peek())
		}
		s.Cancel()
		ui.DrainPosted()
	})
}

func waitForModelState(t *testing.T, m *update.UpdaterModel, want update.State) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		ui.DrainPosted()
		if m.State.Peek() == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	ui.DrainPosted()
	t.Fatalf("timed out waiting for model state %s (got %s, err=%q)", want, m.State.Peek(), m.ErrorMessage.Peek())
}
