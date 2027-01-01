package markdown

import (
	"slices"
	"strconv"
	"strings"

	"github.com/amuluze/kite/ui"
)

// Options configures a Markdown component.
type Options struct {
	// OnLink overrides how Markdown links handle their destination.
	// When nil, links are rendered with ui.URLLinkSpan and activate through the
	// Engine URL opener (installed with Engine.SetURLOpener), leaving URL opening
	// policy to the core runtime. When set, clicking a link calls OnLink with the
	// destination URL instead.
	OnLink func(url string)
}

// Markdown renders a lightweight, pure-Go subset of Markdown built
// only on the public ui package. It supports ATX headings (# through ######),
// paragraphs, bold and italic emphasis, unordered and ordered lists, block
// quotes, fenced code blocks, GFM pipe tables (with column alignment and
// inline cells), GFM task lists and strikethrough, thematic break dividers,
// inline code (monospace), and inline links. Unsupported syntax degrades to
// literal text. source accepts anything
// implementing ui.StringValue (a static string, func() string, *ui.Signal[string]
// or *ui.Memo[string]); reactive sources rebuild only the rendered blocks when
// their text changes.
func Markdown[V ui.StringValue](source V, opts ...Options) *ui.Node {
	opt := mergeOptions(opts)
	m := ui.DefaultTheme.Metrics

	root := ui.Column().
		FillWidth().
		Align(ui.AlignStretch).
		Gap(nonNegative(m.SpaceSM)).
		Foreground(ui.ThemeText)
	root.Role(ui.AXRoleGroup).AccessibilityLabel("Markdown document")

	if src, ok := any(source).(string); ok {
		blocks := parseDocument(src)
		root.Children(func() {
			for _, b := range blocks {
				renderBlock(b, opt, m)
			}
		})
		return root
	}

	read := stringReader(source)
	root.Children(func() {
		var doc incrementalDocument
		blocks := ui.NewMemoFunc(func() []blockItem {
			return doc.update(read())
		}, slices.Equal)
		ui.Each(blocks,
			func(b blockItem) blockItem { return b },
			func(b blockItem) { renderBlock(b, opt, m) },
		)
	})
	return root
}

func mergeOptions(opts []Options) Options {
	var out Options
	for _, o := range opts {
		if o.OnLink != nil {
			out.OnLink = o.OnLink
		}
	}
	return out
}

func stringReader[V ui.StringValue](source V) func() string {
	switch x := any(source).(type) {
	case string:
		return func() string { return x }
	case func() string:
		return x
	case *ui.Signal[string]:
		return x.Get
	case *ui.Memo[string]:
		return x.Get
	default:
		panic("markdown: unsupported source type")
	}
}

type inlineBase struct {
	fontSize float64
	weight   ui.FontWeight
}

func (b inlineBase) size(m ui.ThemeMetrics) float64 {
	if b.fontSize > 0 {
		return b.fontSize
	}
	return bodySize(m)
}

func renderBlock(b blockItem, opt Options, m ui.ThemeMetrics) *ui.Node {
	var n *ui.Node
	switch b.kind {
	case blockHeading:
		n = renderHeading(b, opt, m)
	case blockUnorderedList, blockOrderedList:
		n = renderList(b, opt, m)
	case blockQuote:
		n = renderQuote(b, opt, m)
	case blockCode:
		n = renderCodeBlock(b, opt, m)
	case blockTable:
		n = renderTable(b, opt, m)
	case blockThematic:
		n = ui.Column().FillWidth().Height(1).Background(ui.ThemeBorder)
	default:
		n = renderParagraph(b, opt, m)
	}
	if n != nil {
		n.NoShrink(true)
	}
	return n
}

func renderParagraph(b blockItem, opt Options, m ui.ThemeMetrics) *ui.Node {
	base := inlineBase{fontSize: bodySize(m), weight: ui.WeightRegular}
	n := renderInline(b.raw, base, opt, m)
	n.Role(ui.AXRoleStaticText).AccessibilityLabel(plainInline(b.raw))
	return n
}

func renderHeading(b blockItem, opt Options, m ui.ThemeMetrics) *ui.Node {
	size := headingFontSize(b.level, m)
	base := inlineBase{fontSize: size, weight: ui.WeightBold}
	n := renderInline(b.raw, base, opt, m)
	n.Role(ui.AXRoleStaticText).AccessibilityLabel(plainInline(b.raw))
	return n
}

