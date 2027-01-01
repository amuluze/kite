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
	blockTable
	blockThematic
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

// incrementalDocument keeps the previous normalized source and its parsed
// blocks so a reactive Markdown source that only grew at the end reparses from
// the last block instead of from the first line of the whole document.
type incrementalDocument struct {
	valid  bool
	src    string
	blocks []blockItem
	starts []int // line index where each block begins
}

func (d *incrementalDocument) update(raw string) []blockItem {
	src := normalizeSource(raw)
	if d.valid && src == d.src {
		return d.blocks
	}
	// Appending can only change the last previous block (e.g. a list that
	// continues across a blank line or an unclosed code fence); all earlier
	// blocks are reused unchanged and parsing resumes at the last block's line.
	if d.valid && len(src) > len(d.src) && strings.HasPrefix(src, d.src) && len(d.blocks) > 0 {
		lines := strings.Split(src, "\n")
		last := len(d.blocks) - 1
		startLine := 0
		if last < len(d.starts) {
			startLine = d.starts[last]
		}
		if startLine < 0 {
			startLine = 0
		}
		if startLine > len(lines) {
			startLine = len(lines)
		}
		kept := make([]blockItem, last)
		copy(kept, d.blocks[:last])
		keptStarts := make([]int, last)
		if last <= len(d.starts) {
			copy(keptStarts, d.starts[:last])
		}
		var tailStarts []int
		tail := parseLines(lines[startLine:], last, &tailStarts)
		for i := range tailStarts {
			tailStarts[i] += startLine
		}
		d.blocks = append(kept, tail...)
		d.starts = append(keptStarts, tailStarts...)
		d.src = src
		d.valid = true
		return d.blocks
	}
	lines := strings.Split(src, "\n")
	var starts []int
	blocks := parseLines(lines, 0, &starts)
	d.src = src
	d.blocks = blocks
	d.starts = starts
	d.valid = true
	return blocks
}

func parseDocument(src string) []blockItem {
	lines := strings.Split(normalizeSource(src), "\n")
	return parseLines(lines, 0, nil)
}

func parseLines(lines []string, firstIndex int, starts *[]int) []blockItem {
	var blocks []blockItem
	appendBlock := func(startLine int, b blockItem) {
		b.index = firstIndex + len(blocks)
		blocks = append(blocks, b)
		if starts != nil {
			*starts = append(*starts, startLine)
		}
	}

	for i := 0; i < len(lines); {
		line := lines[i]
		if isBlank(line) {
			i++
			continue
		}
		blockStart := i

		if isThematicBreak(line) {
			appendBlock(blockStart, blockItem{kind: blockThematic, raw: line})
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
			appendBlock(blockStart, blockItem{
				kind:     blockCode,
				language: fence.lang,
				raw:      strings.Join(content, "\n"),
			})
			continue
		}

		if level, text, ok := parseHeading(line); ok {
			appendBlock(blockStart, blockItem{kind: blockHeading, level: level, raw: text})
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
			appendBlock(blockStart, blockItem{kind: blockQuote, raw: strings.Join(qlines, "\n")})
			continue
		}

		if ok, first := parseListItem(line); ok {
			items, next := collectUnorderedItems(lines, i, first)
			i = next
			appendBlock(blockStart, blockItem{kind: blockUnorderedList, raw: strings.Join(items, "\n")})
			continue
		}
		if ok, num, first := parseOrderedItem(line); ok {
			items, next := collectOrderedItems(lines, i, first)
			i = next
			appendBlock(blockStart, blockItem{
				kind:  blockOrderedList,
				start: num,
				raw:   strings.Join(items, "\n"),
			})
			continue
		}
		if isTableStart(lines, i) {
			tblLines := []string{lines[i], lines[i+1]}
			j := i + 2
			for j < len(lines) {
				if isBlank(lines[j]) || !strings.Contains(lines[j], "|") || startsBlock(lines[j]) {
					break
				}
				tblLines = append(tblLines, lines[j])
				j++
			}
			appendBlock(blockStart, blockItem{kind: blockTable, raw: strings.Join(tblLines, "\n")})
			i = j
			continue
		}

		para := []string{strings.TrimSpace(line)}
		i++
		for i < len(lines) {
			next := lines[i]
			if isBlank(next) || startsBlock(next) || isTableStart(lines, i) {
				break
			}
			para = append(para, strings.TrimSpace(next))
			i++
		}
		if raw := strings.Join(para, " "); raw != "" {
			appendBlock(blockStart, blockItem{kind: blockParagraph, raw: raw})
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

// isTableStart reports whether lines[i] is a pipe-table header followed by a
// matching delimiter row (cells of hyphens with optional alignment colons).
func isTableStart(lines []string, i int) bool {
	if i < 0 || i+1 >= len(lines) || !strings.Contains(lines[i], "|") {
		return false
	}
	header := splitTableRow(lines[i])
	if len(header) == 0 {
		return false
	}
	delim := splitTableRow(lines[i+1])
	if len(delim) != len(header) {
		return false
	}
	for _, c := range delim {
		if _, ok := tableDelimiterAlign(c); !ok {
			return false
		}
	}
	return true
}

type tableAlign uint8

const (
	tableAlignLeft tableAlign = iota
	tableAlignCenter
	tableAlignRight
)

// tableDelimiterAlign parses one delimiter cell (:---:, ---:, :---, ---).
func tableDelimiterAlign(cell string) (tableAlign, bool) {
	s := strings.TrimSpace(cell)
	if s == "" {
		return tableAlignLeft, false
	}
	left := strings.HasPrefix(s, ":")
	if left {
		s = s[1:]
	}
	right := strings.HasSuffix(s, ":")
	if right {
		s = s[:len(s)-1]
	}
	if s == "" {
		return tableAlignLeft, false
	}
	for i := range len(s) {
		if s[i] != '-' {
			return tableAlignLeft, false
		}
	}
	switch {
	case left && right:
		return tableAlignCenter, true
	case right:
		return tableAlignRight, true
	default:
		return tableAlignLeft, true
	}
}

// splitTableRow splits a pipe-table row into trimmed cells. Pipes inside
// backtick code spans and backslash-escaped pipes (\|) stay in their cell.
func splitTableRow(line string) []string {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return nil
	}
	var cells []string
	var cur strings.Builder
	inCode := 0
	for i := 0; i < len(trimmed); {
		c := trimmed[i]
		if c == '\\' && inCode == 0 && i+1 < len(trimmed) && trimmed[i+1] == '|' {
			cur.WriteByte('\\')
			cur.WriteByte('|')
			i += 2
			continue
		}
		if c == '`' {
			n := 1
			for i+n < len(trimmed) && trimmed[i+n] == '`' {
				n++
			}
			run := trimmed[i : i+n]
			if inCode == 0 {
				inCode = n
			} else if inCode == n {
				inCode = 0
			}
			cur.WriteString(run)
			i += n
			continue
		}
		if c == '|' && inCode == 0 {
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
			i++
			continue
		}
		cur.WriteByte(c)
		i++
	}
	cells = append(cells, strings.TrimSpace(cur.String()))
	if len(cells) > 0 && strings.HasPrefix(trimmed, "|") && cells[0] == "" {
		cells = cells[1:]
	}
	if len(cells) > 0 && strings.HasSuffix(trimmed, "|") && cells[len(cells)-1] == "" {
		// A trailing escaped pipe remains a cell character because the loop
		// consumed both bytes into cur; only a real outer pipe leaves an empty cell.
		cells = cells[:len(cells)-1]
	}
	return cells
}

func startsBlock(line string) bool {
	if isThematicBreak(line) {
		return true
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
