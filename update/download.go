package update

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

var (
	// ErrSizeMismatch is returned when artifact byte count differs from manifest size
	// or exceeds Config.MaxArtifactBytes.
	ErrSizeMismatch = errors.New("update: artifact size mismatch")
	// ErrHashMismatch is returned when downloaded artifact SHA-256 differs from manifest.
	ErrHashMismatch = errors.New("update: artifact sha256 mismatch")
	// ErrUnsupportedArtifact is returned when no artifact matches this OS and arch.
	ErrUnsupportedArtifact = errors.New("update: no artifact matching host os/arch")
	// ErrVerificationFailed is returned when codesign, stapler or spctl validation fails.
	ErrVerificationFailed = errors.New("update: bundle verification failed")
	// ErrTeamIDMismatch is returned when downloaded bundle TeamIdentifier differs from current.
	ErrTeamIDMismatch = errors.New("update: bundle TeamIdentifier mismatch")
	// ErrNotAppBundle is returned when install is attempted from outside a signed .app bundle.
	ErrNotAppBundle = errors.New("update: current executable is not inside a .app bundle")
)

type downloadedState struct {
	release    Release
	appPath    string
	ready      bool
	stagingDir string
}

// Download downloads release's host-matching artifact over HTTPS into
// UserCacheDir()/kite-updates/<bundleid>/staging-* (bounded by release size and
// MaxArtifactBytes), verifies SHA-256 and size while streaming, extracts ZIP
// (or mounts DMG read-only) and verifies codesign + Team ID + stapler/spctl.
// On any error or context cancellation partial files are removed and no ready
// download is published.
func (u *Updater) Download(ctx context.Context, release Release, progress func(float64)) error {
	return u.downloadWithPhase(ctx, release, progress, nil)
}

func (u *Updater) downloadWithPhase(ctx context.Context, release Release, progress func(float64), phase func(string)) error {
	if err := VerifyManifest(u.pub, release); err != nil {
		return err
	}
	curVer := u.currentVersion
	if curVer != "" {
		if cmp, err := compareSemver(release.Version, curVer); err != nil || cmp <= 0 {
			if err != nil {
				return err
			}
			if cmp == 0 {
				return ErrUpToDate
			}
			return ErrDowngrade
		}
	}
	art, err := selectArtifactFor(release.Artifacts, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return err
	}
	if err := validateHTTPSURL(art.URL); err != nil {
		return err
	}
	if art.Size <= 0 || art.Size > u.maxArtifactBytes {
		return fmt.Errorf("%w: declared size %d exceeds MaxArtifactBytes %d or <= 0", ErrSizeMismatch, art.Size, u.maxArtifactBytes)
	}
	if progress != nil {
		progress(0)
	}

	baseDir := u.cacheDir
	if baseDir == "" {
		baseDir, err = os.UserCacheDir()
		if err != nil {
			return fmt.Errorf("update: locate UserCacheDir: %w", err)
		}
	}
	bundleID := u.resolvedBundleID()
	rootDir := filepath.Join(baseDir, "kite-updates", bundleID)
	if err := os.MkdirAll(rootDir, 0o700); err != nil {
		return fmt.Errorf("update: create cache root: %w", err)
	}
	stagingDir, err := os.MkdirTemp(rootDir, "staging-*")
	if err != nil {
		return fmt.Errorf("update: create staging dir: %w", err)
	}
	if err := os.Chmod(stagingDir, 0o700); err != nil {
		os.RemoveAll(stagingDir)
		return err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(stagingDir)
		}
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, art.URL, nil)
	if err != nil {
		return err
	}
	if req.URL.Scheme != "https" {
		return ErrInsecureURL
	}
	resp, err := u.httpClient().Do(req)
	if err != nil {
		return fmt.Errorf("update: download request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("update: artifact download returned HTTP %d", resp.StatusCode)
	}

	partPath := filepath.Join(stagingDir, "artifact.part")
	f, err := os.OpenFile(partPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}

	h := sha256.New()
	buf := make([]byte, 32*1024)
	var written int64
	limited := io.LimitReader(resp.Body, art.Size+1)
	for {
		if err := ctx.Err(); err != nil {
			f.Close()
			return err
		}
		n, rerr := limited.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				return werr
			}
			_, _ = h.Write(buf[:n])
			written += int64(n)
			if progress != nil {
				p := float64(written) / float64(art.Size)
				if p > 1 {
					p = 1
				}
				progress(p)
			}
		}
		if rerr != nil {
			if rerr == io.EOF {
				break
			}
			f.Close()
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("update: read artifact body: %w", rerr)
		}
	}
	if cerr := f.Close(); cerr != nil {
		return cerr
	}
	if written != art.Size {
		return fmt.Errorf("%w: received %d bytes, manifest size is %d", ErrSizeMismatch, written, art.Size)
	}
	gotSHA := hex.EncodeToString(h.Sum(nil))
	if gotSHA != art.SHA256 {
		return fmt.Errorf("%w: got %s, manifest sha256 %s", ErrHashMismatch, gotSHA, art.SHA256)
	}

	// Byte stream is intact; verify bundle contents and signature next.
	if phase != nil {
		phase("Verifying")
	}
	archivePath := filepath.Join(stagingDir, "artifact"+artifactExtFromURL(art.URL))
	if err := os.Rename(partPath, archivePath); err != nil {
		return err
	}
	appPath, err := u.extractAndVerifyApp(ctx, archivePath, art.URL, stagingDir)
	if err != nil {
		return err
	}
	if progress != nil {
		progress(1)
	}

	u.mu.Lock()
	u.dl = downloadedState{release: release, appPath: appPath, ready: true, stagingDir: stagingDir}
	u.mu.Unlock()
	ok = true
	return nil
}

