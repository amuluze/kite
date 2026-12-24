package bundle

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// DMGOptions configures a macOS DMG image built with the system hdiutil tool.
type DMGOptions struct {
	Dir          string   // base directory for relative paths; default "."
	Output       string   // destination .dmg (".dmg" appended if missing); default <FirstApp>.dmg
	VolumeName   string   // hdiutil -volname; default derived from first .app name
	FS           string   // "HFS+" (default) or "APFS"
	Format       string   // hdiutil -format (4 alnum uppercase letters, default "UDZO")
	SignIdentity string   // optional DMG codesign identity ("" leaves DMG unsigned)
	Timestamp    *bool    // override DMG --timestamp; nil defaults to non-ad-hoc signed identity
	Apps         []string // existing .app bundles to place in the DMG root
}

// DMGResult reports the published DMG path and whether it was signed.
type DMGResult struct {
	DMGPath string
	Signed  bool
}

type dmgConfig struct {
	dir          string
	apps         []string
	output       string
	volumeName   string
	fsName       string
	format       string
	signIdentity string
	timestamp    bool
}

func normalizeDMGOptions(opts DMGOptions) (dmgConfig, error) {
	dir := strings.TrimSpace(opts.Dir)
	if dir == "" {
		dir = "."
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return dmgConfig{}, err
	}
	if st, err := os.Stat(absDir); err != nil || !st.IsDir() {
		return dmgConfig{}, fmt.Errorf("DMG build directory %q is not an existing directory", absDir)
	}

	if len(opts.Apps) == 0 {
		return dmgConfig{}, errors.New("kite dmg: at least one .app bundle is required")
	}
	apps := make([]string, 0, len(opts.Apps))
	seenBase := make(map[string]bool, len(opts.Apps))
	for _, rawApp := range opts.Apps {
		p := strings.TrimSpace(rawApp)
		if p == "" {
			return dmgConfig{}, errors.New("kite dmg: empty app bundle path")
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(absDir, p)
		}
		p = filepath.Clean(p)
		base := filepath.Base(p)
		if !strings.HasSuffix(strings.ToLower(base), ".app") || len(base) <= 4 {
			return dmgConfig{}, fmt.Errorf("kite dmg: input %q is not an .app bundle", p)
		}
		exists, err := preflightOutput(p)
		if err != nil {
			return dmgConfig{}, fmt.Errorf("kite dmg input %q: %w", p, err)
		}
		if !exists {
			return dmgConfig{}, fmt.Errorf("kite dmg input app bundle %q does not exist", p)
		}
		nameWithoutExt := base[:len(base)-len(".app")]
		if strings.EqualFold(nameWithoutExt, "Applications") {
			return dmgConfig{}, fmt.Errorf("kite dmg: app name %q conflicts with reserved /Applications symlink in DMG root", nameWithoutExt)
		}
		if seenBase[base] {
			return dmgConfig{}, fmt.Errorf("kite dmg: duplicate app bundle name %q in DMG root", base)
		}
		seenBase[base] = true
		apps = append(apps, p)
	}

	firstBase := filepath.Base(apps[0])
	volumeName := strings.TrimSpace(opts.VolumeName)
	if volumeName == "" {
		volumeName = firstBase[:len(firstBase)-len(".app")]
	}
	if strings.ContainsAny(volumeName, "/\\\x00\n\r") || strings.HasPrefix(volumeName, "-") {
		return dmgConfig{}, fmt.Errorf("invalid DMG volume name %q", volumeName)
	}
	if n := len([]rune(volumeName)); n == 0 || n > 255 {
		return dmgConfig{}, fmt.Errorf("DMG volume name length must be between 1 and 255 characters, got %d", n)
	}

	fsName := strings.ToUpper(strings.TrimSpace(opts.FS))
	if fsName == "" {
		fsName = "HFS+"
	}
	if fsName != "HFS+" && fsName != "APFS" {
		return dmgConfig{}, fmt.Errorf("unsupported DMG filesystem %q (want HFS+ or APFS)", opts.FS)
	}

	format := strings.ToUpper(strings.TrimSpace(opts.Format))
	if format == "" {
		format = "UDZO"
	}
	if len(format) != 4 {
		return dmgConfig{}, fmt.Errorf("invalid DMG format code %q", format)
	}
	for _, c := range format {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return dmgConfig{}, fmt.Errorf("invalid DMG format code %q (4 uppercase letters/digits)", format)
		}
	}

	rawOut := strings.TrimSpace(opts.Output)
	if rawOut == "" {
		rawOut = firstBase[:len(firstBase)-len(".app")] + ".dmg"
	}
	if !strings.HasSuffix(strings.ToLower(rawOut), ".dmg") {
		rawOut += ".dmg"
	}
	out := rawOut
	if !filepath.IsAbs(out) {
		out = filepath.Join(absDir, out)
	}
	out = filepath.Clean(out)
	baseOut := filepath.Base(out)
	if len(baseOut) <= 4 || out == absDir {
		return dmgConfig{}, fmt.Errorf("invalid DMG output path %q", out)
	}
	outDir := filepath.Dir(out)
	// Never write the DMG or its staging dir inside an input bundle.
	for _, app := range apps {
		if out == app || strings.HasPrefix(out, app+string(os.PathSeparator)) || strings.HasPrefix(outDir, app+string(os.PathSeparator)) {
			return dmgConfig{}, fmt.Errorf("DMG output %q must not be inside source bundle %q", out, app)
		}
	}
	if err := preflightDMGOutput(out); err != nil {
		return dmgConfig{}, err
	}

	signIdentity := strings.TrimSpace(opts.SignIdentity)
	timestamp := signIdentity != "" && signIdentity != "-"
	if opts.Timestamp != nil {
		timestamp = *opts.Timestamp
	}

	return dmgConfig{
		dir: absDir, apps: apps, output: out, volumeName: volumeName,
		fsName: fsName, format: format, signIdentity: signIdentity, timestamp: timestamp,
	}, nil
}

