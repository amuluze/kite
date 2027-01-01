package ui

import (
	"strings"
	"testing"
)

func TestWrapAppendStaysEqualToFullWrap(t *testing.T) {
	var texts []string
	texts = append(texts, "第一段中文 content with spaces and averyveryverylongwordthatwrapsmidword")
	texts = append(texts, "\n\n- item one\n- item two continues with more words here\n")
	texts = append(texts, "第二段：多行文本\n第二行继续增长直到换行边界附近然后继续追加字符\n\n```go\nfunc f() {\n")
	for i := range 30 {
		texts = append(texts, "line "+strings.Repeat("ab ", i%7+1)+"\n")
	}
	texts = append(texts, "}\n```\n", "最后一段短句。", "追加中文", " and more English words to test wrapping boundaries.\n")

	for _, width := range []float64{40, 90, 160} {
		for _, mono := range []bool{false, true} {
			for _, size := range []float64{11, 13} {
				text := ""
				prevLines := []string(nil)
				// First run on a node whose text grows in place.
				sig := NewSignal("")
				tt := NewTester(func() {
					Column().Children(func() {
						Wrap(sig).Width(width).FontSize(size).Monospace(mono).Key("w")
					})
				}, 400, 300)
				n := tt.FindKey("w")
				for _, chunk := range texts {
					text += chunk
					sig.Set(text)
					tt.Scene()
					got := tt.Engine().wrapNodeLines(n, width)
					want := tt.Engine().wrapLinesMode(text, size, WeightRegular, width, 0, false, mono)
					if len(got) != len(want) {
						t.Fatalf("width=%v mono=%v size=%v text len=%d: got %d lines want %d\ngot=%q\nwant=%q", width, mono, size, len(text), len(got), len(want), got, want)
					}
					for i := range got {
						if got[i] != want[i] {
							t.Fatalf("width=%v mono=%v size=%v line %d: got %q want %q", width, mono, size, i, got[i], want[i])
						}
					}
					prevLines = got
				}
				_ = prevLines
				tt.Engine().Close()

				// Rebuilt node per delta (like the last Markdown code block):
				// the engine append cache must still keep earlier lines exact.
				text = ""
				key := NewSignal(0)
				sig2 := NewSignal("")
				tt2 := NewTester(func() {
					Column().Children(func() {
						DynamicOn(key.Get, func(int) {
							Wrap(sig2).Width(width).FontSize(size).Monospace(mono).Key("w2")
						})
					})
				}, 400, 300)
				for _, chunk := range texts {
					text += chunk
					sig2.Set(text)
					key.Update(func(k int) int { return k + 1 })
					tt2.Scene()
					n2 := tt2.FindKey("w2")
					got := tt2.Engine().wrapNodeLines(n2, width)
					want := tt2.Engine().wrapLinesMode(text, size, WeightRegular, width, 0, false, mono)
					if len(got) != len(want) {
						t.Fatalf("rebuilt width=%v mono=%v size=%v: got %d want %d", width, mono, size, len(got), len(want))
					}
					for i := range got {
						if got[i] != want[i] {
							t.Fatalf("rebuilt width=%v mono=%v size=%v line %d: got %q want %q", width, mono, size, i, got[i], want[i])
						}
					}
				}
				tt2.Engine().Close()
			}
		}
	}
}

