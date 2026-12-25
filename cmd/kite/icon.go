package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/amuluze/kite/internal/iconc"
)

func newIconFlagSet(stderr io.Writer, outPath, pkg, prefix, dir, name *string, check *bool) *flag.FlagSet {
	fs := flag.NewFlagSet("kite icon", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(outPath, "o", "", "output Go file path (required)")
	fs.StringVar(pkg, "pkg", "icons", "package name for generated Go file")
	fs.StringVar(prefix, "prefix", "Icon", "exported function name prefix derived from SVG file names")
	fs.StringVar(dir, "dir", "", "directory whose top-level .svg files are compiled (non-recursive)")
	fs.StringVar(name, "name", "", "custom exported function name (single input only; must start with uppercase)")
	fs.BoolVar(check, "check", false, "verify existing -o matches generated content without writing (exit 1 on mismatch)")
	fs.Usage = func() {
		fmt.Fprint(stderr, usageText)
		fs.PrintDefaults()
	}
	return fs
}

func runIcon(args []string, stdout, stderr io.Writer) int {
	var outPath, pkg, prefix, dir, name string
	var check bool
	fs := newIconFlagSet(stderr, &outPath, &pkg, &prefix, &dir, &name, &check)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if outPath == "" {
		fmt.Fprintln(stderr, "kite icon: -o is required")
		return 2
	}
	if err := iconc.ValidatePackageName(pkg); err != nil {
		fmt.Fprintf(stderr, "kite icon: %v\n", err)
		return 2
	}

	files, err := collectIconInputs(dir, fs.Args())
	if err != nil {
		fmt.Fprintf(stderr, "kite icon: %v\n", err)
		return 1
	}
	if len(files) == 0 {
		fmt.Fprintln(stderr, "kite icon: no SVG input files (pass .svg files or -dir)")
		return 2
	}
	if name != "" {
		if len(files) != 1 {
			fmt.Fprintln(stderr, "kite icon: -name is only allowed with exactly one input SVG file")
			return 2
		}
		if err := iconc.ValidateExportedSymbol(name); err != nil {
			fmt.Fprintf(stderr, "kite icon: %v\n", err)
			return 2
		}
	} else {
		// Validate derived symbol names (and -prefix) up front as usage errors.
		seenSym := map[string]string{}
		for _, f := range files {
			sym, err := iconc.DeriveSymbolName(prefix, f)
			if err != nil {
				fmt.Fprintf(stderr, "kite icon: %v\n", err)
				return 2
			}
			if prev, dup := seenSym[sym]; dup {
				fmt.Fprintf(stderr, "kite icon: inputs %q and %q both derive exported symbol %q (use -prefix or unique names)\n", prev, f, sym)
				return 2
			}
			seenSym[sym] = f
		}
	}

	inputs := make([]iconc.Input, 0, len(files))
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintf(stderr, "kite icon: %v\n", err)
			return 1
		}
		in := iconc.Input{Name: filepath.Base(f), SVG: string(data), Source: f}
		if name != "" {
			in.Symbol = name
		}
		inputs = append(inputs, in)
	}

	data, err := iconc.BuildSource(inputs, pkg, prefix)
	if err != nil {
		fmt.Fprintf(stderr, "kite icon: %v\n", err)
		return 1
	}

	if check {
		existing, err := os.ReadFile(outPath)
		if err != nil {
			fmt.Fprintf(stderr, "kite icon: -check failed to read %s: %v (run kite icon without -check to regenerate)\n", outPath, err)
			return 1
		}
		if !bytes.Equal(existing, data) {
			fmt.Fprintf(stderr, "kite icon: %s is out of date (run kite icon without -check to regenerate)\n%s\n", outPath, diffSummary(string(existing), string(data)))
			return 1
		}
		fmt.Fprintf(stdout, "icon: up to date: %s\n", outPath)
		return 0
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		fmt.Fprintf(stderr, "kite icon: %v\n", err)
		return 1
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		fmt.Fprintf(stderr, "kite icon: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, outPath)
	return 0
}

// diffSummary returns bounded unified-style context for the first differing
// lines between existing and expected generated content.
func diffSummary(existing, generated string) string {
	ea := strings.Split(existing, "\n")
	ga := strings.Split(generated, "\n")
	n := len(ea)
	if len(ga) < n {
		n = len(ga)
	}
	first := -1
	for i := 0; i < n; i++ {
		if ea[i] != ga[i] {
			first = i
			break
		}
	}
	if first < 0 {
		if len(ea) == len(ga) {
			return ""
		}
		first = n
	}
	var b strings.Builder
	start := first - 2
	if start < 0 {
		start = 0
	}
	end := first + 6
	if end > n {
		end = n
	}
	fmt.Fprintf(&b, "--- existing (lines %d-%d of %d)\n+++ generated (lines %d-%d of %d)", start+1, end, len(ea), start+1, end, len(ga))
	for i := start; i < end; i++ {
		if ea[i] != ga[i] {
			fmt.Fprintf(&b, "\n%d - %s\n%d + %s", i+1, ea[i], i+1, ga[i])
		} else {
			fmt.Fprintf(&b, "\n%d   %s", i+1, ea[i])
		}
	}
	return b.String()
}

// collectIconInputs merges top-level .svg files from dir (if set) with positional
// paths, deduplicates by cleaned absolute path and sorts by cleaned path.
func collectIconInputs(dir string, args []string) ([]string, error) {
	byAbs := map[string]string{}
	add := func(p string) error {
		abs, err := filepath.Abs(p)
		if err != nil {
			return err
		}
		clean := filepath.Clean(p)
		if _, ok := byAbs[abs]; !ok {
			byAbs[abs] = clean
		}
		return nil
	}
	if dir != "" {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".svg") {
				continue
			}
			if err := add(filepath.Join(dir, e.Name())); err != nil {
				return nil, err
			}
		}
	}
	for _, a := range args {
		if err := add(a); err != nil {
			return nil, err
		}
	}
	out := make([]string, 0, len(byAbs))
	for _, clean := range byAbs {
		out = append(out, clean)
	}
	sort.Strings(out)
	return out, nil
}
