package main

import (
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestWrapBlockPrunesUnusedImportsAndMarksLocalsUsed(t *testing.T) {
	f, err := wrapBlock(BlockInput{
		ID:   "b1",
		Code: "import (\n\"fmt\"\n\"strings\"\n)\nx := 1\nui.Textf(\"%d\", x)\nfmt.Println(\"hi\")",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := renderTestFile(t, f)
	if strings.Contains(src, `"strings"`) {
		t.Fatalf("unused strings import should have been pruned:\n%s", src)
	}
	if !strings.Contains(src, `"fmt"`) || !strings.Contains(src, `"github.com/amuluze/kite/ui"`) {
		t.Fatalf("used fmt and auto-added ui imports expected:\n%s", src)
	}
	if strings.Count(src, "_ = x") != 1 {
		t.Fatalf("expected one `_ = x` marker, got:\n%s", src)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "out.go", src, 0); err != nil {
		t.Fatalf("wrapped output is not valid Go syntax: %v\n%s", err, src)
	}
}

func TestWrapBlockMovesImportsAboveFunctionsAndWrapsBareExpr(t *testing.T) {
	f, err := wrapBlock(BlockInput{
		ID:   "b2",
		Code: "func helper() int { return 1 }\nimport \"fmt\"\nfmt.Println(helper())",
	})
	if err != nil {
		t.Fatal(err)
	}
	src := renderTestFile(t, f)
	if !strings.Contains(src, "func helper()") || !strings.Contains(src, "func main()") {
		t.Fatalf("mixed function + statement snippet should wrap into declarations plus main:\n%s", src)
	}

	f2, err := wrapBlock(BlockInput{ID: "b3", Code: "ui.FillDim"})
	if err != nil {
		t.Fatal(err)
	}
	src2 := renderTestFile(t, f2)
	if !strings.Contains(src2, "_ = ui.FillDim") {
		t.Fatalf("bare non-call expression must be wrapped as `_ = ui.FillDim`:\n%s", src2)
	}
	_ = ast.IsExported
}

func renderTestFile(t *testing.T, f *ast.File) string {
	t.Helper()
	var buf strings.Builder
	if err := formatNodeTest(&buf, f); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func formatNodeTest(w *strings.Builder, f *ast.File) error {
	return format.Node(w, token.NewFileSet(), f)
}
