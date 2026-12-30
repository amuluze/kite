package bundle

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/amuluze/kite/update"
)

func readReleaseWorkflow(t *testing.T) (string, string) {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return root, string(b)
}

func extractWorkflowRunBlock(t *testing.T, yamlText, stepName string) string {
	t.Helper()
	lines := strings.Split(yamlText, "\n")
	want := "- name: " + stepName
	for i, line := range lines {
		if strings.TrimSpace(line) != want {
			continue
		}
		for j := i + 1; j < len(lines); j++ {
			trim := strings.TrimSpace(lines[j])
			if strings.HasPrefix(trim, "- name:") || (len(line)-len(strings.TrimLeft(line, " ")) > len(lines[j])-len(strings.TrimLeft(lines[j], " ")) && trim != "") {
				break
			}
			if trim == "run: |" {
				runIndent := len(lines[j]) - len(strings.TrimLeft(lines[j], " "))
				var body []string
				var contentIndent int
				for k := j + 1; k < len(lines); k++ {
					l := lines[k]
					if strings.TrimSpace(l) == "" {
						body = append(body, "")
						continue
					}
					ind := len(l) - len(strings.TrimLeft(l, " "))
					if ind <= runIndent {
						break
					}
					if contentIndent == 0 {
						contentIndent = ind
					}
					prefix := contentIndent
					if ind < prefix {
						prefix = ind
					}
					body = append(body, l[prefix:])
				}
				return strings.Join(body, "\n")
			}
		}
	}
	t.Fatalf("run: | block for step %q not found in release.yml", stepName)
	return ""
}

