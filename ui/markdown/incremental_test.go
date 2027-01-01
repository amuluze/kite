package markdown

import (
	"reflect"
	"strings"
	"testing"
)

func TestIncrementalDocumentMatchesFullParse(t *testing.T) {
	cases := []string{
		"# Heading\n\nParagraph one.\n\nParagraph two continues.\n\n- item a\n\n- item b after blank\n\n```go\nfunc f() {\n",
		"plain paragraph\nsecond line\n\n> quote one\n> quote two\n\n1. ordered\n2. next\n",
		"```fence\nno close yet\nstill inside\n```\n\ntext",
		"para with **bold** and `code`\n\n| not a table |\n\n---\n\nend",
		"| a | b |\n|---|---|\n| 1 | 2 |\n",
	}
	for ci, base := range cases {
		var doc incrementalDocument
		var full string
		// Start with an initial chunk, then grow byte by byte and line by line.
		for _, chunk := range []string{base} {
			full += chunk
			got := doc.update(full)
			want := parseDocument(full)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("case %d initial mismatch:\ngot=%#v\nwant=%#v", ci, got, want)
			}
		}
		// Grow with an appended continuation that exercises last-block growth,
		// list continuation across blank lines and code fence closing.
		extras := []string{"more text", " continued", "\n\nnext paragraph", "\n\n- item c", "\nmore list?", "\n```\n\nafter", "\r\nwith crlf", "\n", "\n"}
		full2 := base
		for _, extra := range extras {
			full2 += extra
			got := doc.update(full2)
			want := parseDocument(full2)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("case %d append %q mismatch:\ngot=%#v\nwant=%#v", ci, extra, got, want)
			}
		}
		// Grow one byte at a time over a multibyte suffix.
		full3 := full2
		for _, r := range "追加中文段落\n\n- 列表\n\n结尾" {
			full3 += string(r)
			got := doc.update(full3)
			want := parseDocument(full3)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("case %d rune %q mismatch:\ngot=%#v\nwant=%#v", ci, string(r), got, want)
			}
		}
		// A replacement that is not a prefix extension parses fresh.
		replaced := "replacement\n\n- new list\n"
		got := doc.update(replaced)
		want := parseDocument(replaced)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("case %d replacement mismatch:\ngot=%#v\nwant=%#v", ci, got, want)
		}
	}
}

func TestIncrementalBlockStartsResetForReusedBlocks(t *testing.T) {
	var doc incrementalDocument
	text := "alpha\n\nbeta\n"
	doc.update(text)
	text += "\n- one\n\n- two\n"
	blocks := doc.update(text)
	if want := parseDocument(text); !reflect.DeepEqual(blocks, want) {
		t.Fatalf("list across blank line mismatch:\ngot=%#v\nwant=%#v", blocks, want)
	}
	if len(blocks) != 3 || !strings.Contains(blocks[2].raw, "one") || !strings.Contains(blocks[2].raw, "two") {
		t.Fatalf("expected list continuation block, got %#v", blocks)
	}
}