func renderList(b blockItem, opt Options, m ui.ThemeMetrics) *ui.Node {
	items := strings.Split(b.raw, "\n")
	ordered := b.kind == blockOrderedList
	gap := nonNegative(m.SpaceXS)
	bulletGap := nonNegative(m.SpaceXS)
	bulletWidth := nonNegative(m.SpaceMD)

	return ui.Column().
		FillWidth().
		Gap(gap).
		Children(func() {
			for i, item := range items {
				marker := "•"
				if ordered {
					marker = strconv.Itoa(b.start+i) + "."
				}
				checked, taskBody, isTask := splitTaskItem(item)
				if isTask {
					item = taskBody
				}
				ui.Row().
					FillWidth().
					Align(ui.AlignStart).
					Gap(bulletGap).
					Children(func() {
						if isTask {
							w := ui.Row().Width(bulletWidth).NoShrink().MarginLTRB(0, 2, 0, 0)
							w.Children(func() {
								taskCheckbox(checked, m)
							})
						} else {
							ui.Text(marker).
								Foreground(ui.ThemeMuted).
								MinWidth(bulletWidth)
						}
						base := inlineBase{fontSize: bodySize(m), weight: ui.WeightRegular}
						n := renderInline(item, base, opt, m)
						n.Role(ui.AXRoleStaticText).AccessibilityLabel(plainInline(item))
					})
			}
		})
}

// splitTaskItem recognizes the GFM task-list marker at the start of a list
// item ("[ ] task", "[x] task", "[X] task") and returns the remaining text.
func splitTaskItem(item string) (checked bool, body string, ok bool) {
	s := strings.TrimSpace(item)
	if len(s) < 3 || s[0] != '[' || s[2] != ']' {
		return false, "", false
	}
	switch s[1] {
	case ' ':
		checked = false
	case 'x', 'X':
		checked = true
	default:
		return false, "", false
	}
	if len(s) == 3 {
		return checked, "", true
	}
	if s[3] != ' ' && s[3] != '\t' {
		return false, "", false
	}
	return checked, strings.TrimSpace(s[4:]), true
}

func taskCheckbox(checked bool, m ui.ThemeMetrics) *ui.Node {
	box := ui.Column().Width(12).Height(12).Radius(3).NoShrink().
		Align(ui.AlignCenter).Justify(ui.JustifyCenter)
	if checked {
		box.Background(ui.ThemeAccent).Border(1, ui.ThemeAccent)
		box.Children(func() {
			fs := captionSize(m) - 3
			if fs < 8 {
				fs = 8
			}
			ui.Text("✓").FontSize(fs).Bold().Foreground(ui.ThemeOnAccent)
		})
	} else {
		box.Background(ui.ThemeField).Border(1, ui.ThemeBorder)
	}
	return box
}

func renderQuote(b blockItem, opt Options, m ui.ThemeMetrics) *ui.Node {
	inner := parseDocument(b.raw)
	spaceSM := nonNegative(m.SpaceSM)
	spaceXS := nonNegative(m.SpaceXS)
	return ui.Row().
		FillWidth().
		Align(ui.AlignStretch).
		Background(ui.ThemeField).
		Radius(nonNegative(m.RadiusSmall)).
		Pad(spaceSM).
		Gap(spaceSM).
		Children(func() {
			ui.Column().
				Width(3).
				Background(ui.ThemeBorder)
			ui.Column().
				FillWidth().
				Gap(spaceXS).
				Children(func() {
					for _, ib := range inner {
						renderBlock(ib, opt, m)
					}
				})
		})
}

func renderCodeBlock(b blockItem, opt Options, m ui.ThemeMetrics) *ui.Node {
	spaceSM := nonNegative(m.SpaceSM)
	spaceXS := nonNegative(m.SpaceXS)
	return ui.Column().
		FillWidth().
		Align(ui.AlignStretch).
		Background(ui.ThemeSurfaceAlt).
		Border(1, ui.ThemeBorder).
		Radius(nonNegative(m.RadiusSmall)).
		Pad(spaceSM).
		Gap(spaceXS).
		Children(func() {
			if b.language != "" {
				ui.Text(b.language).
					Foreground(ui.ThemeMuted).
					FontSize(captionSize(m)).
					AccessibilityLabel("Code language: " + b.language)
			}
			if b.raw != "" {
				ui.Wrap(b.raw).
					Monospace().
					Foreground(ui.ThemeText).
					FontSize(bodySize(m)).
					FillWidth()
			}
		})
}

// tableData is one parsed pipe table. Header and body cells are raw inline
// markdown; aligns comes from the delimiter row.
type tableData struct {
	header []string
	aligns []tableAlign
	rows   [][]string
}

