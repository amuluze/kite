package markdown

import (
	"reflect"
	"strings"
	"testing"

	"github.com/amuluze/kite/ui"
)

func sceneTextOps(sc ui.Scene) []ui.Op {
	var out []ui.Op
	for _, op := range sc.Ops {
		if op.Kind == ui.OpText || op.Kind == ui.OpTextMono {
			out = append(out, op)
		}
	}
	return out
}

func findTextOp(sc ui.Scene, text string) (ui.Op, bool) {
	for _, op := range sceneTextOps(sc) {
		if op.Text == text {
			return op, true
		}
	}
	return ui.Op{}, false
}

func findTextOpKind(sc ui.Scene, kind ui.OpKind, text string) (ui.Op, bool) {
	for _, op := range sceneTextOps(sc) {
		if op.Kind == kind && op.Text == text {
			return op, true
		}
	}
	return ui.Op{}, false
}

func anyTextContains(sc ui.Scene, substr string) bool {
	for _, op := range sceneTextOps(sc) {
		if strings.Contains(op.Text, substr) {
			return true
		}
	}
	return false
}

func countTextOp(sc ui.Scene, text string) int {
	n := 0
	for _, op := range sceneTextOps(sc) {
		if op.Text == text {
			n++
		}
	}
	return n
}

func sceneHasColor(sc ui.Scene, kind ui.OpKind, color ui.Color) bool {
	for _, op := range sc.Ops {
		if op.Kind == kind && op.Color == color {
			return true
		}
	}
	return false
}

func sceneHasTransform(sc ui.Scene) bool {
	for _, op := range sc.Ops {
		if op.Kind == ui.OpPushTransform {
			return true
		}
	}
	return false
}

func TestParseDocumentBlocksAndDegrade(t *testing.T) {
	src := "# Title ##\n\nParagraph\nline two\n\n- a\n- b\n\n3. three\n4. four\n\n> quote\n\n```go\ncode\n```\n"
	blocks := parseDocument(src)
	wantKinds := []blockKind{blockHeading, blockParagraph, blockUnorderedList, blockOrderedList, blockQuote, blockCode}
	if len(blocks) != len(wantKinds) {
		t.Fatalf("block count = %d, want %d: %+v", len(blocks), len(wantKinds), blocks)
	}
	for i, want := range wantKinds {
		if blocks[i].kind != want {
			t.Fatalf("block %d kind = %v, want %v", i, blocks[i].kind, want)
		}
	}
	if blocks[0].level != 1 || blocks[0].raw != "Title" {
		t.Fatalf("heading = %+v, want level 1 raw Title", blocks[0])
	}
	if blocks[1].raw != "Paragraph line two" {
		t.Fatalf("paragraph raw = %q, want soft-wrapped paragraph", blocks[1].raw)
	}
	if blocks[2].raw != "a\nb" {
		t.Fatalf("unordered list raw = %q, want a\\nb", blocks[2].raw)
	}
	if blocks[3].start != 3 || blocks[3].raw != "three\nfour" {
		t.Fatalf("ordered list = %+v, want start 3 and three\\nfour", blocks[3])
	}
	if blocks[4].raw != "quote" {
		t.Fatalf("quote raw = %q", blocks[4].raw)
	}
	if blocks[5].language != "go" || blocks[5].raw != "code" {
		t.Fatalf("code block = %+v, want lang go content code", blocks[5])
	}

	// Empty and whitespace-only documents produce no blocks.
	if got := parseDocument(""); len(got) != 0 {
		t.Fatalf("empty document blocks = %+v, want none", got)
	}
	if got := parseDocument(" \n\t\r\n "); len(got) != 0 {
		t.Fatalf("blank document blocks = %+v, want none", got)
	}

	// CRLF and lone CR normalize and never leak into parsed text.
	crlf := parseDocument("# CRLF\r\n\r\nBody\r\nmore\r\n")
	if len(crlf) != 2 || crlf[0].raw != "CRLF" || crlf[1].raw != "Body more" {
		t.Fatalf("CRLF blocks = %+v", crlf)
	}
	for _, b := range crlf {
		if strings.Contains(b.raw, "\r") {
			t.Fatalf("CR leaked into block: %+v", b)
		}
	}

	// Unclosed and tilde fences consume their content rather than dropping it.
	unclosed := parseDocument("```sh\nline 1\nline 2")
	if len(unclosed) != 1 || unclosed[0].kind != blockCode || unclosed[0].language != "sh" ||
		unclosed[0].raw != "line 1\nline 2" {
		t.Fatalf("unclosed fence = %+v", unclosed)
	}
	tilde := parseDocument("~~~\ncode\n~~~")
	if len(tilde) != 1 || tilde[0].kind != blockCode || tilde[0].raw != "code" || tilde[0].language != "" {
		t.Fatalf("tilde fence = %+v", tilde)
	}

	// Thematic breaks parse as dividers rather than literal paragraphs.
	thematic := parseDocument("---\n***\n- - -")
	if len(thematic) != 3 {
		t.Fatalf("thematic break blocks = %+v, want 3", thematic)
	}
	for _, b := range thematic {
		if b.kind != blockThematic {
			t.Fatalf("thematic break parsed as %v raw %q, want blockThematic", b.kind, b.raw)
		}
	}
	seven := parseDocument("####### seven")
	if len(seven) != 1 || seven[0].kind != blockParagraph || seven[0].raw != "####### seven" {
		t.Fatalf("seven hashes = %+v", seven)
	}
	noSpace := parseDocument("#nospace")
	if len(noSpace) != 1 || noSpace[0].kind != blockParagraph {
		t.Fatalf("hash without space = %+v", noSpace)
	}

	// Indented nested list markers are folded as literal item text, not faked
	// as a second rendered list level.
	nested := parseDocument("- parent\n    - child\n- sibling")
	if len(nested) != 1 || nested[0].kind != blockUnorderedList {
		t.Fatalf("nested list blocks = %+v", nested)
	}
	if nested[0].raw != "parent - child\nsibling" {
		t.Fatalf("nested list raw = %q, want literal nested marker", nested[0].raw)
	}

	// A blank line between list items keeps one list.
	loose := parseDocument("- a\n\n- b")
	if len(loose) != 1 || loose[0].raw != "a\nb" {
		t.Fatalf("loose list = %+v", loose)
	}
}

