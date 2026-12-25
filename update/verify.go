package update

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// currentCodeIdentity holds parsed TeamIdentifier and ad-hoc status of a bundle.
type currentCodeIdentity struct {
	teamID string
	adHoc  bool
}

type commandRunner func(ctx context.Context, name string, args ...string) ([]byte, error)

func defaultCommandRunner() commandRunner {
	return func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, name, args...).CombinedOutput()
	}
}

type artifactVerifier interface {
	VerifyBundle(ctx context.Context, appPath string, cur currentCodeIdentity) error
}

const (
	gatekeeperStaplerOrSPCTL = 0
	gatekeeperCodesignOnly   = 1 // ad-hoc codesign-only policy (no Apple ticket/Gatekeeper)
)

// macVerifier checks code signature integrity, TeamIdentifier equality with
// the running app and Gatekeeper ticket/assessment policy.
type macVerifier struct {
	runner         commandRunner
	gatekeeperMode int
}

func (u *Updater) resolveCurrentIdentity(ctx context.Context) (currentCodeIdentity, error) {
	if u.currentIdentity != nil {
		return u.currentIdentity()
	}
	runner := u.execRunner()
	exe, err := os.Executable()
	if err != nil {
		return currentCodeIdentity{}, err
	}
	realExe, err := resolveSymlinks(exe)
	if err != nil {
		realExe = exe
	}
	appPath := enclosingAppBundle(realExe)
	if appPath == "" {
		return currentCodeIdentity{}, fmt.Errorf("%w: current process is not running from a .app bundle", ErrNotAppBundle)
	}
	return readCodeIdentityFromRunner(ctx, runner, appPath)
}

func readCodeIdentityFromRunner(ctx context.Context, runner commandRunner, appPath string) (currentCodeIdentity, error) {
	out, err := runner(ctx, "codesign", "-d", "--verbose=4", appPath)
	text := string(out)
	if err != nil {
		return currentCodeIdentity{}, fmt.Errorf("%w: codesign -d failed on %s: %s", ErrVerificationFailed, appPath, strings.TrimSpace(text))
	}
	id := currentCodeIdentity{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "TeamIdentifier=") {
			t := strings.TrimPrefix(line, "TeamIdentifier=")
			if t != "" && t != "not set" {
				id.teamID = t
			}
		}
		if line == "Signature=adhoc" {
			id.adHoc = true
		}
	}
	if id.teamID == "" {
		// Unsigned or ad-hoc without TeamIdentifier; mark adHoc only when codesign
		// explicitly reported Signature=adhoc.
		if !id.adHoc {
			return currentCodeIdentity{}, fmt.Errorf("%w: bundle %s has no TeamIdentifier and is not adhoc signed", ErrVerificationFailed, appPath)
		}
	}
	return id, nil
}

func (m *macVerifier) VerifyBundle(ctx context.Context, appPath string, cur currentCodeIdentity) error {
	runner := m.runner
	if runner == nil {
		runner = defaultCommandRunner()
	}
	// 1. Deep strict code signature verification.
	if out, err := runner(ctx, "codesign", "--verify", "--deep", "--strict", appPath); err != nil {
		return fmt.Errorf("%w: codesign --verify --deep --strict failed on %s: %s", ErrVerificationFailed, appPath, strings.TrimSpace(string(out)))
	}
	// 2. Team ID / signature identity must match current running process exactly.
	id, err := readCodeIdentityFromRunner(ctx, runner, appPath)
	if err != nil {
		return err
	}
	if cur.teamID != "" {
		if id.teamID != cur.teamID || id.adHoc {
			return fmt.Errorf("%w: candidate TeamIdentifier=%q adHoc=%v, current TeamIdentifier=%q", ErrTeamIDMismatch, id.teamID, id.adHoc, cur.teamID)
		}
	} else if cur.adHoc {
		// Ad-hoc local builds can only update from ad-hoc signed packages signed
		// (codesign --verify above already proved signature valid); never allow
		// a differently-anchored Team ID or unsigned bundle to bypass.
		if !id.adHoc {
			return fmt.Errorf("%w: ad-hoc current process cannot update from TeamIdentifier=%q package", ErrTeamIDMismatch, id.teamID)
		}
	} else {
		return errors.New("update: current code identity is neither TeamID nor ad-hoc")
	}
	// 3. Offline stapled ticket or spctl assessment. Ad-hoc signed bundles
	// cannot carry Apple notarization tickets or pass Gatekeeper assessment.
	// Once an ad-hoc current process is updating from an ad-hoc candidate
	// (already enforced above), deep strict codesign verification plus identity
	// match is the complete policy, matching verifyInstallLocalBundle on the
	// helper side.
	if m.gatekeeperMode == gatekeeperCodesignOnly || (cur.adHoc && id.adHoc) {
		return nil
	}
	outStapler, errStapler := runner(ctx, "xcrun", "stapler", "validate", appPath)
	if errStapler == nil {
		return nil
	}
	outSPCTL, errSPCTL := runner(ctx, "spctl", "-a", "-t", "exec", appPath)
	if errSPCTL == nil {
		return nil
	}
	return fmt.Errorf("%w: neither stapler validate (%s) nor spctl assessment (%s) passed for %s", ErrVerificationFailed, strings.TrimSpace(string(outStapler)), strings.TrimSpace(string(outSPCTL)), appPath)
}
