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
// quotes, fenced code blocks, inline code (monospace), and inline links.
// Unsupported syntax degrades to literal text. source accepts anything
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
		blocks := ui.NewMemoFunc(func() []blockItem {
			return parseDocument(read())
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
				ui.Row().
					FillWidth().
					Align(ui.AlignStart).
					Gap(bulletGap).
					Children(func() {
						ui.Text(marker).
							Foreground(ui.ThemeMuted).
							MinWidth(bulletWidth)
						base := inlineBase{fontSize: bodySize(m), weight: ui.WeightRegular}
						n := renderInline(item, base, opt, m)
						n.Role(ui.AXRoleStaticText).AccessibilityLabel(plainInline(item))
					})
			}
		})
}

func renderQuote(b blockItem, opt Options, m ui.ThemeMetrics) *ui.Node {
	inner := parseDocument(b.raw)
	spaceSM := nonNegative(m.SpaceSM)
	spaceXS := nonNegative(m.SpaceXS)
	return ui.Row().
		FillWidth().
		Align(ui.AlignStretch).
		Background(ui.ThemeSurface).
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
					Background(ui.ThemeSurfaceAlt).
					FontSize(size).
					Radius(radius).
					PadXY(spaceXS/2, 0)
				if base.weight == ui.WeightBold {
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
	sp := ui.Span{Text: t.text, FontWeight: weight}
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
				items = append(items, flowItem{kind: flowCode, text: t.text})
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