func TestRichLinesCacheInvalidatesOnSetSpans(t *testing.T) {
	tt := NewTester(func() {
		Column().Children(func() {
			RichText(Span{Text: "hello world wrapping text line"}).Width(80).Key("rt")
		})
	}, 200, 120)
	defer tt.Engine().Close()
	n := tt.FindKey("rt")
	e := tt.Engine()

	first := e.richLines(n, 80)
	second := e.richLines(n, 80)
	if len(first) == 0 || len(second) != len(first) {
		t.Fatalf("unexpected rich lines: %d / %d", len(first), len(second))
	}
	if &first[0] != &second[0] {
		t.Fatal("unchanged RichText did not reuse its cached line slice")
	}
	if len(first) < 2 {
		t.Fatalf("want multiple wrapped lines at width 80, got %d", len(first))
	}
	n.SetSpans(Span{Text: "much longer replacement text that wraps to several lines"})
	third := e.richLines(n, 80)
	if len(third) <= len(first) {
		t.Fatalf("SetSpans did not invalidate cached lines: %d -> %d", len(first), len(third))
	}
	if &third[0] == &first[0] {
		t.Fatal("SetSpans kept the stale line slice")
	}
}

func TestRichAppendStaysEqualToFullLayout(t *testing.T) {
	chunks := []string{"开头中文 paragraph text that wraps around at spaces", " and continues ", "until the line breaks somewhere.", " 第二段 starts here", " with more English words ", "以及中文继续追加内容直到超过宽度边界", " and averyveryverylongwordwithoutspaces", "tail"}
	for _, width := range []float64{70, 120, 200} {
		for _, size := range []float64{11, 13} {
			text := ""
			key := NewSignal(0)
			sig := NewSignal("")
			tt := NewTester(func() {
				Column().Children(func() {
					DynamicOn(key.Get, func(int) {
						RichText(Span{Text: sig.Get()}).Width(width).FontSize(size).Key("rt")
					})
				})
			}, 400, 300)
			appendReused := true
			var prevPrefixPtr *richRun
			for _, chunk := range chunks {
				text += chunk
				sig.Set(text)
				key.Update(func(k int) int { return k + 1 })
				tt.Scene()
				n := tt.FindKey("rt")
				e := tt.Engine()
				got := e.richLines(n, width)
				if prevPrefixPtr != nil && len(got) > 0 && len(got[0].runs) > 0 {
					// At least one earlier line must be shared with the previous
					// layout; a full re-layout would allocate new runs.
					if &got[0].runs[0] != prevPrefixPtr {
						appendReused = false
					}
				}
				if len(got) > 1 && len(got[0].runs) > 0 {
					prevPrefixPtr = &got[0].runs[0]
				}
				// Reference: full richItems + paragraph wrap with no engine cache.
				defSize := n.baseFontSize()
				paras := e.richParagraphs(n)
				want := make([]richLine, 0, len(paras))
				for _, para := range paras {
					if len(para) == 0 {
						want = append(want, e.makeRichLine(nil, defSize, WeightRegular, false))
						continue
					}
					want = append(want, e.wrapRichParagraph(para, defSize, false, width)...)
				}
				if len(got) != len(want) {
					t.Fatalf("width=%v size=%v text=%d: got %d lines want %d\ngot=%q\nwant=%q", width, size, len(text), len(got), len(want), richLineTexts(got), richLineTexts(want))
				}
				for i := range got {
					if richLineTextForTest(got[i]) != richLineTextForTest(want[i]) {
						t.Fatalf("width=%v size=%v line %d: got %q want %q", width, size, i, richLineTextForTest(got[i]), richLineTextForTest(want[i]))
					}
					if len(got[i].runs) > 0 && len(want[i].runs) > 0 && got[i].runs[0].srcStart != want[i].runs[0].srcStart {
						t.Fatalf("width=%v size=%v line %d srcStart got %d want %d", width, size, i, got[i].runs[0].srcStart, want[i].runs[0].srcStart)
					}
				}
			}
			if !appendReused {
				t.Fatalf("width=%v size=%v: growing RichText rebuilt all lines instead of reusing the prefix", width, size)
			}
			tt.Engine().Close()
		}
	}
}

func richLineTextForTest(l richLine) string {
	var sb strings.Builder
	for _, r := range l.runs {
		sb.WriteString(r.text)
	}
	return sb.String()
}

func richLineTexts(lines []richLine) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = richLineTextForTest(l)
	}
	return out
}
