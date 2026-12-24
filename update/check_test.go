package update

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func rewriteTransportToHTTPS(handler func(r *http.Request) (int, []byte)) http.RoundTripper {
	return roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		status, body := handler(r)
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewReader(body)),
		}, nil
	})
}

func TestConfigRequiresHTTPSAndPublicKeyWithoutInsecureKnobs(t *testing.T) {
	pub, _ := testVectorKeys(t)
	// Public Config must not expose any RoundTripper or Insecure* escape hatch.
	ct := reflect.TypeOf(Config{})
	for i := 0; i < ct.NumField(); i++ {
		f := ct.Field(i)
		if !f.IsExported() {
			continue
		}
		if strings.Contains(strings.ToLower(f.Name), "insecure") || f.Type == reflect.TypeOf((*http.RoundTripper)(nil)).Elem() {
			t.Fatalf("public Config leaks insecure/transport knob %s", f.Name)
		}
	}

	cases := []struct {
		name string
		cfg  Config
	}{
		{"missing key", Config{AppcastURL: "https://example.com/appcast.json"}},
		{"short key", Config{AppcastURL: "https://example.com/appcast.json", PublicKey: make([]byte, 16)}},
		{"http appcast", Config{AppcastURL: "http://example.com/appcast.json", PublicKey: pub}},
		{"file appcast", Config{AppcastURL: "file:///tmp/appcast.json", PublicKey: pub}},
		{"invalid url", Config{AppcastURL: "://bad", PublicKey: pub}},
		{"negative max bytes", Config{AppcastURL: "https://example.com/appcast.json", PublicKey: pub, MaxArtifactBytes: -5}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := New(tc.cfg)
			if err == nil || u != nil {
				t.Fatalf("expected error for %s, got u=%v err=%v", tc.name, u, err)
			}
			if tc.name == "http appcast" || tc.name == "file appcast" {
				if !errors.Is(err, ErrInsecureURL) {
					t.Fatalf("want ErrInsecureURL, got %v", err)
				}
			}
		})
	}
	ok, err := New(Config{AppcastURL: "https://example.com/appcast.json", PublicKey: pub, CurrentVersion: "1.0.0-rc.1"})
	if err != nil || ok == nil {
		t.Fatalf("valid HTTPS config rejected: %v", err)
	}
}

