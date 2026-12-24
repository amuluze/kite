package bundle

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNormalizeNotarizeOptionsCredentials(t *testing.T) {
	dir := t.TempDir()
	keyFile := writeTempFile(t, dir, "AuthKey_ABC.p8", "-----BEGIN PRIVATE KEY-----\nFAKE\n-----END PRIVATE KEY-----\n")

	cases := []struct {
		name    string
		opts    NotarizeOptions
		wantErr bool
	}{
		{"profile ok", NotarizeOptions{Dir: dir, KeychainProfile: "ci-notary"}, false},
		{"api key triple ok", NotarizeOptions{Dir: dir, KeyPath: "AuthKey_ABC.p8", KeyID: "KEY1234567", Issuer: "69a6de7e-1234-47e3-e053-5b8c7c11a4d1"}, false},
		{"both profile and api key rejected", NotarizeOptions{Dir: dir, KeychainProfile: "p", KeyPath: keyFile, KeyID: "K", Issuer: "I"}, true},
		{"profile and partial key rejected", NotarizeOptions{Dir: dir, KeychainProfile: "p", KeyID: "K"}, true},
		{"neither credentials rejected", NotarizeOptions{Dir: dir}, true},
		{"missing issuer rejected", NotarizeOptions{Dir: dir, KeyPath: keyFile, KeyID: "K"}, true},
		{"missing key-id rejected", NotarizeOptions{Dir: dir, KeyPath: keyFile, Issuer: "I"}, true},
		{"missing key file path rejected", NotarizeOptions{Dir: dir, KeyID: "K", Issuer: "I"}, true},
		{"nonexistent key file rejected", NotarizeOptions{Dir: dir, KeyPath: "Nope.p8", KeyID: "K", Issuer: "I"}, true},
		{"negative timeout rejected", NotarizeOptions{Dir: dir, KeychainProfile: "p", Timeout: -time.Minute}, true},
		{"fractional second timeout rejected", NotarizeOptions{Dir: dir, KeychainProfile: "p", Timeout: 1500 * time.Millisecond}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			o := tc.opts
			if o.Target == "" {
				o.Target = filepath.Join(dir, "App.dmg")
			}
			_, err := normalizeNotarizeOptions(o)
			if (err != nil) != tc.wantErr {
				t.Fatalf("normalizeNotarizeOptions err = %v, wantErr=%v", err, tc.wantErr)
			}
		})
	}

	c, err := normalizeNotarizeOptions(NotarizeOptions{Dir: dir, KeychainProfile: "p", Target: filepath.Join(dir, "App.dmg")})
	if err != nil {
		t.Fatal(err)
	}
	if c.timeout != 30*time.Minute {
		t.Fatalf("default timeout = %v, want 30m", c.timeout)
	}

	fCases := map[time.Duration]string{
		30 * time.Minute:              "30m",
		time.Hour:                     "1h",
		90 * time.Second:              "90s",
		150 * time.Second:             "150s",
		3*time.Minute + 0*time.Second: "3m",
	}
	for d, want := range fCases {
		if got := formatNotaryTimeout(d); got != want {
			t.Fatalf("formatNotaryTimeout(%v) = %q, want %q", d, got, want)
		}
	}
}

