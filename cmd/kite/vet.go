package main

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/amuluze/kite/internal/vetcheck"
)

func runVet(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "kite vet: at least one package pattern is required (for example ./internal/ui)")
		return 2
	}
	for _, a := range args {
		if a == "-h" || a == "--help" {
			fmt.Fprint(stdout, vetUsageText)
			return 0
		}
		if strings.HasPrefix(a, "-") {
			fmt.Fprintf(stderr, "kite vet: unknown flag %q\n", a)
			return 2
		}
	}
	diags, err := vetcheck.Check(ctx, ".", args)
	if err != nil {
		fmt.Fprintf(stderr, "kite vet: %v\n", err)
		return 2
	}
	if len(diags) == 0 {
		fmt.Fprintln(stdout, "kite vet: ok")
		return 0
	}
	for _, d := range diags {
		fmt.Fprintln(stderr, d.String())
	}
	fmt.Fprintf(stderr, "kite vet: %d issue(s) found\n", len(diags))
	return 1
}

const vetUsageText = `Usage:
  kite vet <package-pattern> [more patterns...]

Checks Kite reactive code in non-test Go files of the named packages:
  KV101  process-level ui.Post (use target Engine.Post or Context.Post)
  KV102  unchecked Engine.Post / Context.Post return value
  KV103  Signal.Set / Signal.Update inside background goroutines or AfterFunc
  KV104  Signal.Set / Signal.Update inside Draw / DrawOver callbacks
  KV105  *ui.Node / *ui.Engine passed or captured across goroutines
Exits 0 when clean, 1 when issues are found, 2 on usage or load error.
`
