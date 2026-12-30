// Command kite provides project-level packaging helpers for Kite apps.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"time"

	"github.com/amuluze/kite/internal/bundle"
)

const usageText = `kite - Kite packaging CLI

Usage:
  kite build [flags] [package]
  kite dmg [flags] <App.app> [more App.app ...]
  kite notarize [flags] <App.app|file.dmg>
  kite icon [flags] <file.svg ...>
  kite vet <package> [more packages...]

build:
  Builds a pure-Go macOS .app bundle (CGO_ENABLED=0) and optionally signs it.
  With no package argument, package defaults to ".". Relative -o, -icon,
  -entitlements and -info-plist paths are resolved against -dir.
  -tags passes extra Go build tags to go build (e.g. -tags desktop).

dmg:
  Creates a compressed DMG (HFS+ by default) containing the given .app bundles
  and an /Applications symlink. Relative -o paths are resolved against -dir.

notarize:
  Submits an existing .app (via ditto zip) or .dmg to Apple notarytool with a
  bounded wait, staples and validates the ticket and runs spctl assessment.
  Credentials: --keychain-profile OR --key/--key-id/--issuer. A plaintext
  password flag is intentionally not supported to keep secrets out of ps argv.

icon:
  Compiles SVG fill geometry at build time into pure-Go ui.Path functions in a
  single .go file (no runtime XML parsing, no new dependencies, no cgo). Pure
  stroke-only shapes (fill="none") and <line> are rejected; convert strokes to
  outlines first. Colors are chosen by ui.Icon(path, size).Foreground(...).

vet:
  Checks non-test Go files for Kite reactive misuse: process-level ui.Post,
  unchecked Engine.Post / Context.Post results, background Signal.Set/Update,
  Signal writes inside Draw/DrawOver, and *ui.Node / *ui.Engine crossing
  goroutines.

Examples:
  kite build -o dist/Counter.app -name Counter -id com.example.counter -sign - ./examples/counter
  kite build -universal -sign "Developer ID Application: Org (TEAM)" -o dist/App.app .
  kite dmg -o dist/App.dmg -volname MyApp -sign "Developer ID Application: Org (TEAM)" dist/App.app
  kite notarize --keychain-profile my-profile dist/App.dmg
  kite notarize --key AuthKey.p8 --key-id KEYID --issuer ISSUER-UUID dist/App.dmg
  kite icon -o internal/icons/icons.go -pkg icons -dir assets/icons
  kite icon -o internal/icons/icons.go -check
`

// optionalBool implements a tri-state bool flag whose default representation is
// "auto" (or explicit false when configured). Supports bare -flag and -flag=false.
type optionalBool struct {
	ptr *(*bool)
}

func (b optionalBool) String() string {
	if b.ptr == nil || *b.ptr == nil {
		return "auto"
	}
	return strconv.FormatBool(**b.ptr)
}

func (b optionalBool) Set(s string) error {
	v, err := strconv.ParseBool(s)
	if err != nil {
		return err
	}
	*b.ptr = &v
	return nil
}

func (b optionalBool) IsBoolFlag() bool { return true }

func newBuildFlagSet(stderr io.Writer, opts *bundle.Options) *flag.FlagSet {
	fs := flag.NewFlagSet("kite build", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&opts.Dir, "dir", ".", "module/package working directory")
	fs.StringVar(&opts.Output, "o", "", "output .app path (relative to -dir; .app appended if omitted)")
	fs.StringVar(&opts.Name, "name", "", "CFBundleName (default derived from package or directory)")
	fs.StringVar(&opts.BundleID, "id", "", "CFBundleIdentifier (default com.kite.<name>)")
	fs.StringVar(&opts.Version, "version", "", "CFBundleShortVersionString (default 0.1.0)")
	fs.StringVar(&opts.BuildVersion, "build-version", "", "CFBundleVersion build number (default 1)")
	fs.StringVar(&opts.MinMacOS, "min-macos", "12.0", "LSMinimumSystemVersion (must be >= 12.0)")
	fs.StringVar(&opts.IconPath, "icon", "", "optional .icns file copied as AppIcon.icns (validated with iconutil)")
	fs.StringVar(&opts.SignIdentity, "sign", "", "codesign identity, or '-' for ad-hoc signing (default unsigned bundle)")
	fs.BoolVar(&opts.Universal, "universal", false, "build universal2 binary (arm64 + x86_64 merged with lipo)")
	fs.StringVar(&opts.Entitlements, "entitlements", "", "XML plist entitlements path passed to codesign --entitlements")
	fs.Var(optionalBool{ptr: &opts.HardenedRuntime}, "hardened-runtime", "codesign --options runtime (auto: true for Developer ID Application identity, else false; accepts true/false)")
	fs.Var(optionalBool{ptr: &opts.Timestamp}, "timestamp", "codesign secure --timestamp (auto: true for non-ad-hoc identity, false for unsigned or ad-hoc '-'; accepts true/false)")
	fs.StringVar(&opts.InfoPlist, "info-plist", "", "custom XML Info.plist merged under explicit flags and protected core keys")
	fs.BoolVar(&opts.LSUIElement, "lsui-element", false, "write LSUIElement=true for menu-bar/agent apps")
	fs.StringVar(&opts.DocumentTypes, "document-types", "", "CFBundleDocumentTypes inline JSON array or path to a JSON array file")
	fs.StringVar(&opts.LDFlags, "ldflags", "", "extra linker flags passed to go build -ldflags (supports -X github.com/amuluze/kite/app.Version=...)")
	fs.StringVar(&opts.Tags, "tags", "", "extra Go build tags passed to go build -tags=<tags> (e.g. desktop or desktop,sqlite)")
	return fs
}

