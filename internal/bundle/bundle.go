// Package bundle builds macOS .app bundles from pure-Go packages using the Go
// toolchain and codesign (all pure Go, no cgo).
package bundle

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

// Options configures a macOS .app build. Relative Dir paths use the current
// working directory; relative Output and IconPath are resolved against Dir.
type Options struct {
	Dir          string
	Package      string // Go package argument passed to `go build`; default "."
	Output       string // .app destination; ".app" is appended when missing
	Name         string // CFBundleName; default derived from Package/Dir
	BundleID     string // CFBundleIdentifier; default com.kite.<exec-name>
	Version      string // CFBundleShortVersionString; default "0.1.0"
	BuildVersion string // CFBundleVersion; default "1"
	MinMacOS     string // optional LSMinimumSystemVersion
	IconPath     string // optional .icns file copied to Resources/AppIcon.icns
	SignIdentity string // optional codesign identity; "-" means ad-hoc signing
	Universal    bool   // build arm64 + x86_64 thin binaries and merge via lipo
}

// Result reports the produced bundle and main executable paths.
type Result struct {
	AppPath    string
	Executable string
	Signed     bool
	Universal  bool
}

type config struct {
	dir          string
	pkg          string
	output       string
	name         string
	execName     string
	bundleID     string
	version      string
	buildVersion string
	minMacOS     string
	iconPath     string
	signIdentity string
	universal    bool
}

func normalizeOptions(opts Options) (config, error) {
	dir := opts.Dir
	if dir == "" {
		dir = "."
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return config{}, err
	}
	if st, err := os.Stat(absDir); err != nil {
		return config{}, fmt.Errorf("build directory: %w", err)
	} else if !st.IsDir() {
		return config{}, fmt.Errorf("build directory %q is not a directory", absDir)
	}

	pkg := strings.TrimSpace(opts.Package)
	if pkg == "" {
		pkg = "."
	}
	name := strings.TrimSpace(opts.Name)
	if name == "" {
		clean := strings.TrimSuffix(filepath.ToSlash(pkg), "/")
		base := path.Base(clean)
		if base == "." || base == ".." || base == "/" || base == "" {
			base = filepath.Base(absDir)
		}
		name = base
	}
	if strings.ContainsAny(name, "\x00\n\r") {
		return config{}, errors.New("bundle name must not contain NUL or newline")
	}
	execName := sanitizeExecutable(name)

	rawOut := strings.TrimSpace(opts.Output)
	if rawOut == "" {
		rawOut = execName + ".app"
	}
	if !strings.HasSuffix(strings.ToLower(rawOut), ".app") {
		rawOut += ".app"
	}
	out := rawOut
	if !filepath.IsAbs(out) {
		out = filepath.Join(absDir, out)
	}
	out = filepath.Clean(out)
	baseOut := filepath.Base(out)
	if baseOut == ".app" || len(baseOut) <= 4 || out == absDir {
		return config{}, fmt.Errorf("invalid bundle output path %q", out)
	}

	bundleID := strings.TrimSpace(opts.BundleID)
	if bundleID == "" {
		bundleID = "com.kite." + sanitizeBundleSegment(execName)
	}
	if !validBundleID(bundleID) {
		return config{}, fmt.Errorf("invalid bundle identifier %q (use dot-separated letters, digits, '-' or '.')", bundleID)
	}

	version := strings.TrimSpace(opts.Version)
	if version == "" {
		version = "0.1.0"
	}
	buildVersion := strings.TrimSpace(opts.BuildVersion)
	if buildVersion == "" {
		buildVersion = "1"
	}
	minMacOS := strings.TrimSpace(opts.MinMacOS)
	if !shortNumericVersion(version) || !shortNumericVersion(buildVersion) || (minMacOS != "" && !shortNumericVersion(minMacOS)) {
		return config{}, errors.New("version, build version, and min-macos must contain 1-3 dot-separated integers")
	}

	iconPath := strings.TrimSpace(opts.IconPath)
	if iconPath != "" {
		if !filepath.IsAbs(iconPath) {
			iconPath = filepath.Join(absDir, iconPath)
		}
		iconPath = filepath.Clean(iconPath)
		if !strings.EqualFold(filepath.Ext(iconPath), ".icns") {
			return config{}, fmt.Errorf("icon path %q must have .icns extension", iconPath)
		}
		st, err := os.Stat(iconPath)
		if err != nil {
			return config{}, fmt.Errorf("icon: %w", err)
		}
		if !st.Mode().IsRegular() {
			return config{}, fmt.Errorf("icon %q is not a regular file", iconPath)
		}
	}

	return config{
		dir: absDir, pkg: pkg, output: out, name: name, execName: execName,
		bundleID: bundleID, version: version, buildVersion: buildVersion,
		minMacOS: minMacOS, iconPath: iconPath, signIdentity: strings.TrimSpace(opts.SignIdentity),
		universal: opts.Universal,
	}, nil
}

