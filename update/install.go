package update

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

var (
	// ErrNoVerifiedDownload is returned when InstallAndRelaunch is called before a
	// successful Download (no verified staged bundle ready).
	ErrNoVerifiedDownload = errors.New("update: no verified download ready to install")
	// ErrUnsupportedPlatform is returned on platforms without .app bundle install support.
	ErrUnsupportedPlatform = errors.New("update: automatic .app install is only supported on macOS")
)

type installTimings struct {
	waitExitMS int
	graceMS    int
}

func defaultInstallTimings() installTimings {
	return installTimings{waitExitMS: 60000, graceMS: 5000}
}

type installJob struct {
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

type installResult struct {
	Status  string `json:"status"` // "ok", "rolled_back", "aborted_timeout", "rollback_failed"
	Reason  string `json:"reason,omitempty"`
	Version string `json:"version,omitempty"`
	Backup  string `json:"backup,omitempty"`
}

// InstallAndRelaunch spawns the pure-Go updater helper for the verified bundle
// from the latest Download call and returns once the detached helper process
// has been started. It never modifies the running .app before the calling
// process exits; after a nil return the application should call app.Quit() to
// terminate normally (OnShouldClose vetoes abort the update via PID timeout).
func (u *Updater) InstallAndRelaunch() error {
	if _, err := u.launchInstallHelperWithTimings(u.timingsOrDefault()); err != nil {
		return err
	}
	return nil
}

func (u *Updater) timingsOrDefault() installTimings {
	if u.installTimings.waitExitMS > 0 && u.installTimings.graceMS > 0 {
		return u.installTimings
	}
	return defaultInstallTimings()
}

func randomHexToken() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// buildInstallJob validates paths without mutating anything.
func buildInstallJob(exePath, stagedApp, goos string, t installTimings) (installJob, error) {
	if goos != "darwin" {
		return installJob{}, ErrUnsupportedPlatform
	}
	realExe, err := filepath.EvalSymlinks(exePath)
	if err != nil {
		return installJob{}, fmt.Errorf("%w: resolve executable %s: %v", ErrNotAppBundle, exePath, err)
	}
	realExe, err = filepath.Abs(realExe)
	if err != nil {
		return installJob{}, err
	}
	appDir := enclosingAppBundle(realExe)
	if appDir == "" || strings.EqualFold(filepath.Ext(appDir), ".app") == false {
		return installJob{}, fmt.Errorf("%w: executable %s not inside <App>.app/Contents/MacOS", ErrNotAppBundle, realExe)
	}
	// Target .app must be a real directory, not a symlink.
	if st, err := os.Lstat(appDir); err != nil || st.Mode()&os.ModeSymlink != 0 || !st.IsDir() {
		return installJob{}, fmt.Errorf("%w: target bundle %s must be a real directory", ErrNotAppBundle, appDir)
	}
	stagedAbs, err := filepath.Abs(stagedApp)
	if err != nil {
		return installJob{}, err
	}
	stagedReal, err := filepath.EvalSymlinks(stagedAbs)
	if err != nil || !strings.HasSuffix(stagedReal, ".app") {
		return installJob{}, fmt.Errorf("update: staged bundle %s is not an existing .app directory", stagedApp)
	}
	if st, err := os.Lstat(stagedReal); err != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return installJob{}, fmt.Errorf("update: staged bundle %s must be a real directory", stagedReal)
	}
	execRel, err := filepath.Rel(appDir, realExe)
	if err != nil || strings.HasPrefix(execRel, "..") {
		return installJob{}, fmt.Errorf("%w: executable escapes bundle", ErrNotAppBundle)
	}
	execRelSlash := filepath.ToSlash(execRel)
	if !strings.HasPrefix(execRelSlash, "Contents/MacOS/") {
		return installJob{}, fmt.Errorf("%w: executable %s is not inside Contents/MacOS", ErrNotAppBundle, realExe)
	}
	token := randomHexToken()
	dir := filepath.Dir(appDir)
	return installJob{
		SourceApp:  stagedReal,
		TargetApp:  appDir,
		BackupApp:  filepath.Join(dir, ".old-"+token),
		ExecRel:    execRelSlash,
		Token:      token,
		WaitExitMS: t.waitExitMS,
		GraceMS:    t.graceMS,
	}, nil
}