func TestParseInlineEmphasisCodeLinksAndDegrade(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []inlineToken
	}{
		{
			name: "bold",
			src:  "**bold**",
			want: []inlineToken{{text: "bold", bold: true}},
		},
		{
			name: "italic",
			src:  "*italic*",
			want: []inlineToken{{text: "italic", italic: true}},
		},
		{
			name: "underscore italic and bold",
			src:  "_it_ and __bold__",
			want: []inlineToken{
				{text: "it", italic: true},
				{text: " and "},
				{text: "bold", bold: true},
			},
		},
		{
			name: "bold and italic",
			src:  "***both***",
			want: []inlineToken{{text: "both", bold: true, italic: true}},
		},
		{
			name: "nested emphasis",
			src:  "**bold *inner* bold**",
			want: []inlineToken{
				{text: "bold ", bold: true},
				{text: "inner", bold: true, italic: true},
				{text: " bold", bold: true},
			},
		},
		{
			name: "inline code shields markers",
			src:  "`a *b* ``c`` `",
			want: []inlineToken{{text: "a *b* ``c`` ", code: true}},
		},
		{
			name: "double backtick code with single tick",
			src:  "`` code ` tick ``",
			want: []inlineToken{{text: "code ` tick", code: true}},
		},
		{
			name: "link",
			src:  "[docs](https://example.com/docs)",
			want: []inlineToken{{text: "docs", link: true, url: "https://example.com/docs"}},
		},
		{
			name: "link with balanced parens and formatted label",
			src:  "[a **b**](https://example.com/a_(b))",
			want: []inlineToken{
				{text: "a ", link: true, url: "https://example.com/a_(b)"},
				{text: "b", bold: true, link: true, url: "https://example.com/a_(b)"},
			},
		},
		{
			name: "escaped markers",
			src:  `\*not italic\*`,
			want: []inlineToken{{text: "*not italic*"}},
		},
		{
			name: "intraword underscore stays literal",
			src:  "snake_case_name",
			want: []inlineToken{{text: "snake_case_name"}},
		},
		{
			name: "unmatched markers stay literal",
			src:  "**open *also open `tick",
			want: []inlineToken{{text: "**open *also open `tick"}},
		},
		{
			name: "image degrades to literal",
			src:  "![alt](image.png)",
			want: []inlineToken{{text: "![alt](image.png)"}},
		},
		{
			name: "empty destination degrades to literal",
			src:  "[no url]()",
			want: []inlineToken{{text: "[no url]()"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := parseInline(tc.src)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("parseInline(%q) = %+v, want %+v", tc.src, got, tc.want)
			}
		})
	}
}

