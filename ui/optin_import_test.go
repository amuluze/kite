package ui

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestOptInImportBoundary enforces the dependency direction of the optional
// component packages: they may import only the public core kite/ui package and
// the standard library. Reaching into private packages, the macOS backend, or
// another optional domain package fails the test.
func TestOptInImportBoundary(t *testing.T) {
	domains := []string{
		"display", "feedback", "overlay", "inputs", "navigation", "media",
		"data", "calendar", "chart", "command", "markdown", "code",
	}
	for _, domain := range domains {
		dir := filepath.Join(".", domain)
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("optional package %s missing: %v", domain, err)
		}
		parsed := 0
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
				continue
			}
			parsed++
			path := filepath.Join(dir, entry.Name())
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
			for _, spec := range file.Imports {
				importPath, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					t.Fatalf("import path in %s: %v", path, err)
				}
				if importPath == "C" {
					t.Errorf("%s imports cgo; optional packages must stay pure Go", path)
					continue
				}
				if importPath == "github.com/amuluze/kite/ui" {
					continue
				}
				first := strings.SplitN(importPath, "/", 2)[0]
				if !strings.Contains(first, ".") {
					continue // standard library
				}
				t.Errorf("%s imports forbidden package %q; optional packages may import only the public kite/ui package and the standard library", path, importPath)
			}
		}
		if parsed == 0 {
			t.Errorf("optional package %s has no Go source files", domain)
		}
	}
}
