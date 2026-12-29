package main

import (
	"go/ast"
	"testing"
)

func commentGroup(lines ...string) *ast.CommentGroup {
	group := &ast.CommentGroup{}
	for _, line := range lines {
		group.List = append(group.List, &ast.Comment{Text: line})
	}
	return group
}

func TestDocSummaryExperimentalRequiresFirstLine(t *testing.T) {
	if _, experimental := docSummary(nil); experimental {
		t.Fatal("nil doc comment must not be experimental")
	}
	cases := []struct {
		name string
		doc  *ast.CommentGroup
		want bool
	}{
		{
			name: "first line marker",
			doc:  commentGroup("// Experimental: Foo is experimental.", "func Foo()"),
			want: true,
		},
		{
			name: "marker in second paragraph",
			doc: commentGroup(
				"// Bar configures a component.",
				"//",
				"// Experimental: Bar is experimental.",
				"type Bar struct{}",
			),
			want: false,
		},
		{
			name: "no marker",
			doc:  commentGroup("// Baz is stable.", "func Baz()"),
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := docSummary(tc.doc); got != tc.want {
				t.Fatalf("docSummary() experimental = %v, want %v", got, tc.want)
			}
		})
	}
}
