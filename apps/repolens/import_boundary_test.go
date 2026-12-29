package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestImportBoundary enforces RepoLens's dependency boundary across all .go
// files (including internal packages and tests): only Kite root, ui, update and
// apps/repolens/... plus standard library may be imported.
func TestImportBoundary(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}

	fset := token.NewFileSet()
	fileCount := 0
	err = filepath.WalkDir(wd, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if path != wd && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		fileCount++
		f, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			t.Errorf("parse imports of %s: %v", path, parseErr)
			return nil
		}
		for _, spec := range f.Imports {
			p, unqErr := strconv.Unquote(spec.Path.Value)
			if unqErr != nil {
				t.Errorf("%s: unquote import %s: %v", path, spec.Path.Value, unqErr)
				continue
			}
			if isAllowedRepoLensImport(p) {
				continue
			}
			t.Errorf("%s imports disallowed path %q (allowed: stdlib, kite, kite/ui, kite/update, apps/repolens/...)", path, p)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", wd, err)
	}
	if fileCount < 8 {
		t.Fatalf("import gate scanned only %d .go files in %s; expected at least 8 (wrong directory or empty scan)", fileCount, wd)
	}
}

func isAllowedRepoLensImport(p string) bool {
	if strings.HasPrefix(p, "github.com/amuluze/kite/") {
		return p == "github.com/amuluze/kite/app" ||
			p == "github.com/amuluze/kite/ui" ||
			p == "github.com/amuluze/kite/update" ||
			strings.HasPrefix(p, "github.com/amuluze/kite/ui/") ||
			strings.HasPrefix(p, "github.com/amuluze/kite/apps/repolens/")
	}
	first := strings.SplitN(p, "/", 2)[0]
	return !strings.Contains(first, ".")
}
