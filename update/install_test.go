package update

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInstallAndRelaunchRefusals(t *testing.T) {
	u, _ := New(Config{
		PublicKey:      mustPub(t),
		AppcastURL:     "https://updates.example.com/appcast.json",
		CurrentVersion: "1.0.0-rc.1",
	})
	// No verified Download yet -> ErrNoVerifiedDownload (before touching filesystem).
	if err := u.InstallAndRelaunch(); !errors.Is(err, ErrNoVerifiedDownload) {
		t.Fatalf("expected ErrNoVerifiedDownload before Download, got %v", err)
	}
	// Mark fake verified state and test refusal on go test binary path (outside .app).
	u.mu.Lock()
	u.dl = downloadedState{release: testVectorManifest(t), appPath: t.TempDir(), ready: true}
	u.mu.Unlock()
	if runtime.GOOS == "darwin" {
		if err := u.InstallAndRelaunch(); !errors.Is(err, ErrNotAppBundle) {
			t.Fatalf("go test binary outside .app must return ErrNotAppBundle, got %v", err)
		}
	}

	// Cross-platform prepare logic checks via explicit goos parameter:
	dir := realTempDir(t)
	appDir := filepath.Join(dir, "MyApp.app")
	exePath := filepath.Join(appDir, "Contents", "MacOS", "MyApp")
	os.MkdirAll(filepath.Dir(exePath), 0o755)
	os.WriteFile(exePath, []byte("#!/bin/sh\n"), 0o755)
	os.WriteFile(filepath.Join(appDir, "Contents", "Info.plist"), []byte("<plist/>"), 0o644)
	staged := filepath.Join(dir, "staged.app")
	os.MkdirAll(filepath.Join(staged, "Contents", "MacOS"), 0o755)
	os.WriteFile(filepath.Join(staged, "Contents", "MacOS", "MyApp"), []byte("#!/bin/sh\n"), 0o755)

	if _, err := buildInstallJob(exePath, staged, "linux", installTimings{waitExitMS: 1000, graceMS: 500}); !errors.Is(err, ErrUnsupportedPlatform) {
		t.Fatalf("non-darwin must return ErrUnsupportedPlatform, got %v", err)
	}
	if _, err := buildInstallJob("/tmp/go-build123/b001/exe/MyApp", staged, "darwin", installTimings{waitExitMS: 1000, graceMS: 500}); !errors.Is(err, ErrNotAppBundle) {
		t.Fatalf("go run executable path must return ErrNotAppBundle, got %v", err)
	}
	// Symlink executable pointing outside .app rejected after EvalSymlinks.
	outsideBin := filepath.Join(dir, "outside-bin")
	os.WriteFile(outsideBin, []byte("#!/bin/sh\n"), 0o755)
	os.Remove(exePath)
	os.Symlink(outsideBin, exePath)
	if _, err := buildInstallJob(exePath, staged, "darwin", installTimings{waitExitMS: 1000, graceMS: 500}); !errors.Is(err, ErrNotAppBundle) {
		t.Fatalf("symlink escaping .app must return ErrNotAppBundle, got %v", err)
	}
	// Valid .app produces job with sibling backup (.old-<token>) and exact ExecRel.
	os.Remove(exePath)
	os.WriteFile(exePath, []byte("#!/bin/sh\n"), 0o755)
	job, err := buildInstallJob(exePath, staged, "darwin", installTimings{waitExitMS: 1000, graceMS: 500})
	if err != nil {
		t.Fatalf("valid .app rejected: %v", err)
	}
	if job.TargetApp != appDir || filepath.Dir(job.BackupApp) != filepath.Dir(job.TargetApp) || !strings.HasPrefix(filepath.Base(job.BackupApp), ".old-") || job.ExecRel != "Contents/MacOS/MyApp" || job.Token == "" {
		t.Fatalf("unexpected install job fields: %+v", job)
	}
	// Symlink .app bundle directory itself is refused (target must not be a symlink).
}

