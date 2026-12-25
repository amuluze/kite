// Command testapp is a test-only real executable used by updsvc's live update
// E2E. It imports github.com/amuluze/kite/update so update.init() handles both
// the hidden __kite_updater_helper re-exec entry point and the launch-token
// marker handshake before main() runs.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/amuluze/kite/update"

	"github.com/amuluze/kite/apps/repolens/internal/updsvc"
)

var (
	buildVersion = "1.0.0"
	launchAction = "ok" // "ok" stays alive past helper grace period; "fail" exits 7 early
)

type fixtureTransport struct {
	files map[string]string // "<host><path>" -> local fixture file path
}

func (t *fixtureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	key := req.URL.Host + req.URL.Path
	path, ok := t.files[key]
	if req.URL.Scheme != "https" || !ok {
		return nil, fmt.Errorf("fixture transport: rejected non-fixture request %s", req.URL)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("fixture transport: read %s: %w", path, err)
	}
	ct := "application/octet-stream"
	if strings.HasSuffix(path, ".json") {
		ct = "application/json"
	}
	return &http.Response{
		StatusCode:    http.StatusOK,
		Status:        "200 OK",
		Header:        http.Header{"Content-Type": []string{ct}},
		Body:          io.NopCloser(bytes.NewReader(data)),
		ContentLength: int64(len(data)),
		Request:       req,
	}, nil
}

func main() {
	fs := flag.NewFlagSet("testapp", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	printVer := fs.Bool("print-version", false, "print buildVersion and exit 0")
	runUpdate := fs.Bool("run-update", false, "run Check -> Download -> InstallAndRelaunch against fixture dir")
	fixtureDir := fs.String("fixture-dir", "", "directory containing appcast.json and artifact.zip")
	cacheDir := fs.String("cache-dir", "", "isolated updater staging cache directory")
	appcastURL := fs.String("appcast-url", "https://updates.example.test/appcast.json", "HTTPS appcast URL")
	bundleID := fs.String("bundle-id", "com.kite.repolens.updsvc.e2e", "bundle identifier")
	pubHex := fs.String("pubkey", "", "hex Ed25519 public key")
	curVersion := fs.String("current-version", "", "running version (defaults to buildVersion)")
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}

	if *printVer {
		fmt.Println(buildVersion)
		return
	}
	if *runUpdate {
		os.Exit(runUpdateDriver(*fixtureDir, *cacheDir, *appcastURL, *bundleID, *pubHex, *curVersion))
	}

	// Normal zero-argument launch: this is the mode used by the updater helper
	// both for startNewChild and for launchDetachedOld after a rollback.
	logLaunch()
	if launchAction == "fail" {
		time.Sleep(150 * time.Millisecond)
		os.Exit(7)
	}
	hold := 12 * time.Second
	if raw := os.Getenv("REPOLENS_E2E_HOLD_MS"); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms > 0 {
			hold = time.Duration(ms) * time.Millisecond
		}
	}
	time.Sleep(hold)
}

func logLaunch() {
	logPath := os.Getenv("REPOLENS_E2E_LAUNCH_LOG")
	if logPath == "" {
		logPath = filepath.Join(os.TempDir(), "repolens-testapp-launch.log")
	}
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	marker := 0
	if os.Getenv("KITE_UPDATER_MARKER_FILE") != "" {
		marker = 1
	}
	fmt.Fprintf(f, "launch version=%s pid=%d marker=%d action=%s\n", buildVersion, os.Getpid(), marker, launchAction)
	_ = f.Close()
}

func runUpdateDriver(fixtureDir, cacheDir, appcastURL, bundleID, pubHex, curVersion string) int {
	if curVersion == "" {
		curVersion = buildVersion
	}
	http.DefaultTransport = &fixtureTransport{files: map[string]string{
		"updates.example.test/appcast.json": filepath.Join(fixtureDir, "appcast.json"),
		"updates.example.test/artifact.zip": filepath.Join(fixtureDir, "artifact.zip"),
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	svc, err := updsvc.New(updsvc.Config{
		AppcastURL:     appcastURL,
		PublicKeyHex:   pubHex,
		CurrentVersion: curVersion,
		BundleID:       bundleID,
		CacheDir:       cacheDir,
		RequestTimeout: 30 * time.Second,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "NEW_ERROR: %v\n", err)
		return 3
	}
	if !svc.Available() {
		fmt.Fprintf(os.Stderr, "UNAVAILABLE: %s\n", svc.UnavailableReason())
		return 4
	}

	rel, err := svc.Check(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "CHECK_ERROR: %v\n", err)
		return 10
	}
	fmt.Printf("CHECK_OK version=%s\n", rel.Version)

	progressCalls := 0
	lastProgress := 0.0
	if err := svc.Download(ctx, rel, func(p float64) {
		progressCalls++
		lastProgress = p
	}); err != nil {
		fmt.Fprintf(os.Stderr, "DOWNLOAD_ERROR: %v\n", err)
		return 11
	}
	fmt.Printf("DOWNLOAD_OK progressCalls=%d lastProgress=%.3f\n", progressCalls, lastProgress)

	staged, ok := svc.StagedAppPath()
	if !ok || staged == "" || !strings.HasSuffix(staged, ".app") {
		fmt.Fprintf(os.Stderr, "STAGED_ERROR: ok=%v path=%q\n", ok, staged)
		return 13
	}
	cleanStaged, _ := filepath.Abs(staged)
	cleanCache, _ := filepath.Abs(cacheDir)
	if !strings.HasPrefix(cleanStaged, cleanCache+string(os.PathSeparator)) {
		fmt.Fprintf(os.Stderr, "STAGED_OUTSIDE_CACHE: staged=%s cache=%s\n", cleanStaged, cleanCache)
		return 14
	}
	fmt.Printf("STAGED_APP ok=true path=%s\n", staged)

	if err := svc.InstallAndRelaunch(); err != nil {
		fmt.Fprintf(os.Stderr, "INSTALL_ERROR: %v\n", err)
		return 12
	}
	fmt.Printf("INSTALL_HELPER_STARTED version=%s\n", rel.Version)
	return 0
}