// installFakeNotaryTools puts fake xcrun, ditto and spctl scripts on PATH.
func installFakeNotaryTools(t *testing.T) string {
	t.Helper()
	fakeBin := t.TempDir()
	trace := filepath.Join(fakeBin, "trace.log")
	xcrunScript := `#!/bin/sh
printf 'xcrun:' >> "$KITE_NOT_TRACE"
for a in "$@"; do printf ' <%s>' "$a" >> "$KITE_NOT_TRACE"; done
printf '\n' >> "$KITE_NOT_TRACE"
if [ "$1" = "notarytool" ]; then
  case "$2" in
    submit)
      if [ "$KITE_FAKE_SUBMIT_FAIL" = "1" ]; then echo '{"message":"auth rejected"}'; exit 4; fi
      printf '{"id":"11111111-2222-3333-4444-555555555555","status":"In Progress"}\n'
      exit 0
      ;;
    wait)
      if [ "$KITE_FAKE_WAIT_FAIL" = "1" ]; then echo 'wait timed out'; exit 5; fi
      printf 'wait finished\n'
      exit 0
      ;;
    info)
      status="${KITE_FAKE_INFO_STATUS:-Accepted}"
      printf '{"id":"11111111-2222-3333-4444-555555555555","status":"%s"}\n' "$status"
      exit 0
      ;;
  esac
fi
if [ "$1" = "stapler" ]; then
  if [ "$KITE_FAKE_STAPLER_FAIL" = "$2" ]; then
    echo "stapler $2 failed"
    exit 6
  fi
  exit 0
fi
exit 0
`
	dittoScript := `#!/bin/sh
printf 'ditto:' >> "$KITE_NOT_TRACE"
for a in "$@"; do printf ' <%s>' "$a" >> "$KITE_NOT_TRACE"; done
printf '\n' >> "$KITE_NOT_TRACE"
last=""
for a in "$@"; do last="$a"; done
printf 'PK-fake-zip' > "$last"
exit 0
`
	spctlScript := `#!/bin/sh
printf 'spctl:' >> "$KITE_NOT_TRACE"
for a in "$@"; do printf ' <%s>' "$a" >> "$KITE_NOT_TRACE"; done
printf '\n' >> "$KITE_NOT_TRACE"
if [ -n "$KITE_FAKE_SPCTL_EXIT" ]; then exit "$KITE_FAKE_SPCTL_EXIT"; fi
exit 0
`
	for name, body := range map[string]string{"xcrun": xcrunScript, "ditto": dittoScript, "spctl": spctlScript} {
		if err := os.WriteFile(filepath.Join(fakeBin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("KITE_NOT_TRACE", trace)
	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	// Clear any ambient injected failure vars from outer environment.
	for _, k := range []string{"KITE_FAKE_SUBMIT_FAIL", "KITE_FAKE_WAIT_FAIL", "KITE_FAKE_INFO_STATUS", "KITE_FAKE_STAPLER_FAIL", "KITE_FAKE_SPCTL_EXIT"} {
		t.Setenv(k, "")
	}
	return trace
}

func readTraceText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}

func TestNotarizeDMGSequenceAndFlags(t *testing.T) {
	dir := t.TempDir()
	dmg := filepath.Join(dir, "App.dmg")
	os.WriteFile(dmg, []byte("dmg"), 0o644)
	trace := installFakeNotaryTools(t)

	res, err := Notarize(context.Background(), NotarizeOptions{Dir: dir, Target: "App.dmg", KeychainProfile: "ci-prof", Timeout: time.Minute})
	if err != nil {
		t.Fatalf("Notarize fake DMG failed: %v", err)
	}
	if res.SubmissionID != "11111111-2222-3333-4444-555555555555" || res.Status != "Accepted" || res.Target != dmg {
		t.Fatalf("unexpected NotarizeResult: %+v", res)
	}
	text := readTraceText(t, trace)
	if strings.Contains(text, "ditto:") {
		t.Fatalf("ditto should not be called for direct DMG submission:\n%s", text)
	}
	seq := []string{
		"<notarytool> <submit>",
		"<notarytool> <wait>",
		"<notarytool> <info>",
		"<stapler> <staple>",
		"<stapler> <validate>",
		"spctl: <-a>",
	}
	prev := -1
	for _, needle := range seq {
		i := strings.Index(text, needle)
		if i <= prev || i < 0 {
			t.Fatalf("sequence broken at %q (index %d after %d):\n%s", needle, i, prev, text)
		}
		prev = i
	}
	if !strings.Contains(text, "<--keychain-profile> <ci-prof>") || !strings.Contains(text, "<--timeout> <1m>") {
		t.Fatalf("profile or timeout arg missing:\n%s", text)
	}
	if strings.Contains(text, "<--password>") || strings.Contains(text, "<--key>") {
		t.Fatalf("unexpected credential args in profile mode:\n%s", text)
	}
	if !strings.Contains(text, "<-t> <open>") || !strings.Contains(text, "context:primary-signature") {
		t.Fatalf("DMG spctl open assessment missing:\n%s", text)
	}
}

func TestNotarizeAppUsesDittoZipAndAppStaple(t *testing.T) {
	dir := t.TempDir()
	app := makeFakeAppBundle(t, dir, "My.app")
	keyFile := writeTempFile(t, dir, "Key.p8", "fake-p8-key-material")
	trace := installFakeNotaryTools(t)

	res, err := Notarize(context.Background(), NotarizeOptions{
		Dir: dir, Target: app, KeyPath: keyFile, KeyID: "KEYID12345", Issuer: "issuer-uuid",
	})
	if err != nil {
		t.Fatalf("Notarize fake App failed: %v", err)
	}
	if res.SubmissionID == "" {
		t.Fatal("expected submission id")
	}
	text := readTraceText(t, trace)
	iDitto := strings.Index(text, "ditto: <-c> <-k> <--keepParent>")
	iSubmit := strings.Index(text, "<notarytool> <submit>")
	if iDitto < 0 || iSubmit <= iDitto {
		t.Fatalf("expected ditto zip before submit:\n%s", text)
	}
	if !strings.Contains(text, "<--key>") || !strings.Contains(text, keyFile) || !strings.Contains(text, "<--key-id> <KEYID12345>") || !strings.Contains(text, "<--issuer> <issuer-uuid>") {
		t.Fatalf("API key arguments missing:\n%s", text)
	}
	if strings.Contains(text, "<--keychain-profile>") || strings.Contains(text, "fake-p8-key-material") {
		t.Fatalf("profile or raw private key leaked into args/trace:\n%s", text)
	}
	// stapler must staple the .app (not the temp zip).
	iStaple := strings.Index(text, "<stapler> <staple>")
	stapleLine := text[iStaple : strings.Index(text[iStaple:], "\n")+iStaple]
	if !strings.Contains(stapleLine, "<"+app+">") || strings.Contains(stapleLine, ".zip") {
		t.Fatalf("stapler stapled wrong path: %s", stapleLine)
	}
	if !strings.Contains(text, "<-t> <exec>") {
		t.Fatalf("app spctl exec assessment missing:\n%s", text)
	}
}

func TestNotarizeFailureShortCircuitsAndSubmissionID(t *testing.T) {
	newTarget := func(t *testing.T) string {
		d := t.TempDir()
		return makeFakeAppBundle(t, d, "A.app")
	}
	const subID = "11111111-2222-3333-4444-555555555555"

	t.Run("submit fails stops before wait and has empty id", func(t *testing.T) {
		trace := installFakeNotaryTools(t)
		t.Setenv("KITE_FAKE_SUBMIT_FAIL", "1")
		res, err := Notarize(context.Background(), NotarizeOptions{Target: newTarget(t), KeychainProfile: "p"})
		if err == nil {
			t.Fatal("expected submit error")
		}
		if res.SubmissionID != "" {
			t.Fatalf("SubmissionID should be empty on submit failure: %+v", res)
		}
		text := readTraceText(t, trace)
		if strings.Contains(text, "<notarytool> <wait>") || strings.Contains(text, "stapler") {
			t.Fatalf("tools ran after failed submit:\n%s", text)
		}
	})

	for _, tc := range []struct {
		name        string
		envK, envV  string
		wantNoSub   bool
		mustContain string
	}{
		{"rejected status never staples", "KITE_FAKE_INFO_STATUS", "Invalid", false, "stapler"},
		{"wait fail in progress never staples", "KITE_FAKE_WAIT_FAIL", "1", false, "stapler"},
		{"staple fail stops validate and spctl", "KITE_FAKE_STAPLER_FAIL", "staple", false, "validate"},
		{"validate fail stops spctl", "KITE_FAKE_STAPLER_FAIL", "validate", false, "spctl:"},
		{"spctl failure fails overall", "KITE_FAKE_SPCTL_EXIT", "3", false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			trace := installFakeNotaryTools(t)
			t.Setenv(tc.envK, tc.envV)
			if tc.envK == "KITE_FAKE_WAIT_FAIL" {
				t.Setenv("KITE_FAKE_INFO_STATUS", "In Progress")
			}
			res, err := Notarize(context.Background(), NotarizeOptions{Target: newTarget(t), KeychainProfile: "p"})
			if err == nil {
				t.Fatal("expected error")
			}
			if res.SubmissionID != subID {
				t.Fatalf("SubmissionID not preserved on failure: %+v", res)
			}
			if !strings.Contains(err.Error(), subID) {
				t.Fatalf("error message must mention submission ID %s for retry: %v", subID, err)
			}
			text := readTraceText(t, trace)
			if tc.mustContain != "" && strings.Contains(text, tc.mustContain) {
				t.Fatalf("later step %q ran after failure:\n%s", tc.mustContain, text)
			}
			if tc.wantNoSub && strings.Contains(text, "<stapler>") {
				t.Fatalf("stapler ran when it must not:\n%s", text)
			}
		})
	}
}

func TestNotarizeInvalidTargetsRejected(t *testing.T) {
	dir := t.TempDir()
	trace := installFakeNotaryTools(t)
	for _, target := range []string{filepath.Join(dir, "missing.dmg"), dir} {
		if _, err := Notarize(context.Background(), NotarizeOptions{Dir: dir, Target: target, KeychainProfile: "p"}); err == nil {
			t.Fatalf("invalid target %q accepted", target)
		}
	}
	// .app symlink to a real directory is refused.
	realApp := makeFakeAppBundle(t, dir, "Real.app")
	linkApp := filepath.Join(dir, "Sym.app")
	os.Symlink(realApp, linkApp)
	if _, err := Notarize(context.Background(), NotarizeOptions{Dir: dir, Target: linkApp, KeychainProfile: "p"}); err == nil {
		t.Fatal("symlink .app target accepted")
	}
	if strings.TrimSpace(readTraceText(t, trace)) != "" {
		t.Fatalf("external tools ran despite preflight target rejection:\n%s", readTraceText(t, trace))
	}
}
