package main

import (
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestBuildInventoryMatchesGoDoc(t *testing.T) {
	if testing.Short() {
		t.Skip("go doc cross-check skipped in -short")
	}
	pkgs := []string{"github.com/amuluze/kite", "github.com/amuluze/kite/ui", "github.com/amuluze/kite/update"}
	out, err := buildInventory(pkgs)
	if err != nil {
		t.Fatalf("buildInventory failed: %v", err)
	}
	for _, p := range out.Packages {
		if len(p.Types) == 0 || len(p.Methods) == 0 {
			t.Fatalf("package %s unexpectedly empty inventory", p.ImportPath)
		}
		cmd := exec.Command("go", "doc", "-all", p.ImportPath)
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		raw, err := cmd.Output()
		if err != nil {
			t.Fatalf("go doc -all %s: %v", p.ImportPath, err)
		}
		godoc := string(raw)
		// Every AST type signature token must appear in go doc output.
		for _, ty := range p.Types {
			if !strings.Contains(godoc, "type "+ty.Name) {
				t.Fatalf("type %s missing from go doc for %s", ty.Name, p.ImportPath)
			}
		}
		for _, m := range p.Methods {
			// go doc formats multi-line signatures across lines for huge signatures;
			// collapse whitespace in both for presence check.
			collapsedDoc := strings.Join(strings.Fields(godoc), " ")
			collapsedSig := strings.Join(strings.Fields(m.Signature), " ")
			if !strings.Contains(collapsedDoc, collapsedSig) {
				t.Fatalf("AST method signature %q not found in go doc -all %s", m.Signature, p.ImportPath)
			}
		}
		// Inventory must be parseable as valid Go declarations.
		fset := token.NewFileSet()
		for _, m := range p.Methods {
			if _, err := parser.ParseFile(fset, "x.go", "package p\n"+m.Signature+" {}", 0); err != nil {
				t.Fatalf("method signature not valid Go: %s: %v", m.Signature, err)
			}
		}
	}
	_ = os.Getwd
}
