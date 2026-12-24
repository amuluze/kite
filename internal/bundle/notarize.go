package bundle

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const defaultNotarizeTimeout = 30 * time.Minute

// NotarizeOptions configures `xcrun notarytool` submission, bounded wait,
// stapling and Gatekeeper assessment for an existing .app or .dmg.
// Plaintext passwords are intentionally not supported on argv: use a
// keychain profile or App Store Connect API key file.
type NotarizeOptions struct {
	Dir             string        // base directory for relative paths; default "."
	Target          string        // existing .app bundle or .dmg file (relative to Dir)
	KeychainProfile string        // notarytool --keychain-profile (mutually exclusive with API key)
	KeyPath         string        // App Store Connect API .p8 key file (needs KeyID and Issuer)
	KeyID           string        // API Key ID
	Issuer          string        // API Issuer ID (UUID)
	Timeout         time.Duration // bounded `notarytool wait` duration; default 30m (whole seconds, >=1s)
}

// NotarizeResult reports the submission ID and final notary status. When a step
// after submission fails, SubmissionID is still returned so callers can resume
// querying without uploading a duplicate archive.
type NotarizeResult struct {
	SubmissionID string
	Status       string
	Target       string
}

type notarizeConfig struct {
	dir     string
	target  string
	isApp   bool
	profile string
	keyPath string
	keyID   string
	issuer  string
	timeout time.Duration
}

func normalizeNotarizeOptions(opts NotarizeOptions) (notarizeConfig, error) {
	dir := strings.TrimSpace(opts.Dir)
	if dir == "" {
		dir = "."
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return notarizeConfig{}, err
	}

	profile := strings.TrimSpace(opts.KeychainProfile)
	keyPath := strings.TrimSpace(opts.KeyPath)
	keyID := strings.TrimSpace(opts.KeyID)
	issuer := strings.TrimSpace(opts.Issuer)
	for label, v := range map[string]string{"keychain-profile": profile, "key": keyPath, "key-id": keyID, "issuer": issuer} {
		if strings.ContainsAny(v, "\x00\n\r") {
			return notarizeConfig{}, fmt.Errorf("%s must not contain NUL or newline characters", label)
		}
	}
	if profile != "" && strings.HasPrefix(profile, "-") {
		return notarizeConfig{}, errors.New("keychain-profile name must not start with '-'")
	}

	profileMode := profile != ""
	setCount := 0
	for _, v := range []string{keyPath, keyID, issuer} {
		if v != "" {
			setCount++
		}
	}
	if profileMode && setCount > 0 {
		return notarizeConfig{}, errors.New("keychain-profile is mutually exclusive with key/key-id/issuer")
	}
	if !profileMode && setCount == 0 {
		return notarizeConfig{}, errors.New("notarize credentials required: provide either keychain-profile or key, key-id and issuer (plaintext --password is intentionally unsupported)")
	}
	if !profileMode && setCount != 3 {
		return notarizeConfig{}, errors.New("API key authentication requires key, key-id and issuer together (all three must be set)")
	}
	if setCount == 3 {
		p := keyPath
		if !filepath.IsAbs(p) {
			p = filepath.Join(absDir, p)
		}
		p = filepath.Clean(p)
		st, err := os.Stat(p)
		if err != nil {
			return notarizeConfig{}, fmt.Errorf("API key file: %w", err)
		}
		if !st.Mode().IsRegular() {
			return notarizeConfig{}, fmt.Errorf("API key path %q is not a regular file", p)
		}
		keyPath = p
	}

	timeout := opts.Timeout
	if timeout == 0 {
		timeout = defaultNotarizeTimeout
	}
	if timeout < time.Second || timeout%time.Second != 0 {
		return notarizeConfig{}, fmt.Errorf("notarize timeout %v must be a positive whole number of seconds (e.g. 30m, 1h, 90s)", timeout)
	}

	rawTarget := strings.TrimSpace(opts.Target)
	if rawTarget == "" {
		return notarizeConfig{}, errors.New("notarize target (.app or .dmg) is required")
	}
	target := rawTarget
	if !filepath.IsAbs(target) {
		target = filepath.Join(absDir, target)
	}
	target = filepath.Clean(target)
	lowerBase := strings.ToLower(filepath.Base(target))
	isApp := strings.HasSuffix(lowerBase, ".app") && len(lowerBase) > 4
	isDMG := strings.HasSuffix(lowerBase, ".dmg") && len(lowerBase) > 4
	if !isApp && !isDMG {
		return notarizeConfig{}, fmt.Errorf("notarize target %q must be an .app bundle or .dmg file", target)
	}

	return notarizeConfig{
		dir: absDir, target: target, isApp: isApp,
		profile: profile, keyPath: keyPath, keyID: keyID, issuer: issuer, timeout: timeout,
	}, nil
}