func TestMarkdownRendersBlocksAndInline(t *testing.T) {
	src := strings.Join([]string{
		"# Heading 1",
		"## Heading 2",
		"### Heading 3",
		"#### Heading 4",
		"##### Heading 5",
		"###### Heading 6",
		"",
		"Paragraph with **bold** and *italic* and `inline` and [site](https://example.com).",
		"",
		"- alpha",
		"- beta",
		"",
		"3. third",
		"4. fourth",
		"",
		"> quoted **text**",
		"",
		"```go",
		`fmt.Println("hi")`,
		"```",
	}, "\n")

	var doc *ui.Node
	tt := ui.NewTester(func() {
		doc = Markdown(src)
	}, 560, 900)
	if doc == nil {
		t.Fatal("Markdown returned nil node")
	}
	sc := tt.Scene()
	if len(sc.Ops) < 20 {
		t.Fatalf("scene ops = %d, want a populated scene", len(sc.Ops))
	}
	if tt.ViewRuns() != 1 {
		t.Fatalf("view runs = %d, want 1", tt.ViewRuns())
	}
	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("untracked reads = %v", got)
	}
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Fatalf("owned writes = %v", got)
	}

	// Headings render as bold text with strictly descending sizes.
	prevSize := 0.0
	for level := 1; level <= 6; level++ {
		label := "Heading " + string(rune('0'+level))
		op, ok := findTextOp(sc, label)
		if !ok {
			t.Fatalf("heading %d text %q not painted; texts=%v", level, label, tt.Texts())
		}
		if op.FontWeight != ui.WeightBold {
			t.Fatalf("heading %d weight = %v, want bold", level, op.FontWeight)
		}
		if level > 1 && op.FontSize >= prevSize {
			t.Fatalf("heading %d size = %v, want smaller than previous %v", level, op.FontSize, prevSize)
		}
		prevSize = op.FontSize
	}

	// Paragraph inline styles: bold, italic skew, monospace inline code, link.
	boldOp, ok := findTextOp(sc, "bold")
	if !ok || boldOp.FontWeight != ui.WeightBold {
		t.Fatalf("bold op = %+v found=%v, want WeightBold", boldOp, ok)
	}
	italicOp, ok := findTextOp(sc, "italic")
	if !ok {
		t.Fatalf("italic text missing; texts=%v", tt.Texts())
	}
	if italicOp.FontWeight != ui.WeightRegular {
		t.Fatalf("italic text weight = %v, want regular emphasis (skew transform)", italicOp.FontWeight)
	}
	if !sceneHasTransform(sc) {
		t.Fatal("italic paragraph did not apply a skew transform")
	}
	if _, ok := findTextOpKind(sc, ui.OpTextMono, "inline"); !ok {
		t.Fatalf("inline code not painted as monospace; ops=%v", tt.Texts())
	}
	linkOp, ok := findTextOp(sc, "site")
	if !ok {
		t.Fatalf("link text missing; texts=%v", tt.Texts())
	}
	if linkOp.Color != ui.DefaultTheme.Accent {
		t.Fatalf("link color = %+v, want theme accent %+v", linkOp.Color, ui.DefaultTheme.Accent)
	}
	if !sceneHasColor(sc, ui.OpLine, ui.DefaultTheme.Accent) {
		t.Fatal("link underline did not use theme accent")
	}

	// Lists: bullets and ordered markers with item text.
	if got := countTextOp(sc, "•"); got != 2 {
		t.Fatalf("unordered bullets = %d, want 2", got)
	}
	for _, want := range []string{"alpha", "beta", "3.", "4.", "third", "fourth"} {
		if !tt.HasText(want) {
			t.Fatalf("list text %q missing; texts=%v", want, tt.Texts())
		}
	}

	// Quote block with themed surface and bar.
	if !anyTextContains(sc, "quoted") {
		t.Fatalf("quote text missing; texts=%v", tt.Texts())
	}
	if op, ok := findTextOp(sc, "text"); !ok || op.FontWeight != ui.WeightBold {
		t.Fatalf("quote bold op = %+v found=%v, want bold", op, ok)
	}
	if !sceneHasColor(sc, ui.OpRect, ui.DefaultTheme.Field) {
		t.Fatal("quote container did not use ThemeField")
	}
	if !sceneHasColor(sc, ui.OpRect, ui.DefaultTheme.Border) {
		t.Fatal("quote bar did not use ThemeBorder")
	}

	// Fenced code block: language label plus monospace code text.
	if !tt.HasText("go") {
		t.Fatalf("code language label missing; texts=%v", tt.Texts())
	}
	if _, ok := findTextOpKind(sc, ui.OpTextMono, `fmt.Println("hi")`); !ok {
		t.Fatalf("fenced code block not painted as monospace; texts=%v", tt.Texts())
	}
	if !sceneHasColor(sc, ui.OpRect, ui.DefaultTheme.SurfaceAlt) {
		t.Fatal("code block did not use ThemeSurfaceAlt")
	}

	// Accessibility: document group, heading and composed paragraph labels.
	if got := tt.FindAX(ui.AXRoleGroup, "Markdown document"); len(got) != 0 {
		if len(got) != 1 {
			t.Fatalf("markdown group AX nodes = %d, want 1", len(got))
		}
	} else {
		t.Fatal("markdown document AX group missing")
	}
	if got := tt.FindAX(ui.AXRoleStaticText, "Heading 1"); len(got) == 0 {
		t.Fatal("heading AX static text missing")
	}
	if got := tt.FindAX(ui.AXRoleStaticText, "Paragraph with bold and italic and inline and site."); len(got) == 0 {
		t.Fatal("composed paragraph AX static text missing")
	}
}

