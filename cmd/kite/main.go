// Command kite provides project-level packaging helpers for Kite apps.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/amuluze/kite/internal/bundle"
)

const usageText = `kite - Kite packaging CLI

Usage:
  kite build [flags] [package]

Builds a pure-Go macOS .app bundle (CGO_ENABLED=0). With no package argument,
package defaults to ".". Relative -o and -icon paths are resolved against -dir.

Example:
  kite build -o dist/Counter.app -name Counter -id com.example.counter -sign - ./examples/counter
  kite build -universal -o dist/Universal.app ./examples/counter
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText)
		return 2
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usageText)
		return 0
	case "build":
	default:
		fmt.Fprintf(stderr, "kite: unknown command %q\n\n%s", args[0], usageText)
		return 2
	}

	fs := flag.NewFlagSet("kite build", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, usageText)
		fs.PrintDefaults()
	}
	opts := bundle.Options{}
	fs.StringVar(&opts.Dir, "dir", ".", "module/package working directory")
	fs.StringVar(&opts.Output, "o", "", "output .app path (relative to -dir; .app appended if omitted)")
	fs.StringVar(&opts.Name, "name", "", "CFBundleName (default derived from package or directory)")
	fs.StringVar(&opts.BundleID, "id", "", "CFBundleIdentifier (default com.kite.<name>)")
	fs.StringVar(&opts.Version, "version", "", "CFBundleShortVersionString (default 0.1.0)")
	fs.StringVar(&opts.BuildVersion, "build-version", "", "CFBundleVersion build number (default 1)")
	fs.StringVar(&opts.MinMacOS, "min-macos", "", "optional LSMinimumSystemVersion, e.g. 12.0")
	fs.StringVar(&opts.IconPath, "icon", "", "optional .icns file copied as AppIcon.icns")
	fs.StringVar(&opts.SignIdentity, "sign", "", "codesign identity, or '-' for ad-hoc signing (default unsigned bundle)")
	fs.BoolVar(&opts.Universal, "universal", false, "build universal2 binary (arm64 + x86_64 merged with lipo)")

	if err := fs.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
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

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	res, err := bundle.Build(ctx, opts)
	if err != nil {
		fmt.Fprintf(stderr, "kite build: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, res.AppPath)
	return 0
}