func parseTable(raw string) (tableData, bool) {
	lines := strings.Split(raw, "\n")
	if len(lines) < 2 {
		return tableData{}, false
	}
	header := splitTableRow(lines[0])
	delim := splitTableRow(lines[1])
	if len(header) == 0 || len(header) != len(delim) {
		return tableData{}, false
	}
	tbl := tableData{header: header, aligns: make([]tableAlign, len(delim))}
	for i, c := range delim {
		align, ok := tableDelimiterAlign(c)
		if !ok {
			return tableData{}, false
		}
		tbl.aligns[i] = align
	}
	for _, line := range lines[2:] {
		if isBlank(line) {
			continue
		}
		cells := splitTableRow(line)
		if len(cells) == 0 {
			continue
		}
		row := make([]string, len(header))
		for i := range row {
			if i < len(cells) {
				row[i] = cells[i]
			}
		}
		tbl.rows = append(tbl.rows, row)
	}
	return tbl, true
}

func markdownDisplayWidth(s string) int {
	w := 0
	for _, r := range s {
		switch {
		case r >= 0x1100 && r <= 0x115f, r >= 0x2e80 && r <= 0xa4cf, r >= 0xac00 && r <= 0xd7a3,
			r >= 0xf900 && r <= 0xfaff, r >= 0xfe30 && r <= 0xfe6f, r >= 0xff00 && r <= 0xff60,
			r >= 0xffe0 && r <= 0xffe6, r >= 0x1f300 && r <= 0x1faff, r >= 0x20000 && r <= 0x3fffd:
			w += 2
		default:
			w++
		}
	}
	return w
}

func tableColumnWeights(tbl tableData) []float64 {
	weights := make([]float64, len(tbl.header))
	for i, h := range tbl.header {
		weights[i] = float64(markdownDisplayWidth(h))
	}
	for _, row := range tbl.rows {
		for i, cell := range row {
			if i >= len(weights) {
				break
			}
			if w := float64(markdownDisplayWidth(cell)); w > weights[i] {
				weights[i] = w
			}
		}
	}
	for i := range weights {
		if weights[i] < 6 {
			weights[i] = 6
		}
		if weights[i] > 36 {
			weights[i] = 36
		}
	}
	return weights
}

func renderTable(b blockItem, opt Options, m ui.ThemeMetrics) *ui.Node {
	tbl, ok := parseTable(b.raw)
	if !ok {
		return renderParagraph(b, opt, m)
	}
	spaceSM := nonNegative(m.SpaceSM)
	spaceXS := nonNegative(m.SpaceXS)
	radius := nonNegative(m.RadiusSmall)
	weights := tableColumnWeights(tbl)
	if len(weights) == 0 {
		return renderParagraph(b, opt, m)
	}
	padY := max(spaceXS, 4.0)
	row := func(cells []string, bold bool) {
		r := ui.Row().FillWidth().Align(ui.AlignStretch)
		r.Children(func() {
			for i, w := range weights {
				cell := ""
				if i < len(cells) {
					cell = cells[i]
				}
				base := inlineBase{fontSize: bodySize(m), weight: ui.WeightRegular}
				if bold {
					base.weight = ui.WeightSemibold
				}
				col := ui.Column().
					Basis(ui.Px(0)).
					Grow(w).
					MinWidth(0).
					Align(ui.AlignStretch).
					Style(ui.PaddingLTRB(spaceSM, padY, spaceSM, padY))
				col.Children(func() {
					n := renderInline(strings.TrimSpace(cell), base, opt, m)
					switch tbl.aligns[i] {
					case tableAlignCenter:
						n.TextAlign(ui.TextCenter)
					case tableAlignRight:
						n.TextAlign(ui.TextEnd)
					}
				})
			}
		})
	}
	root := ui.Column().FillWidth().Align(ui.AlignStretch).
		Background(ui.ThemeSurfaceAlt).
		Border(1, ui.ThemeBorder).
		Radius(radius)
	root.Children(func() {
		row(tbl.header, true)
		for _, r := range tbl.rows {
			ui.Column().FillWidth().Height(1).Background(ui.ThemeBorder)
			row(r, false)
		}
	})
	return root
}