func TestMarkdownLinkActivationURLAndOnLink(t *testing.T) {
	var opened []string
	tt := ui.NewTester(func() {
		Markdown("[docs](https://example.com/docs)")
	}, 300, 80)
	tt.Engine().SetURLOpener(func(u string) { opened = append(opened, u) })
	tt.Click(5, 6)
	if len(opened) != 1 || opened[0] != "https://example.com/docs" {
		t.Fatalf("opened URLs = %v, want [https://example.com/docs]", opened)
	}
	// Clicking non-link space inside the same paragraph must not open.
	tt.Click(260, 6)
	if len(opened) != 1 {
		t.Fatalf("non-link click opened URL: %v", opened)
	}

	// Destinations with balanced parentheses are preserved verbatim.
	var parenURL string
	ttParen := ui.NewTester(func() {
		Markdown("[link](https://example.com/a_(b))")
	}, 300, 80)
	ttParen.Engine().SetURLOpener(func(u string) { parenURL = u })
	ttParen.Click(5, 6)
	if parenURL != "https://example.com/a_(b)" {
		t.Fatalf("parenthesized URL = %q, want https://example.com/a_(b)", parenURL)
	}

	// Options.OnLink takes over activation and bypasses the core URL opener.
	var handled []string
	opened = nil
	ttOpt := ui.NewTester(func() {
		Markdown("[guide](https://example.com/guide)", Options{
			OnLink: func(u string) { handled = append(handled, u) },
		})
	}, 300, 80)
	ttOpt.Engine().SetURLOpener(func(u string) { opened = append(opened, u) })
	ttOpt.Click(5, 6)
	if len(handled) != 1 || handled[0] != "https://example.com/guide" {
		t.Fatalf("OnLink handled = %v, want [https://example.com/guide]", handled)
	}
	if len(opened) != 0 {
		t.Fatalf("OnLink should bypass URL opener, opened=%v", opened)
	}
}

