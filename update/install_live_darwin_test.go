//go:build darwin

package update

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

var builtFixturePath string

func buildFixtureExecutable(t *testing.T) string {
	t.Helper()
	if builtFixturePath != "" {
		if _, err := os.Stat(builtFixturePath); err == nil {
			return builtFixturePath
		}
	}
	dir := realTempDir(t)
	out := filepath.Join(dir, "fixture")
	cmd := exec.Command("go", "build", "-o", out, "github.com/amuluze/kite/update/internal/testapp")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build update/internal/testapp fixture failed: %v\n%s", err, b)
	}
	builtFixturePath = out
	return out
}

func makeSignedApp(t *testing.T, parent, name, version, mode string, fixtureBin string) string {
	t.Helper()
	app := filepath.Join(parent, name)
	macOS := filepath.Join(app, "Contents", "MacOS")
	os.MkdirAll(macOS, 0o755)
	exeName := strings.TrimSuffix(name, ".app")
	if err := copyTreeNoFollow(fixtureBin, filepath.Join(macOS, exeName)); err != nil {
		t.Fatal(err)
	}
	os.Chmod(filepath.Join(macOS, exeName), 0o755)
	os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte(fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>CFBundleExecutable</key><string>%s</string><key>CFBundleIdentifier</key><string>com.kite.updatetest</string><key>CFBundlePackageType</key><string>APPL</string><key>CFBundleShortVersionString</key><string>%s</string><key>CFBundleVersion</key><string>1</string></dict></plist>`, exeName, version)), 0o644)
	os.WriteFile(filepath.Join(app, "Contents", "version.txt"), []byte(version+"\n"), 0o644)
	os.WriteFile(filepath.Join(app, "Contents", "mode.txt"), []byte(mode+"\n"), 0o644)

	// Ad-hoc sign the bundle with real codesign.
	cs := exec.Command("codesign", "--force", "--deep", "--sign", "-", app)
	if out, err := cs.CombinedOutput(); err != nil {
		t.Fatalf("codesign ad-hoc failed: %v\n%s", err, out)
	}
	return app
}

func readTargetAppBundleVersion(t *testing.T, targetApp string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(targetApp, "Contents", "version.txt"))
	if err != nil {
		t.Fatalf("read version.txt: %v", err)
	}
	return strings.TrimSpace(string(b))
}

func readLaunchLog(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		return nil
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	return lines
}

func waitForCondition(t *testing.T, timeout time.Duration, desc string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(40 * time.Millisecond)
	}
	t.Fatalf("timed out after %s waiting for: %s", timeout, desc)
}

func cleanupPIDsFromFile(t *testing.T, pidFile string) {
	t.Helper()
	raw, err := os.ReadFile(pidFile)
	if err != nil {
		return
	}
	var pid int
	fmt.Sscanf(string(raw), "%d", &pid)
	if pid > 1 {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
}

func TestLiveHelperUpdateHappyPathAndRollbackOnExitAndCrash(t *testing.T) {
	fixtureBin := buildFixtureExecutable(t)

	t.Run("happy path swaps and removes backup after launch confirmation", func(t *testing.T) {
		dir := realTempDir(t)
		logPath := filepath.Join(dir, "launches.log")
		t.Setenv("KITE_TEST_LAUNCH_LOG", logPath)

		targetApp := makeSignedApp(t, dir, "Demo.app", "1.0.0-rc.1", "normal", fixtureBin)
		stagedApp := makeSignedApp(t, dir, "NewDemo.app", "1.0.0-rc.2", "normal", fixtureBin)
		pidFile := filepath.Join(targetApp, "Contents", "running.pid")

		parent := exec.Command(filepath.Join(targetApp, "Contents", "MacOS", "Demo"))
		if err := parent.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = parent.Process.Kill(); _ = parent.Wait() }()
		waitForCondition(t, 5*time.Second, "v1 running.pid written", func() bool {
			b, err := os.ReadFile(pidFile)
			return err == nil && strings.TrimSpace(string(b)) == fmt.Sprint(parent.Process.Pid)
		})

		u, _ := New(Config{PublicKey: mustPub(t), AppcastURL: "https://updates.example.com/appcast.json", CurrentVersion: "1.0.0-rc.1"})
		u.exePathOverride = filepath.Join(targetApp, "Contents", "MacOS", "Demo")
		u.pidOverride = parent.Process.Pid
		u.dl = downloadedState{release: testVectorManifest(t), appPath: stagedApp, ready: true, stagingDir: filepath.Join(dir, "staging-cache")}
		os.MkdirAll(u.dl.stagingDir, 0o700)
		u.installTimings = installTimings{waitExitMS: 8000, graceMS: 1000}
		// Keep staged bundle inside a separate dir; u.dl.stagingDir is used for job files.
		jobDir := filepath.Join(u.dl.stagingDir)
		_ = jobDir

		// Spawn helper first while v1 is still alive -> proves helper waits for original PID exit.
		_, resultPath := spawnForTest(t, u)

		// Small delay then terminate parent normally (SIGTERM).
		time.Sleep(150 * time.Millisecond)
		_ = parent.Process.Signal(syscall.SIGTERM)
		_ = parent.Wait()

		waitForResult(t, resultPath)
		var res installResult
		raw, _ := os.ReadFile(resultPath)
		if err := json.Unmarshal(raw, &res); err != nil || res.Status != "ok" {
			t.Fatalf("expected result ok, got %+v err=%v raw=%s", res, err, string(raw))
		}
		if got := readTargetAppBundleVersion(t, targetApp); got != "1.0.0-rc.2" {
			t.Fatalf("target version after update = %s, want 1.0.0-rc.2", got)
		}
		// New running process alive and backup cleaned.
		// Read new PID: running.pid was overwritten by v2 on startup.
		waitForCondition(t, 3*time.Second, "v2 running.pid updated", func() bool {
			b, err := os.ReadFile(pidFile)
			if err != nil {
				return false
			}
			var pid int
			fmt.Sscanf(string(b), "%d", &pid)
			return pid > 0 && pid != parent.Process.Pid && syscall.Kill(pid, 0) == nil
		})
		defer cleanupPIDsFromFile(t, pidFile)
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if strings.Contains(e.Name(), ".old-") || strings.HasPrefix(e.Name(), ".kite-new-") {
				t.Fatalf("backup/staging leftover after successful update: %s", e.Name())
			}
		}
	})

	for _, mode := range []string{"exit1", "crash"} {
		t.Run("fault bundle "+mode+" rolls back to old version and relaunches it", func(t *testing.T) {
			dir := realTempDir(t)
			logPath := filepath.Join(dir, "launches.log")
			t.Setenv("KITE_TEST_LAUNCH_LOG", logPath)

			targetApp := makeSignedApp(t, dir, "Demo.app", "1.0.0-rc.1", "normal", fixtureBin)
			stagedApp := makeSignedApp(t, dir, "NewDemo.app", "1.0.0-rc.2", mode, fixtureBin)
			pidFile := filepath.Join(targetApp, "Contents", "running.pid")

			parent := exec.Command(filepath.Join(targetApp, "Contents", "MacOS", "Demo"))
			if err := parent.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = parent.Process.Kill(); _ = parent.Wait() }()
			waitForCondition(t, 5*time.Second, "v1 running.pid written", func() bool {
				b, err := os.ReadFile(pidFile)
				return err == nil && strings.TrimSpace(string(b)) == fmt.Sprint(parent.Process.Pid)
			})

			u, _ := New(Config{PublicKey: mustPub(t), AppcastURL: "https://updates.example.com/appcast.json", CurrentVersion: "1.0.0-rc.1"})
			u.exePathOverride = filepath.Join(targetApp, "Contents", "MacOS", "Demo")
			u.pidOverride = parent.Process.Pid
			u.pidOverride = parent.Process.Pid
			u.dl = downloadedState{release: testVectorManifest(t), appPath: stagedApp, ready: true, stagingDir: filepath.Join(dir, "staging-cache")}
			os.MkdirAll(u.dl.stagingDir, 0o700)
			u.installTimings = installTimings{waitExitMS: 8000, graceMS: 1000}

			_, resultPath := spawnForTest(t, u)
			time.Sleep(150 * time.Millisecond)
			_ = parent.Process.Signal(syscall.SIGTERM)
			_ = parent.Wait()

			waitForResult(t, resultPath)
			var res installResult
			raw, _ := os.ReadFile(resultPath)
			if err := json.Unmarshal(raw, &res); err != nil || res.Status != "rolled_back" {
				t.Fatalf("expected rolled_back after %s fault bundle, got %+v err=%v raw=%s", mode, res, err, string(raw))
			}
			if got := readTargetAppBundleVersion(t, targetApp); got != "1.0.0-rc.1" {
				t.Fatalf("old version not restored after rollback: got %s", got)
			}
			// Old relaunched version is running and alive.
			waitForCondition(t, 5*time.Second, "relrolled old version PID alive", func() bool {
				b, err := os.ReadFile(pidFile)
				if err != nil {
					return false
				}
				var pid int
				fmt.Sscanf(string(b), "%d", &pid)
				return pid > 0 && pid != parent.Process.Pid && syscall.Kill(pid, 0) == nil
			})
			defer cleanupPIDsFromFile(t, pidFile)

			logs := readLaunchLog(logPath)
			// v1 launch + old version relaunch both logged (fault mode between them for exit1/crash).
			normalLaunches := 0
			for _, l := range logs {
				if strings.HasPrefix(l, "launch:normal:1.0.0-rc.1") {
					normalLaunches++
				}
			}
			if normalLaunches < 2 {
				t.Fatalf("expected v1 to be launched at least twice (initial + rollback), launch log: %v", logs)
			}
			entries, _ := os.ReadDir(dir)
			for _, e := range entries {
				if strings.Contains(e.Name(), ".old-") || strings.HasPrefix(e.Name(), ".kite-new-") || strings.HasPrefix(e.Name(), ".failed-") {
					t.Fatalf("leftover backup/failed staging dir after rollback: %s", e.Name())
				}
			}
		})
	}
}

func runDirectInstallExpectVerifyAbort(t *testing.T, targetApp, stagedApp, execRel string) {
	t.Helper()
	c := exec.Command("true")
	if err := c.Run(); err != nil {
		t.Fatalf("run true: %v", err)
	}
	jobDir := realTempDir(t)
	if err := os.Chmod(jobDir, 0o700); err != nil {
		t.Fatal(err)
	}
	token := "deadbeefcafe"
	job := installJob{
		PID:        c.Process.Pid,
		SourceApp:  stagedApp,
		TargetApp:  targetApp,
		BackupApp:  filepath.Join(filepath.Dir(targetApp), ".old-"+token),
		ExecRel:    execRel,
		Version:    "1.0.0-rc.2",
		Token:      token,
		MarkerPath: filepath.Join(jobDir, "marker"),
		ResultPath: filepath.Join(jobDir, "result.json"),
		WaitExitMS: 1000,
		GraceMS:    300,
	}
	code := executeInstallJob(job)
	raw, err := os.ReadFile(job.ResultPath)
	if err != nil {
		t.Fatalf("read result.json: %v", err)
	}
	var res installResult
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("decode result.json: %v", err)
	}
	if res.Status != "aborted_verify" || code == 0 {
		t.Fatalf("expected aborted_verify non-zero exit, got code=%d status=%q reason=%q", code, res.Status, res.Reason)
	}
	if got := readTargetAppBundleVersion(t, targetApp); got != "1.0.0-rc.1" {
		t.Fatalf("target version changed: %s", got)
	}
	entries, _ := os.ReadDir(filepath.Dir(targetApp))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".kite-new-") || strings.HasPrefix(e.Name(), ".old-") {
			t.Fatalf("leftover staging/backup bundle after verify abort: %s", e.Name())
		}
	}
}

func TestHelperPreRenameVerifyRejectsMismatchedBundleID(t *testing.T) {
	fixtureBin := buildFixtureExecutable(t)
	dir := realTempDir(t)
	targetApp := makeSignedApp(t, dir, "Demo.app", "1.0.0-rc.1", "normal", fixtureBin)
	stagedApp := makeSignedApp(t, dir, "Staged.app", "1.0.0-rc.2", "normal", fixtureBin)

	plistPath := filepath.Join(stagedApp, "Contents", "Info.plist")
	raw, err := os.ReadFile(plistPath)
	if err != nil {
		t.Fatal(err)
	}
	updated := strings.Replace(string(raw), "com.kite.updatetest", "com.kite.otherapp", 1)
	if updated == string(raw) {
		t.Fatal("CFBundleIdentifier not replaced in staged Info.plist")
	}
	if err := os.WriteFile(plistPath, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	cs := exec.Command("codesign", "--force", "--deep", "--sign", "-", stagedApp)
	if out, err := cs.CombinedOutput(); err != nil {
		t.Fatalf("re-sign staged app failed: %v\n%s", err, out)
	}
	// Sanity: staged app itself has a valid signature.
	if out, err := exec.Command("codesign", "--verify", "--deep", "--strict", stagedApp).CombinedOutput(); err != nil {
		t.Fatalf("staged app signature invalid after re-sign: %v\n%s", err, out)
	}

	runDirectInstallExpectVerifyAbort(t, targetApp, stagedApp, "Contents/MacOS/Demo")
}

func TestHelperPreRenameVerifyRejectsTamperedStagedBinary(t *testing.T) {
	fixtureBin := buildFixtureExecutable(t)
	dir := realTempDir(t)
	targetApp := makeSignedApp(t, dir, "Demo.app", "1.0.0-rc.1", "normal", fixtureBin)
	stagedApp := makeSignedApp(t, dir, "Staged.app", "1.0.0-rc.2", "normal", fixtureBin)

	exePath := filepath.Join(stagedApp, "Contents", "MacOS", "Staged")
	f, err := os.OpenFile(exePath, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("\ntampered-after-signing\n")); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("codesign", "--verify", "--deep", "--strict", stagedApp).CombinedOutput(); err == nil {
		t.Fatalf("expected tampered staged app to fail codesign --verify, passed: %s", out)
	}

	runDirectInstallExpectVerifyAbort(t, targetApp, stagedApp, "Contents/MacOS/Demo")
}

func spawnForTest(t *testing.T, u *Updater) (string, string) {
	t.Helper()
	jobPath, err := u.launchInstallHelperWithTimings(u.installTimings)
	if err != nil {
		t.Fatalf("launchInstallHelper failed: %v", err)
	}
	// read ResultPath from job file
	raw, err := os.ReadFile(jobPath)
	if err != nil {
		t.Fatal(err)
	}
	var j installJob
	json.Unmarshal(raw, &j)
	t.Cleanup(func() {
		// Ensure result file written and no runaway child left from normal modes.
	})
	return jobPath, j.ResultPath
}

func waitForResult(t *testing.T, resultPath string) {
	t.Helper()
	deadline := time.Now().Add(25 * time.Second)
	for time.Now().Before(deadline) {
		if st, err := os.Stat(resultPath); err == nil && st.Size() > 2 {
			// give helper time to finish cleanup after writing result
			time.Sleep(200 * time.Millisecond)
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("helper result.json not produced in time: %s", resultPath)
}
