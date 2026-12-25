package update

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestMacVerifierAdHocPolicySkipsStaplerAndSPCTL(t *testing.T) {
	ctx := context.Background()
	calls := []string{}
	runner := func(_ context.Context, name string, args ...string) ([]byte, error) {
		calls = append(calls, name+" "+strings.Join(args, " "))
		switch name {
		case "codesign":
			if len(args) >= 2 && args[0] == "-d" {
				return []byte("Identifier=com.example.demo\nSignature=adhoc\nTeamIdentifier=not set\n"), nil
			}
			return nil, nil
		case "xcrun", "spctl":
			return []byte("unexpected gatekeeper call"), errors.New("must not run for ad-hoc")
		}
		return nil, nil
	}
	v := &macVerifier{runner: runner, gatekeeperMode: gatekeeperStaplerOrSPCTL}
	if err := v.VerifyBundle(ctx, "/tmp/Demo.app", currentCodeIdentity{adHoc: true}); err != nil {
		t.Fatalf("ad-hoc to ad-hoc VerifyBundle failed: %v", err)
	}
	joined := strings.Join(calls, "\n")
	if !strings.Contains(joined, "codesign --verify --deep --strict") {
		t.Fatalf("missing deep strict codesign verification, calls=%v", calls)
	}
	if strings.Contains(joined, "stapler") || strings.Contains(joined, "spctl") {
		t.Fatalf("ad-hoc verification must not call stapler/spctl, calls=%v", calls)
	}
}

func TestMacVerifierAdHocPolicyStillRejectsTeamIDCandidateAndTeamIDKeepsGatekeeper(t *testing.T) {
	ctx := context.Background()
	// 1) ad-hoc current cannot accept a TeamIdentifier candidate through ad-hoc shortcut.
	calls := []string{}
	runnerMismatch := func(_ context.Context, name string, args ...string) ([]byte, error) {
		calls = append(calls, name)
		if name == "codesign" && len(args) >= 2 && args[0] == "-d" {
			return []byte("Signature=Developer ID Application: Example (TEAM123)\nTeamIdentifier=TEAM123\n"), nil
		}
		return nil, nil
	}
	v := &macVerifier{runner: runnerMismatch, gatekeeperMode: gatekeeperStaplerOrSPCTL}
	err := v.VerifyBundle(ctx, "/tmp/Signed.app", currentCodeIdentity{adHoc: true})
	if !errors.Is(err, ErrTeamIDMismatch) {
		t.Fatalf("expected ErrTeamIDMismatch for TeamID candidate on ad-hoc current, got %v", err)
	}
	for _, c := range calls {
		if c == "xcrun" || c == "spctl" {
			t.Fatalf("mismatched candidate must fail before gatekeeper tools: %v", calls)
		}
	}

	// 2) TeamID current still requires stapler or spctl to pass.
	teamRunner := func(_ context.Context, name string, args ...string) ([]byte, error) {
		if name == "codesign" && len(args) >= 2 && args[0] == "-d" {
			return []byte("Signature=Developer ID Application: Example (TEAM123)\nTeamIdentifier=TEAM123\n"), nil
		}
		return []byte("rejected"), errors.New("rejected")
	}
	vt := &macVerifier{runner: teamRunner, gatekeeperMode: gatekeeperStaplerOrSPCTL}
	if err := vt.VerifyBundle(ctx, "/tmp/Signed.app", currentCodeIdentity{teamID: "TEAM123"}); !errors.Is(err, ErrVerificationFailed) {
		t.Fatalf("TeamID verification must still require stapler/spctl when both fail, got %v", err)
	}
}