func TestMarkdownDisabledLink(t *testing.T) {
	var opened []string
	var doc *ui.Node
	tt := ui.NewTester(func() {
		doc = Markdown("[docs](https://example.com/docs)")
	}, 300, 80)
	tt.Engine().SetURLOpener(func(u string) { opened = append(opened, u) })

	if doc == nil {
		t.Fatal("Markdown returned nil node")
	}
	doc.Disabled(true)
	tt.Click(5, 6)
	if len(opened) != 0 {
		t.Fatalf("disabled markdown link opened %v", opened)
	}
	doc.Disabled(false)
	tt.Scene()
	tt.Click(5, 6)
	if len(opened) != 1 || opened[0] != "https://example.com/docs" {
		t.Fatalf("re-enabled markdown link opened %v", opened)
	}
}

func TestMarkdownThemeTokensFollowLightAndDark(t *testing.T) {
	var doc *ui.Node
	tt := ui.NewTester(func() {
		doc = Markdown("# Title\n\n> quote\n\n```go\ncode\n```\n\n[docs](https://example.com)")
	}, 420, 400)
	if doc == nil {
		t.Fatal("Markdown returned nil node")
	}

	light := ui.DefaultTheme
	sc := tt.Scene()
	if op, ok := findTextOp(sc, "Title"); !ok || op.Color != light.Text {
		t.Fatalf("light heading op = %+v found=%v, want ThemeText %+v", op, ok, light.Text)
	}
	if !sceneHasColor(sc, ui.OpRect, light.Field) {
		t.Fatal("light quote did not use ThemeField")
	}
	if !sceneHasColor(sc, ui.OpRect, light.SurfaceAlt) {
		t.Fatal("light code block did not use ThemeSurfaceAlt")
	}
	if !sceneHasColor(sc, ui.OpLine, light.Accent) {
		t.Fatal("light link underline did not use ThemeAccent")
	}
	if !sceneHasColor(sc, ui.OpTextMono, light.Text) {
		t.Fatal("light monospace code did not use ThemeText")
	}

	tt.Engine().SetTheme(ui.DarkTheme)
	sc = tt.Scene()
	dark := ui.DarkTheme
	if op, ok := findTextOp(sc, "Title"); !ok || op.Color != dark.Text {
		t.Fatalf("dark heading op = %+v found=%v, want ThemeText %+v", op, ok, dark.Text)
	}
	if !sceneHasColor(sc, ui.OpRect, dark.Field) {
		t.Fatal("dark quote did not use ThemeField")
	}
	if !sceneHasColor(sc, ui.OpRect, dark.SurfaceAlt) {
		t.Fatal("dark code block did not use ThemeSurfaceAlt")
	}
	if !sceneHasColor(sc, ui.OpLine, dark.Accent) {
		t.Fatal("dark link underline did not use ThemeAccent")
	}
	if !sceneHasColor(sc, ui.OpTextMono, dark.Text) {
		t.Fatal("dark monospace code did not use ThemeText")
	}
	if sceneHasColor(sc, ui.OpRect, light.Surface) || sceneHasColor(sc, ui.OpLine, light.Accent) {
		t.Fatal("dark theme scene retained light theme colors")
	}
}

func TestMarkdownReactiveSignalSource(t *testing.T) {
	src := ui.NewSignal("# Hello\n\nWorld")
	tt := ui.NewTester(func() {
		Markdown(src)
	}, 360, 400)
	if !tt.HasText("Hello") || !tt.HasText("World") {
		t.Fatalf("initial reactive render texts = %v", tt.Texts())
	}
	if tt.ViewRuns() != 1 {
		t.Fatalf("view runs = %d, want 1", tt.ViewRuns())
	}

	src.Set("# Changed\n\n- one\n- two")
	tt.Pump()
	sc := tt.Scene()
	if !tt.HasText("Changed") || !tt.HasText("one") || !tt.HasText("two") {
		t.Fatalf("updated reactive render texts = %v", tt.Texts())
	}
	if tt.HasText("Hello") || tt.HasText("World") {
		t.Fatalf("stale blocks remained after source update: %v", tt.Texts())
	}
	if tt.ViewRuns() != 1 {
		t.Fatalf("reactive update re-ran view: %d", tt.ViewRuns())
	}

	src.Set("")
	tt.Pump()
	if got := tt.Texts(); len(got) != 0 {
		t.Fatalf("empty reactive document texts = %v, want none", got)
	}

	src.Set("Back **again**")
	tt.Pump()
	sc = tt.Scene()
	if !anyTextContains(sc, "Back") {
		t.Fatalf("recovered texts = %v", tt.Texts())
	}
	if op, ok := findTextOp(sc, "again"); !ok || op.FontWeight != ui.WeightBold {
		t.Fatalf("recovered bold op = %+v found=%v, want bold", op, ok)
	}
	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("untracked reads = %v", got)
	}
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Fatalf("owned writes = %v", got)
	}
}