func TestHelperPIDWaitTimeoutNeverTouchesOldBundle(t *testing.T) {
	// Spawn a real sleeping process that will not exit on its own.
	sleeper := exec.Command("sleep", "30")
	if err := sleeper.Start(); err != nil {
		t.Skip("sleep command unavailable")
	}
	defer func() {
		_ = sleeper.Process.Kill()
		_, _ = sleeper.Process.Wait()
	}()

	dir := realTempDir(t)
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	targetApp := makeFakeAppBundle(t, dir, "Target.app", "1.0.0-old")
	sourceApp := makeFakeAppBundle(t, dir, "New.app", "1.0.0-new")
	backupApp := filepath.Join(dir, ".old-toktimeout")
	job := installJob{
		PID:        sleeper.Process.Pid,
		SourceApp:  sourceApp,
		TargetApp:  targetApp,
		BackupApp:  backupApp,
		ExecRel:    "Contents/MacOS/Target",
		Version:    "1.0.0-new",
		Token:      "toktimeout",
		MarkerPath: filepath.Join(dir, "marker"),
		ResultPath: filepath.Join(dir, "result.json"),
		WaitExitMS: 300,
		GraceMS:    500,
	}
	jobPath := filepath.Join(dir, "job.json")
	writeJSON0600(t, jobPath, job)

	// Invoke REAL hidden helper entrypoint via init() subprocess hook.
	cmd := exec.Command(os.Args[0], "__kite_updater_helper", "--job", jobPath)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		} else {
			t.Fatalf("helper exec error: %v", err)
		}
	}
	if code == 0 {
		t.Fatalf("expected non-zero exit on parent PID timeout, got 0 output=%s", out)
	}
	verBytes, err := os.ReadFile(filepath.Join(targetApp, "Contents", "version.txt"))
	if err != nil || strings.TrimSpace(string(verBytes)) != "1.0.0-old" {
		t.Fatalf("old bundle version changed during timeout: %s err=%v", verBytes, err)
	}
	if _, err := os.Lstat(backupApp); !os.IsNotExist(err) {
		t.Fatalf("backup bundle should not exist on timeout: err=%v", err)
	}
	var res installResult
	raw, _ := os.ReadFile(job.ResultPath)
	if err := json.Unmarshal(raw, &res); err != nil || res.Status != "aborted_timeout" {
		t.Fatalf("result.json = %+v (raw=%s, err=%v)", res, string(raw), err)
	}
	// Sibling directory should have no leftover .kite-new-* local staging.
	sibs, _ := os.ReadDir(dir)
	for _, s := range sibs {
		if strings.HasPrefix(s.Name(), ".kite-new-") {
			t.Fatalf("leftover local staging dir after timeout: %s", s.Name())
		}
	}
}

func validJobFixture(t *testing.T) (installJob, string) {
	t.Helper()
	dir := realTempDir(t)
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	targetApp := makeFakeAppBundle(t, dir, "Target.app", "1.0.0-old")
	sourceApp := makeFakeAppBundle(t, dir, "Source.app", "1.0.0-new")
	job := installJob{
		PID:        4242,
		SourceApp:  sourceApp,
		TargetApp:  targetApp,
		BackupApp:  filepath.Join(dir, ".old-abc123token"),
		ExecRel:    "Contents/MacOS/Target",
		Version:    "1.0.0-new",
		Token:      "abc123token",
		MarkerPath: filepath.Join(dir, "launch.marker"),
		ResultPath: filepath.Join(dir, "result.json"),
		WaitExitMS: 300,
		GraceMS:    300,
	}
	jobPath := filepath.Join(dir, "job.json")
	writeJSON0600(t, jobPath, job)
	return job, jobPath
}

