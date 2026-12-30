package main

import (
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func wrapTestBlock(t *testing.T, b BlockInput) string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := wrapBlock(fset, b)
	if err != nil {
		t.Fatal(err)
	}
	var buf strings.Builder
	if err := format.Node(&buf, fset, f); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestWrapBlockPrunesUnusedImportsAndMarksLocalsUsed(t *testing.T) {
	src := wrapTestBlock(t, BlockInput{
		ID:   "b1",
		Code: "import (\n\"fmt\"\n\"strings\"\n)\nx := 1\nui.Textf(\"%d\", x)\nfmt.Println(\"hi\")",
	})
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
	src := wrapTestBlock(t, BlockInput{
		ID:   "b2",
		Code: "func helper() int { return 1 }\nimport \"fmt\"\nfmt.Println(helper())",
	})
	if !strings.Contains(src, "func helper()") || !strings.Contains(src, "func main()") {
		t.Fatalf("mixed function + statement snippet should wrap into declarations plus main:\n%s", src)
	}

	src2 := wrapTestBlock(t, BlockInput{ID: "b3", Code: "ui.FillDim"})
	if !strings.Contains(src2, "_ = ui.FillDim") {
		t.Fatalf("bare non-call expression must be wrapped as `_ = ui.FillDim`:\n%s", src2)
	}
	_ = ast.IsExported
}

func TestFormatBlockKeepsInlineCommentPositions(t *testing.T) {
	src, err := formatBlock(BlockInput{
		ID:   "comments",
		Code: "selected := 0\n_ = []int{1 /* one */, 2}\n// 打开业务重命名\n_ = selected",
	})
	if err != nil {
		t.Fatal(err)
	}
	out := string(src)
	if !strings.Contains(out, "1 /* one */, 2") {
		t.Fatalf("inline comment moved away from its composite literal element:\n%s", out)
	}
	if !strings.Contains(out, "// 打开业务重命名") {
		t.Fatalf("line comment missing from formatted block:\n%s", out)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "out.go", out, 0); err != nil {
		t.Fatalf("formatted output is not valid Go syntax: %v\n%s", err, out)
	}
}