func newDMGFlagSet(stderr io.Writer, opts *bundle.DMGOptions) *flag.FlagSet {
	fs := flag.NewFlagSet("kite dmg", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&opts.Dir, "dir", ".", "working directory for relative -o and app paths")
	fs.StringVar(&opts.Output, "o", "", "output .dmg path (relative to -dir; default <AppName>.dmg)")
	fs.StringVar(&opts.VolumeName, "volname", "", "DMG volume name (default derived from first app name)")
	fs.StringVar(&opts.FS, "fs", "HFS+", "DMG filesystem: HFS+ (default) or APFS")
	fs.StringVar(&opts.Format, "format", "UDZO", "hdiutil image format code (default UDZO)")
	fs.StringVar(&opts.SignIdentity, "sign", "", "optional DMG codesign identity ('' leaves DMG unsigned)")
	fs.Var(optionalBool{ptr: &opts.Timestamp}, "timestamp", "DMG codesign --timestamp (auto: true for non-ad-hoc identity; accepts true/false)")
	return fs
}

func newNotarizeFlagSet(stderr io.Writer, opts *bundle.NotarizeOptions) *flag.FlagSet {
	fs := flag.NewFlagSet("kite notarize", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&opts.Dir, "dir", ".", "working directory for relative target and key paths")
	fs.StringVar(&opts.KeychainProfile, "keychain-profile", "", "notarytool keychain profile name (mutually exclusive with API key flags)")
	fs.StringVar(&opts.KeyPath, "key", "", "App Store Connect API .p8 private key file path (requires -key-id and -issuer)")
	fs.StringVar(&opts.KeyID, "key-id", "", "App Store Connect API Key ID")
	fs.StringVar(&opts.Issuer, "issuer", "", "App Store Connect Issuer ID (UUID)")
	fs.DurationVar(&opts.Timeout, "timeout", 30*time.Minute, "bounded notarytool wait duration (whole seconds, e.g. 30m, 1h, 90s)")
	return fs
}

type cliFlagSpec struct {
	Command string `json:"command"`
	Name    string `json:"name"`
	Default string `json:"default"`
	Usage   string `json:"usage"`
}

func collectFlagSpecs(command string, fs *flag.FlagSet) []cliFlagSpec {
	specs := make([]cliFlagSpec, 0, 20)
	fs.VisitAll(func(f *flag.Flag) {
		specs = append(specs, cliFlagSpec{Command: command, Name: f.Name, Default: f.DefValue, Usage: f.Usage})
	})
	return specs
}

func writeFlagSpecsJSON(stdout io.Writer) int {
	var specs []cliFlagSpec
	{
		bo := bundle.Options{}
		specs = append(specs, collectFlagSpecs("build", newBuildFlagSet(io.Discard, &bo))...)
	}
	{
		do := bundle.DMGOptions{}
		specs = append(specs, collectFlagSpecs("dmg", newDMGFlagSet(io.Discard, &do))...)
	}
	{
		no := bundle.NotarizeOptions{}
		specs = append(specs, collectFlagSpecs("notarize", newNotarizeFlagSet(io.Discard, &no))...)
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(specs); err != nil {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText)
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usageText)
		return 0
	case "build":
		return runBuild(ctx, args[1:], stdout, stderr)
	case "dmg":
		return runDMG(ctx, args[1:], stdout, stderr)
	case "notarize":
		return runNotarize(ctx, args[1:], stdout, stderr)
	case "icon":
		return runIcon(args[1:], stdout, stderr)
	case "vet":
		return runVet(ctx, args[1:], stdout, stderr)
	case "__flags-json":
		return writeFlagSpecsJSON(stdout)
	default:
		fmt.Fprintf(stderr, "kite: unknown command %q\n\n%s", args[0], usageText)
		return 2
	}
}

func runBuild(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	opts := bundle.Options{}
	fs := newBuildFlagSet(stderr, &opts)
	fs.Usage = func() {
		fmt.Fprint(stderr, usageText)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "kite build: expected at most one package argument")
		return 2
	}
	if fs.NArg() == 1 {
		opts.Package = fs.Arg(0)
	}

	res, err := bundle.Build(ctx, opts)
	if err != nil {
		fmt.Fprintf(stderr, "kite build: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, res.AppPath)
	return 0
}

func runDMG(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	opts := bundle.DMGOptions{}
	fs := newDMGFlagSet(stderr, &opts)
	fs.Usage = func() {
		fmt.Fprint(stderr, usageText)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "kite dmg: expected at least one App.app path argument")
		return 2
	}
	opts.Apps = append([]string(nil), fs.Args()...)

	res, err := bundle.CreateDMG(ctx, opts)
	if err != nil {
		fmt.Fprintf(stderr, "kite dmg: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, res.DMGPath)
	return 0
}

func runNotarize(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	opts := bundle.NotarizeOptions{}
	fs := newNotarizeFlagSet(stderr, &opts)
	fs.Usage = func() {
		fmt.Fprint(stderr, usageText)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "kite notarize: expected exactly one <App.app|file.dmg> argument")
		return 2
	}
	opts.Target = fs.Arg(0)

	res, err := bundle.Notarize(ctx, opts)
	if res.SubmissionID != "" {
		fmt.Fprintf(stderr, "notary submission id: %s\n", res.SubmissionID)
	}
	if err != nil {
		fmt.Fprintf(stderr, "kite notarize: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "%s\t%s\n", res.SubmissionID, res.Status)
	return 0
}