func sanitizeExecutable(name string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range name {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-'
		if ok {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	s := strings.Trim(b.String(), "-.")
	if s == "" {
		return "App"
	}
	return s
}

func sanitizeBundleSegment(name string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(name) {
		ok := r >= 'a' && r <= 'z' || r >= '0' && r <= '9'
		if ok {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		return "app"
	}
	return s
}

func validBundleID(s string) bool {
	if !strings.Contains(s, ".") || strings.HasPrefix(s, ".") || strings.HasSuffix(s, ".") || strings.Contains(s, "..") {
		return false
	}
	for _, r := range s {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-'
		if !ok {
			return false
		}
	}
	return true
}

func shortNumericVersion(s string) bool {
	if s == "" {
		return false
	}
	parts := strings.Split(s, ".")
	if len(parts) > 3 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, r := range part {
			if r < '0' || r > '9' {
				return false
			}
		}
	}
	return true
}

// preflightOutput guards against overwriting arbitrary user directories.
func preflightOutput(out string) (exists bool, err error) {
	st, err := os.Lstat(out)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if st.Mode()&os.ModeSymlink != 0 {
		return false, fmt.Errorf("refusing to overwrite symlink output %q", out)
	}
	if !st.IsDir() {
		return false, fmt.Errorf("refusing to overwrite non-directory output %q", out)
	}
	plist := filepath.Join(out, "Contents", "Info.plist")
	if pst, err := os.Stat(plist); err != nil || !pst.Mode().IsRegular() {
		return false, fmt.Errorf("refusing to overwrite directory %q without Contents/Info.plist marker", out)
	}
	return true, nil
}

func buildEnv(environ []string) []string {
	out := make([]string, 0, len(environ)+1)
	for _, kv := range environ {
		if strings.HasPrefix(kv, "CGO_ENABLED=") {
			continue
		}
		out = append(out, kv)
	}
	return append(out, "CGO_ENABLED=0")
}

func buildArchEnv(environ []string, goarch string) []string {
	out := make([]string, 0, len(environ)+3)
	for _, kv := range environ {
		if strings.HasPrefix(kv, "CGO_ENABLED=") || strings.HasPrefix(kv, "GOOS=") || strings.HasPrefix(kv, "GOARCH=") {
			continue
		}
		out = append(out, kv)
	}
	return append(out, "GOOS=darwin", "GOARCH="+goarch, "CGO_ENABLED=0")
}

func escapeXML(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func renderInfoPlist(c config) string {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	b.WriteString("<plist version=\"1.0\">\n<dict>\n")
	keyStr := func(k, v string) {
		b.WriteString("  <key>" + escapeXML(k) + "</key><string>" + escapeXML(v) + "</string>\n")
	}
	keyStr("CFBundleDevelopmentRegion", "en")
	keyStr("CFBundleExecutable", c.execName)
	keyStr("CFBundleIdentifier", c.bundleID)
	keyStr("CFBundleInfoDictionaryVersion", "6.0")
	keyStr("CFBundleName", c.name)
	keyStr("CFBundlePackageType", "APPL")
	keyStr("CFBundleShortVersionString", c.version)
	keyStr("CFBundleVersion", c.buildVersion)
	if c.minMacOS != "" {
		keyStr("LSMinimumSystemVersion", c.minMacOS)
	}
	if c.iconPath != "" {
		keyStr("CFBundleIconFile", "AppIcon.icns")
	}
	b.WriteString("  <key>CFBundleSupportedPlatforms</key>\n  <array><string>MacOSX</string></array>\n")
	b.WriteString("  <key>NSHighResolutionCapable</key><true/>\n")
	b.WriteString("</dict>\n</plist>\n")
	return b.String()
}

// lipoVerifyArchArgs follows lipo's documented syntax
// `lipo <input_file> -verify_arch <arch>`; Xcode 16's lipo rejects putting
// -verify_arch before the input path (older/newer builds may tolerate it).
func lipoVerifyArchArgs(execPath, arch string) []string {
	return []string{execPath, "-verify_arch", arch}
}

// Build compiles a pure-Go binary with CGO_ENABLED=0 and packages it into a
// macOS .app bundle. Builds and signs happen in a staging directory before the
// existing verified bundle is replaced, so a failed build leaves the previous
// bundle untouched.
func Build(ctx context.Context, opts Options) (Result, error) {
	c, err := normalizeOptions(opts)
	if err != nil {
		return Result{}, err
	}
	if _, err := preflightOutput(c.output); err != nil {
		return Result{}, err
	}
	if runtime.GOOS != "darwin" {
		return Result{}, errors.New("macOS .app bundles can only be built on macOS")
	}

	parent := filepath.Dir(c.output)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return Result{}, fmt.Errorf("create output parent: %w", err)
	}
	stageRoot, err := os.MkdirTemp(parent, ".kite-bundle-*")
	if err != nil {
		return Result{}, fmt.Errorf("create staging directory: %w", err)
	}
	defer os.RemoveAll(stageRoot)

	stageApp := filepath.Join(stageRoot, filepath.Base(c.output))
	macosDir := filepath.Join(stageApp, "Contents", "MacOS")
	resDir := filepath.Join(stageApp, "Contents", "Resources")
	if err := os.MkdirAll(resDir, 0o755); err != nil {
		return Result{}, fmt.Errorf("create Resources directory: %w", err)
	}
	if err := os.MkdirAll(macosDir, 0o755); err != nil {
		return Result{}, fmt.Errorf("create MacOS directory: %w", err)
	}
	execPath := filepath.Join(macosDir, c.execName)

	if c.universal {
		lipo, err := exec.LookPath("lipo")
		if err != nil {
			return Result{}, errors.New("lipo not found in PATH (required for universal2 build)")
		}
		thinPaths := make([]string, 0, 2)
		for _, goarch := range []string{"arm64", "amd64"} {
			thin := filepath.Join(stageRoot, "thin-"+goarch)
			goBuild := exec.CommandContext(ctx, "go", "build", "-o", thin, c.pkg)
			goBuild.Dir = c.dir
			goBuild.Env = buildArchEnv(os.Environ(), goarch)
			if out, err := goBuild.CombinedOutput(); err != nil {
				return Result{}, fmt.Errorf("go build (%s) failed: %w\n%s", goarch, err, strings.TrimSpace(string(out)))
			}
			thinPaths = append(thinPaths, thin)
		}
		merge := exec.CommandContext(ctx, lipo, "-create", thinPaths[0], thinPaths[1], "-output", execPath)
		if out, err := merge.CombinedOutput(); err != nil {
			return Result{}, fmt.Errorf("lipo create failed: %w\n%s", err, strings.TrimSpace(string(out)))
		}
		for _, arch := range []string{"arm64", "x86_64"} {
			verifyArch := exec.CommandContext(ctx, lipo, lipoVerifyArchArgs(execPath, arch)...)
			if out, err := verifyArch.CombinedOutput(); err != nil {
				return Result{}, fmt.Errorf("lipo verify_arch %s failed: %w\n%s", arch, err, strings.TrimSpace(string(out)))
			}
		}
	} else {
		goBuild := exec.CommandContext(ctx, "go", "build", "-o", execPath, c.pkg)
		goBuild.Dir = c.dir
		goBuild.Env = buildEnv(os.Environ())
		if out, err := goBuild.CombinedOutput(); err != nil {
			return Result{}, fmt.Errorf("go build failed: %w\n%s", err, strings.TrimSpace(string(out)))
		}
	}
	if err := os.Chmod(execPath, 0o755); err != nil {
		return Result{}, fmt.Errorf("chmod executable: %w", err)
	}
	if c.iconPath != "" {
		data, err := os.ReadFile(c.iconPath)
		if err != nil {
			return Result{}, fmt.Errorf("read icon: %w", err)
		}
		if err := os.WriteFile(filepath.Join(resDir, "AppIcon.icns"), data, 0o644); err != nil {
			return Result{}, fmt.Errorf("write icon: %w", err)
		}
	}
	plistPath := filepath.Join(stageApp, "Contents", "Info.plist")
	if err := os.WriteFile(plistPath, []byte(renderInfoPlist(c)), 0o644); err != nil {
		return Result{}, fmt.Errorf("write Info.plist: %w", err)
	}

	if c.signIdentity != "" {
		codesign, err := exec.LookPath("codesign")
		if err != nil {
			return Result{}, errors.New("codesign not found in PATH")
		}
		args := []string{"--force", "--sign", c.signIdentity, stageApp}
		if out, err := exec.CommandContext(ctx, codesign, args...).CombinedOutput(); err != nil {
			return Result{}, fmt.Errorf("codesign failed: %w\n%s", err, strings.TrimSpace(string(out)))
		}
		verify := exec.CommandContext(ctx, codesign, "--verify", "--strict", stageApp)
		if out, err := verify.CombinedOutput(); err != nil {
			return Result{}, fmt.Errorf("codesign verification failed: %w\n%s", err, strings.TrimSpace(string(out)))
		}
	}

	// Recheck immediately before replacing an existing bundle.
	if _, err := preflightOutput(c.output); err != nil {
		return Result{}, err
	}
	if err := os.RemoveAll(c.output); err != nil {
		return Result{}, fmt.Errorf("remove previous bundle: %w", err)
	}
	if err := os.Rename(stageApp, c.output); err != nil {
		return Result{}, fmt.Errorf("publish bundle: %w", err)
	}
	return Result{
		AppPath:    c.output,
		Executable: filepath.Join(c.output, "Contents", "MacOS", c.execName),
		Signed:     c.signIdentity != "",
		Universal:  c.universal,
	}, nil
}