func TestMarkdownMemoAndFuncSource(t *testing.T) {
	base := ui.NewSignal("alpha")
	upper := ui.NewMemoFunc(func() string { return strings.ToUpper(base.Get()) }, nil)
	tt := ui.NewTester(func() {
		Markdown(upper)
	}, 240, 100)
	if !tt.HasText("ALPHA") {
		t.Fatalf("memo initial texts = %v", tt.Texts())
	}
	base.Set("beta")
	tt.Pump()
	if !tt.HasText("BETA") || tt.HasText("ALPHA") {
		t.Fatalf("memo updated texts = %v", tt.Texts())
	}

	ttFunc := ui.NewTester(func() {
		Markdown(func() string { return "fn text" })
	}, 240, 100)
	if !ttFunc.HasText("fn text") {
		t.Fatalf("func source texts = %v", ttFunc.Texts())
	}
}

func TestMarkdownEdgeCases(t *testing.T) {
	// Empty and blank documents still return a node but paint no text.
	var emptyDoc *ui.Node
	ttEmpty := ui.NewTester(func() {
		emptyDoc = Markdown("")
	}, 240, 120)
	if emptyDoc == nil {
		t.Fatal("empty Markdown returned nil node")
	}
	if got := ttEmpty.Texts(); len(got) != 0 {
		t.Fatalf("empty document texts = %v", got)
	}
	ttBlank := ui.NewTester(func() {
		Markdown(" \t \r\n\r\n ")
	}, 240, 120)
	if got := ttBlank.Texts(); len(got) != 0 {
		t.Fatalf("blank document texts = %v", got)
	}

	// CRLF input renders cleanly without carriage returns.
	srcCRLF := "# CRLF Title\r\n\r\nText **bold**\r\n\r\n- item\r\n"
	ttCRLF := ui.NewTester(func() {
		Markdown(srcCRLF)
	}, 320, 240)
	for _, text := range ttCRLF.Texts() {
		if strings.Contains(text, "\r") {
			t.Fatalf("CR leaked into painted text %q", text)
		}
	}
	for _, want := range []string{"CRLF Title", "bold", "item"} {
		if !ttCRLF.HasText(want) {
			t.Fatalf("CRLF render missing %q; texts=%v", want, ttCRLF.Texts())
		}
	}

	// Unsupported or malformed syntax degrades to visible literal text.
	special := strings.Join([]string{
		`\*not italic\*`,
		"snake_case_name",
		"**unclosed",
		"<b>html</b>",
		"![alt](image.png)",
		"[no url]()",
		"####### seven",
		"#nospace",
		`\# escaped heading`,
		"| a | b |",
		"- [ ] task",
		"`unmatched",
		"``code ` tick``",
		"",
		"```sh",
		"line **not bold** one",
		"line two",
	}, "\n\n")
	ttSpecial := ui.NewTester(func() {
		Markdown(special)
	}, 360, 700)
	sc := ttSpecial.Scene()
	if sceneHasTransform(sc) {
		t.Fatal("special syntax unexpectedly applied italic skew")
	}
	for _, want := range []string{
		"*not italic*",
		"snake_case_name",
		"**unclosed",
		"<b>html</b>",
		"![alt](image.png)",
		"[no url]()",
		"####### seven",
		"#nospace",
		"# escaped heading",
		"| a | b |",
		"task",
		"`unmatched",
	} {
		if !anyTextContains(sc, want) {
			t.Fatalf("degraded text %q missing; texts=%v", want, ttSpecial.Texts())
		}
	}
	if _, ok := findTextOpKind(sc, ui.OpTextMono, "code ` tick"); !ok {
		t.Fatalf("multi-backtick inline code missing; texts=%v", ttSpecial.Texts())
	}
	if _, ok := findTextOpKind(sc, ui.OpTextMono, "line **not bold** one"); !ok {
		t.Fatalf("unclosed fenced code content missing; texts=%v", ttSpecial.Texts())
	}
	if _, ok := findTextOpKind(sc, ui.OpTextMono, "line two"); !ok {
		t.Fatalf("unclosed fenced code continuation missing; texts=%v", ttSpecial.Texts())
	}
	for _, op := range sceneTextOps(sc) {
		if strings.Contains(op.Text, "not bold") && op.FontWeight == ui.WeightBold {
			t.Fatalf("markdown inside fenced code was parsed as bold: %+v", op)
		}
	}
}