func testVectorManifest(t *testing.T) Manifest {
	t.Helper()
	var m Manifest
	if err := json.Unmarshal([]byte(vectorManifestJSON), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func signedManifestJSON(t *testing.T, m Manifest) []byte {
	t.Helper()
	_, priv := testVectorKeys(t)
	sig, err := SignManifest(priv, m)
	if err != nil {
		t.Fatalf("sign test manifest: %v", err)
	}
	m.Signature = sig
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestCheckHTTPSFetchSignatureAntiDowngradeAndPolicies(t *testing.T) {
	pub, _ := testVectorKeys(t)
	base := testVectorManifest(t)
	base.Artifacts[0].Size = 100
	base.Artifacts[1].Size = 200
	// Make sizes small placeholders for Check (Download not used here).
	// Re-sign each variant inside Check as needed.

	newTestU := func(cfg Config, handler func(r *http.Request) (int, []byte)) *Updater {
		if cfg.CurrentVersion == "" {
			cfg.CurrentVersion = "1.0.0-rc.1"
		}
		if cfg.PublicKey == nil {
			cfg.PublicKey = pub
		}
		if cfg.AppcastURL == "" {
			cfg.AppcastURL = "https://updates.example.com/appcast.json"
		}
		u, err := New(cfg)
		if err != nil {
			t.Fatal(err)
		}
		u.transport = rewriteTransportToHTTPS(handler)
		u.minOSProvider = func() (string, error) { return "12.6.5", nil }
		return u
	}

	t.Run("valid newer release", func(t *testing.T) {
		u := newTestU(Config{KeyID: "kite-release-2026"}, func(r *http.Request) (int, []byte) {
			if r.URL.Scheme != "https" || r.URL.Host != "updates.example.com" {
				t.Errorf("expected https scheme on outgoing request, got %s", r.URL.String())
			}
			return 200, signedManifestJSON(t, base)
		})
		rel, err := u.Check(context.Background())
		if err != nil {
			t.Fatalf("Check failed: %v", err)
		}
		if rel.Version != "1.0.0-rc.2" || rel.KeyID != "kite-release-2026" || len(rel.Artifacts) != 2 || rel.Signature == "" {
			t.Fatalf("unexpected release fields: %+v", rel)
		}
	})

	t.Run("prerelease ordering rc1 < rc2 < 1.0.0", func(t *testing.T) {
		for _, tc := range []struct {
			cur, next string
			wantErr   error
		}{
			{"1.0.0-rc.1", "1.0.0", nil},
			{"1.0.0", "1.0.0-rc.2", ErrDowngrade},
			{"1.0.0-rc.2", "1.0.0-rc.1", ErrDowngrade},
			{"0.9.0", "1.0.0-rc.1", nil},
			{"1.0.0-rc.1", "1.0.0-rc.1", ErrUpToDate},
			{"1.0.0-rc.2", "v1.0.0-rc.2", ErrUpToDate},
		} {
			m := base
			m.Version = tc.next
			wantCurrent := tc.cur
			u := newTestU(Config{CurrentVersion: wantCurrent}, func(r *http.Request) (int, []byte) {
				return 200, signedManifestJSON(t, m)
			})
			rel, err := u.Check(context.Background())
			if tc.wantErr == nil {
				if err != nil || rel.Version != tc.next {
					t.Fatalf("cur=%s next=%s: got rel=%+v err=%v, want release", tc.cur, tc.next, rel, err)
				}
			} else if !errors.Is(err, tc.wantErr) || rel.Version != "" {
				t.Fatalf("cur=%s next=%s: got err=%v, want %v and zero Release", tc.cur, tc.next, err, tc.wantErr)
			}
		}
	})

	t.Run("mandatory never bypasses signature or key id or context cancel", func(t *testing.T) {
		m := base
		m.Mandatory = true
		raw := signedManifestJSON(t, m)
		// Tamper mandatory/version in JSON after signing.
		tampered := bytes.Replace(raw, []byte(`"mandatory":true`), []byte(`"mandatory":false`), 1)
		u := newTestU(Config{}, func(r *http.Request) (int, []byte) { return 200, tampered })
		if _, err := u.Check(context.Background()); !errors.Is(err, ErrInvalidSignature) {
			t.Fatalf("tampered mandatory flag must fail signature, got %v", err)
		}

		// Bad signature with mandatory=true rejected.
		mBad := m
		mBad.Signature = "AAAA"
		// Re-sign with wrong key:
		wrongPriv := ed25519.NewKeyFromSeed(make([]byte, 32))
		signedByWrong, _ := SignManifest(wrongPriv, mBad)
		badM := m
		badM.Signature = signedByWrong
		rawWrong, _ := json.Marshal(badM)
		uBad := newTestU(Config{}, func(r *http.Request) (int, []byte) { return 200, rawWrong })
		if _, err := uBad.Check(context.Background()); !errors.Is(err, ErrInvalidSignature) {
			t.Fatalf("bad signature must fail, got %v", err)
		}

		// KeyID mismatch rejected.
		uKey := newTestU(Config{KeyID: "expected-other-key"}, func(r *http.Request) (int, []byte) {
			return 200, signedManifestJSON(t, m)
		})
		if _, err := uKey.Check(context.Background()); !errors.Is(err, ErrKeyIDMismatch) {
			t.Fatalf("expected ErrKeyIDMismatch, got %v", err)
		}

		// min_os unsatisfied rejected.
		mOS := m
		mOS.MinOS = "15.0"
		uOS := newTestU(Config{}, func(r *http.Request) (int, []byte) { return 200, signedManifestJSON(t, mOS) })
		if _, err := uOS.Check(context.Background()); !errors.Is(err, ErrMinOSNotMet) {
			t.Fatalf("expected ErrMinOSNotMet, got %v", err)
		}

		// Context cancellation honored before/while requesting.
		uCancel := newTestU(Config{}, func(r *http.Request) (int, []byte) {
			<-r.Context().Done()
			return 0, nil
		})
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()
		if _, err := uCancel.Check(ctx); err == nil {
			t.Fatal("expected context deadline error")
		}
	})

	t.Run("http and status and size and malformed body errors", func(t *testing.T) {
		// http redirect target rejected by client scheme check
		if _, err := newTestU(Config{}, func(r *http.Request) (int, []byte) { return 404, []byte("not found") }).Check(context.Background()); err == nil {
			t.Fatal("404 must return error")
		}
		if _, err := newTestU(Config{}, func(r *http.Request) (int, []byte) { return 200, []byte(`{"version":"1.0.0-rc.2","unknown_extra":1}`) }).Check(context.Background()); err == nil {
			t.Fatal("malformed/unknown-field manifest must return error")
		}
		huge := bytes.Repeat([]byte("x"), 5<<20)
		if _, err := newTestU(Config{}, func(r *http.Request) (int, []byte) { return 200, huge }).Check(context.Background()); err == nil {
			t.Fatal("oversized manifest must return error")
		}
		// Invalid semver current version rejected when no override available.
		uBadCur := newTestU(Config{CurrentVersion: "not-a-semver"}, func(r *http.Request) (int, []byte) { return 200, signedManifestJSON(t, base) })
		if _, err := uBadCur.Check(context.Background()); err == nil {
			t.Fatal("non-semver CurrentVersion must fail")
		}
	})
}

func TestStrictSemverPrecedence(t *testing.T) {
	cases := []struct {
		a, b string
		want int
		ok   bool
	}{
		{"1.0.0-alpha", "1.0.0-alpha.1", -1, true},
		{"1.0.0-alpha.1", "1.0.0-alpha.beta", -1, true},
		{"1.0.0-alpha.beta", "1.0.0-beta", -1, true},
		{"1.0.0-beta", "1.0.0-beta.2", -1, true},
		{"1.0.0-beta.2", "1.0.0-beta.11", -1, true},
		{"1.0.0-beta.11", "1.0.0-rc.1", -1, true},
		{"1.0.0-rc.1", "1.0.0", -1, true},
		{"1.2.3", "1.10.0", -1, true},
		{"v1.2.3", "1.2.3+build.5", 0, true},
		{"01.2.3", "1.2.3", 0, false},
		{"1.2.3-01", "1.2.3-01", 0, false},
		{"1.2", "1.2.0", 0, false},
		{"1.2.3 ", "1.2.3", 0, false},
	}
	for _, tc := range cases {
		got, err := compareSemver(tc.a, tc.b)
		if (err == nil) != tc.ok || (tc.ok && got != tc.want) {
			t.Fatalf("compareSemver(%q,%q) = (%d,%v), want (%d, ok=%v)", tc.a, tc.b, got, err, tc.want, tc.ok)
		}
	}
}