func writeFakeBinTool(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseDryRunStepScriptParameterized(t *testing.T) {
	_, yamlText := readReleaseWorkflow(t)
	script := extractWorkflowRunBlock(t, yamlText, "Build unsigned universal2 dry-run app and DMG")
	workDir := t.TempDir()
	fakeBin := filepath.Join(workDir, "bin")
	os.MkdirAll(fakeBin, 0o755)
	traceFile := filepath.Join(workDir, "dryrun.trace")

	goScript := `#!/bin/sh
printf 'go:' >> "$KITE_DRY_TRACE"
for a in "$@"; do printf ' <%s>' "$a" >> "$KITE_DRY_TRACE"; done
printf '\n' >> "$KITE_DRY_TRACE"
out=""
prev=""
for a in "$@"; do
  if [ "$prev" = "-o" ]; then out="$a"; fi
  prev="$a"
done
if [ "$1" = "run" ] && [ "$2" = "./cmd/kite" ] && [ "$3" = "build" ]; then
  mkdir -p "$out/Contents/MacOS"
  printf 'dummy-exe\n' > "$out/Contents/MacOS/Custom-DryRun"
  chmod 755 "$out/Contents/MacOS/Custom-DryRun"
  printf '<plist/>\n' > "$out/Contents/Info.plist"
  exit 0
fi
if [ "$1" = "run" ] && [ "$2" = "./cmd/kite" ] && [ "$3" = "dmg" ]; then
  printf 'dummy-dmg\n' > "$out"
  exit 0
fi
exit 1
`
	lipoScript := `#!/bin/sh
printf 'lipo:' >> "$KITE_DRY_TRACE"
for a in "$@"; do printf ' <%s>' "$a" >> "$KITE_DRY_TRACE"; done
printf '\n' >> "$KITE_DRY_TRACE"
exit 0
`
	writeFakeBinTool(t, fakeBin, "go", goScript)
	writeFakeBinTool(t, fakeBin, "lipo", lipoScript)
	writeFakeBinTool(t, fakeBin, "codesign", "#!/bin/sh\nexit 0\n")
	writeFakeBinTool(t, fakeBin, "hdiutil", "#!/bin/sh\nexit 0\n")

	summaryFile := filepath.Join(workDir, "summary.md")
	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = workDir
	cmd.Env = []string{
		"PATH=" + fakeBin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + workDir,
		"APP_PACKAGE=./cmd/customapp",
		"APP_NAME=Custom Counter",
		"APP_SLUG=CustomDryRun",
		"APP_BUNDLE_ID=com.example.customdry",
		"GITHUB_REF=refs/tags/v1.2.3-rc.1",
		"GITHUB_STEP_SUMMARY=" + summaryFile,
		"KITE_DRY_TRACE=" + traceFile,
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("dry-run script failed: %v\n%s", err, out)
	}
	traceB, _ := os.ReadFile(traceFile)
	trace := string(traceB)
	if !strings.Contains(trace, "<-version> <1.2.3>") || !strings.Contains(trace, "<dist/dry-run/CustomDryRun.app>") || !strings.Contains(trace, "<dist/dry-run/CustomDryRun-unsigned-universal2.dmg>") {
		t.Fatalf("dry-run script must derive short version and APP_SLUG paths from env/tag:\n%s", trace)
	}
	if strings.Count(trace, "Contents/MacOS/Custom-DryRun") < 2 || !strings.Contains(trace, "lipo: <dist/dry-run/CustomDryRun.app/Contents/MacOS/Custom-DryRun> <-verify_arch> <arm64>") {
		t.Fatalf("dry-run lipo must target discovered executable rather than hardcoded APP_SLUG path:\n%s", trace)
	}
	if _, err := os.Stat(filepath.Join(workDir, "dist", "dry-run", "CustomDryRun-unsigned-universal2.dmg")); err != nil {
		t.Fatalf("dry-run DMG not created: %v", err)
	}
}

func TestReleaseWorkflowStaticSecurityContract(t *testing.T) {
	_, yamlText := readReleaseWorkflow(t)
	if strings.Contains(yamlText, "pull_request") {
		t.Fatal("release.yml must never trigger on pull_request (fork secret exposure risk)")
	}
	for _, banned := range []string{"--clobber", "--password", "--apple-id"} {
		if strings.Contains(yamlText, banned) {
			t.Fatalf("release.yml contains forbidden flag %q", banned)
		}
	}

	idxJobs := strings.Index(yamlText, "\njobs:")
	if idxJobs < 0 {
		t.Fatal("jobs section missing")
	}
	head := yamlText[:idxJobs]
	if !strings.Contains(head, "permissions:\n  contents: read") {
		t.Fatal("top-level workflow permissions must default to contents: read")
	}

	// Slice job blocks at two-space indentation job keys.
	jobStart := func(key string) int {
		i := strings.Index(yamlText, "\n  "+key+":\n")
		if i < 0 {
			t.Fatalf("job %q not found", key)
		}
		return i
	}
	iPre, iDry, iBuild := jobStart("preflight"), jobStart("dry-run"), jobStart("build-signed")
	preBlock := yamlText[iPre:iDry]
	dryBlock := yamlText[iDry:iBuild]
	signedBlock := yamlText[iBuild:]

	for name, blk := range map[string]string{"preflight": preBlock, "dry-run": dryBlock} {
		if strings.Contains(blk, "contents: write") {
			t.Fatalf("job %s must not have contents: write", name)
		}
		if strings.Contains(blk, "secrets.") {
			t.Fatalf("job %s must not read GitHub secrets", name)
		}
	}
	for _, want := range []string{
		"environment: release",
		"contents: write",
		"if: github.event_name == 'push' && startsWith(github.ref, 'refs/tags/v') && vars.KITE_SIGNED_RELEASE == 'true'",
		"needs: [preflight, dry-run]",
		"APP_SLUG:",
		"trap cleanup EXIT",
		"set +x",
	} {
		if !strings.Contains(signedBlock, want) {
			t.Fatalf("build-signed block missing %q", want)
		}
	}
	// App artifact names and executable lookup must be parameterized by APP_SLUG
	// rather than hardcoding framework-specific Counter paths.
	for name, blk := range map[string]string{"dry-run": dryBlock, "build-signed": signedBlock} {
		if strings.Contains(blk, "Contents/MacOS/KiteCounter") {
			t.Fatalf("%s must not hardcode Contents/MacOS/KiteCounter", name)
		}
	}
	if !strings.Contains(dryBlock, "APP_SLUG:") {
		t.Fatal("dry-run block must define APP_SLUG")
	}
	if !strings.Contains(preBlock, "--json assets") || !strings.Contains(preBlock, "README_VERSION_CHECK") {
		t.Fatal("preflight must inspect existing release assets and support README_VERSION_CHECK")
	}
}

func TestReleaseSignedStepScriptTrapAndSecretSafety(t *testing.T) {
	root, yamlText := readReleaseWorkflow(t)
	script := extractWorkflowRunBlock(t, yamlText, "Setup temporary keychain and build signed artifacts")
	verifyScript := extractWorkflowRunBlock(t, yamlText, "Assert temporary keychain removed")

	// Build the real kite CLI once; fake go copies it for ./cmd/kite and writes dummy binaries for apps.
	realKiteDir := t.TempDir()
	realKite := filepath.Join(realKiteDir, "kite-real")
	buildCmd := exec.Command("go", "build", "-o", realKite, "./cmd/kite")
	buildCmd.Dir = root
	buildCmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("building real kite CLI failed: %v\n%s", err, out)
	}
	realUpdatetool := filepath.Join(realKiteDir, "updatetool-real")
	utBuild := exec.Command("go", "build", "-o", realUpdatetool, "./internal/tools/updatetool")
	utBuild.Dir = root
	utBuild.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := utBuild.CombinedOutput(); err != nil {
		t.Fatalf("building real updatetool failed: %v\n%s", err, out)
	}

	for _, mode := range []string{"success", "fail-go-build", "fail-codesign"} {
		t.Run(mode, func(t *testing.T) {
			workDir := t.TempDir()
			runnerTemp := filepath.Join(workDir, "runner-temp")
			os.MkdirAll(runnerTemp, 0o755)
			fakeBin := t.TempDir()
			traceFile := filepath.Join(workDir, "tools.trace")

			goScript := `#!/bin/sh
printf 'go:' >> "$KITE_WF_TRACE"
for a in "$@"; do printf ' <%s>' "$a" >> "$KITE_WF_TRACE"; done
printf '\n' >> "$KITE_WF_TRACE"
if [ "$1" = "version" ]; then
  printf 'path\tgithub.com/amuluze/kite\n'
  exit 0
fi
out=""
prev=""
last=""
for a in "$@"; do
  if [ "$prev" = "-o" ]; then out="$a"; fi
  prev="$a"
  last="$a"
done
if [ "$last" = "./cmd/kite" ]; then
  cp "$KITE_REAL_BIN" "$out"
  chmod 755 "$out"
  exit 0
fi
if [ "$last" = "./internal/tools/updatetool" ]; then
  cp "$KITE_UPTOOL_REAL_BIN" "$out"
  chmod 755 "$out"
  exit 0
fi
if [ "$KITE_FAKE_GO_APP_FAIL" = "1" ]; then
  echo "injected go build failure"
  exit 23
fi
printf '#!/bin/sh\necho fake-bin\n' > "$out"
chmod 755 "$out"
exit 0
`
			securityScript := `#!/bin/sh
printf 'security:' >> "$KITE_WF_TRACE"
for a in "$@"; do printf ' <%s>' "$a" >> "$KITE_WF_TRACE"; done
printf '\n' >> "$KITE_WF_TRACE"
last=""
for a in "$@"; do last="$a"; done
if [ "$1" = "create-keychain" ]; then
  : > "$last"
elif [ "$1" = "delete-keychain" ]; then
  rm -f "$last"
elif [ "$1" = "list-keychains" ]; then
  printf '"/Library/Keychains/System.keychain"\n'
elif [ "$1" = "find-identity" ]; then
  printf '  1) "ABCDEF012345" "Developer ID Application: Test Org (TEAM123)"\n'
fi
exit 0
`
			lipoScript := `#!/bin/sh
out=""
prev=""
for a in "$@"; do if [ "$prev" = "-output" ]; then out="$a"; fi; prev="$a"; done
if [ -n "$out" ]; then printf 'fatbin' > "$out"; fi
exit 0
`
			codesignScript := `#!/bin/sh
printf 'codesign:' >> "$KITE_WF_TRACE"
for a in "$@"; do printf ' <%s>' "$a" >> "$KITE_WF_TRACE"; done
printf '\n' >> "$KITE_WF_TRACE"
if [ -n "$KITE_FAKE_CODESIGN_FAIL" ]; then echo "codesign injected error"; exit 7; fi
exit 0
`
			hdiutilScript := `#!/bin/sh
printf 'hdiutil:' >> "$KITE_WF_TRACE"
for a in "$@"; do printf ' <%s>' "$a" >> "$KITE_WF_TRACE"; done
printf '\n' >> "$KITE_WF_TRACE"
out=""
mp=""
prev=""
for a in "$@"; do
  if [ "$prev" = "-o" ]; then out="$a"; fi
  if [ "$prev" = "-mountpoint" ]; then mp="$a"; fi
  prev="$a"
done
if [ "$1" = "create" ] && [ -n "$out" ]; then
  printf 'fake-dmg-bytes' > "$out"
fi
if [ "$1" = "attach" ] && [ -n "$mp" ]; then
  mkdir -p "$mp"
  cp -R dist/build/KiteApp.app "$mp/"
fi
exit 0
`
			xcrunScript := `#!/bin/sh
printf 'xcrun:' >> "$KITE_WF_TRACE"
for a in "$@"; do printf ' <%s>' "$a" >> "$KITE_WF_TRACE"; done
printf '\n' >> "$KITE_WF_TRACE"
if [ "$1" = "notarytool" ]; then
  case "$2" in
    submit) printf '{"id":"aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee","status":"In Progress"}\n'; exit 0 ;;
    info) printf '{"id":"aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee","status":"Accepted"}\n'; exit 0 ;;
    wait) exit 0 ;;
  esac
fi
exit 0
`
			spctlScript := `#!/bin/sh
printf 'spctl:' >> "$KITE_WF_TRACE"
for a in "$@"; do printf ' <%s>' "$a" >> "$KITE_WF_TRACE"; done
printf '\n' >> "$KITE_WF_TRACE"
exit 0
`
			dittoScript := `#!/bin/sh
last=""
for a in "$@"; do last="$a"; done
printf 'PK-zip' > "$last"
exit 0
`
			for name, body := range map[string]string{
				"go": goScript, "security": securityScript, "lipo": lipoScript,
				"codesign": codesignScript, "hdiutil": hdiutilScript, "xcrun": xcrunScript,
				"spctl": spctlScript, "ditto": dittoScript,
			} {
				writeFakeBinTool(t, fakeBin, name, body)
			}

			p12Password := "P12-Passw0rd-SuperSecret-987654"
			p12RawMarker := "RAW-P12-PRIVATE-BYTES-MARKER-000001"
			p8RawMarker := "RAW-P8-API-KEY-PRIVATE-MARKER-000002"
			upPub, upPriv, err := ed25519.GenerateKey(rand.Reader)
			if err != nil {
				t.Fatal(err)
			}
			upPrivB64 := base64.StdEncoding.EncodeToString(upPriv)
			upPubB64 := base64.StdEncoding.EncodeToString(upPub)
			env := []string{
				"GITHUB_REPOSITORY=acme/sample-app",
				"APP_SLUG=SampleApp",
				"UPDATE_ED25519_PRIVATE_KEY=" + upPrivB64,
				"UPDATE_ED25519_PUBLIC_KEY=" + upPubB64,
				"KITE_UPTOOL_REAL_BIN=" + realUpdatetool,
				"HOME=" + workDir,
				"PATH=" + fakeBin + string(os.PathListSeparator) + os.Getenv("PATH"),
				"RUNNER_TEMP=" + runnerTemp,
				"GITHUB_REF=refs/tags/v0.8.0",
				"GITHUB_RUN_NUMBER=42",
				"GITHUB_RUN_ID=12345",
				"APP_PACKAGE=./examples/counter",
				"APP_NAME=Kite Counter",
				"APP_BUNDLE_ID=com.amuluze.kite.counter",
				"APPLE_CERT_P12_PASSWORD=" + p12Password,
				"APPLE_CERT_P12_BASE64=" + base64.StdEncoding.EncodeToString([]byte(p12RawMarker)),
				"NOTARY_KEY_P8_BASE64=" + base64.StdEncoding.EncodeToString([]byte(p8RawMarker)),
				"NOTARY_KEY_ID=ABC123KEYID",
				"NOTARY_ISSUER=11111111-2222-3333-4444-555555555555",
				"KITE_REAL_BIN=" + realKite,
				"KITE_WF_TRACE=" + traceFile,
			}
			if mode == "fail-go-build" {
				env = append(env, "KITE_FAKE_GO_APP_FAIL=1")
			}
			if mode == "fail-codesign" {
				env = append(env, "KITE_FAKE_CODESIGN_FAIL=1")
			}

			runScript := func(body string) ([]byte, error) {
				cmd := exec.Command("bash", "-c", body)
				cmd.Dir = workDir
				cmd.Env = env
				var combined bytes.Buffer
				cmd.Stdout = &combined
				cmd.Stderr = &combined
				err := cmd.Run()
				return combined.Bytes(), err
			}

			out, runErr := runScript(script)
			outText := string(out)
			for _, secret := range []string{p12Password, p12RawMarker, p8RawMarker, upPrivB64, hex.EncodeToString(upPriv), strings.TrimSpace(string(upPriv))} {
				if strings.Contains(outText, secret) {
					t.Fatalf("script leaked secret material %q into output:\n%s", secret, outText)
				}
			}

			trace, _ := os.ReadFile(traceFile)
			traceText := string(trace)
			if !strings.Contains(traceText, "<create-keychain>") || !strings.Contains(traceText, "<import>") {
				t.Fatalf("expected temporary keychain creation and cert import; runErr=%v out=%s trace=%s", runErr, outText, traceText)
			}

			// In all three cases (success or injected failure), trap must have deleted the keychain and work dir.
			if !strings.Contains(traceText, "<delete-keychain>") {
				t.Fatalf("trap did not invoke security delete-keychain (mode=%s runErr=%v):\n%s\nscript out:\n%s", mode, runErr, traceText, outText)
			}
			if _, err := os.Stat(filepath.Join(runnerTemp, "kite-release")); !os.IsNotExist(err) {
				t.Fatalf("temporary work dir still present after trap in mode %s: err=%v", mode, err)
			}
			if _, err := os.Stat(filepath.Join(runnerTemp, "kite-release", "cert.p12")); !os.IsNotExist(err) {
				t.Fatalf("decoded .p12 file still present after cleanup in mode %s", mode)
			}
			// Post-step always() verification script must also pass.
			if vout, verr := runScript(verifyScript); verr != nil {
				t.Fatalf("Assert temporary keychain removed step failed after mode=%s: %v\n%s", mode, verr, vout)
			}

			if mode == "success" {
				if runErr != nil {
					t.Fatalf("success mode failed: %v\n%s", runErr, outText)
				}
				relDir := filepath.Join(workDir, "dist", "release")
				entries, _ := os.ReadDir(relDir)
				var names []string
				for _, e := range entries {
					names = append(names, e.Name())
				}
				wantFiles := []string{"SampleApp-0.8.0-universal2.dmg", "SampleApp-0.8.0-universal2.zip", "appcast.json", "SHA256SUMS", "sbom.txt"}
				for _, wf := range wantFiles {
					b, err := os.ReadFile(filepath.Join(relDir, wf))
					if err != nil || len(b) == 0 {
						t.Fatalf("expected non-empty release artifact %s: err=%v (dir has %v)", wf, err, names)
					}
				}
				if !strings.Contains(traceText, "<notarytool> <submit>") || !strings.Contains(traceText, "<stapler> <staple>") {
					t.Fatalf("success run did not exercise notary submission and stapling:\n%s", traceText)
				}
				if !strings.Contains(outText, "ok: Ed25519 key pair matches") {
					t.Fatalf("expected updatetool selftest pair verification output, got:\n%s", outText)
				}
				// Verify real signed appcast.json matches public key and real zip size/sha256.
				appcastRaw, rerr := os.ReadFile(filepath.Join(relDir, "appcast.json"))
				if rerr != nil {
					t.Fatal(rerr)
				}
				var m update.Manifest
				if err := json.Unmarshal(appcastRaw, &m); err != nil {
					t.Fatalf("appcast.json invalid JSON: %v", err)
				}
				if err := update.VerifyManifest(upPub, m); err != nil {
					t.Fatalf("appcast.json Ed25519 signature failed VerifyManifest: %v", err)
				}
				zipRaw, _ := os.ReadFile(filepath.Join(relDir, "SampleApp-0.8.0-universal2.zip"))
				sum := sha256.Sum256(zipRaw)
				if m.Version != "0.8.0" || len(m.Artifacts) != 1 || m.Artifacts[0].Size != int64(len(zipRaw)) || m.Artifacts[0].SHA256 != hex.EncodeToString(sum[:]) {
					t.Fatalf("appcast artifact size/sha256 mismatch with zip: %+v (zip len %d sha %x)", m.Artifacts, len(zipRaw), sum)
				}
				if m.Artifacts[0].URL != "https://github.com/acme/sample-app/releases/download/v0.8.0/SampleApp-0.8.0-universal2.zip" {
					t.Fatalf("appcast download URL must belong to the app's own repository and slug: %s", m.Artifacts[0].URL)
				}
				sumsRaw, _ := os.ReadFile(filepath.Join(relDir, "SHA256SUMS"))
				if !strings.Contains(string(sumsRaw), "appcast.json") {
					t.Fatalf("SHA256SUMS should include appcast.json: %s", string(sumsRaw))
				}
			} else {
				if runErr == nil {
					t.Fatalf("mode %s was supposed to fail but succeeded", mode)
				}
				entries, _ := os.ReadDir(filepath.Join(workDir, "dist", "release"))
				for _, e := range entries {
					if strings.HasSuffix(e.Name(), ".dmg") || strings.HasSuffix(e.Name(), ".zip") {
						t.Fatalf("partial release artifact %s present after failed signing step", e.Name())
					}
				}
			}
		})
	}
}

