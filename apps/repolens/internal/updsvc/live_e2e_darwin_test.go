//go:build darwin

package updsvc_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/amuluze/kite/update"
)

const (
	e2eBundleID    = "com.kite.repolens.updsvc.e2e"
	e2eExecName    = "RepoLensE2E"
	e2eAppName     = "RepoLensE2E.app"
	e2eAppcastURL  = "https://updates.example.test/appcast.json"
	e2eZipURL      = "https://updates.example.test/artifact.zip"
	e2eArtifactArc = e2eAppName + "/Contents/Info.plist"
)

var (
	sharedBinOnce sync.Once
	sharedBins    map[string]string // version -> compiled binary path
	sharedBinDir  string
	sharedBinErr  error
)

// TestMain owns the shared temp dir holding prebuilt testapp binaries so both
// E2E tests (and -count=2 reruns) reuse warm binaries and clean them on exit.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "updsvc-e2e-shared-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "mktemp for shared testapp bins: %v\n", err)
		os.Exit(1)
	}
	sharedBinDir = dir
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func ensureSharedBins(t *testing.T) {
	t.Helper()
	sharedBinOnce.Do(func() {
		sharedBinErr = buildSharedTestApps(sharedBinDir)
	})
	if sharedBinErr != nil {
		t.Fatalf("build shared testapp binaries: %v", sharedBinErr)
	}
}

func buildSharedTestApps(dir string) error {
	root, err := repoRootFromCWD()
	if err != nil {
		return err
	}
	specs := []struct{ version, action string }{
		{"1.0.0", "ok"},
		{"1.1.0", "ok"},
		{"1.2.0", "fail"},
	}
	sharedBins = make(map[string]string, len(specs))
	for _, s := range specs {
		out := filepath.Join(dir, "testapp-"+s.version)
		ld := fmt.Sprintf("-X main.buildVersion=%s -X main.launchAction=%s", s.version, s.action)
		cmd := exec.Command("go", "build", "-trimpath", "-ldflags", ld, "-o", out, "github.com/amuluze/kite/apps/repolens/internal/updsvc/testapp")
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		if b, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("go build %s/%s failed: %w\n%s", s.version, s.action, err, b)
		}
		sharedBins[s.version] = out
	}
	return nil
}

func repoRootFromCWD() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	dir := cwd
	for {
		if st, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil && !st.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found above %s", cwd)
		}
		dir = parent
	}
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func e2eRealTempDir(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	if real, err := filepath.EvalSymlinks(d); err == nil {
		return real
	}
	return d
}