// preflightDMGOutput only permits replacing a regular .dmg file (never a
// directory or symlink).
func preflightDMGOutput(out string) error {
	st, err := os.Lstat(out)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to overwrite symlink DMG output %q", out)
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("refusing to overwrite non-regular DMG output %q (only regular files allowed)", out)
	}
	return nil
}

// copyBundleTo copies a bundle tree without dereferencing symlinks and applies
// directory permissions after all children are written.
func copyBundleTo(src, dst string) error {
	type dirPerm struct {
		path string
		mode fs.FileMode
	}
	var dirs []dirPerm
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		mode := info.Mode()
		switch {
		case mode.IsDir():
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			dirs = append(dirs, dirPerm{path: target, mode: mode.Perm()})
			return nil
		case mode&fs.ModeSymlink != 0:
			linkTarget, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(linkTarget, target)
		case mode.IsRegular():
			in, err := os.Open(p)
			if err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode.Perm())
			if err != nil {
				in.Close()
				return err
			}
			_, copyErr := io.Copy(out, in)
			closeErr := out.Close()
			in.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
			return os.Chmod(target, mode.Perm())
		default:
			return fmt.Errorf("unsupported special file %q in bundle", p)
		}
	})
	if err != nil {
		return err
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		if err := os.Chmod(dirs[i].path, dirs[i].mode); err != nil {
			return err
		}
	}
	return nil
}