func (u *Updater) launchInstallHelperWithTimings(timings installTimings) (string, error) {
	u.mu.Lock()
	dl := u.dl
	u.mu.Unlock()
	if !dl.ready || dl.appPath == "" {
		return "", ErrNoVerifiedDownload
	}
	exe := u.exePathOverride
	if exe == "" {
		var err error
		exe, err = os.Executable()
		if err != nil {
			return "", err
		}
	}
	job, err := buildInstallJob(exe, dl.appPath, runtime.GOOS, timings)
	if err != nil {
		return "", err
	}
	jobDir := dl.stagingDir
	if jobDir == "" {
		base := u.cacheDir
		if base == "" {
			if d, derr := os.UserCacheDir(); derr == nil {
				base = d
			} else {
				base = os.TempDir()
			}
		}
		jobDir, err = os.MkdirTemp(base, "kite-updater-job-*")
		if err != nil {
			return "", err
		}
	}
	if err := os.MkdirAll(jobDir, 0o700); err != nil {
		return "", err
	}
	if err := os.Chmod(jobDir, 0o700); err != nil {
		return "", err
	}
	job.MarkerPath = filepath.Join(jobDir, "launch.marker")
	job.ResultPath = filepath.Join(jobDir, "result.json")
	job.PID = os.Getpid()
	if u.pidOverride > 0 {
		job.PID = u.pidOverride
	}
	job.Version = dl.release.Version
	_ = os.Remove(job.ResultPath)
	_ = os.Remove(job.MarkerPath)
	jobPath := filepath.Join(jobDir, "job.json")
	if err := writeAtomicFile0600(jobPath, mustJSON(job)); err != nil {
		return "", err
	}

	// Copy current executable outside the .app bundle so helper image inode is
	// independent of the bundle rename and includes update's init() hook.
	realExe, err := filepath.EvalSymlinks(exe)
	if err != nil {
		realExe = exe
	}
	helperCopy := filepath.Join(jobDir, "kite-updater-helper")
	if err := copyFileWithMode(realExe, helperCopy, 0o755); err != nil {
		return "", fmt.Errorf("update: copy updater helper binary: %w", err)
	}

	cmd := exec.Command(helperCopy, "__kite_updater_helper", "--job", jobPath)
	cmd.SysProcAttr = setsidSysProcAttr()
	cmd.Dir = jobDir
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("update: start updater helper: %w", err)
	}
	_ = cmd.Process.Release()
	return jobPath, nil
}

func mustJSON(v any) []byte {
	raw, _ := json.MarshalIndent(v, "", "  ")
	return raw
}

func copyFileWithMode(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	_, cpErr := io.Copy(out, in)
	cerr := out.Close()
	if cpErr != nil {
		return cpErr
	}
	if err := os.Chmod(dst, perm); err != nil {
		return err
	}
	return cerr
}

func writeAtomicFile0600(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func runHelperCLI(args []string) int {
	jobPath := ""
	for i := 0; i < len(args); i++ {
		if args[i] == "--job" && i+1 < len(args) {
			jobPath = args[i+1]
			i++
		}
	}
	if jobPath == "" || !filepath.IsAbs(jobPath) {
		fmt.Fprintln(os.Stderr, "updater helper: --job <absolute path> required")
		return 2
	}
	raw, err := os.ReadFile(jobPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "updater helper: read job: %v\n", err)
		return 2
	}
	var job installJob
	if err := json.Unmarshal(raw, &job); err != nil {
		fmt.Fprintf(os.Stderr, "updater helper: decode job: %v\n", err)
		return 2
	}
	if err := validateInstallJob(job, jobPath); err != nil {
		// Never write to job.ResultPath on early validation failure: an attacker
		// controlling job.json may have pointed ResultPath at an arbitrary file.
		fmt.Fprintf(os.Stderr, "updater helper: invalid job: %v\n", err)
		return 2
	}
	return executeInstallJob(job)
}

