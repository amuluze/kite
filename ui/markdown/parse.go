package markdown

import (
	"strconv"
	"strings"
	"unicode"
)

type blockKind uint8

const (
	blockParagraph blockKind = iota
	blockHeading
	blockUnorderedList
	blockOrderedList
	blockQuote
	blockCode
)

// blockItem is the reactive-friendly, comparable description of one parsed
// top-level Markdown block. It is intentionally compact: list and quote
// contents are kept as newline-joined source and reparsed when rendered.
type blockItem struct {
	index    int
	kind     blockKind
	level    int
	start    int
	language string
	raw      string
}

type fenceSpec struct {
	char   byte
	length int
	lang   string
}

func normalizeSource(src string) string {
	src = strings.TrimPrefix(src, "\ufeff")
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	return src
}

func isBlank(line string) bool {
	return strings.TrimSpace(line) == ""
}

func trimIndentUpTo3(line string) (string, bool) {
	n := 0
	for n < len(line) && line[n] == ' ' {
		n++
	}
	if n > 3 {
		return line, false
	}
	return line[n:], true
}

func parseDocument(src string) []blockItem {
	lines := strings.Split(normalizeSource(src), "\n")
	var blocks []blockItem
	appendBlock := func(b blockItem) {
		b.index = len(blocks)
		blocks = append(blocks, b)
	}

	for i := 0; i < len(lines); {
		line := lines[i]
		if isBlank(line) {
			i++
			continue
		}

		if fence, ok := parseFenceOpen(line); ok {
			i++
			var content []string
			for i < len(lines) && !isFenceClose(lines[i], fence) {
				content = append(content, lines[i])
				i++
			}
			if i < len(lines) {
				i++ // consume closing fence
			}
			appendBlock(blockItem{
				kind:     blockCode,
				language: fence.lang,
				raw:      strings.Join(content, "\n"),
			})
			continue
		}

		if level, text, ok := parseHeading(line); ok {
			appendBlock(blockItem{kind: blockHeading, level: level, raw: text})
			i++
			continue
		}

		if ok, first := parseQuoteLine(line); ok {
			qlines := []string{first}
			i++
			for i < len(lines) {
				ok2, content := parseQuoteLine(lines[i])
				if !ok2 {
					break
				}
				qlines = append(qlines, content)
				i++
			}
			appendBlock(blockItem{kind: blockQuote, raw: strings.Join(qlines, "\n")})
			continue
		}

		thematic := isThematicBreak(line)
		if !thematic {
			if ok, first := parseListItem(line); ok {
				items, next := collectUnorderedItems(lines, i, first)
				i = next
				appendBlock(blockItem{kind: blockUnorderedList, raw: strings.Join(items, "\n")})
				continue
			}
			if ok, num, first := parseOrderedItem(line); ok {
				items, next := collectOrderedItems(lines, i, first)
				i = next
				appendBlock(blockItem{
					kind:  blockOrderedList,
					start: num,
					raw:   strings.Join(items, "\n"),
				})
				continue
			}
		}

		para := []string{strings.TrimSpace(line)}
		i++
		for i < len(lines) {
			next := lines[i]
			if isBlank(next) || startsBlock(next) {
				break
			}
			para = append(para, strings.TrimSpace(next))
			i++
		}
		if raw := strings.Join(para, " "); raw != "" {
			appendBlock(blockItem{kind: blockParagraph, raw: raw})
		}
	}
	return blocks
}

func collectUnorderedItems(lines []string, start int, first string) ([]string, int) {
	items := []string{first}
	i := start + 1
	for i < len(lines) {
		if !isThematicBreak(lines[i]) {
			if ok, item := parseListItem(lines[i]); ok {
				items = append(items, item)
				i++
				continue
			}
		}
		if isBlank(lines[i]) {
			j := i
			for j < len(lines) && isBlank(lines[j]) {
				j++
			}
			if j < len(lines) && !isThematicBreak(lines[j]) {
				if ok, _ := parseListItem(lines[j]); ok {
					i = j
					continue
				}
			}
			break
		}
		if isIndentedContinuation(lines[i]) {
			items[len(items)-1] += " " + strings.TrimSpace(lines[i])
			i++
			continue
		}
		break
	}
	return items, i
}

func collectOrderedItems(lines []string, start int, first string) ([]string, int) {
	items := []string{first}
	i := start + 1
	for i < len(lines) {
		if ok, _, item := parseOrderedItem(lines[i]); ok {
			items = append(items, item)
			i++
			continue
		}
		if isBlank(lines[i]) {
			j := i
			for j < len(lines) && isBlank(lines[j]) {
				j++
			}
			if j < len(lines) {
				if ok, _, _ := parseOrderedItem(lines[j]); ok {
					i = j
					continue
				}
			}
			break
		}
		if isIndentedContinuation(lines[i]) {
			items[len(items)-1] += " " + strings.TrimSpace(lines[i])
			i++
			continue
		}
		break
	}
	return items, i
}