func TestMarkdownWrappingAndLargeDocumentStability(t *testing.T) {
	// Long prose wraps into multiple painted lines within the available width.
	long := strings.Repeat("word ", 80)
	ttWrap := ui.NewTester(func() {
		Markdown(long)
	}, 160, 400)
	if lines := len(sceneTextOps(ttWrap.Scene())); lines < 3 {
		t.Fatalf("long paragraph painted %d text ops, want wrapped multiple lines", lines)
	}

	// A large document renders deterministically without re-running the view or
	// leaving animation/effect work queued.
	var parts []string
	for i := 0; i < 300; i++ {
		parts = append(parts, "Paragraph text with **bold** emphasis.")
	}
	large := strings.Join(parts, "\n\n")
	tt := ui.NewTester(func() {
		Markdown(large)
	}, 420, 800)
	first := tt.Scene()
	if len(first.Ops) < 100 {
		t.Fatalf("large document ops = %d, want populated", len(first.Ops))
	}
	second := tt.Scene()
	if len(first.Ops) != len(second.Ops) {
		t.Fatalf("large document scene changed between frames: %d vs %d", len(first.Ops), len(second.Ops))
	}
	if tt.ViewRuns() != 1 {
		t.Fatalf("large document view runs = %d, want 1", tt.ViewRuns())
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Fatalf("static effects = %v", got)
	}
}

func TestParseTableBlocksAndCells(t *testing.T) {
	src := "Before\n\n| 层 | 包 | 允许依赖 |\n|:---|:---:|---:|\n| 宿主 | `cmd/gax` | `a|b`、`c\\|d` |\n| 内核 | internal | sdk |\n\nAfter"
	blocks := parseDocument(src)
	if len(blocks) != 3 {
		t.Fatalf("blocks = %+v, want paragraph, table, paragraph (len %d)", blocks, len(blocks))
	}
	if blocks[0].kind != blockParagraph || blocks[1].kind != blockTable || blocks[2].kind != blockParagraph {
		t.Fatalf("block kinds = %v %v %v", blocks[0].kind, blocks[1].kind, blocks[2].kind)
	}
	header := splitTableRow("| 层 | 包 | 允许依赖 |")
	if len(header) != 3 || header[0] != "层" || header[2] != "允许依赖" {
		t.Fatalf("header cells = %#v", header)
	}
	delim := splitTableRow("|:---|:---:|---:|")
	if len(delim) != 3 {
		t.Fatalf("delimiter cells = %#v", delim)
	}
	for i, want := range []tableAlign{tableAlignLeft, tableAlignCenter, tableAlignRight} {
		got, ok := tableDelimiterAlign(delim[i])
		if !ok || got != want {
			t.Fatalf("align %d = %v ok=%v, want %v", i, got, ok, want)
		}
	}
	cells := splitTableRow("| 宿主 | `cmd/gax` | `a|b`、`c\\|d` |")
	if len(cells) != 3 || cells[0] != "宿主" || cells[1] != "`cmd/gax`" || cells[2] != "`a|b`、`c\\|d`" {
		t.Fatalf("body cells = %#v", cells)
	}

	// Tables that are only a header/delimiter still parse as a table; a
	// paragraph with pipes and a non-delimiter next line stays literal.
	headerOnly := parseDocument("| a | b |\n|---|---|")
	if len(headerOnly) != 1 || headerOnly[0].kind != blockTable {
		t.Fatalf("header-only table = %+v", headerOnly)
	}
	notTable := parseDocument("| a | b |\n| c | d |")
	if len(notTable) != 1 || notTable[0].kind != blockParagraph {
		t.Fatalf("non-delimiter pipe lines = %+v", notTable)
	}
}

