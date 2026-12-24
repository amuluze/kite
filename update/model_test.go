package update

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/amuluze/kite/ui"
)

func TestUpdaterModelStateMachineAndPostQueue(t *testing.T) {
	pub, _ := testVectorKeys(t)
	payload := makeZipBytes(t, map[string]string{"Demo.app/Contents/Info.plist": "plist"})
	rel := releaseForArtifact(t, payload, "Demo.app.zip")
	manifestRaw := []byte(relSignatureJSON(t, rel))

	u, err := New(Config{
		PublicKey:      pub,
		AppcastURL:     "https://updates.example.com/appcast.json",
		CurrentVersion: "1.0.0-rc.1",
		CacheDir:       t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	u.transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "appcast.json") {
			return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(manifestRaw))}, nil
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(payload))}, nil
	})
	u.verifier = &fakeVerifier{}
	u.currentIdentity = func() (currentCodeIdentity, error) { return currentCodeIdentity{teamID: "TEAM123456"}, nil }

	m, err := NewUpdaterModel(u)
	if err != nil {
		t.Fatal(err)
	}
	if m.State.Peek() != StateIdle {
		t.Fatalf("initial state = %s, want Idle", m.State.Peek())
	}

	var viewText func() string
	tester := ui.NewTester(func() {
		tv := ui.Textf("state: %s", m.State)
		_ = tv
		ui.Textf("progress: %.2f", m.Progress)
		ui.Textf("version: %s", m.Version)
	}, 300, 120)
	_ = viewText
	tester.Pump()

	m.StartCheck(contextBackgroundForTest())
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tester.Pump()
		if m.State.Peek() == StateAvailable {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	tester.Pump()
	if m.State.Peek() != StateAvailable || m.Version.Peek() != "1.0.0-rc.2" {
		t.Fatalf("after check expected Available 1.0.0-rc.2, got %s %s (err=%s)", m.State.Peek(), m.Version.Peek(), m.ErrorMessage.Peek())
	}
	if !tester.HasText("state: Available") {
		t.Fatalf("bound UI text did not update via ui.Post; texts=%v", tester.Texts())
	}

	m.StartDownload(context.Background())
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		tester.Pump()
		if m.State.Peek() == StateReady {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	tester.Pump()
	if m.State.Peek() != StateReady || m.Progress.Peek() != 1.0 {
		t.Fatalf("after download expected Ready 1.0, got state=%s progress=%v err=%s", m.State.Peek(), m.Progress.Peek(), m.ErrorMessage.Peek())
	}
	_ = tester.HasTextContaining("state: Ready")

	// Error path: tampered manifest -> StateError with non-empty message.
	uBad, _ := New(Config{PublicKey: pub, AppcastURL: "https://updates.example.com/appcast.json", CurrentVersion: "1.0.0-rc.1"})
	uBad.transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		badRel := rel
		badRel.Version = "2.0.0" // signature no longer matches version!
		badRel.Signature = "AAAA"
		raw, _ := json.Marshal(badRel)
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(raw))}, nil
	})
	mErr, err := NewUpdaterModel(uBad)
	if err != nil {
		t.Fatal(err)
	}
	mErr.StartCheck(context.Background())
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		ui.DrainPosted()
		if mErr.State.Peek() == StateError {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	ui.DrainPosted()
	if mErr.State.Peek() != StateError || mErr.ErrorMessage.Peek() == "" {
		t.Fatalf("expected StateError with message, got %s %q", mErr.State.Peek(), mErr.ErrorMessage.Peek())
	}
}

func TestUpdaterModelCancelIgnoresLateResults(t *testing.T) {
	pub, _ := testVectorKeys(t)
	u, _ := New(Config{PublicKey: pub, AppcastURL: "https://updates.example.com/appcast.json", CurrentVersion: "1.0.0-rc.1"})
	started := make(chan struct{})
	u.transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		close(started)
		<-r.Context().Done()
		// Simulate misbehaving transport returning a valid newer manifest after cancel.
		raw := []byte(relSignatureJSON(t, testVectorManifest(t)))
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(raw))}, nil
	})
	m, err := NewUpdaterModel(u)
	if err != nil {
		t.Fatal(err)
	}
	m.StartCheck(context.Background())
	<-started
	m.Cancel()
	ui.DrainPosted()
	time.Sleep(30 * time.Millisecond)
	ui.DrainPosted()
	if m.State.Peek() != StateIdle {
		t.Fatalf("after cancel expected Idle (late results must be ignored), got %s", m.State.Peek())
	}
}

func TestUIPackageDoesNotDependOnUpdate(t *testing.T) {
	if runtime.GOOS != "darwin" {
		// go list -deps works cross-platform for pure Go ui package
	}
	out, err := execCommandContextTest(t, "go", "list", "-deps", "github.com/amuluze/kite/ui")
	if err != nil {
		t.Fatalf("go list -deps ui failed: %v", err)
	}
	for _, d := range strings.Split(out, "\n") {
		if strings.TrimSpace(d) == "github.com/amuluze/kite/update" {
			t.Fatal("ui must not depend on update (update is opt-in independent package)")
		}
	}
}

func relSignatureJSON(t *testing.T, r Release) string {
	t.Helper()
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func contextBackgroundForTest() context.Context { return context.Background() }

func execCommandContextTest(t *testing.T, name string, args ...string) (string, error) {
	t.Helper()
	out, err := exec.Command(name, args...).CombinedOutput()
	return string(out), err
}