func makeE2EApp(t *testing.T, parentDir, version string) string {
	t.Helper()
	if _, err := exec.LookPath("codesign"); err != nil {
		t.Skip("codesign unavailable on this host")
	}
	bin, ok := sharedBins[version]
	if !ok {
		t.Fatalf("no prebuilt testapp binary for version %s", version)
	}
	app := filepath.Join(parentDir, e2eAppName)
	macOSDir := filepath.Join(app, "Contents", "MacOS")
	if err := os.MkdirAll(macOSDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := copyExecutableFile(bin, filepath.Join(macOSDir, e2eExecName)); err != nil {
		t.Fatal(err)
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleDevelopmentRegion</key><string>en</string>
<key>CFBundleExecutable</key><string>%s</string>
<key>CFBundleIdentifier</key><string>%s</string>
<key>CFBundleInfoDictionaryVersion</key><string>6.0</string>
<key>CFBundleName</key><string>%s</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>%s</string>
<key>CFBundleVersion</key><string>%s</string>
<key>LSMinimumSystemVersion</key><string>12.0</string>
</dict></plist>
`, e2eExecName, e2eBundleID, e2eExecName, version, version)
	if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	signAndVerifyApp(t, app)
	return app
}

func signAndVerifyApp(t *testing.T, app string) {
	t.Helper()
	if out, err := exec.Command("codesign", "--force", "--deep", "--sign", "-", app).CombinedOutput(); err != nil {
		t.Fatalf("codesign ad-hoc failed on %s: %v\n%s", app, err, out)
	}
	if out, err := exec.Command("codesign", "--verify", "--deep", "--strict", app).CombinedOutput(); err != nil {
		t.Fatalf("codesign verify failed on %s: %v\n%s", app, err, out)
	}
}

func copyExecutableFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	_, cpErr := io.Copy(out, in)
	closeErr := out.Close()
	if cpErr != nil {
		return cpErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Chmod(dst, 0o755)
}

func zipE2EApp(t *testing.T, appPath string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	base := filepath.Base(appPath)
	err := filepath.WalkDir(appPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(appPath, path)
		if err != nil {
			return err
		}
		name := base
		if rel != "." {
			name = base + "/" + filepath.ToSlash(rel)
		}
		hdr := &zip.FileHeader{Name: name, Method: zip.Store}
		hdr.SetMode(info.Mode())
		if info.IsDir() {
			hdr.Name = strings.TrimSuffix(name, "/") + "/"
			_, err = zw.CreateHeader(hdr)
			return err
		}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		_, cpErr := io.Copy(w, f)
		f.Close()
		return cpErr
	})
	if err != nil {
		t.Fatalf("zip walk failed: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	if !bytes.Contains(data, []byte(e2eArtifactArc)) {
		t.Fatalf("zip missing expected entry %s", e2eArtifactArc)
	}
	return data
}

func writeSignedFixture(t *testing.T, zipData []byte, version string) (fixtureDir string, pubHex string) {
	t.Helper()
	fixtureDir = t.TempDir()
	zipPath := filepath.Join(fixtureDir, "artifact.zip")
	if err := os.WriteFile(zipPath, zipData, 0o644); err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(zipData)
	m := update.Manifest{
		Version:     version,
		MinOS:       "12.0",
		PublishedAt: time.Now().UTC().Format(time.RFC3339),
		KeyID:       "repolens-e2e-key",
		Artifacts: []update.Artifact{{
			OS:     "darwin",
			Arch:   runtime.GOARCH,
			URL:    e2eZipURL,
			Size:   int64(len(zipData)),
			SHA256: hex.EncodeToString(sum[:]),
		}},
	}
	sig, err := update.SignManifest(priv, m)
	if err != nil {
		t.Fatalf("SignManifest: %v", err)
	}
	m.Signature = sig
	appcastJSON, err := update.EncodeManifestJSON(m)
	if err != nil {
		t.Fatalf("EncodeManifestJSON: %v", err)
	}
	if err := os.WriteFile(filepath.Join(fixtureDir, "appcast.json"), appcastJSON, 0o644); err != nil {
		t.Fatal(err)
	}
	return fixtureDir, hex.EncodeToString(pub)
}

type helperJob struct {
	PID        int    `json:"pid"`
	SourceApp  string `json:"source_app"`
	TargetApp  string `json:"target_app"`
	BackupApp  string `json:"backup_app"`
	ExecRel    string `json:"exec_rel"`
	Version    string `json:"version"`
	Token      string `json:"token"`
	MarkerPath string `json:"marker_path"`
	ResultPath string `json:"result_path"`
	WaitExitMS int    `json:"wait_exit_ms"`
	GraceMS    int    `json:"grace_ms"`
}

type helperResult struct {
	Status  string `json:"status"`
	Reason  string `json:"reason"`
	Version string `json:"version"`
}

func runUpdateChildRound(t *testing.T, targetApp, fixtureDir, cacheDir, pubHex, curVersion, launchLog string) string {
	t.Helper()
	exe := filepath.Join(targetApp, "Contents", "MacOS", e2eExecName)
	t.Setenv("REPOLENS_E2E_LAUNCH_LOG", launchLog)
	t.Setenv("REPOLENS_E2E_HOLD_MS", "12000")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe,
		"-run-update",
		"-fixture-dir", fixtureDir,
		"-cache-dir", cacheDir,
		"-appcast-url", e2eAppcastURL,
		"-bundle-id", e2eBundleID,
		"-pubkey", pubHex,
		"-current-version", curVersion,
	)
	var out lockedBuffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err := cmd.Run()
	t.Logf("updater child (pid=%d, err=%v) output:\n%s", cmd.Process.Pid, err, out.String())
	if err != nil || ctx.Err() != nil {
		t.Fatalf("updater child failed (err=%v, ctxErr=%v); killing leftovers via cleanup", err, ctx.Err())
	}

	// job.json lives inside dl.stagingDir under our isolated CacheDir.
	jobFiles, _ := filepath.Glob(filepath.Join(cacheDir, "kite-updates", e2eBundleID, "staging-*", "job.json"))
	if len(jobFiles) != 1 {
		t.Fatalf("expected exactly 1 staged job.json under isolated cache, found %v", jobFiles)
	}
	var job helperJob
	rawJob, err := os.ReadFile(jobFiles[0])
	if err != nil || json.Unmarshal(rawJob, &job) != nil {
		t.Fatalf("read/decode job.json failed: err=%v raw=%s", err, rawJob)
	}
	if job.PID != cmd.Process.Pid {
		t.Fatalf("helper job PID = %d, want child PID %d", job.PID, cmd.Process.Pid)
	}
	if job.ResultPath != filepath.Join(filepath.Dir(jobFiles[0]), "result.json") {
		t.Fatalf("job ResultPath %q not sibling of job.json %q", job.ResultPath, jobFiles[0])
	}
	t.Logf("helper job.json: target=%s backup=%s execRel=%s version=%s waitExitMS=%d graceMS=%d", job.TargetApp, filepath.Base(job.BackupApp), job.ExecRel, job.Version, job.WaitExitMS, job.GraceMS)
	return out.String()
}

func waitForHelperResult(t *testing.T, cacheDir, launchLog string, timeout time.Duration) (helperResult, string, string) {
	t.Helper()
	glob := filepath.Join(cacheDir, "kite-updates", e2eBundleID, "staging-*", "result.json")
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		matches, _ := filepath.Glob(glob)
		if len(matches) == 1 {
			if raw, err := os.ReadFile(matches[0]); err == nil && len(bytes.TrimSpace(raw)) > 2 {
				var res helperResult
				if err := json.Unmarshal(raw, &res); err == nil && res.Status != "" {
					return res, matches[0], launchLog
				}
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	matches, _ := filepath.Glob(glob)
	t.Fatalf("timed out after %s waiting for helper result.json (glob matches=%v); launch log:\n%s", timeout, matches, readLaunchLogText(launchLog))
	return helperResult{}, "", ""
}

func readLaunchLogText(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return "<missing launch log>"
	}
	return string(b)
}

var pidFieldRE = regexp.MustCompile(`\bpid=(\d+)\b`)

func killRoundProcesses(launchLog, cacheDir, targetApp string) {
	if b, err := os.ReadFile(launchLog); err == nil {
		for _, m := range pidFieldRE.FindAllStringSubmatch(string(b), -1) {
			if pid, err := strconv.Atoi(m[1]); err == nil && pid > 1 {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
	}
	// Belt-and-braces for any still-running helper spawned from this round's
	// isolated staging dir (argv contains "<cacheDir>/.../job.json").
	if cacheDir != "" {
		_ = exec.Command("pkill", "-KILL", "-f", cacheDir).Run()
	}
	if targetApp != "" {
		_ = exec.Command("pkill", "-KILL", "-f", filepath.Join(targetApp, "Contents", "MacOS", e2eExecName)).Run()
	}
}

func assertNoBackupOrFailedBundlesLeft(t *testing.T, installDir string) {
	t.Helper()
	entries, err := os.ReadDir(installDir)
	if err != nil {
		t.Fatalf("read install dir %s: %v", installDir, err)
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".old-") || strings.HasPrefix(name, ".kite-new-") || strings.HasPrefix(name, ".failed-") {
			t.Fatalf("leftover swap/backup bundle in %s: %s", installDir, name)
		}
	}
}

func assertPrintVersion(t *testing.T, targetApp, wantVersion string) {
	t.Helper()
	exe := filepath.Join(targetApp, "Contents", "MacOS", e2eExecName)
	out, err := exec.Command(exe, "-print-version").CombinedOutput()
	if err != nil {
		t.Fatalf("%s -print-version failed: %v (%s)", exe, err, out)
	}
	if got := strings.TrimSpace(string(out)); got != wantVersion {
		t.Fatalf("target binary buildVersion = %q, want %q", got, wantVersion)
	}
	t.Logf("verified %s -print-version -> %q", targetApp, strings.TrimSpace(string(out)))
}

func assertCodesignStrict(t *testing.T, targetApp string) {
	t.Helper()
	if out, err := exec.Command("codesign", "--verify", "--deep", "--strict", targetApp).CombinedOutput(); err != nil {
		t.Fatalf("codesign --verify --deep --strict failed on %s: %v\n%s", targetApp, err, out)
	}
	t.Logf("codesign --verify --deep --strict passed on %s", targetApp)
}

func assertCleanUserCache(t *testing.T) {
	t.Helper()
	uc, err := os.UserCacheDir()
	if err != nil {
		return
	}
	kiteCache := filepath.Join(uc, "kite-updates")
	t.Cleanup(func() {
		if entries, err := os.ReadDir(kiteCache); err == nil {
			for _, e := range entries {
				if strings.HasPrefix(e.Name(), e2eBundleID) {
					t.Errorf("user cache polluted with E2E bundle cache: %s", filepath.Join(kiteCache, e.Name()))
				}
			}
		}
	})
}

func TestRealUpdaterDownloadInstallE2E(t *testing.T) {
	ensureSharedBins(t)
	assertCleanUserCache(t)
	roundDir := e2eRealTempDir(t)
	logPath := filepath.Join(roundDir, "launches.log")
	t.Setenv("REPOLENS_E2E_LAUNCH_LOG", logPath)

	targetApp := makeE2EApp(t, filepath.Join(roundDir, "install"), "1.0.0")
	newApp := makeE2EApp(t, filepath.Join(roundDir, "v2src"), "1.1.0")
	zipData := zipE2EApp(t, newApp)
	fixtureDir, pubHex := writeSignedFixture(t, zipData, "1.1.0")
	cacheDir := filepath.Join(roundDir, "cache")

	installDir := filepath.Dir(targetApp)
	t.Cleanup(func() { killRoundProcesses(logPath, cacheDir, targetApp) })

	start := time.Now()
	out := runUpdateChildRound(t, targetApp, fixtureDir, cacheDir, pubHex, "1.0.0", logPath)
	for _, want := range []string{"CHECK_OK version=1.1.0", "DOWNLOAD_OK", "STAGED_APP ok=true", "INSTALL_HELPER_STARTED version=1.1.0"} {
		if !strings.Contains(out, want) {
			t.Fatalf("child output missing %q", want)
		}
	}

	res, resultPath, _ := waitForHelperResult(t, cacheDir, logPath, 30*time.Second)
	t.Logf("happy path result.json: status=%s version=%s reason=%q (%s)", res.Status, res.Version, res.Reason, resultPath)
	if res.Status != "ok" || res.Version != "1.1.0" {
		t.Fatalf("expected result status=ok version=1.1.0, got %+v", res)
	}

	// 1. Disk bundle replaced with the new binary and signature still strict-valid.
	assertPrintVersion(t, targetApp, "1.1.0")
	assertCodesignStrict(t, targetApp)

	// 2. Helper actually restarted the new .app: launch log records a main()
	//    execution from 1.1.0 with marker env set and a live PID after grace.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(readLaunchLogText(logPath), "version=1.1.0 ") {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	logs := readLaunchLogText(logPath)
	t.Logf("launch log after happy-path update:\n%s", logs)
	if !strings.Contains(logs, "version=1.1.0 ") || !strings.Contains(logs, "action=ok") {
		t.Fatalf("helper-restarted 1.1.0 did not record launch: %s", logs)
	}
	foundLiveNew := false
	for _, line := range strings.Split(strings.TrimSpace(logs), "\n") {
		if strings.Contains(line, "version=1.1.0 ") {
			if m := pidFieldRE.FindStringSubmatch(line); m != nil {
				pid, _ := strconv.Atoi(m[1])
				if err := syscall.Kill(pid, 0); err == nil {
					foundLiveNew = true
					t.Logf("confirmed helper-relaunched v1.1.0 process still alive (pid=%d)", pid)
				}
			}
		}
	}
	if !foundLiveNew {
		t.Fatalf("expected helper-relaunched 1.1.0 process alive after grace period; log:\n%s", logs)
	}

	assertNoBackupOrFailedBundlesLeft(t, installDir)
	t.Logf("E2E happy path completed in %s (helper graceMS=5000 default from public API)", time.Since(start).Round(time.Millisecond))
}

func TestRealUpdaterRollbackOnBadLaunchE2E(t *testing.T) {
	ensureSharedBins(t)
	assertCleanUserCache(t)
	roundDir := e2eRealTempDir(t)
	logPath := filepath.Join(roundDir, "launches.log")
	t.Setenv("REPOLENS_E2E_LAUNCH_LOG", logPath)

	targetApp := makeE2EApp(t, filepath.Join(roundDir, "install"), "1.0.0")
	badApp := makeE2EApp(t, filepath.Join(roundDir, "badsrc"), "1.2.0")
	zipData := zipE2EApp(t, badApp)
	fixtureDir, pubHex := writeSignedFixture(t, zipData, "1.2.0")
	cacheDir := filepath.Join(roundDir, "cache")

	installDir := filepath.Dir(targetApp)
	t.Cleanup(func() { killRoundProcesses(logPath, cacheDir, targetApp) })

	start := time.Now()
	out := runUpdateChildRound(t, targetApp, fixtureDir, cacheDir, pubHex, "1.0.0", logPath)
	if !strings.Contains(out, "CHECK_OK version=1.2.0") || !strings.Contains(out, "DOWNLOAD_OK") {
		t.Fatalf("unexpected bad-version child output: %s", out)
	}

	res, resultPath, _ := waitForHelperResult(t, cacheDir, logPath, 30*time.Second)
	t.Logf("rollback result.json: status=%s version=%s reason=%q (%s)", res.Status, res.Version, res.Reason, resultPath)
	if res.Status != "rolled_back" {
		t.Fatalf("expected status=rolled_back for bad 1.2.0 launch, got %+v", res)
	}
	if !strings.Contains(res.Reason, "exited before grace period") {
		t.Fatalf("expected early-exit rollback reason, got %q", res.Reason)
	}

	// Old bundle restored atomically back to TargetApp and passes strict codesign.
	assertPrintVersion(t, targetApp, "1.0.0")
	assertCodesignStrict(t, targetApp)

	// launchDetachedOld relaunches restored 1.0.0; verify its launch line comes
	// after the failing 1.2.0 launch line.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		l := readLaunchLogText(logPath)
		badIdx := strings.Index(l, "version=1.2.0 ")
		oldIdx := strings.Index(l, "version=1.0.0 ")
		if badIdx >= 0 && oldIdx > badIdx {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	logs := readLaunchLogText(logPath)
	t.Logf("launch log across failed 1.2.0 and rollback relaunch:\n%s", logs)
	badIdx := strings.Index(logs, "version=1.2.0 ")
	oldIdx := strings.Index(logs, "version=1.0.0 ")
	if badIdx < 0 || oldIdx <= badIdx {
		t.Fatalf("expected 1.2.0 fail launch followed by restored 1.0.0 relaunch, got:\n%s", logs)
	}
	if !strings.Contains(logs[badIdx:oldIdx], "action=fail") {
		t.Fatalf("expected 1.2.0 launch record to carry action=fail, got: %s", logs[badIdx:oldIdx])
	}

	assertNoBackupOrFailedBundlesLeft(t, installDir)
	t.Logf("E2E rollback completed in %s (real early non-zero exit code 7 triggered rollback)", time.Since(start).Round(time.Millisecond))
}