func formatNotaryTimeout(d time.Duration) string {
	if d%time.Hour == 0 {
		return strconv.FormatInt(int64(d/time.Hour), 10) + "h"
	}
	if d%time.Minute == 0 {
		return strconv.FormatInt(int64(d/time.Minute), 10) + "m"
	}
	return strconv.FormatInt(int64(d/time.Second), 10) + "s"
}

func (c notarizeConfig) credentialArgs() []string {
	if c.profile != "" {
		return []string{"--keychain-profile", c.profile}
	}
	return []string{"--key", c.keyPath, "--key-id", c.keyID, "--issuer", c.issuer}
}

func runNotaryToolJSON(ctx context.Context, xcrun, dir string, args []string, out any) ([]byte, error) {
	cmd := exec.CommandContext(ctx, xcrun, args...)
	cmd.Dir = dir
	combined, err := cmd.CombinedOutput()
	if err != nil {
		return combined, err
	}
	if out != nil {
		if jerr := json.Unmarshal(combined, out); jerr != nil {
			return combined, fmt.Errorf("parse notarytool JSON output: %w (output: %s)", jerr, shortOutputSnippet(combined))
		}
	}
	return combined, nil
}

func shortOutputSnippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	const max = 1200
	if len(s) > max {
		return s[:max] + "...(truncated)"
	}
	return s
}

func lookupSpctl() (string, error) {
	if p, err := exec.LookPath("spctl"); err == nil {
		return p, nil
	}
	const fallback = "/usr/sbin/spctl"
	if st, err := os.Stat(fallback); err == nil && st.Mode().IsRegular() {
		return fallback, nil
	}
	return "", errors.New("spctl not found in PATH or /usr/sbin/spctl")
}

