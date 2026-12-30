// Command apidump emits the exact exported symbol inventory (functions,
// receiver-qualified methods, types and exported struct fields) of given Go
// packages using go/parser and go/printer — no regex guessing.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"os/exec"
	"sort"
	"strings"
)

type TypeInfo struct {
	Name         string `json:"name"`
	Signature    string `json:"signature"`
	Kind         string `json:"kind"` // "struct", "interface", "other"
	StructBody   string `json:"struct_body,omitempty"`
	Doc          string `json:"doc,omitempty"`
	Experimental bool   `json:"experimental"`
}

type FuncInfo struct {
	Name         string `json:"name"`
	Signature    string `json:"signature"`
	Doc          string `json:"doc,omitempty"`
	Experimental bool   `json:"experimental"`
}

type MethodInfo struct {
	RecvBase     string `json:"recv_base"` // base type identifier e.g. "Window" or "Signal"
	Signature    string `json:"signature"` // "func (w *Window) Close()" exact printer output
	Name         string `json:"name"`
	Doc          string `json:"doc,omitempty"`
	Experimental bool   `json:"experimental"`
}

type FieldInfo struct {
	TypeName  string `json:"type_name"`
	FieldName string `json:"field_name"`
	Decl      string `json:"decl"` // e.g. "Width int"
	Doc       string `json:"doc,omitempty"`
	Order     int    `json:"order"` // 1-based declaration order within TypeName
}

type PackageInventory struct {
	ImportPath string       `json:"import_path"`
	Name       string       `json:"name"`
	Types      []TypeInfo   `json:"types"`
	Funcs      []FuncInfo   `json:"funcs"`
	Methods    []MethodInfo `json:"methods"`
	Fields     []FieldInfo  `json:"fields"`
}

type Output struct {
	Packages []PackageInventory `json:"packages"`
}

func exprString(fset *token.FileSet, n ast.Node) string {
	var buf bytes.Buffer
	_ = printer.Fprint(&buf, fset, n)
	return strings.Join(strings.Fields(buf.String()), " ")
}

func docSummary(doc *ast.CommentGroup) (string, bool) {
	if doc == nil {
		return "", false
	}
	text := strings.TrimSpace(doc.Text())
	lines := strings.Split(text, "\n")
	firstLine := ""
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			firstLine = line
			break
		}
	}
	var para []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			if len(para) > 0 {
				break
			}
			continue
		}
		para = append(para, line)
	}
	joined := strings.Join(para, " ")
	return joined, strings.HasPrefix(firstLine, "Experimental:")
}

// commentText flattens a doc group and an optional trailing line comment into
// one single-line summary for generated Markdown field tables.
func commentText(doc, line *ast.CommentGroup) string {
	var parts []string
	if doc != nil {
		parts = append(parts, doc.Text())
	}
	if line != nil {
		parts = append(parts, line.Text())
	}
	return strings.Join(strings.Fields(strings.Join(parts, " ")), " ")
}