// DownloadedRelease reports the verified release and extracted .app path from
// the most recent successful Download call.
func (u *Updater) DownloadedRelease() (Release, string, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.dl.release, u.dl.appPath, u.dl.ready
}

func (u *Updater) execRunner() commandRunner {
	if u.execCommand != nil {
		return u.execCommand
	}
	return defaultCommandRunner()
}

func (u *Updater) resolvedBundleID() string {
	if u.bundleID != "" {
		return sanitizeCacheComponent(u.bundleID)
	}
	if exe, err := os.Executable(); err == nil {
		if b := resolveBundleIDFromExe(exe); b != "" {
			return sanitizeCacheComponent(b)
		}
	}
	return "default"
}

func sanitizeCacheComponent(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || s == "." || s == ".." {
		return "default"
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' || c == '-' || c == '_' {
			b.WriteByte(c)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func artifactExtFromURL(raw string) string {
	u, err := url.Parse(raw)
	if err == nil {
		if strings.EqualFold(filepath.Ext(u.Path), ".dmg") {
			return ".dmg"
		}
	}
	if strings.HasSuffix(strings.ToLower(raw), ".dmg") {
		return ".dmg"
	}
	return ".zip"
}

func selectArtifactFor(arts []Artifact, goos, goarch string) (Artifact, error) {
	var exact, universal *Artifact
	for i := range arts {
		a := arts[i]
		if a.OS != goos {
			continue
		}
		if a.Arch == goarch && exact == nil {
			exact = &arts[i]
		}
		if a.Arch == "universal2" && universal == nil {
			universal = &arts[i]
		}
	}
	if exact != nil {
		return *exact, nil
	}
	if universal != nil {
		return *universal, nil
	}
	return Artifact{}, fmt.Errorf("%w: goos=%s goarch=%s", ErrUnsupportedArtifact, goos, goarch)
}

func (u *Updater) extractAndVerifyApp(ctx context.Context, archivePath, rawURL, stagingDir string) (string, error) {
	var appPath string
	var err error
	if artifactExtFromURL(rawURL) == ".dmg" {
		appPath, err = u.extractAppFromDMG(ctx, archivePath, stagingDir)
	} else {
		zr, zerr := zip.OpenReader(archivePath)
		if zerr != nil {
			return "", fmt.Errorf("update: open zip artifact: %w", zerr)
		}
		dest := filepath.Join(stagingDir, "unzipped")
		extractedRoot, xerr := extractZipFiles(zr.File, dest)
		zr.Close()
		if xerr != nil {
			return "", xerr
		}
		appPath, err = findSingleAppBundle(extractedRoot)
	}
	if err != nil {
		return "", err
	}
	verifier := u.verifier
	if verifier == nil {
		verifier = &macVerifier{runner: u.execRunner(), gatekeeperMode: gatekeeperStaplerOrSPCTL}
	}
	cur, err := u.resolveCurrentIdentity(ctx)
	if err != nil {
		return "", err
	}
	if err := verifier.VerifyBundle(ctx, appPath, cur); err != nil {
		return "", err
	}
	return appPath, nil
}

func (u *Updater) extractAppFromDMG(ctx context.Context, dmgPath, stagingDir string) (string, error) {
	runner := u.execRunner()
	mountDir := filepath.Join(stagingDir, "mnt")
	if err := os.MkdirAll(mountDir, 0o700); err != nil {
		return "", err
	}
	if out, err := runner(ctx, "hdiutil", "attach", "-nobrowse", "-readonly", "-mountpoint", mountDir, dmgPath); err != nil {
		return "", fmt.Errorf("update: hdiutil attach failed: %v: %s", err, strings.TrimSpace(string(out)))
	}
	defer func() {
		dctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_, _ = runner(dctx, "hdiutil", "detach", mountDir)
	}()
	srcApp, err := findSingleAppBundle(mountDir)
	if err != nil {
		return "", err
	}
	destApp := filepath.Join(stagingDir, "app", filepath.Base(srcApp))
	if err := copyTreeNoFollow(srcApp, destApp); err != nil {
		return "", err
	}
	return destApp, nil
}

func findSingleAppBundle(root string) (string, error) {
	var found []string
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(rootAbs)
	if err != nil {
		return "", err
	}
	var search func(dir string, depth int) error
	search = func(dir string, depth int) error {
		if depth > 3 {
			return nil
		}
		es, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, e := range es {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			// Never follow symlinks when searching for bundles.
			if e.Type()&os.ModeSymlink != 0 {
				continue
			}
			if !e.IsDir() {
				continue
			}
			full := filepath.Join(dir, e.Name())
			if strings.HasSuffix(e.Name(), ".app") {
				found = append(found, full)
				continue
			}
			if err := search(full, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	_ = entries
	if err := search(rootAbs, 0); err != nil {
		return "", err
	}
	if len(found) != 1 {
		return "", fmt.Errorf("update: expected exactly one top-level .app bundle in archive, found %d (%v)", len(found), found)
	}
	return found[0], nil
}

func extractZipReader(ra io.ReaderAt, size int64, destDir string) (string, error) {
	zr, err := zip.NewReader(ra, size)
	if err != nil {
		return "", fmt.Errorf("update: invalid zip archive: %w", err)
	}
	return extractZipFiles(zr.File, destDir)
}

func extractZipFiles(files []*zip.File, destDir string) (string, error) {
	root, err := filepath.Abs(destDir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", err
	}
	seen := make(map[string]bool, len(files))
	type symlinkSpec struct{ linkPath, target string }
	var links []symlinkSpec

	for _, f := range files {
		name := strings.ReplaceAll(f.Name, "\\", "/")
		if name == "" {
			continue
		}
		if strings.HasPrefix(name, "/") || filepath.IsAbs(name) {
			return "", fmt.Errorf("update: zip entry has absolute path %q", f.Name)
		}
		clean := filepath.Clean(filepath.FromSlash(name))
		if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return "", fmt.Errorf("update: zip-slip entry %q escapes archive root", f.Name)
		}
		target := filepath.Join(root, clean)
		if target != root && !strings.HasPrefix(target, root+string(filepath.Separator)) {
			return "", fmt.Errorf("update: zip entry %q escapes archive root", f.Name)
		}
		if seen[target] {
			return "", fmt.Errorf("update: duplicate zip entry path %q", clean)
		}
		seen[target] = true

		mode := f.Mode()
		switch {
		case mode&os.ModeSymlink != 0:
			rc, err := f.Open()
			if err != nil {
				return "", err
			}
			linkTargetBytes, err := io.ReadAll(io.LimitReader(rc, 4096))
			rc.Close()
			if err != nil {
				return "", err
			}
			linkTarget := string(linkTargetBytes)
			links = append(links, symlinkSpec{linkPath: target, target: linkTarget})
		case mode.IsDir() || strings.HasSuffix(name, "/"):
			if err := os.MkdirAll(target, 0o755); err != nil {
				return "", err
			}
		case mode.IsRegular():
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return "", err
			}
			perm := mode.Perm()
			if perm == 0 {
				perm = 0o644
			}
			rc, err := f.Open()
			if err != nil {
				return "", err
			}
			wf, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
			if err != nil {
				rc.Close()
				return "", err
			}
			_, cpErr := io.Copy(wf, rc)
			wf.Close()
			rc.Close()
			if cpErr != nil {
				return "", cpErr
			}
		default:
			return "", fmt.Errorf("update: unsupported special file type in zip entry %q", f.Name)
		}
	}

	// Second pass: create symlinks only after all files exist, never traversing symlinks
	// during file writes, and only when link target stays inside root.
	for _, l := range links {
		if filepath.IsAbs(l.target) {
			return "", fmt.Errorf("update: absolute symlink %q in archive is not allowed", l.target)
		}
		lexicalTarget := filepath.Clean(filepath.Join(filepath.Dir(l.linkPath), l.target))
		if lexicalTarget != root && !strings.HasPrefix(lexicalTarget, root+string(filepath.Separator)) {
			return "", fmt.Errorf("update: symlink %q target %q escapes archive root", l.linkPath, l.target)
		}
		// Parent directories of link must be real directories inside root.
		if err := os.MkdirAll(filepath.Dir(l.linkPath), 0o755); err != nil {
			return "", err
		}
		realParent, err := filepath.EvalSymlinks(filepath.Dir(l.linkPath))
		if err != nil || (realParent != root && !strings.HasPrefix(realParent, root+string(filepath.Separator))) {
			return "", fmt.Errorf("update: symlink parent escapes archive root for %q", l.linkPath)
		}
		if err := os.Symlink(l.target, l.linkPath); err != nil {
			return "", err
		}
	}
	return root, nil
}

func copyTreeNoFollow(src, dst string) error {
	st, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if st.Mode()&os.ModeSymlink != 0 {
		link, err := os.Readlink(src)
		if err != nil {
			return err
		}
		return os.Symlink(link, dst)
	}
	if st.IsDir() {
		if err := os.MkdirAll(dst, st.Mode().Perm()); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := copyTreeNoFollow(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("unsupported non-regular file %s during copy", src)
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, st.Mode().Perm())
	if err != nil {
		return err
	}
	_, cpErr := io.Copy(out, in)
	cerr := out.Close()
	if cpErr != nil {
		return cpErr
	}
	if cerr != nil {
		return cerr
	}
	return copyCodeSigXattrs(src, dst)
}