func renderInline(raw string, base inlineBase, opt Options, m ui.ThemeMetrics) *ui.Node {
	tokens := parseInline(raw)
	size := base.size(m)

	needsFlow := false
	for _, t := range tokens {
		if t.code || t.italic {
			needsFlow = true
			break
		}
	}

	if !needsFlow {
		spans := make([]ui.Span, 0, len(tokens))
		for _, t := range tokens {
			spans = append(spans, inlineSpan(t, base, opt))
		}
		if len(spans) == 0 {
			spans = append(spans, ui.Span{Text: ""})
		}
		return ui.RichText(spans...).
			FillWidth().
			Foreground(ui.ThemeText).
			FontSize(size)
	}

	items := buildFlowItems(tokens, base, opt)
	spaceXS := nonNegative(m.SpaceXS)
	radius := nonNegative(m.RadiusSmall)
	flow := ui.Flow().
		FillWidth().
		Gap(0).
		Align(ui.AlignCenter)
	flow.Children(func() {
		for _, it := range items {
			switch it.kind {
			case flowSpace:
				ui.Text(it.text).
					Foreground(ui.ThemeText).
					FontSize(size)
			case flowCode:
				code := ui.Text(it.text).
					Monospace().
					Foreground(ui.ThemeText).
					Background(ui.ThemeField).
					FontSize(size).
					Radius(radius).
					PadXY(spaceXS, 0)
				if it.bold || base.weight == ui.WeightBold {
					code.Bold()
				}
			default:
				rt := ui.RichText(it.spans...).
					Foreground(ui.ThemeText).
					FontSize(size)
				if it.italic {
					rt.Transform(ui.AffineTransform{A: 1, B: 0, C: -0.18, D: 1})
				}
			}
		}
	})
	return flow
}

func inlineSpan(t inlineToken, base inlineBase, opt Options) ui.Span {
	weight := base.weight
	if t.bold {
		weight = ui.WeightBold
	}
	sp := ui.Span{Text: t.text, FontWeight: weight, Strikethrough: t.strike}
	if t.link && t.url != "" {
		if opt.OnLink != nil {
			url := t.url
			handler := opt.OnLink
			sp.Color = ui.ThemeAccent
			sp.OnClick = func() { handler(url) }
		} else {
			link := ui.URLLinkSpan(t.text, t.url)
			sp.Color = link.Color
			sp.URL = link.URL
		}
	}
	return sp
}

type flowKind uint8

const (
	flowProse flowKind = iota
	flowCode
	flowSpace
)

type flowItem struct {
	kind   flowKind
	bold   bool
	italic bool
	text   string
	spans  []ui.Span
}

func buildFlowItems(tokens []inlineToken, base inlineBase, opt Options) []flowItem {
	var items []flowItem
	var cur *flowItem
	flush := func() {
		if cur != nil && len(cur.spans) > 0 {
			items = append(items, *cur)
		}
		cur = nil
	}
	for _, t := range tokens {
		if t.code {
			flush()
			if t.text != "" {
				items = append(items, flowItem{kind: flowCode, bold: t.bold, text: t.text})
			}
			continue
		}
		lead, core, trail := splitEdgeSpace(t.text)
		if lead != "" {
			flush()
			items = append(items, flowItem{kind: flowSpace, text: lead})
		}
		if core != "" {
			if cur == nil || cur.italic != t.italic {
				flush()
				cur = &flowItem{kind: flowProse, italic: t.italic}
			}
			tt := t
			tt.text = core
			cur.spans = append(cur.spans, inlineSpan(tt, base, opt))
		}
		if trail != "" {
			flush()
			items = append(items, flowItem{kind: flowSpace, text: trail})
		}
	}
	flush()
	return items
}

func bodySize(m ui.ThemeMetrics) float64 {
	return positive(m.FontSizeBody, 14)
}

func captionSize(m ui.ThemeMetrics) float64 {
	return positive(m.FontSizeCaption, 12)
}

func titleSize(m ui.ThemeMetrics) float64 {
	return positive(m.FontSizeTitle, 26)
}

func headingFontSize(level int, m ui.ThemeMetrics) float64 {
	body := bodySize(m)
	title := titleSize(m)
	if title < body {
		title = body
	}
	lerp := func(t float64) float64 { return body + (title-body)*t }
	switch level {
	case 1:
		return title
	case 2:
		return lerp(0.78)
	case 3:
		return lerp(0.58)
	case 4:
		return lerp(0.38)
	case 5:
		return lerp(0.18)
	default:
		return body
	}
}

func positive(v, fallback float64) float64 {
	if v <= 0 || v != v {
		return fallback
	}
	return v
}

func nonNegative(v float64) float64 {
	if v < 0 || v != v {
		return 0
	}
	return v
}
