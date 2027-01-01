package markdown

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type inlineStyle struct {
	bold   bool
	italic bool
	strike bool
	link   bool
	url    string
}

type inlineToken struct {
	text   string
	bold   bool
	italic bool
	strike bool
	code   bool
	link   bool
	url    string
}

func parseInline(src string) []inlineToken {
	var out []inlineToken
	parseInlineRunes([]rune(src), inlineStyle{}, &out)
	return out
}

func parseInlineRunes(src []rune, st inlineStyle, out *[]inlineToken) {
	var lit []rune
	flush := func() {
		if len(lit) > 0 {
			appendInlineToken(out, inlineToken{
				text:   string(lit),
				bold:   st.bold,
				italic: st.italic,
				strike: st.strike,
				link:   st.link,
				url:    st.url,
			})
			lit = nil
		}
	}
	emit := func(t inlineToken) {
		flush()
		appendInlineToken(out, t)
	}

	for i := 0; i < len(src); {
		r := src[i]
		switch r {
		case '\\':
			if i+1 < len(src) {
				emit(inlineToken{
					text:   string(src[i+1]),
					bold:   st.bold,
					italic: st.italic,
					strike: st.strike,
					link:   st.link,
					url:    st.url,
				})
				i += 2
			} else {
				lit = append(lit, '\\')
				i++
			}
		case '`':
			n := runeRun(src, i, '`')
			if j := closingBacktickRun(src, i+n, n); j >= 0 {
				code := strings.ReplaceAll(string(src[i+n:j]), "\n", " ")
				if len(code) >= 2 &&
					(code[0] == ' ' || code[0] == '\t') &&
					(code[len(code)-1] == ' ' || code[len(code)-1] == '\t') &&
					strings.TrimSpace(code) != "" {
					code = code[1 : len(code)-1]
				}
				emit(inlineToken{text: code, code: true, strike: st.strike})
				i = j + n
			} else {
				lit = append(lit, src[i:i+n]...)
				i += n
			}
		case '!':
			if i+1 < len(src) && src[i+1] == '[' {
				if _, _, end, ok := matchLink(src, i+1); ok {
					// Images are intentionally unsupported: keep the whole
					// construct as literal text instead of rendering a pseudo image.
					emit(inlineToken{
						text:   string(src[i:end]),
						bold:   st.bold,
						italic: st.italic,
						link:   st.link,
						url:    st.url,
					})
					i = end
					continue
				}
			}
			lit = append(lit, r)
			i++
		case '[':
			if !st.link {
				if label, url, end, ok := matchLink(src, i); ok && url != "" {
					flush()
					inner := st
					inner.link = true
					inner.url = url
					parseInlineRunes([]rune(label), inner, out)
					i = end
					continue
				}
			}
			lit = append(lit, r)
			i++
		case '*', '_':
			run := runeRun(src, i, r)
			nextOK := i+run < len(src) && !unicode.IsSpace(src[i+run])
			prevGuard := r == '_' && i > 0 && isWordRune(src[i-1])
			if nextOK && !prevGuard {
				if run >= 3 {
					if j := closingEmphasisRun(src, i+3, r, 3); j >= 0 {
						flush()
						inner := st
						inner.bold = true
						inner.italic = true
						parseInlineRunes(src[i+3:j], inner, out)
						i = j + 3
						continue
					}
				}
				if run >= 2 {
					if j := closingEmphasisRun(src, i+2, r, 2); j >= 0 {
						flush()
						inner := st
						inner.bold = true
						parseInlineRunes(src[i+2:j], inner, out)
						i = j + 2
						continue
					}
				}
				if run == 1 {
					if j := closingEmphasisRun(src, i+1, r, 1); j >= 0 {
						flush()
						inner := st
						inner.italic = true
						parseInlineRunes(src[i+1:j], inner, out)
						i = j + 1
						continue
					}
				}
			}
			lit = append(lit, src[i:i+run]...)
			i += run
		case '~':
			run := runeRun(src, i, '~')
			nextOK := i+run < len(src) && !unicode.IsSpace(src[i+run])
			if run >= 2 && nextOK {
				if j := closingEmphasisRun(src, i+2, '~', 2); j >= 0 {
					flush()
					inner := st
					inner.strike = true
					parseInlineRunes(src[i+2:j], inner, out)
					i = j + 2
					continue
				}
			}
			lit = append(lit, src[i:i+run]...)
			i += run
		default:
			lit = append(lit, r)
			i++
		}
	}
	flush()
}