// Notarize submits an .app (zipped with ditto) or .dmg to Apple notarytool with
// bounded waiting, staples the ticket onto the original target and runs spctl
// assessment. It never invokes stapler or spctl unless notary status is Accepted.
func Notarize(ctx context.Context, opts NotarizeOptions) (NotarizeResult, error) {
	c, err := normalizeNotarizeOptions(opts)
	if err != nil {
		return NotarizeResult{}, err
	}

	// Target preflight before any external tool runs.
	st, err := os.Lstat(c.target)
	if err != nil {
		return NotarizeResult{}, fmt.Errorf("notarize target: %w", err)
	}
	if st.Mode()&os.ModeSymlink != 0 {
		return NotarizeResult{}, fmt.Errorf("refusing symlink notarize target %q", c.target)
	}
	if c.isApp {
		if !st.IsDir() {
			return NotarizeResult{}, fmt.Errorf("notarize target %q is not a directory (.app bundle)", c.target)
		}
		if exists, err := preflightOutput(c.target); err != nil || !exists {
			return NotarizeResult{}, fmt.Errorf("notarize target %q is not a valid bundle: %v", c.target, err)
		}
	} else if !st.Mode().IsRegular() {
		return NotarizeResult{}, fmt.Errorf("notarize target %q is not a regular .dmg file", c.target)
	}

	if runtime.GOOS != "darwin" {
		return NotarizeResult{}, errors.New("notarization can only run on macOS (requires xcrun notarytool/stapler)")
	}

	xcrun, err := exec.LookPath("xcrun")
	if err != nil {
		return NotarizeResult{}, errors.New("xcrun not found in PATH")
	}
	creds := c.credentialArgs()

	// Archive selection: DMG is submitted directly; .app is zipped with ditto
	// (notarytool requires archives for bundles) but stapled on the bundle itself.
	archive := c.target
	if c.isApp {
		ditto, err := exec.LookPath("ditto")
		if err != nil {
			return NotarizeResult{}, errors.New("ditto not found in PATH (required to zip .app for notarization)")
		}
		tmpDir, err := os.MkdirTemp("", "kite-notarize-*")
		if err != nil {
			return NotarizeResult{}, fmt.Errorf("create notarize archive staging: %w", err)
		}
		defer os.RemoveAll(tmpDir)
		zipPath := filepath.Join(tmpDir, filepath.Base(c.target)+".zip")
		dittoCmd := exec.CommandContext(ctx, ditto, "-c", "-k", "--keepParent", c.target, zipPath)
		dittoCmd.Dir = c.dir
		if out, err := dittoCmd.CombinedOutput(); err != nil {
			return NotarizeResult{}, fmt.Errorf("ditto zip failed: %w\n%s", err, shortOutputSnippet(out))
		}
		if zst, zerr := os.Stat(zipPath); zerr != nil || !zst.Mode().IsRegular() || zst.Size() == 0 {
			return NotarizeResult{}, fmt.Errorf("ditto did not produce a non-empty zip archive at %s (err=%v)", zipPath, zerr)
		}
		archive = zipPath
	}

	// 1. Submit without --wait and parse submission id from JSON output.
	submitArgs := append([]string{"notarytool", "submit", archive}, creds...)
	submitArgs = append(submitArgs, "--output-format", "json", "--no-progress")
	var submitOut struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	out, submitErr := runNotaryToolJSON(ctx, xcrun, c.dir, submitArgs, &submitOut)
	if submitErr != nil {
		return NotarizeResult{}, fmt.Errorf("notarytool submit failed: %w\n%s", submitErr, shortOutputSnippet(out))
	}
	subID := strings.TrimSpace(submitOut.ID)
	if subID == "" || strings.HasPrefix(subID, "-") {
		return NotarizeResult{}, fmt.Errorf("notarytool submit output missing valid submission id: %s", shortOutputSnippet(out))
	}

	res := NotarizeResult{SubmissionID: subID, Target: c.target}

	// 2. Bounded wait via notarytool wait --timeout; on timeout/error, still
	// query `info` once to catch a completion that landed at the boundary.
	waitArgs := append([]string{"notarytool", "wait", subID}, creds...)
	waitArgs = append(waitArgs, "--timeout", formatNotaryTimeout(c.timeout))
	waitCtx, cancelWait := context.WithTimeout(ctx, c.timeout+2*time.Minute)
	waitOut, waitErr := runNotaryToolJSON(waitCtx, xcrun, c.dir, waitArgs, nil)
	cancelWait()

	// 3. Query authoritative status via notarytool info --output-format json.
	infoArgs := append([]string{"notarytool", "info", subID}, creds...)
	infoArgs = append(infoArgs, "--output-format", "json", "--no-progress")
	var infoOut struct {
		Status string `json:"status"`
	}
	_, infoErr := runNotaryToolJSON(ctx, xcrun, c.dir, infoArgs, &infoOut)
	res.Status = infoOut.Status
	accepted := infoErr == nil && strings.EqualFold(strings.TrimSpace(infoOut.Status), "Accepted")
	if !accepted {
		detail := fmt.Sprintf("status is %q", infoOut.Status)
		if infoErr != nil {
			detail = fmt.Sprintf("notarytool info error: %v", infoErr)
		}
		if waitErr != nil {
			return res, fmt.Errorf("notarization not confirmed for submission %s (%s; wait failed: %v: %s). Re-query with `xcrun notarytool info %s` or `notarytool wait %s` using your credentials instead of re-uploading.", subID, detail, waitErr, shortOutputSnippet(waitOut), subID, subID)
		}
		return res, fmt.Errorf("notarization submission %s was not Accepted: %s (no stapling performed)", subID, detail)
	}

	// 4. Staple ticket and validate.
	for _, verb := range []string{"staple", "validate"} {
		stapleCmd := exec.CommandContext(ctx, xcrun, "stapler", verb, c.target)
		stapleCmd.Dir = c.dir
		if out, err := stapleCmd.CombinedOutput(); err != nil {
			return res, fmt.Errorf("stapler %s failed for %s (submission %s): %w\n%s", verb, c.target, subID, err, shortOutputSnippet(out))
		}
	}

	// 5. Gatekeeper assessment.
	spctl, err := lookupSpctl()
	if err != nil {
		return res, err
	}
	var spArgs []string
	if c.isApp {
		spArgs = []string{"-a", "-t", "exec", "-vv", c.target}
	} else {
		spArgs = []string{"-a", "-t", "open", "--context", "context:primary-signature", "-vv", c.target}
	}
	spCmd := exec.CommandContext(ctx, spctl, spArgs...)
	spCmd.Dir = c.dir
	if out, err := spCmd.CombinedOutput(); err != nil {
		return res, fmt.Errorf("spctl Gatekeeper assessment failed for %s (submission %s): %w\n%s", c.target, subID, err, shortOutputSnippet(out))
	}
	return res, nil
}