func TestValidateInstallJob(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, job *installJob, jobPath *string)
	}{
		{"valid baseline", func(t *testing.T, job *installJob, jobPath *string) {}},
		{"job.json symlink", func(t *testing.T, job *installJob, jobPath *string) {
			realPath := *jobPath + ".real"
			if err := os.Rename(*jobPath, realPath); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(realPath, *jobPath); err != nil {
				t.Fatal(err)
			}
		}},
		{"job.json 0644", func(t *testing.T, job *installJob, jobPath *string) {
			if err := os.Chmod(*jobPath, 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{"job dir 0755", func(t *testing.T, job *installJob, jobPath *string) {
			if runtime.GOOS == "windows" {
				t.Skip("POSIX dir mode bits not enforced on windows")
			}
			if err := os.Chmod(filepath.Dir(*jobPath), 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		{"ResultPath outside job dir", func(t *testing.T, job *installJob, jobPath *string) {
			job.ResultPath = filepath.Join(filepath.Dir(filepath.Dir(*jobPath)), "evil-zshrc")
		}},
		{"ResultPath nested subdir", func(t *testing.T, job *installJob, jobPath *string) {
			job.ResultPath = filepath.Join(filepath.Dir(*jobPath), "sub", "result.json")
		}},
		{"MarkerPath outside job dir", func(t *testing.T, job *installJob, jobPath *string) {
			job.MarkerPath = filepath.Join(filepath.Dir(filepath.Dir(*jobPath)), "marker")
		}},
		{"PID zero", func(t *testing.T, job *installJob, jobPath *string) { job.PID = 0 }},
		{"PID one", func(t *testing.T, job *installJob, jobPath *string) { job.PID = 1 }},
		{"ExecRel traversal", func(t *testing.T, job *installJob, jobPath *string) {
			job.ExecRel = "Contents/MacOS/../../evil"
		}},
		{"ExecRel outside MacOS", func(t *testing.T, job *installJob, jobPath *string) {
			job.ExecRel = "Contents/PlugIns/x"
		}},
		{"ExecRel inner dotdot", func(t *testing.T, job *installJob, jobPath *string) {
			job.ExecRel = "Contents/MacOS/../Target"
		}},
		{"BackupApp wrong sibling", func(t *testing.T, job *installJob, jobPath *string) {
			job.BackupApp = filepath.Join(filepath.Dir(job.TargetApp), "other.app")
		}},
		{"BackupApp wrong name", func(t *testing.T, job *installJob, jobPath *string) {
			job.BackupApp = filepath.Join(filepath.Dir(job.TargetApp), ".old-wrongtoken")
		}},
		{"symlink TargetApp", func(t *testing.T, job *installJob, jobPath *string) {
			dir := filepath.Dir(*jobPath)
			realApp := filepath.Join(dir, "RealTarget.app")
			if err := os.Rename(job.TargetApp, realApp); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(realApp, job.TargetApp); err != nil {
				t.Fatal(err)
			}
		}},
		{"non-canonical TargetApp", func(t *testing.T, job *installJob, jobPath *string) {
			job.TargetApp = filepath.Dir(*jobPath) + string(filepath.Separator) + "sub" + string(filepath.Separator) + ".." + string(filepath.Separator) + "Target.app"
			job.BackupApp = filepath.Join(filepath.Dir(job.TargetApp), ".old-"+job.Token)
		}},
		{"missing Info.plist", func(t *testing.T, job *installJob, jobPath *string) {
			if err := os.Remove(filepath.Join(job.TargetApp, "Contents", "Info.plist")); err != nil {
				t.Fatal(err)
			}
		}},
		{"token with slash", func(t *testing.T, job *installJob, jobPath *string) {
			job.Token = "bad/token"
			job.BackupApp = filepath.Join(filepath.Dir(job.TargetApp), ".old-"+job.Token)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			job, jobPath := validJobFixture(t)
			tc.mutate(t, &job, &jobPath)
			err := validateInstallJob(job, jobPath)
			if tc.name == "valid baseline" {
				if err != nil {
					t.Fatalf("valid job rejected: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected validation error for %s, got nil", tc.name)
			}
		})
	}
}

func TestHelperForgedResultPathOutsideJobDirNotWritten(t *testing.T) {
	job, jobPath := validJobFixture(t)
	forged := filepath.Join(filepath.Dir(filepath.Dir(jobPath)), "forged-outside-zshrc")
	if filepath.Dir(forged) == filepath.Dir(jobPath) {
		t.Fatal("forged path must be outside job dir")
	}
	job.ResultPath = forged
	writeJSON0600(t, jobPath, job)

	cmd := exec.Command(os.Args[0], "__kite_updater_helper", "--job", jobPath)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected non-zero exit for forged ResultPath, got 0; output=%s", out)
	}
	if _, statErr := os.Lstat(forged); !os.IsNotExist(statErr) {
		t.Fatalf("forged ResultPath was written (err=%v)", statErr)
	}
}
func mustPub(t *testing.T) []byte {
	t.Helper()
	pub, _ := testVectorKeys(t)
	return pub
}

func makeFakeAppBundle(t *testing.T, parent, name, version string) string {
	t.Helper()
	app := filepath.Join(parent, name)
	macOS := filepath.Join(app, "Contents", "MacOS")
	if err := os.MkdirAll(macOS, 0o755); err != nil {
		t.Fatal(err)
	}
	base := strings.TrimSuffix(name, ".app")
	os.WriteFile(filepath.Join(macOS, base), []byte("#!/bin/sh\nexit 0\n"), 0o755)
	os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte("<plist/>"), 0o644)
	os.WriteFile(filepath.Join(app, "Contents", "version.txt"), []byte(version+"\n"), 0o644)
	return app
}

func writeJSON0600(t *testing.T, path string, v any) {
	t.Helper()
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	_ = os.Chmod(path, 0o600)
}

func realTempDir(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	real, err := filepath.EvalSymlinks(d)
	if err != nil {
		return d
	}
	return real
}