func validateInstallJob(job installJob, jobPath string) error {
	if jobPath == "" || !filepath.IsAbs(jobPath) || filepath.Clean(jobPath) != jobPath {
		return fmt.Errorf("job path must be clean and absolute")
	}
	st, err := os.Lstat(jobPath)
	if err != nil {
		return fmt.Errorf("lstat job file: %w", err)
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("job file must be a regular non-symlink file")
	}
	if !hasExactPerm(st, 0o600) {
		return fmt.Errorf("job file permissions must be 0600")
	}
	if !fileOwnedByCurrentUser(st) {
		return fmt.Errorf("job file must be owned by current user")
	}
	jobDir := filepath.Dir(jobPath)
	dst, err := os.Lstat(jobDir)
	if err != nil || !dst.IsDir() || dst.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("job directory must be a real non-symlink directory")
	}
	if !hasExactPerm(dst, 0o700) {
		return fmt.Errorf("job directory permissions must be 0700")
	}
	if !fileOwnedByCurrentUser(dst) {
		return fmt.Errorf("job directory must be owned by current user")
	}

	directChild := func(p string) bool {
		if p == "" || !filepath.IsAbs(p) || filepath.Clean(p) != p {
			return false
		}
		base := filepath.Base(p)
		return filepath.Dir(p) == jobDir && base != "." && base != ".." && base != string(filepath.Separator)
	}
	if !directChild(job.ResultPath) {
		return fmt.Errorf("result path must be a direct child of job directory")
	}
	if !directChild(job.MarkerPath) {
		return fmt.Errorf("marker path must be a direct child of job directory")
	}
	if job.ResultPath == jobPath || job.MarkerPath == jobPath {
		return fmt.Errorf("result/marker path must not overwrite job file")
	}
	if exe, err := os.Executable(); err == nil {
		if job.ResultPath == filepath.Clean(exe) || job.MarkerPath == filepath.Clean(exe) {
			return fmt.Errorf("result/marker path must not overwrite helper binary")
		}
	}

	if job.PID <= 1 {
		return fmt.Errorf("pid must be > 1")
	}
	if job.Token == "" || len(job.Token) > 64 {
		return fmt.Errorf("invalid token length")
	}
	for _, r := range job.Token {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return fmt.Errorf("token must be alphanumeric")
		}
	}

	for _, app := range []string{job.TargetApp, job.SourceApp} {
		if !filepath.IsAbs(app) || !strings.EqualFold(filepath.Ext(app), ".app") {
			return fmt.Errorf("bundle path %q must be absolute and end in .app", app)
		}
		ast, err := os.Lstat(app)
		if err != nil || !ast.IsDir() || ast.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("bundle %q must be a real non-symlink directory", app)
		}
		real, err := filepath.EvalSymlinks(app)
		if err != nil || real != filepath.Clean(app) {
			return fmt.Errorf("bundle path %q is not canonical", app)
		}
	}
	if job.BackupApp != filepath.Join(filepath.Dir(job.TargetApp), ".old-"+job.Token) {
		return fmt.Errorf("backup path must be .old-<token> sibling of target")
	}
	if ist, err := os.Lstat(filepath.Join(job.TargetApp, "Contents", "Info.plist")); err != nil || !ist.Mode().IsRegular() {
		return fmt.Errorf("target bundle must contain regular Contents/Info.plist")
	}

	if filepath.ToSlash(filepath.Clean(job.ExecRel)) != job.ExecRel || !strings.HasPrefix(job.ExecRel, "Contents/MacOS/") {
		return fmt.Errorf("exec_rel must be a clean path under Contents/MacOS/")
	}
	for _, seg := range strings.Split(job.ExecRel, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return fmt.Errorf("exec_rel contains invalid segment")
		}
	}
	macOSDir := filepath.Join(job.TargetApp, "Contents", "MacOS")
	joined := filepath.Join(job.TargetApp, filepath.FromSlash(job.ExecRel))
	if rel, err := filepath.Rel(macOSDir, joined); err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("exec_rel escapes Contents/MacOS")
	}
	return nil
}