func TestReleasePublishAndPreflightBashGuards(t *testing.T) {
	_, yamlText := readReleaseWorkflow(t)
	publishScript := extractWorkflowRunBlock(t, yamlText, "Publish GitHub Release from verified artifacts")
	preflightScript := extractWorkflowRunBlock(t, yamlText, "Verify tag ancestry CI and non-overwrite")
	jqPath, jqErr := exec.LookPath("jq")
	_ = jqPath
	if jqErr != nil {
		t.Log("jq not in PATH; preflight jq execution subchecks will be skipped on this host (present on GitHub ubuntu runners)")
	}

	for _, tag := range []string{"v0.8.0", "v0.8.0-alpha.1"} {
		t.Run("publish "+tag, func(t *testing.T) {
			workDir := t.TempDir()
			fakeBin := t.TempDir()
			ghTrace := filepath.Join(fakeBin, "gh.trace")
			ghScript := `#!/bin/sh
printf '%s\n' "$*" >> "$KITE_GH_TRACE"
if [ "$1" = "release" ] && [ "$2" = "view" ]; then
  if [ "$FAKE_GH_RELEASE_MODE" = "absent" ]; then exit 1; fi
  for a in "$@"; do if [ "$a" = "--json" ]; then printf '%s\n' "$FAKE_GH_ASSETS_JSON"; exit 0; fi; done
  exit 0
fi
if [ "$1" = "release" ] && [ "$2" = "create" ]; then
  touch "$KITE_GH_CREATE_MARKER"
  exit 0
fi
if [ "$1" = "release" ] && [ "$2" = "upload" ]; then
  touch "$KITE_GH_UPLOAD_MARKER"
  exit 0
fi
exit 0
`
			writeFakeBinTool(t, fakeBin, "gh", ghScript)
			version := strings.TrimPrefix(tag, "v")
			relDir := filepath.Join(workDir, "dist", "release")
			os.MkdirAll(relDir, 0o755)
			for _, suffix := range []string{".dmg", ".zip"} {
				os.WriteFile(filepath.Join(relDir, "SampleApp-"+version+"-universal2"+suffix), []byte("artifact"), 0o644)
			}
			os.WriteFile(filepath.Join(relDir, "SHA256SUMS"), []byte("sums"), 0o644)
			os.WriteFile(filepath.Join(relDir, "sbom.txt"), []byte("sbom"), 0o644)
			os.WriteFile(filepath.Join(relDir, "appcast.json"), []byte("{}"), 0o644)

			createMarker := filepath.Join(fakeBin, "created.marker")
			uploadMarker := filepath.Join(fakeBin, "uploaded.marker")
			runPub := func(mode, assetsJSON string) ([]byte, error) {
				cmd := exec.Command("bash", "-c", publishScript)
				cmd.Dir = workDir
				cmd.Env = []string{
					"PATH=" + fakeBin + string(os.PathListSeparator) + os.Getenv("PATH"),
					"HOME=" + workDir,
					"RUNNER_TEMP=" + workDir,
					"GITHUB_REF=refs/tags/" + tag,
					"GITHUB_RUN_ID=77",
					"REPO=amuluze/kite",
					"APP_SLUG=SampleApp",
					"KITE_GH_TRACE=" + ghTrace,
					"KITE_GH_CREATE_MARKER=" + createMarker,
					"KITE_GH_UPLOAD_MARKER=" + uploadMarker,
					"FAKE_GH_RELEASE_MODE=" + mode,
					"FAKE_GH_ASSETS_JSON=" + assetsJSON,
				}
				out, err := cmd.CombinedOutput()
				return out, err
			}
			readTrace := func() string {
				b, _ := os.ReadFile(ghTrace)
				return string(b)
			}

			// 1. Release already containing binary assets: refuse any create/upload.
			out, err := runPub("has-assets", `{"assets":[{"name":"SampleApp-`+version+`-universal2.zip"}]}`)
			if err == nil {
				t.Fatalf("publish succeeded even though release already has assets: %s", out)
			}
			if _, err := os.Stat(createMarker); !os.IsNotExist(err) {
				t.Fatal("gh release create was called for release with existing assets")
			}
			if _, err := os.Stat(uploadMarker); !os.IsNotExist(err) {
				t.Fatal("gh release upload was called for release with existing assets")
			}
			os.Remove(ghTrace)

			// 2. Existing source-only Release (0 assets): upload first-time assets without clobber, keep notes.
			out, err = runPub("empty", `{"assets":[]}`)
			if err != nil {
				t.Fatalf("publish failed to upload to existing source-only release %s: %v\n%s", tag, err, out)
			}
			if _, err := os.Stat(createMarker); !os.IsNotExist(err) {
				t.Fatal("gh release create must not be called for an already existing release")
			}
			if _, err := os.Stat(uploadMarker); err != nil {
				t.Fatalf("expected gh release upload for existing source-only release: %v", err)
			}
			trace := readTrace()
			foundUpload := false
			for _, ln := range strings.Split(strings.TrimSpace(trace), "\n") {
				if strings.Contains(ln, "--clobber") {
					t.Fatalf("publish must never pass --clobber: %s", ln)
				}
				if strings.Contains(ln, "release upload "+tag) && strings.Contains(ln, "SampleApp-"+version+"-universal2.zip") && strings.Contains(ln, "appcast.json") {
					foundUpload = true
				}
			}
			if !foundUpload {
				t.Fatalf("expected release upload argv with slugged zip and appcast.json: %s", trace)
			}
			os.Remove(ghTrace)
			os.Remove(uploadMarker)

			// 3. No existing Release: create it with assets and prerelease flag when needed.
			out, err = runPub("absent", `{"assets":[]}`)
			if err != nil {
				t.Fatalf("publish failed for new release %s: %v\n%s", tag, err, out)
			}
			if _, err := os.Stat(uploadMarker); !os.IsNotExist(err) {
				t.Fatal("gh release upload must not run when release was just created")
			}
			lines := strings.Split(strings.TrimSpace(readTrace()), "\n")
			lastLine := lines[len(lines)-1]
			if !strings.Contains(lastLine, "release create "+tag) || strings.Contains(lastLine, "--clobber") || !strings.Contains(lastLine, "appcast.json") || !strings.Contains(lastLine, "SampleApp-"+version+"-universal2.zip") {
				t.Fatalf("unexpected gh release create argv: %s", lastLine)
			}
			if tag == "v0.8.0-alpha.1" && !strings.Contains(lastLine, "--prerelease") {
				t.Fatalf("prerelease tag missing --prerelease flag: %s", lastLine)
			}
			if tag == "v0.8.0" && strings.Contains(lastLine, "--prerelease") {
				t.Fatalf("stable tag must not pass --prerelease: %s", lastLine)
			}
			notesRaw, err := os.ReadFile(filepath.Join(workDir, "kite-release-notes-77.md"))
			if err != nil {
				t.Fatalf("generated NOTES file missing: %v", err)
			}
			notesStr := string(notesRaw)
			prevIdx := -1
			for _, h := range []string{"## 安装与升级", "## 主要变化", "## API 与兼容性", "## 边界与验证"} {
				idx := strings.Index(notesStr, h)
				if idx <= prevIdx {
					t.Fatalf("generated NOTES missing or out-of-order heading %q:\n%s", h, notesStr)
				}
				prevIdx = idx
			}
		})
	}

	if jqErr == nil {
		cases := []struct {
			name           string
			tag            string
			ancestor       string
			readmeMatch    bool
			readmeCheckOff bool
			ciStatus       string
			releaseView    string
			assetsJSON     string
			wantOK         bool
		}{
			{"happy path", "v0.8.0", "ok", true, false, "success", "absent", `{"assets":[]}`, true},
			{"non semver tag rejected", "vlatest", "ok", true, false, "success", "absent", `{"assets":[]}`, false},
			{"tag not ancestor of main rejected", "v0.8.0", "no", true, false, "success", "absent", `{"assets":[]}`, false},
			{"README version mismatch rejected", "v0.8.0", "ok", false, false, "success", "absent", `{"assets":[]}`, false},
			{"README version check disabled by env", "v0.8.0", "ok", false, true, "success", "absent", `{"assets":[]}`, true},
			{"go CI failure rejected", "v0.8.0", "ok", true, false, "failure", "absent", `{"assets":[]}`, false},
			{"existing empty source-only release allowed", "v0.8.0", "ok", true, false, "success", "exists", `{"assets":[]}`, true},
			{"existing release with assets rejected", "v0.8.0", "ok", true, false, "success", "exists", `{"assets":[{"name":"app.zip"}]}`, false},
		}
		for _, tc := range cases {
			t.Run("preflight "+tc.name, func(t *testing.T) {
				workDir := t.TempDir()
				fakeBin := t.TempDir()
				gitScript := `#!/bin/sh
if [ "$1" = "merge-base" ]; then
  if [ "$FAKE_GIT_ANCESTOR" = "ok" ]; then exit 0; fi
  exit 1
fi
exit 0
`
				ghScript := `#!/bin/sh
if [ "$1" = "api" ]; then
  printf '{"check_runs":[{"id":2,"name":"go","status":"completed","conclusion":"%s"},{"id":3,"name":"docs","status":"completed","conclusion":"success"}]}\n' "$FAKE_CI_GO_STATUS"
  exit 0
fi
if [ "$1" = "release" ] && [ "$2" = "view" ]; then
  if [ "$FAKE_GH_RELEASE_VIEW" != "exists" ]; then exit 1; fi
  for a in "$@"; do if [ "$a" = "--json" ]; then printf '%s\n' "$FAKE_GH_ASSETS_JSON"; exit 0; fi; done
  exit 0
fi
exit 0
`
				writeFakeBinTool(t, fakeBin, "git", gitScript)
				writeFakeBinTool(t, fakeBin, "gh", ghScript)
				readmeContent := "当前版本：`" + tc.tag + "`\n"
				if !tc.readmeMatch {
					readmeContent = "当前版本：`v9.9.9`\n"
				}
				os.WriteFile(filepath.Join(workDir, "README.md"), []byte(readmeContent), 0o644)

				cmd := exec.Command("bash", "-c", preflightScript)
				cmd.Dir = workDir
				cmd.Env = []string{
					"PATH=" + fakeBin + string(os.PathListSeparator) + os.Getenv("PATH"),
					"HOME=" + workDir,
					"GITHUB_REF=refs/tags/" + tc.tag,
					"GITHUB_EVENT_NAME=push",
					"GITHUB_SHA=deadbeef",
					"REPO=amuluze/kite",
					"FAKE_GIT_ANCESTOR=" + tc.ancestor,
					"FAKE_CI_GO_STATUS=" + tc.ciStatus,
					"FAKE_GH_RELEASE_VIEW=" + tc.releaseView,
					"FAKE_GH_ASSETS_JSON=" + tc.assetsJSON,
				}
				if tc.readmeCheckOff {
					cmd.Env = append(cmd.Env, "README_VERSION_CHECK=0")
				}
				out, err := cmd.CombinedOutput()
				if (err == nil) != tc.wantOK {
					t.Fatalf("preflight wantOK=%v got err=%v\nout=%s", tc.wantOK, err, out)
				}
			})
		}
	}
}
