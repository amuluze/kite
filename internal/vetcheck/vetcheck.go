// Package vetcheck implements the static checks behind `kite vet` for
// Kite reactive code: post usage, goroutine Signal writes, Draw writes and
// cross-goroutine UI handle sharing.
package vetcheck

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const uiPkgPath = "github.com/amuluze/kite/ui"

// Diagnostic is one source-level finding.
type Diagnostic struct {
	Pos     token.Position
	Code    string
	Message string
}

func (d Diagnostic) String() string {
	return fmt.Sprintf("%s:%d:%d: [%s] %s", d.Pos.Filename, d.Pos.Line, d.Pos.Column, d.Code, d.Message)
}

type listedPackage struct {
	Dir        string
	ImportPath string
	Name       string
	GoFiles    []string
	Export     string
}

func goList(ctx context.Context, dir string, extra []string, patterns []string) ([]listedPackage, error) {
	args := append([]string{"list"}, extra...)
	args = append(args, patterns...)
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("go %s failed: %w\n%s", strings.Join(args, " "), err, stderr.String())
	}
	var pkgs []listedPackage
	dec := json.NewDecoder(&out)
	for {
		var p listedPackage
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decode go list output: %w", err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs, nil
}

// Check analyzes patterns (for example "./internal/ui") relative to dir using
// `go list -deps -export` and go/types. Returned diagnostics are sorted by
// file position. A non-nil error indicates the packages could not be loaded.
func Check(ctx context.Context, dir string, patterns []string) ([]Diagnostic, error) {
	if dir == "" {
		dir = "."
	}
	if len(patterns) == 0 {
		return nil, errors.New("vetcheck: at least one package pattern is required")
	}
	roots, err := goList(ctx, dir, []string{"-json"}, patterns)
	if err != nil {
		return nil, err
	}
	deps, err := goList(ctx, dir, []string{"-deps", "-export", "-json"}, patterns)
	if err != nil {
		return nil, err
	}
	rootSet := map[string]bool{}
	for _, r := range roots {
		rootSet[r.ImportPath] = true
	}
	byImport := map[string]listedPackage{}
	for _, p := range deps {
		byImport[p.ImportPath] = p
	}
	lookup := func(path string) (io.ReadCloser, error) {
		p, ok := byImport[path]
		if !ok || p.Export == "" {
			return nil, fmt.Errorf("export data not found for %s", path)
		}
		return os.Open(p.Export)
	}
	fset := token.NewFileSet()
	imp := importer.ForCompiler(fset, "gc", lookup)

	var diags []Diagnostic
	seen := map[string]bool{}
	add := func(pos token.Position, code, msg string) {
		key := fmt.Sprintf("%s:%d:%d:%s", pos.Filename, pos.Line, pos.Column, code)
		if seen[key] {
			return
		}
		seen[key] = true
		diags = append(diags, Diagnostic{Pos: pos, Code: code, Message: msg})
	}

	sortedRoots := make([]string, 0, len(roots))
	for _, r := range roots {
		if rootSet[r.ImportPath] {
			sortedRoots = append(sortedRoots, r.ImportPath)
		}
	}
	sort.Strings(sortedRoots)

	for _, ip := range sortedRoots {
		p, ok := byImport[ip]
		if !ok || len(p.GoFiles) == 0 {
			continue
		}
		files := make([]*ast.File, 0, len(p.GoFiles))
		for _, gf := range p.GoFiles {
			path := gf
			if !filepath.IsAbs(path) {
				path = filepath.Join(p.Dir, gf)
			}
			af, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
			if err != nil {
				return nil, fmt.Errorf("parse %s: %w", path, err)
			}
			files = append(files, af)
		}
		info := &types.Info{
			Types:      map[ast.Expr]types.TypeAndValue{},
			Defs:       map[*ast.Ident]types.Object{},
			Uses:       map[*ast.Ident]types.Object{},
			Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
		typeErrCount := 0
		cfg := types.Config{
			Importer:                 imp,
			DisableUnusedImportCheck: true,
			Error: func(err error) {
				if typeErrCount < 5 {
					typeErrCount++
					if te, ok := err.(types.Error); ok {
						add(fset.Position(te.Pos), "KV000", "type error: "+te.Msg)
					}
				}
			},
		}
		_, _ = cfg.Check(ip, fset, files, info)
		for _, af := range files {
			v := &ruleVisitor{info: info, fset: fset, add: add}
			ast.Walk(v, af)
		}
	}

	sort.Slice(diags, func(i, j int) bool {
		a, b := diags[i].Pos, diags[j].Pos
		if a.Filename != b.Filename {
			return a.Filename < b.Filename
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Column != b.Column {
			return a.Column < b.Column
		}
		return diags[i].Code < diags[j].Code
	})
	return diags, nil
}

type ruleVisitor struct {
	info  *types.Info
	fset  *token.FileSet
	add   func(token.Position, string, string)
	stack []ast.Node
}

func (v *ruleVisitor) Visit(n ast.Node) ast.Visitor {
	if n == nil {
		v.stack = v.stack[:len(v.stack)-1]
		return nil
	}
	v.stack = append(v.stack, n)
	v.check(n)
	return v
}

func (v *ruleVisitor) posOf(n ast.Node) token.Position {
	return v.fset.Position(n.Pos())
}

func (v *ruleVisitor) ancestorsHas(match func(ast.Node) bool) bool {
	for i := len(v.stack) - 2; i >= 0; i-- {
		if match(v.stack[i]) {
			return true
		}
	}
	return false
}

func isKiteUISelector(sel *types.Selection, names ...string) bool {
	if sel == nil || sel.Obj() == nil || sel.Obj().Pkg() == nil {
		return false
	}
	if sel.Obj().Pkg().Path() != uiPkgPath {
		return false
	}
	name := sel.Obj().Name()
	for _, want := range names {
		if name == want {
			return true
		}
	}
	return false
}

func isSignalSetOrUpdate(info *types.Info, e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	selExpr, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	sel := info.Selections[selExpr]
	if !isKiteUISelector(sel, "Set", "Update") {
		return false
	}
	recv := sel.Recv()
	recv = types.Unalias(recv)
	if ptr, ok := recv.(*types.Pointer); ok {
		recv = types.Unalias(ptr.Elem())
	}
	named, ok := recv.(*types.Named)
	return ok && named.Obj() != nil && strings.HasPrefix(named.Obj().Name(), "Signal")
}

func isDrawOrDrawOverCall(n ast.Node, info *types.Info) bool {
	call, ok := n.(*ast.CallExpr)
	if !ok {
		return false
	}
	selExpr, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	return isKiteUISelector(info.Selections[selExpr], "Draw", "DrawOver")
}

func isNodeOrEngineType(t types.Type) bool {
	if t == nil {
		return false
	}
	t = types.Unalias(t)
	ptr, ok := t.(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok || named.Obj() == nil || named.Obj().Pkg() == nil {
		return false
	}
	return named.Obj().Pkg().Path() == uiPkgPath && (named.Obj().Name() == "Node" || named.Obj().Name() == "Engine")
}

func (v *ruleVisitor) check(n ast.Node) {
	switch node := n.(type) {
	case *ast.CallExpr:
		// KV101: process-level ui.Post(...)
		if selExpr, ok := node.Fun.(*ast.SelectorExpr); ok && selExpr.Sel.Name == "Post" {
			if ident, ok := selExpr.X.(*ast.Ident); ok {
				if pn, ok := v.info.Uses[ident].(*types.PkgName); ok && pn.Imported().Path() == uiPkgPath {
					v.add(v.posOf(node), "KV101", "禁止使用进程级 ui.Post，请使用目标窗口的 Engine.Post 或 Context.Post 并检查返回值")
				}
			}
		}
		// KV102: unchecked Engine.Post / Context.Post return value
		if selExpr, ok := node.Fun.(*ast.SelectorExpr); ok && isKiteUISelector(v.info.Selections[selExpr], "Post") {
			recvType := types.Unalias(v.info.Selections[selExpr].Recv())
			if ptr, ok := recvType.(*types.Pointer); ok {
				recvType = types.Unalias(ptr.Elem())
			}
			named, _ := recvType.(*types.Named)
			if named != nil && (named.Obj().Name() == "Engine" || named.Obj().Name() == "Context") {
				unchecked := false
				if len(v.stack) >= 2 {
					switch p := v.stack[len(v.stack)-2].(type) {
					case *ast.ExprStmt:
						unchecked = true
					case *ast.DeferStmt:
						unchecked = true
					case *ast.AssignStmt:
						if len(p.Lhs) == 1 {
							if id, ok := p.Lhs[0].(*ast.Ident); ok && id.Name == "_" {
								unchecked = true
							}
						}
					}
				}
				if unchecked {
					v.add(v.posOf(node), "KV102", "Engine.Post / Context.Post 返回值未检查（引擎关闭时返回 false，应退出投递泵）")
				}
			}
		}
		// KV103: Signal.Set/Update in background goroutine or time.AfterFunc
		if isSignalSetOrUpdate(v.info, node) {
			if v.ancestorsHas(func(a ast.Node) bool {
				switch x := a.(type) {
				case *ast.GoStmt:
					return true
				case *ast.CallExpr:
					if selExpr, ok := x.Fun.(*ast.SelectorExpr); ok && selExpr.Sel.Name == "AfterFunc" {
						if id, ok := selExpr.X.(*ast.Ident); ok {
							if pn, ok := v.info.Uses[id].(*types.PkgName); ok && pn.Imported().Path() == "time" {
								return true
							}
						}
					}
				}
				return false
			}) {
				v.add(v.posOf(node), "KV103", "禁止在后台 goroutine 中直接调用 Signal.Set/Update，请通过目标 Engine.Post 回到 UI 线程")
			}
			// KV104: Set/Update inside Draw / DrawOver callback
			if v.ancestorsHas(func(a ast.Node) bool { return isDrawOrDrawOverCall(a, v.info) }) {
				v.add(v.posOf(node), "KV104", "禁止在 Draw/DrawOver 回调中调用 Signal.Set/Update，请用 Peek 读取并在 Effect 或外部事件中更新后 Repaint")
			}
		}
	case *ast.GoStmt:
		// KV105: *ui.Node / *ui.Engine captured or passed into a goroutine
		for _, arg := range node.Call.Args {
			if isNodeOrEngineType(v.info.TypeOf(arg)) {
				v.add(v.posOf(arg), "KV105", "禁止将 *ui.Node / *ui.Engine 跨 goroutine 传递，请只传递纯 Go 数据与 Engine.Post 回调")
			}
		}
		ast.Inspect(node.Call, func(inner ast.Node) bool {
			lit, ok := inner.(*ast.FuncLit)
			if !ok {
				return true
			}
			ast.Inspect(lit.Body, func(bn ast.Node) bool {
				id, ok := bn.(*ast.Ident)
				if !ok {
					return true
				}
				obj := v.info.Uses[id]
				if obj == nil || (obj.Pos() >= lit.Pos() && obj.Pos() <= lit.End()) {
					return true
				}
				if isNodeOrEngineType(obj.Type()) {
					v.add(v.posOf(id), "KV105", "禁止在 goroutine 闭包中捕获 *ui.Node / *ui.Engine，请改用纯 Go 数据与 Engine.Post")
				}
				return true
			})
			return false
		})
	}
}
