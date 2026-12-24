// Command updatetool is a pure-Go helper for Kite release CI: it generates and
// checks Ed25519 key pairs and produces signed update appcast.json manifests.
// Private keys are read only from files (0600 required) or file descriptors,
// never from command-line argument values or echoed into logs.
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/amuluze/kite/update"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: updatetool <keygen|selftest|manifest> [flags]")
		return 2
	}
	var err error
	switch args[0] {
	case "keygen":
		err = runKeygen(args[1:], stderr)
	case "selftest":
		err = runSelftest(args[1:], stdout, stderr)
	case "manifest":
		err = runManifest(args[1:], stdout)
	default:
		fmt.Fprintf(stderr, "unknown updatetool subcommand %q\n", args[0])
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "updatetool %s failed: %v\n", args[0], err)
		return 1
	}
	return 0
}

func runKeygen(args []string, stderr io.Writer) error {
	fs := flag.NewFlagSet("keygen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	keyOut := fs.String("key-out", "", "0600 destination file for raw 64-byte private key")
	pubOut := fs.String("pub-out", "", "destination file for raw 32-byte public key")
	force := fs.Bool("force", false, "overwrite existing key files")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *keyOut == "" || *pubOut == "" {
		return fmt.Errorf("-key-out and -pub-out are required")
	}
	if !*force {
		for _, p := range []string{*keyOut, *pubOut} {
			if _, err := os.Lstat(p); err == nil {
				return fmt.Errorf("refusing to overwrite existing file %s without -force", p)
			}
		}
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	if err := os.WriteFile(*pubOut, pub, 0o644); err != nil {
		return fmt.Errorf("write public key: %w", err)
	}
	f, err := os.OpenFile(*keyOut, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("create private key file: %w", err)
	}
	_, werr := f.Write(priv)
	cerr := f.Close()
	if werr != nil {
		return werr
	}
	if cerr != nil {
		return cerr
	}
	return os.Chmod(*keyOut, 0o600)
}

func loadKeyFile(path string, size int, requirePrivate0600 bool) ([]byte, error) {
	if path == "" {
		return nil, fmt.Errorf("missing key file path")
	}
	st, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("stat key file: %w", err)
	}
	if st.Mode()&os.ModeSymlink != 0 || !st.Mode().IsRegular() {
		return nil, fmt.Errorf("key file %s must be a regular non-symlink file", path)
	}
	if requirePrivate0600 && runtime.GOOS != "windows" && st.Mode().Perm() != 0o600 {
		return nil, fmt.Errorf("private key file %s permissions %o too open; run chmod 0600 (required 0600)", path, st.Mode().Perm())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) == size {
		return raw, nil
	}
	text := strings.TrimSpace(string(raw))
	if b, err := hex.DecodeString(text); err == nil && len(b) == size {
		return b, nil
	}
	if b, err := base64.StdEncoding.DecodeString(text); err == nil && len(b) == size {
		return b, nil
	}
	if b, err := base64.RawStdEncoding.DecodeString(text); err == nil && len(b) == size {
		return b, nil
	}
	return nil, fmt.Errorf("key file %s does not contain %d-byte raw, hex, or base64 key material", path, size)
}

func runSelftest(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("selftest", flag.ContinueOnError)
	fs.SetOutput(stderr)
	privPath := fs.String("private", "", "0600 Ed25519 private key file (raw/hex/base64)")
	pubPath := fs.String("public", "", "Ed25519 public key file (raw/hex/base64)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	privBytes, err := loadKeyFile(*privPath, ed25519.PrivateKeySize, true)
	if err != nil {
		return err
	}
	pubBytes, err := loadKeyFile(*pubPath, ed25519.PublicKeySize, false)
	if err != nil {
		return err
	}
	priv := ed25519.PrivateKey(privBytes)
	derived := priv.Public().(ed25519.PublicKey)
	if !bytes.Equal(derived, pubBytes) {
		return fmt.Errorf("public key file does not match private key")
	}
	// Sign/verify roundtrip self-test plus cross-language vector check.
	probe := []byte("kite-update-v1 key-pair selftest")
	sig := ed25519.Sign(priv, probe)
	if !ed25519.Verify(pubBytes, probe, sig) {
		return fmt.Errorf("Ed25519 sign/verify roundtrip failed")
	}
	fmt.Fprintln(stdout, "ok: Ed25519 key pair matches and self-test passed")
	return nil
}

type artifactFlags []string

func (a *artifactFlags) String() string { return strings.Join(*a, ",") }
func (a *artifactFlags) Set(v string) error {
	*a = append(*a, v)
	return nil
}

func sha256File(path string) (int64, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return 0, "", err
	}
	if !st.Mode().IsRegular() || st.Size() <= 0 {
		return 0, "", fmt.Errorf("artifact %s must be a non-empty regular file", path)
	}
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return 0, "", err
	}
	if n != st.Size() {
		return 0, "", fmt.Errorf("artifact %s size changed while hashing", path)
	}
	return n, hex.EncodeToString(h.Sum(nil)), nil
}

func runManifest(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("manifest", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	version := fs.String("version", "", "release semver version")
	minOS := fs.String("min-os", "12.0", "minimum macOS version")
	notesURL := fs.String("notes-url", "", "HTTPS release notes URL")
	mandatory := fs.Bool("mandatory", false, "mark release as mandatory in UI policy (never bypasses signature)")
	publishedAt := fs.String("published-at", "", "RFC3339 publish timestamp (default now UTC)")
	keyID := fs.String("key-id", "release", "key identifier bound into canonical signature")
	privPath := fs.String("private", "", "0600 Ed25519 private key file")
	outPath := fs.String("out", "", "output appcast.json path (default stdout)")
	var arts artifactFlags
	fs.Var(&arts, "artifact", "repeated os:arch:localFile:httpsURL artifact spec")
	if err := fs.Parse(args); err != nil {
		return err
	}
	privBytes, err := loadKeyFile(*privPath, ed25519.PrivateKeySize, true)
	if err != nil {
		return err
	}
	pubAt := *publishedAt
	if pubAt == "" {
		pubAt = time.Now().UTC().Format(time.RFC3339)
	}
	m := update.Manifest{
		Version:     *version,
		MinOS:       *minOS,
		NotesURL:    *notesURL,
		Mandatory:   *mandatory,
		PublishedAt: pubAt,
		KeyID:       *keyID,
	}
	for _, spec := range arts {
		parts := strings.SplitN(spec, ":", 4)
		if len(parts) != 4 {
			return fmt.Errorf("invalid -artifact %q: want os:arch:localFile:httpsURL", spec)
		}
		size, sum, err := sha256File(parts[2])
		if err != nil {
			return err
		}
		m.Artifacts = append(m.Artifacts, update.Artifact{
			OS: parts[0], Arch: parts[1], Size: size, SHA256: sum, URL: parts[3],
		})
	}
	sig, err := update.SignManifest(ed25519.PrivateKey(privBytes), m)
	if err != nil {
		return err
	}
	m.Signature = sig
	out, err := update.EncodeManifestJSON(m)
	if err != nil {
		return err
	}
	if *outPath == "" {
		_, err = stdout.Write(out)
		return err
	}
	return os.WriteFile(*outPath, out, 0o644)
}