func bundleIDFromApp(appPath string) string {
	raw, err := os.ReadFile(filepath.Join(appPath, "Contents", "Info.plist"))
	if err != nil {
		return ""
	}
	re := regexp.MustCompile(`<key>\s*CFBundleIdentifier\s*</key>\s*<string>([^<]+)</string>`)
	m := re.FindSubmatch(raw)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(string(m[1]))
}

func verifyInstallLocalBundle(ctx context.Context, targetApp, localStage string, runner commandRunner, gatekeeperMode int) error {
	if runner == nil {
		runner = defaultCommandRunner()
	}
	targetIdentity, err := readCodeIdentityFromRunner(ctx, runner, targetApp)
	if err != nil {
		return err
	}
	targetBID := bundleIDFromApp(targetApp)
	stageBID := bundleIDFromApp(localStage)
	if targetBID == "" || stageBID == "" || targetBID != stageBID {
		return fmt.Errorf("bundle identifier mismatch: target=%q staged=%q", targetBID, stageBID)
	}
	mode := gatekeeperMode
	if targetIdentity.adHoc {
		mode = gatekeeperCodesignOnly
	}
	v := &macVerifier{runner: runner, gatekeeperMode: mode}
	return v.VerifyBundle(ctx, localStage, targetIdentity)
}