func appendInlineToken(out *[]inlineToken, t inlineToken) {
	if t.text == "" {
		return
	}
	if n := len(*out); n > 0 {
		p := &(*out)[n-1]
		if p.bold == t.bold && p.italic == t.italic && p.strike == t.strike && p.code == t.code && p.link == t.link && p.url == t.url {
			p.text += t.text
			return
		}
	}
	*out = append(*out, t)
}

func runeRun(src []rune, start int, marker rune) int {
	n := 0
	for start+n < len(src) && src[start+n] == marker {
		n++
	}
	return n
}

func closingBacktickRun(src []rune, start, n int) int {
	for j := start; j < len(src); {
		if src[j] == '`' {
			c := runeRun(src, j, '`')
			if c == n {
				return j
			}
			j += c
			continue
		}
		j++
	}
	return -1
}

func closingEmphasisRun(src []rune, start int, marker rune, need int) int {
	for j := start; j < len(src); {
		switch src[j] {
		case '\\':
			if j+1 < len(src) {
				j += 2
			} else {
				j++
			}
			continue
		case '`':
			n := runeRun(src, j, '`')
			if c := closingBacktickRun(src, j+n, n); c >= 0 {
				j = c + n
			} else {
				j += n
			}
			continue
		}
		if src[j] != marker {
			j++
			continue
		}
		c := runeRun(src, j, marker)
		if j > start && !unicode.IsSpace(src[j-1]) {
			closeOK := true
			if marker == '_' {
				afterIdx := j + need
				if afterIdx < len(src) && isWordRune(src[afterIdx]) {
					closeOK = false
				}
			}
			if closeOK {
				if need == 1 && c == 1 {
					return j
				}
				if need > 1 && c >= need {
					return j
				}
			}
		}
		j += c
	}
	return -1
}

// matchLink parses [label](destination) starting at start (which must be '[').
// It returns the label source, destination, index just after ')', and whether
// a valid link was found. Balanced brackets in labels and parentheses in
// destinations are honored.
func matchLink(src []rune, start int) (label, url string, end int, ok bool) {
	if start < 0 || start >= len(src) || src[start] != '[' {
		return "", "", 0, false
	}
	depth := 1
	j := start + 1
	labelEnd := -1
	for j < len(src) {
		switch src[j] {
		case '\\':
			if j+1 < len(src) {
				j += 2
			} else {
				j++
			}
		case '`':
			n := runeRun(src, j, '`')
			if c := closingBacktickRun(src, j+n, n); c >= 0 {
				j = c + n
			} else {
				j += n
			}
		case '[':
			depth++
			j++
		case ']':
			depth--
			if depth == 0 {
				labelEnd = j
				j = len(src)
			} else {
				j++
			}
		default:
			j++
		}
	}
	if labelEnd < 0 || labelEnd+1 >= len(src) || src[labelEnd+1] != '(' {
		return "", "", 0, false
	}
	p := labelEnd + 2
	pdepth := 1
	closeParen := -1
	for j = p; j < len(src); j++ {
		if src[j] == '\\' && j+1 < len(src) {
			j++
			continue
		}
		if src[j] == '(' {
			pdepth++
		} else if src[j] == ')' {
			pdepth--
			if pdepth == 0 {
				closeParen = j
				break
			}
		}
	}
	if closeParen < 0 {
		return "", "", 0, false
	}
	dest := strings.TrimSpace(string(src[p:closeParen]))
	if dest == "" {
		return "", "", 0, false
	}
	url = extractLinkDestination(dest)
	if url == "" {
		return "", "", 0, false
	}
	return string(src[start+1 : labelEnd]), url, closeParen + 1, true
}

func extractLinkDestination(dest string) string {
	if strings.HasPrefix(dest, "<") {
		if idx := strings.IndexByte(dest, '>'); idx > 1 {
			return strings.TrimSpace(dest[1:idx])
		}
		return ""
	}
	fields := strings.Fields(dest)
	if len(fields) == 0 {
		return ""
	}
	return strings.ReplaceAll(fields[0], `\ `, " ")
}

func inlinePlainText(tokens []inlineToken) string {
	var b strings.Builder
	for _, t := range tokens {
		b.WriteString(t.text)
	}
	return b.String()
}

func plainInline(src string) string {
	return inlinePlainText(parseInline(src))
}

func splitEdgeSpace(s string) (lead, core, trail string) {
	start := 0
	for start < len(s) {
		r, sz := utf8.DecodeRuneInString(s[start:])
		if !unicode.IsSpace(r) {
			break
		}
		start += sz
	}
	if start == len(s) {
		return s, "", ""
	}
	end := len(s)
	for end > start {
		r, sz := utf8.DecodeLastRuneInString(s[:end])
		if !unicode.IsSpace(r) {
			break
		}
		end -= sz
	}
	return s[:start], s[start:end], s[end:]
}