func parseFenceOpen(line string) (fenceSpec, bool) {
	s, ok := trimIndentUpTo3(line)
	if !ok || len(s) < 3 {
		return fenceSpec{}, false
	}
	ch := s[0]
	if ch != '`' && ch != '~' {
		return fenceSpec{}, false
	}
	n := 0
	for n < len(s) && s[n] == ch {
		n++
	}
	if n < 3 {
		return fenceSpec{}, false
	}
	info := strings.TrimSpace(s[n:])
	if ch == '`' && strings.ContainsRune(info, '`') {
		return fenceSpec{}, false
	}
	lang := ""
	if fields := strings.Fields(info); len(fields) > 0 {
		lang = fields[0]
	}
	return fenceSpec{char: ch, length: n, lang: lang}, true
}

func isFenceClose(line string, fence fenceSpec) bool {
	s, ok := trimIndentUpTo3(line)
	if !ok || len(s) == 0 || s[0] != fence.char {
		return false
	}
	n := 0
	for n < len(s) && s[n] == fence.char {
		n++
	}
	if n < fence.length {
		return false
	}
	return strings.TrimSpace(s[n:]) == ""
}

func parseHeading(line string) (int, string, bool) {
	s, ok := trimIndentUpTo3(line)
	if !ok || len(s) == 0 || s[0] != '#' {
		return 0, "", false
	}
	n := 0
	for n < len(s) && s[n] == '#' {
		n++
	}
	if n < 1 || n > 6 {
		return 0, "", false
	}
	rest := s[n:]
	if rest == "" {
		return n, "", true
	}
	if rest[0] != ' ' && rest[0] != '\t' {
		return 0, "", false
	}
	return n, stripClosingHeadingHashes(strings.TrimSpace(rest)), true
}

func stripClosingHeadingHashes(text string) string {
	trimmed := strings.TrimRight(text, " \t")
	i := len(trimmed)
	for i > 0 && trimmed[i-1] == '#' {
		i--
	}
	if i == len(trimmed) {
		return trimmed
	}
	if i == 0 {
		return ""
	}
	if trimmed[i-1] == ' ' || trimmed[i-1] == '\t' {
		return strings.TrimSpace(trimmed[:i])
	}
	return trimmed
}

func parseQuoteLine(line string) (bool, string) {
	s, ok := trimIndentUpTo3(line)
	if !ok || len(s) == 0 || s[0] != '>' {
		return false, ""
	}
	rest := s[1:]
	if len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t') {
		rest = rest[1:]
	}
	return true, rest
}

func parseListItem(line string) (bool, string) {
	s, ok := trimIndentUpTo3(line)
	if !ok || len(s) == 0 {
		return false, ""
	}
	ch := s[0]
	if ch != '-' && ch != '*' && ch != '+' {
		return false, ""
	}
	if len(s) == 1 {
		return true, ""
	}
	if s[1] != ' ' && s[1] != '\t' {
		return false, ""
	}
	return true, strings.TrimSpace(s[2:])
}

func parseOrderedItem(line string) (bool, int, string) {
	s, ok := trimIndentUpTo3(line)
	if !ok || len(s) == 0 {
		return false, 0, ""
	}
	n := 0
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		n++
	}
	if n == 0 || n > 9 || n >= len(s) {
		return false, 0, ""
	}
	ch := s[n]
	if ch != '.' && ch != ')' {
		return false, 0, ""
	}
	num, err := strconv.Atoi(s[:n])
	if err != nil {
		return false, 0, ""
	}
	rest := s[n+1:]
	if rest == "" {
		return true, num, ""
	}
	if rest[0] != ' ' && rest[0] != '\t' {
		return false, 0, ""
	}
	return true, num, strings.TrimSpace(rest)
}

func isThematicBreak(line string) bool {
	s := strings.TrimSpace(line)
	if len(s) < 3 {
		return false
	}
	var marker byte
	count := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ' ' || c == '\t' {
			continue
		}
		if c != '-' && c != '*' && c != '_' {
			return false
		}
		if marker == 0 {
			marker = c
		} else if marker != c {
			return false
		}
		count++
	}
	return count >= 3
}

func isIndentedContinuation(line string) bool {
	if isBlank(line) {
		return false
	}
	n := 0
	for n < len(line) && (line[n] == ' ' || line[n] == '\t') {
		if line[n] == '\t' {
			return true
		}
		n++
	}
	return n >= 2
}

func startsBlock(line string) bool {
	if isThematicBreak(line) {
		return false
	}
	if _, ok := parseFenceOpen(line); ok {
		return true
	}
	if _, _, ok := parseHeading(line); ok {
		return true
	}
	if ok, _ := parseQuoteLine(line); ok {
		return true
	}
	if ok, _ := parseListItem(line); ok {
		return true
	}
	if ok, _, _ := parseOrderedItem(line); ok {
		return true
	}
	return false
}

// isWordRune reports whether r participates in an identifier-like word for the
// intraword underscore rule, keeping snake_case text literal.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