func executeInstallJob(job installJob) int {
	writeResult := func(status, reason string) {
		_ = writeAtomicFile0600(job.ResultPath, mustJSON(installResult{Status: status, Reason: reason, Version: job.Version}))
	}
	fail := func(status, reason string, code int) int {
		writeResult(status, reason)
		fmt.Fprintf(os.Stderr, "updater helper: %s: %s\n", status, reason)
		return code
	}

	if job.TargetApp == "" || job.SourceApp == "" || job.BackupApp == "" || job.ResultPath == "" || job.Token == "" {
		return 2
	}
	// Ensure backup path lives in exact same directory as target (.old-<token> sibling)
	// and target is not a symlink so renames never cross volume or touch link targets.
	cleanDir := filepath.Clean(filepath.Dir(job.TargetApp))
	if filepath.Clean(filepath.Dir(job.BackupApp)) != cleanDir || filepath.Base(job.BackupApp) == "" {
		return fail("aborted_invalid_job", "backup path must be a sibling of target .app", 2)
	}
	realTarget, err := filepath.EvalSymlinks(job.TargetApp)
	if err != nil || filepath.Clean(realTarget) != filepath.Clean(job.TargetApp) {
		return fail("aborted_invalid_job", "target path is not a canonical existing .app directory", 2)
	}

	// 1. Wait for original PID to exit before touching any bundle.
	waitMS := job.WaitExitMS
	if waitMS <= 0 {
		waitMS = 60000
	}
	deadline := time.Now().Add(time.Duration(waitMS) * time.Millisecond)
	for pidAlive(job.PID) {
		if time.Now().After(deadline) {
			return fail("aborted_timeout", fmt.Sprintf("parent pid %d did not exit within %dms", job.PID, waitMS), 2)
		}
		time.Sleep(50 * time.Millisecond)
	}

	// 2. Copy staged bundle to a local staging directory on target's volume so
	// subsequent os.Rename is guaranteed same-filesystem atomic.
	targetDir := filepath.Dir(job.TargetApp)
	localStage := filepath.Join(targetDir, ".kite-new-"+job.Token+".app")
	_ = os.RemoveAll(localStage)
	copiedLocal := false
	defer func() {
		if copiedLocal {
			_ = os.RemoveAll(localStage)
		}
	}()
	if err := copyTreeNoFollow(job.SourceApp, localStage); err != nil {
		return fail("aborted_stage_copy", err.Error(), 3)
	}
	copiedLocal = true
	if err := os.Chmod(localStage, 0o700); err != nil {
		return fail("aborted_stage_copy", err.Error(), 3)
	}
	newExecRel := stagedExecRel(localStage, job.ExecRel)
	newExeLocal := filepath.Join(localStage, filepath.FromSlash(newExecRel))
	if st, err := os.Stat(newExeLocal); err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0o111 == 0 {
		return fail("aborted_stage_copy", "staged bundle lacks expected executable "+newExecRel, 3)
	}
	if _, err := os.Lstat(job.BackupApp); err == nil {
		return fail("aborted_backup_exists", "backup path already exists: "+job.BackupApp, 3)
	}

	// Re-verify the exact copied bundle on the target volume right before swap.
	if runtime.GOOS == "darwin" {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		vErr := verifyInstallLocalBundle(ctx, job.TargetApp, localStage, defaultCommandRunner(), gatekeeperStaplerOrSPCTL)
		cancel()
		if vErr != nil {
			return fail("aborted_verify", vErr.Error(), 4)
		}
	}

	// 3. Atomic swap: old target -> backup, localStage -> target.
	if err := os.Rename(job.TargetApp, job.BackupApp); err != nil {
		return fail("failed_rename_backup", err.Error(), 3)
	}
	if err := os.Rename(localStage, job.TargetApp); err != nil {
		rbErr := os.Rename(job.BackupApp, job.TargetApp)
		if rbErr != nil {
			return fail("rollback_failed", fmt.Sprintf("swap failed (%v) and restoring backup failed (%v); backup at %s", err, rbErr, job.BackupApp), 5)
		}
		_ = os.RemoveAll(localStage)
		copiedLocal = false
		launchDetachedOld(filepath.Join(job.TargetApp, filepath.FromSlash(job.ExecRel)))
		return fail("rolled_back", "rename of staged bundle failed, old bundle restored: "+err.Error(), 0)
	}
	copiedLocal = false

	// 4. Launch new version and confirm liveness marker + grace survival.
	graceMS := job.GraceMS
	if graceMS <= 0 {
		graceMS = 5000
	}
	_ = os.Remove(job.MarkerPath)
	_, exited, done, proc, startErr := startNewChild(job, newExecRel)
	if startErr != nil {
		return rollbackFailedStart(job, done, exited, proc, "start new failed: "+startErr.Error(), writeResult)
	}

	markerSeen := false
	var earlyExitErr error
	childAlreadyExited := false
	graceDeadline := time.Now().Add(time.Duration(graceMS) * time.Millisecond)
	for time.Now().Before(graceDeadline) {
		select {
		case err := <-done:
			childAlreadyExited = true
			earlyExitErr = err
		default:
		}
		if childAlreadyExited {
			break
		}
		if b, err := os.ReadFile(job.MarkerPath); err == nil && strings.TrimSpace(string(b)) == job.Token {
			markerSeen = true
		}
		time.Sleep(40 * time.Millisecond)
	}
	if !childAlreadyExited {
		select {
		case err := <-done:
			childAlreadyExited = true
			earlyExitErr = err
		default:
		}
	}

	if childAlreadyExited || !markerSeen {
		reason := "startup confirmation timeout or missing launch token marker"
		if childAlreadyExited {
			reason = fmt.Sprintf("new version exited before grace period: %v", earlyExitErr)
		}
		return rollbackFromSwap(job, proc, done, childAlreadyExited, reason, writeResult)
	}

	// Confirmed healthy: remove backup only now, then clean marker and report ok.
	if err := os.RemoveAll(job.BackupApp); err != nil {
		return fail("failed_cleanup_backup", "new version running, backup cleanup error: "+err.Error(), 4)
	}
	_ = os.Remove(job.MarkerPath)
	_ = proc // child continues running; helper exits cleanly.
	writeResult("ok", "")
	return 0
}