// CreateDMG stages the input .app bundles alongside a fixed "/Applications"
// symlink, builds a compressed HFS+/APFS image with hdiutil, verifies it,
// optionally signs the DMG and atomically renames it onto the destination.
func CreateDMG(ctx context.Context, opts DMGOptions) (DMGResult, error) {
	c, err := normalizeDMGOptions(opts)
	if err != nil {
		return DMGResult{}, err
	}
	if runtime.GOOS != "darwin" {
		return DMGResult{}, errors.New("DMG images can only be created on macOS (requires hdiutil)")
	}

	outDir := filepath.Dir(c.output)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return DMGResult{}, fmt.Errorf("create DMG output parent: %w", err)
	}
	stageRoot, err := os.MkdirTemp(outDir, ".kite-dmg-*")
	if err != nil {
		return DMGResult{}, fmt.Errorf("create DMG staging directory: %w", err)
	}
	defer os.RemoveAll(stageRoot)

	srcDir := filepath.Join(stageRoot, "src")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		return DMGResult{}, err
	}
	for _, app := range c.apps {
		if err := ctx.Err(); err != nil {
			return DMGResult{}, err
		}
		if err := copyBundleTo(app, filepath.Join(srcDir, filepath.Base(app))); err != nil {
			return DMGResult{}, fmt.Errorf("stage app %q into DMG: %w", app, err)
		}
	}
	// Fixed destination only: never link an arbitrary caller-supplied target.
	linkPath := filepath.Join(srcDir, "Applications")
	if err := os.Symlink("/Applications", linkPath); err != nil {
		return DMGResult{}, fmt.Errorf("create Applications symlink: %w", err)
	}
	if got, err := os.Readlink(linkPath); err != nil || got != "/Applications" {
		return DMGResult{}, fmt.Errorf("verify Applications symlink safety: target=%q err=%v", got, err)
	}

	hdiutil, err := exec.LookPath("hdiutil")
	if err != nil {
		return DMGResult{}, errors.New("hdiutil not found in PATH (required for DMG creation)")
	}
	stageDMG := filepath.Join(stageRoot, filepath.Base(c.output))
	createCmd := exec.CommandContext(ctx, hdiutil, "create", "-volname", c.volumeName, "-srcfolder", srcDir, "-format", c.format, "-fs", c.fsName, "-o", stageDMG)
	if out, err := createCmd.CombinedOutput(); err != nil {
		return DMGResult{}, fmt.Errorf("hdiutil create failed: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	verifyCmd := exec.CommandContext(ctx, hdiutil, "verify", stageDMG)
	if out, err := verifyCmd.CombinedOutput(); err != nil {
		return DMGResult{}, fmt.Errorf("hdiutil verify failed: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	if st, err := os.Stat(stageDMG); err != nil || !st.Mode().IsRegular() || st.Size() == 0 {
		return DMGResult{}, fmt.Errorf("hdiutil did not produce a non-empty DMG at %s (err=%v)", stageDMG, err)
	}

	if c.signIdentity != "" {
		codesign, err := exec.LookPath("codesign")
		if err != nil {
			return DMGResult{}, errors.New("codesign not found in PATH")
		}
		args := codesignSignArgs(stageDMG, c.signIdentity, false, c.timestamp, "")
		if out, err := exec.CommandContext(ctx, codesign, args...).CombinedOutput(); err != nil {
			return DMGResult{}, fmt.Errorf("DMG codesign failed: %w\n%s", err, strings.TrimSpace(string(out)))
		}
		verifySig := exec.CommandContext(ctx, codesign, "--verify", "--strict", stageDMG)
		if out, err := verifySig.CombinedOutput(); err != nil {
			return DMGResult{}, fmt.Errorf("DMG codesign verification failed: %w\n%s", err, strings.TrimSpace(string(out)))
		}
	}

	// Recheck right before atomic same-filesystem rename (regular file only).
	if err := preflightDMGOutput(c.output); err != nil {
		return DMGResult{}, err
	}
	if err := os.Rename(stageDMG, c.output); err != nil {
		return DMGResult{}, fmt.Errorf("publish DMG: %w", err)
	}
	return DMGResult{DMGPath: c.output, Signed: c.signIdentity != ""}, nil
}