func receiverBaseType(recv ast.Expr) string {
	switch t := recv.(type) {
	case *ast.StarExpr:
		return receiverBaseType(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return receiverBaseType(t.X)
	case *ast.IndexListExpr:
		return receiverBaseType(t.X)
	}
	return ""
}

func collectPackage(importPath string) (PackageInventory, error) {
	cmd := exec.Command("go", "list", "-json", importPath)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	raw, err := cmd.Output()
	if err != nil {
		return PackageInventory{}, fmt.Errorf("go list %s: %w", importPath, err)
	}
	var meta struct {
		Name    string
		Dir     string
		GoFiles []string
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&meta); err != nil {
		return PackageInventory{}, err
	}
	fset := token.NewFileSet()
	inv := PackageInventory{ImportPath: importPath, Name: meta.Name, Types: []TypeInfo{}, Funcs: []FuncInfo{}, Methods: []MethodInfo{}, Fields: []FieldInfo{}}

	for _, gf := range meta.GoFiles {
		f, err := parser.ParseFile(fset, meta.Dir+"/"+gf, nil, parser.ParseComments)
		if err != nil {
			return PackageInventory{}, err
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				cp := *d
				cp.Body = nil
				cp.Doc = nil
				doc, exp := docSummary(d.Doc)
				if d.Recv == nil {
					inv.Funcs = append(inv.Funcs, FuncInfo{
						Name: d.Name.Name, Signature: exprString(fset, &cp), Doc: doc, Experimental: exp,
					})
				} else if len(d.Recv.List) == 1 {
					base := receiverBaseType(d.Recv.List[0].Type)
					if base == "" || !ast.IsExported(base) {
						continue
					}
					inv.Methods = append(inv.Methods, MethodInfo{
						RecvBase: base, Name: d.Name.Name, Signature: exprString(fset, &cp), Doc: doc, Experimental: exp,
					})
				}
			case *ast.GenDecl:
				if d.Tok != token.TYPE {
					continue
				}
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok || !ts.Name.IsExported() {
						continue
					}
					doc, exp := docSummary(ts.Doc)
					if doc == "" {
						doc, exp = docSummary(d.Doc)
					}
					ti := TypeInfo{Name: ts.Name.Name, Kind: "other", Doc: doc, Experimental: exp}
					switch under := ts.Type.(type) {
					case *ast.StructType:
						ti.Kind = "struct"
						// Build exported-only struct literal body via printer.
						var fieldLines []string
						fieldOrder := 0
						for _, fld := range under.Fields.List {
							typeStr := exprString(fset, fld.Type)
							doc := commentText(fld.Doc, fld.Comment)
							if len(fld.Names) == 0 {
								fname := embeddedFieldName(fld.Type)
								if fname != "" && ast.IsExported(fname) {
									fieldOrder++
									fieldLines = append(fieldLines, typeStr)
									inv.Fields = append(inv.Fields, FieldInfo{TypeName: ti.Name, FieldName: fname, Decl: typeStr, Doc: doc, Order: fieldOrder})
								}
								continue
							}
							var expNames []string
							for _, nm := range fld.Names {
								if nm.IsExported() {
									fieldOrder++
									expNames = append(expNames, nm.Name)
									inv.Fields = append(inv.Fields, FieldInfo{
										TypeName: ti.Name, FieldName: nm.Name, Decl: nm.Name + " " + typeStr, Doc: doc, Order: fieldOrder,
									})
								}
							}
							if len(expNames) > 0 {
								fieldLines = append(fieldLines, strings.Join(expNames, ", ")+" "+typeStr)
							}
						}
						tparams := ""
						if ts.TypeParams != nil && len(ts.TypeParams.List) > 0 {
							var tpParts []string
							for _, tf := range ts.TypeParams.List {
								tstr := exprString(fset, tf.Type)
								for _, tn := range tf.Names {
									tpParts = append(tpParts, tn.Name+" "+tstr)
								}
							}
							tparams = "[" + strings.Join(tpParts, ", ") + "]"
						}
						ti.StructBody = "type " + ti.Name + tparams + " struct {\n"
						for _, line := range fieldLines {
							ti.StructBody += "\t" + line + "\n"
						}
						ti.StructBody += "}"
						ti.Signature = "type " + ti.Name + tparams + " struct"
					case *ast.InterfaceType:
						ti.Kind = "interface"
						assign := ""
						if ts.Assign.IsValid() {
							assign = "= "
						}
						ti.Signature = "type " + ti.Name + " " + assign + exprString(fset, ts.Type)
					default:
						assign := " "
						if ts.Assign.IsValid() {
							assign = " = "
						}
						ti.Signature = "type " + ti.Name + assign + exprString(fset, ts.Type)
					}
					inv.Types = append(inv.Types, ti)
				}
			}
		}
	}
	sort.Slice(inv.Types, func(i, j int) bool { return inv.Types[i].Name < inv.Types[j].Name })
	sort.Slice(inv.Funcs, func(i, j int) bool { return inv.Funcs[i].Name < inv.Funcs[j].Name })
	sort.Slice(inv.Methods, func(i, j int) bool {
		if inv.Methods[i].RecvBase != inv.Methods[j].RecvBase {
			return inv.Methods[i].RecvBase < inv.Methods[j].RecvBase
		}
		return inv.Methods[i].Name < inv.Methods[j].Name
	})
	sort.Slice(inv.Fields, func(i, j int) bool {
		if inv.Fields[i].TypeName != inv.Fields[j].TypeName {
			return inv.Fields[i].TypeName < inv.Fields[j].TypeName
		}
		return inv.Fields[i].FieldName < inv.Fields[j].FieldName
	})
	return inv, nil
}

func embeddedFieldName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return embeddedFieldName(t.X)
	case *ast.IndexExpr:
		return embeddedFieldName(t.X)
	}
	return ""
}

func buildInventory(pkgs []string) (Output, error) {
	out := Output{Packages: []PackageInventory{}}
	for _, p := range pkgs {
		inv, err := collectPackage(p)
		if err != nil {
			return Output{}, err
		}
		out.Packages = append(out.Packages, inv)
	}
	return out, nil
}

func main() {
	pkgs := os.Args[1:]
	if len(pkgs) == 0 {
		pkgs = []string{"github.com/amuluze/kite/app", "github.com/amuluze/kite/ui", "github.com/amuluze/kite/update"}
	}
	out, err := buildInventory(pkgs)
	if err != nil {
		fmt.Fprintln(os.Stderr, "apidump:", err)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, "apidump encode:", err)
		os.Exit(1)
	}
}