func TestMarkdownRendersTableAndThematicBreak(t *testing.T) {
	src := "| 层 | 包 | 允许依赖 |\n|:---|:---:|---:|\n| 宿主 | `cmd/gax` | `sdk`、`a|b` |\n| 内核 | internal/* | 仅 sdk |\n\n---\n\nAfter table"
	var doc *ui.Node
	tt := ui.NewTester(func() {
		doc = Markdown(src)
	}, 640, 480)
	if doc == nil {
		t.Fatal("Markdown returned nil node")
	}
	tt.Scene()
	texts := tt.Texts()
	for _, want := range []string{"层", "包", "允许依赖", "宿主", "cmd/gax", "sdk", "a|b", "内核", "internal/*", "仅 sdk", "After table"} {
		if !tt.HasText(want) {
			t.Fatalf("table text %q missing; texts=%v", want, texts)
		}
	}
	if anyTextContains(tt.Scene(), "|---") || anyTextContains(tt.Scene(), ":---") {
		t.Fatalf("table delimiter row leaked as text: %v", texts)
	}
	if _, ok := findTextOpKind(tt.Scene(), ui.OpTextMono, "cmd/gax"); !ok {
		t.Fatalf("inline code in table cell not monospace; texts=%v", texts)
	}
	// The thematic break paints a 1px divider rect (border/background ops aside).
	foundDivider := false
	for _, op := range tt.Scene().Ops {
		if op.Kind == ui.OpRect && op.Rect.H <= 1 && op.Rect.W > 500 {
			foundDivider = true
			break
		}
	}
	if !foundDivider {
		t.Fatal("thematic break did not paint a full-width divider")
	}
}

func TestParseInlineStrikethroughAndTaskList(t *testing.T) {
	toks := parseInline("keep ~~struck **bold**~~ and `~~code~~`")
	struck := false
	for _, tok := range toks {
		if tok.text == "struck " || tok.text == "bold" {
			if !tok.strike {
				t.Fatalf("token %q not struck: %+v", tok.text, tok)
			}
			struck = true
		}
	}
	if !struck {
		t.Fatalf("strikethrough tokens missing: %+v", toks)
	}
	if single := parseInline("a ~ b ~~unclosed"); len(single) == 0 || single[0].strike {
		t.Fatalf("single ~ or unclosed ~~ unexpectedly struck: %+v", single)
	}
	for _, tc := range []struct {
		item    string
		checked bool
		body    string
		ok      bool
	}{
		{"[ ] todo", false, "todo", true},
		{"[x] done", true, "done", true},
		{"[X] Done", true, "Done", true},
		{"[ ]", false, "", true},
		{"[] nope", false, "", false},
		{"[y] nope", false, "", false},
	} {
		checked, body, ok := splitTaskItem(tc.item)
		if ok != tc.ok || (ok && (checked != tc.checked || body != tc.body)) {
			t.Fatalf("splitTaskItem(%q) = %v %q %v, want %v %q %v", tc.item, checked, body, ok, tc.checked, tc.body, tc.ok)
		}
	}

	src := "~~old~~ **new**\n\n- [ ] open item\n- [x] closed item"
	var doc *ui.Node
	tt := ui.NewTester(func() {
		doc = Markdown(src)
	}, 420, 320)
	if doc == nil {
		t.Fatal("Markdown returned nil node")
	}
	sc := tt.Scene()
	if !anyTextContains(sc, "old") || !anyTextContains(sc, "open item") || !anyTextContains(sc, "closed item") {
		t.Fatalf("strike/task text missing: %v", tt.Texts())
	}
	if anyTextContains(sc, "[ ]") || anyTextContains(sc, "[x]") {
		t.Fatalf("task markers leaked as text: %v", tt.Texts())
	}
	if countTextOp(sc, "✓") != 1 {
		t.Fatalf("checked task check mark count = %d, want 1; texts=%v", countTextOp(sc, "✓"), tt.Texts())
	}
	// Struck runs paint an OpLine strikethrough.
	strikeLine := false
	for _, op := range sc.Ops {
		if op.Kind == ui.OpLine && op.X2 > op.X && op.Y == op.Y2 {
			strikeLine = true
			break
		}
	}
	if !strikeLine {
		t.Fatal("strikethrough did not emit a strike line")
	}
}