func startNewChild(job installJob, execRel string) (string, bool, <-chan error, *os.Process, error) {
	exePath := filepath.Join(job.TargetApp, filepath.FromSlash(execRel))
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return "", false, nil, nil, err
	}
	defer devNull.Close()
	cmd := exec.Command(exePath)
	cmd.Dir = job.TargetApp
	cmd.Stdin = devNull
	cmd.Stdout = devNull
	cmd.Stderr = devNull
	cmd.SysProcAttr = setsidSysProcAttr()
	cmd.Env = childEnvWithMarker(job.MarkerPath, job.Token)
	if err := cmd.Start(); err != nil {
		return "", false, nil, nil, err
	}
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
		close(done)
	}()
	return exePath, false, done, cmd.Process, nil
}

func launchDetachedOld(exePath string) {
	if _, err := os.Stat(exePath); err != nil {
		return
	}
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return
	}
	defer devNull.Close()
	cmd := exec.Command(exePath)
	cmd.Dir = filepath.Dir(exePath)
	cmd.Stdin = devNull
	cmd.Stdout = devNull
	cmd.Stderr = devNull
	cmd.SysProcAttr = setsidSysProcAttr()
	cmd.Env = os.Environ()
	if err := cmd.Start(); err == nil {
		_ = cmd.Process.Release()
	}
}

func rollbackFailedStart(job installJob, done <-chan error, exited bool, proc *os.Process, reason string, writeResult func(string, string)) int {
	return rollbackFromSwap(job, proc, done, exited, reason, writeResult)
}

func rollbackFromSwap(job installJob, proc *os.Process, done <-chan error, alreadyExited bool, reason string, writeResult func(string, string)) int {
	// 1. Stop misbehaving new process if still running.
	if proc != nil && !alreadyExited {
		_ = proc.Kill()
		if done != nil {
			select {
			case <-done:
			case <-time.After(3 * time.Second):
			}
		}
	}
	// 2. Move failed target aside, restore backup via rename (never delete backup first).
	quarantine := filepath.Join(filepath.Dir(job.TargetApp), ".failed-"+job.Token+".app")
	_ = os.RemoveAll(quarantine)
	if err := os.Rename(job.TargetApp, quarantine); err != nil {
		writeResult("rollback_failed", "move failed new bundle aside failed: "+err.Error()+"; old backup intact at "+job.BackupApp)
		return 5
	}
	if err := os.Rename(job.BackupApp, job.TargetApp); err != nil {
		_ = os.Rename(quarantine, job.TargetApp)
		writeResult("rollback_failed", "restore backup rename failed: "+err.Error())
		return 5
	}
	_ = os.RemoveAll(quarantine)
	_ = os.Remove(job.MarkerPath)
	// 3. Relaunch old version from restored bundle.
	launchDetachedOld(filepath.Join(job.TargetApp, filepath.FromSlash(job.ExecRel)))
	writeResult("rolled_back", reason)
	return 0
}

func childEnvWithMarker(markerPath, token string) []string {
	var env []string
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "KITE_UPDATER_MARKER_FILE=") || strings.HasPrefix(e, "KITE_UPDATER_LAUNCH_TOKEN=") {
			continue
		}
		env = append(env, e)
	}
	return append(env, "KITE_UPDATER_MARKER_FILE="+markerPath, "KITE_UPDATER_LAUNCH_TOKEN="+token)
}

var cfBundleExecRE = regexp.MustCompile(`<key>\s*CFBundleExecutable\s*</key>\s*<string>([^<]+)</string>`)

func stagedExecRel(bundleDir, fallback string) string {
	raw, err := os.ReadFile(filepath.Join(bundleDir, "Contents", "Info.plist"))
	if err != nil {
		return fallback
	}
	m := cfBundleExecRE.FindSubmatch(raw)
	if len(m) < 2 {
		return fallback
	}
	name := strings.TrimSpace(string(m[1]))
	if name == "" || filepath.Base(name) != name || strings.ContainsAny(name, "/\\\x00") {
		return fallback
	}
	return "Contents/MacOS/" + name
}
