// Command docblockwrap wraps documentation Go code snippets into standalone
// main packages (pruning unused imports and marking top-level locals used) so a
// single `go build ./...` verifies every non-no-compile snippet compiles.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

type BlockInput struct {
	ID   string `json:"id"`
	File string `json:"file"`
	Line int    `json:"line"`
	Code string `json:"code"`
}

type BlockOutput struct {
	ID       string `json:"id"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Dir      string `json:"dir"`
	Error    string `json:"error,omitempty"`
	Fragment bool   `json:"fragment"`
}

var knownImports = map[string]string{
	"app":     "github.com/amuluze/kite/app",
	"ui":      "github.com/amuluze/kite/ui",
	"update":  "github.com/amuluze/kite/update",
	"fmt":     "fmt",
	"strings": "strings",
	"strconv": "strconv",
	"time":    "time",
	"context": "context",
	"errors":  "errors",
	"os":      "os",
	"io":      "io",
	"math":    "math",
	"json":    "encoding/json",
	"http":    "net/http",
	"color":   "image/color",
	"base64":  "encoding/base64",
	"hex":     "encoding/hex",
	"sha256":  "crypto/sha256",
	"ed25519": "crypto/ed25519",
	"rand":    "crypto/rand",
	"log":     "log",
	"slices":  "slices",
	"sort":    "sort",
	"testing": "testing",
}

// splitLeadingImports extracts import clauses anywhere among top-level lines so
// they can be placed directly after `package main` (required by Go grammar even
// when a snippet writes a helper function before its import block).
func splitLeadingImports(code string) (imports string, rest string) {
	lines := strings.Split(code, "\n")
	var impLines []string
	var restLines []string
	inImportBlock := false
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		if inImportBlock {
			impLines = append(impLines, ln)
			if strings.Contains(t, ")") {
				inImportBlock = false
			}
			continue
		}
		if strings.HasPrefix(t, "import ") {
			impLines = append(impLines, ln)
			if strings.Contains(t, "(") && !strings.Contains(t[strings.Index(t, "("):], ")") {
				inImportBlock = true
			}
			continue
		}
		restLines = append(restLines, ln)
	}
	return strings.Join(impLines, "\n"), strings.Join(restLines, "\n")
}

func wrapBlock(fset *token.FileSet, b BlockInput) (*ast.File, error) {
	code := strings.ReplaceAll(b.Code, "\r\n", "\n")
	impText, bodyText := splitLeadingImports(code)
	prefix := "package main\n"
	if strings.TrimSpace(impText) != "" {
		prefix += impText + "\n"
	}
	cleanedBody := strings.TrimSpace(bodyText)
	// Strip package clause if snippet included one.
	var noPkgLines []string
	for _, ln := range strings.Split(cleanedBody, "\n") {
		if strings.HasPrefix(strings.TrimSpace(ln), "package ") {
			continue
		}
		noPkgLines = append(noPkgLines, ln)
	}
	cleanedBody = strings.TrimSpace(strings.Join(noPkgLines, "\n"))

	var f *ast.File
	inFunc := false

	// 1. Try top-level declarations after import clauses.
	fFile, errFile := parser.ParseFile(fset, b.ID+".go", prefix+cleanedBody, parser.ParseComments)
	if errFile == nil && hasAnyNonImportDecl(fFile) {
		f = fFile
	} else {
		// 2. Try statement fragment inside func main body.
		fFunc, errFunc := parser.ParseFile(fset, b.ID+".go", prefix+"func main() {\n"+cleanedBody+"\n}\n", parser.ParseComments)
		if errFunc == nil {
			f = fFunc
			inFunc = true
		} else {
			// 3. Mixed declarations + trailing statements: parse partial AST with AllErrors,
			// keep valid top-level declarations and move BadDecl spans into func main().
			srcFull := prefix + cleanedBody
			f3, _ := parser.ParseFile(fset, b.ID+".go", srcFull, parser.ParseComments|parser.AllErrors)
			if f3 == nil {
				return nil, fmt.Errorf("snippet parse failed: %v", errFunc)
			}
			var kept []ast.Decl
			var badTexts []string
			for _, d := range f3.Decls {
				if bd, ok := d.(*ast.BadDecl); ok {
					s := fset.Position(bd.Pos()).Offset
					e := fset.Position(bd.End()).Offset
					if s >= 0 && e > s && e <= len(srcFull) {
						badTexts = append(badTexts, srcFull[s:e])
					}
					continue
				}
				kept = append(kept, d)
			}
			if len(badTexts) == 0 {
				return nil, fmt.Errorf("snippet parse failed: %v", errFunc)
			}
			fb, ferr := parser.ParseFile(fset, b.ID+"_body.go", "package main\nfunc main() {\n"+strings.Join(badTexts, "\n")+"\n}\n", 0)
			if ferr != nil || len(fb.Decls) == 0 {
				return nil, fmt.Errorf("mixed snippet statements parse failed: %v", ferr)
			}
			fn := fb.Decls[0].(*ast.FuncDecl)
			f = &ast.File{Name: ast.NewIdent("main"), Decls: append(kept, fn)}
			inFunc = true
		}
	}

	if inFunc {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Name.Name != "main" || fn.Recv != nil {
				continue
			}
			var newBody []ast.Stmt
			var names []string
			for _, stmt := range fn.Body.List {
				// Wrap non-call bare expressions (like `ui.FillDim` or `ui.ThemeAccent`) in `_ = expr`.
				if es, ok := stmt.(*ast.ExprStmt); ok {
					if _, isCall := es.X.(*ast.CallExpr); !isCall {
						newBody = append(newBody, &ast.AssignStmt{
							Lhs: []ast.Expr{ast.NewIdent("_")}, Tok: token.ASSIGN, Rhs: []ast.Expr{es.X},
						})
						continue
					}
				}
				newBody = append(newBody, stmt)
				switch s := stmt.(type) {
				case *ast.AssignStmt:
					if s.Tok == token.DEFINE {
						for _, lhs := range s.Lhs {
							if id, ok := lhs.(*ast.Ident); ok && id.Name != "_" {
								names = append(names, id.Name)
							}
						}
					}
				case *ast.DeclStmt:
					if gd, ok := s.Decl.(*ast.GenDecl); ok && gd.Tok == token.VAR {
						for _, spec := range gd.Specs {
							if vs, ok := spec.(*ast.ValueSpec); ok {
								for _, nm := range vs.Names {
									if nm.Name != "_" {
										names = append(names, nm.Name)
									}
								}
							}
						}
					}
				}
			}
			for _, nm := range names {
				newBody = append(newBody, &ast.AssignStmt{
					Lhs: []ast.Expr{ast.NewIdent("_")}, Tok: token.ASSIGN, Rhs: []ast.Expr{ast.NewIdent(nm)},
				})
			}
			fn.Body.List = newBody
		}
	} else {
		hasMain := false
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "main" && fn.Recv == nil {
				hasMain = true
			}
		}
		if !hasMain {
			f.Decls = append(f.Decls, &ast.FuncDecl{
				Name: ast.NewIdent("main"),
				Type: &ast.FuncType{Params: &ast.FieldList{}},
				Body: &ast.BlockStmt{},
			})
		}
	}

	// Prune unused imports and auto-add known referenced packages.
	usedPkgs := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok {
				usedPkgs[id.Name] = true
			}
		}
		return true
	})

	existingLocal := map[string]bool{}
	var keptDecls []ast.Decl
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.IMPORT {
			keptDecls = append(keptDecls, d)
			continue
		}
		var keptSpecs []ast.Spec
		for _, sp := range gd.Specs {
			imp, ok := sp.(*ast.ImportSpec)
			if !ok {
				continue
			}
			pval, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				continue
			}
			local := path.Base(pval)
			if imp.Name != nil {
				local = imp.Name.Name
			}
			if local == "_" || local == "." {
				keptSpecs = append(keptSpecs, imp)
				continue
			}
			existingLocal[local] = true
			if usedPkgs[local] {
				keptSpecs = append(keptSpecs, imp)
			}
		}
		if len(keptSpecs) > 0 {
			gd.Specs = keptSpecs
			keptDecls = append(keptDecls, gd)
		}
	}

	var addPaths []string
	for pkgName := range usedPkgs {
		if existingLocal[pkgName] {
			continue
		}
		if p, ok := knownImports[pkgName]; ok {
			addPaths = append(addPaths, p)
		}
	}
	if len(addPaths) > 0 {
		sortStrings(addPaths)
		specs := make([]ast.Spec, 0, len(addPaths))
		for _, p := range addPaths {
			specs = append(specs, &ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(p)}})
		}
		keptDecls = append([]ast.Decl{&ast.GenDecl{Tok: token.IMPORT, Specs: specs}}, keptDecls...)
	}
	f.Decls = keptDecls
	return f, nil
}

// formatBlock wraps a snippet and formats it with the same FileSet used to parse
// it, so comment positions and line breaks stay attached to their original nodes.
func formatBlock(b BlockInput) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := wrapBlock(fset, b)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func hasAnyNonImportDecl(f *ast.File) bool {
	for _, d := range f.Decls {
		if gd, ok := d.(*ast.GenDecl); ok && gd.Tok == token.IMPORT {
			continue
		}
		return true
	}
	return false
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func main() {
	outDir := ""
	args := os.Args[1:]
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "-out" {
			outDir = args[i+1]
		}
	}
	if outDir == "" {
		fmt.Fprintln(os.Stderr, "usage: docblockwrap -out <dir>")
		os.Exit(2)
	}
	var in []BlockInput
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		fmt.Fprintln(os.Stderr, "decode stdin:", err)
		os.Exit(2)
	}
	out := make([]BlockOutput, 0, len(in))
	for _, b := range in {
		id := sanitizeID(b.ID)
		dir := filepath.Join(outDir, id)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			out = append(out, BlockOutput{ID: b.ID, File: b.File, Line: b.Line, Error: err.Error()})
			continue
		}
		src, err := formatBlock(b)
		if err != nil {
			out = append(out, BlockOutput{ID: b.ID, File: b.File, Line: b.Line, Error: err.Error()})
			continue
		}
		fpath := filepath.Join(dir, "main.go")
		if err := os.WriteFile(fpath, src, 0o644); err != nil {
			out = append(out, BlockOutput{ID: b.ID, File: b.File, Line: b.Line, Error: err.Error()})
			continue
		}
		out = append(out, BlockOutput{ID: b.ID, File: b.File, Line: b.Line, Dir: id})
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(out)
}

func sanitizeID(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			b.WriteByte(c)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}
