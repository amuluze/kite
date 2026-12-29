package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestNoCgoImportsAST walks every .go source file in the repository and checks
// imports with Go's parser AST rather than relying on CGO_ENABLED=0 alone.
func TestNoCgoImportsAST(t *testing.T) {
	fset := token.NewFileSet()
	checked := 0
	rootDir := ".." // package app lives one level below module root
	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			name := d.Name()
			if path != rootDir && (strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" || name == "dist") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		f, perr := parser.ParseFile(fset, path, data, parser.ImportsOnly)
		if perr != nil {
			t.Errorf("parse Go file %s: %v", path, perr)
			return nil
		}
		checked++
		for _, imp := range f.Imports {
			pval, uerr := strconv.Unquote(imp.Path.Value)
			if uerr == nil && pval == "C" {
				pos := fset.Position(imp.Pos())
				t.Errorf("forbidden import \"C\" in %s:%d (Kite must remain pure Go without cgo)", path, pos.Line)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 50 {
		t.Fatalf("expected to scan >50 repository .go files, scanned only %d", checked)
	}
	_ = ast.ImportSpec{}
}
