package code

import (
	"strconv"
	"strings"

	"github.com/amuluze/kite/ui"
)

// DiffLineKind classifies one rendered line in a line-level diff.
type DiffLineKind int

const (
	// DiffEqual marks an unchanged context line present in both
	// the old and new text.
	DiffEqual DiffLineKind = iota
	// DiffDelete marks a line removed from the old text.
	DiffDelete
	// DiffInsert marks a line added in the new text.
	DiffInsert
)

// DiffLine is one line of a computed line-level diff. OldLine and
// NewLine are 1-based line numbers in the old and new text respectively; 0
// means the line does not exist on that side.
type DiffLine struct {
	Kind    DiffLineKind
	OldLine int
	NewLine int
	Text    string
}

// DiffOptions configures CodeDiff.
type DiffOptions struct {
	// Height fixes the scroll viewport height in points; values <= 0 use 240.
	Height float64
	// HideLineNumbers omits the old and new line number columns.
	HideLineNumbers bool
}

// ComputeDiff returns a deterministic minimal line-level diff
// between oldText and newText. CRLF and lone CR newlines are normalized to LF
// before splitting, empty text has zero lines, and a trailing newline keeps
// the final empty line. Changed runs list deletions before insertions. Very
// large edits (Myers edit distance above 2000) fall back to replacing all
// differing lines so memory stays bounded.
func ComputeDiff(oldText, newText string) []DiffLine {
	a := splitCodeLines(oldText)
	b := splitCodeLines(newText)
	ops := diffOps(a, b)
	lines := make([]DiffLine, 0, len(ops))
	oldNo, newNo := 1, 1
	for i := 0; i < len(ops); {
		if ops[i].kind == opEqual {
			lines = append(lines, DiffLine{
				Kind:    DiffEqual,
				OldLine: oldNo,
				NewLine: newNo,
				Text:    ops[i].text,
			})
			oldNo++
			newNo++
			i++
			continue
		}
		var dels, ins []string
		for i < len(ops) && ops[i].kind != opEqual {
			if ops[i].kind == opDelete {
				dels = append(dels, ops[i].text)
			} else {
				ins = append(ins, ops[i].text)
			}
			i++
		}
		for _, text := range dels {
			lines = append(lines, DiffLine{Kind: DiffDelete, OldLine: oldNo, Text: text})
			oldNo++
		}
		for _, text := range ins {
			lines = append(lines, DiffLine{Kind: DiffInsert, NewLine: newNo, Text: text})
			newNo++
		}
	}
	return lines
}

// CodeDiff returns a scrollable, read-only line-level diff view
// between oldText and newText. Rows use monospaced text, a leading stripe and
// marker ("-", "+", or space), optional old/new line number columns, and
// semantic theme tokens for light and dark themes. Identical empty inputs
// render a muted "No differences" row; identical non-empty inputs render their
// context lines. Very large inputs use the bounded fallback documented on
// ComputeDiff. The returned node is a vertically scrolling container.
func CodeDiff(oldText, newText string, opts ...DiffOptions) *ui.Node {
	var o DiffOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	lines := ComputeDiff(oldText, newText)
	root := codeScroll(o.Height, "Code diff")
	if len(lines) == 0 {
		root.Children(func() {
			emptyCodeRow("No differences")
		})
		return root
	}
	showNumbers := !o.HideLineNumbers
	maxOld, maxNew := 0, 0
	for _, line := range lines {
		if line.OldLine > maxOld {
			maxOld = line.OldLine
		}
		if line.NewLine > maxNew {
			maxNew = line.NewLine
		}
	}
	oldW := lineNumberWidth(maxOld)
	newW := lineNumberWidth(maxNew)
	metrics := ui.DefaultTheme.Metrics
	markerW := codeFontSize() + metrics.SpaceXS
	root.Children(func() {
		for _, line := range lines {
			renderDiffLine(line, showNumbers, oldW, newW, markerW)
		}
	})
	return root
}

func renderDiffLine(line DiffLine, showNumbers bool, oldW, newW, markerW float64) *ui.Node {
	marker := " "
	markerColor := ui.ThemeMuted
	background := ui.ThemeField
	stripe := ui.ThemeField
	switch line.Kind {
	case DiffInsert:
		marker = "+"
		markerColor = ui.ThemeSuccess
		background = ui.ThemeSurface
		stripe = ui.ThemeSuccess
	case DiffDelete:
		marker = "-"
		markerColor = ui.ThemeError
		background = ui.ThemeSurfaceAlt
		stripe = ui.ThemeError
	}
	return codeRow(background, func() {
		stripeCell(stripe)
		if showNumbers {
			oldText, newText := "", ""
			if line.OldLine > 0 {
				oldText = strconv.Itoa(line.OldLine)
			}
			if line.NewLine > 0 {
				newText = strconv.Itoa(line.NewLine)
			}
			textCell(oldText, oldW, ui.ThemeMuted, ui.TextEnd)
			textCell(newText, newW, ui.ThemeMuted, ui.TextEnd)
		}
		markerNode := textCell(marker, markerW, markerColor, ui.TextStart)
		markerNode.Bold()
		textCell(line.Text, 0, ui.ThemeText, ui.TextStart)
	})
}

func splitCodeLines(text string) []string {
	if text == "" {
		return nil
	}
	text = normalizeNewlines(text)
	return strings.Split(text, "\n")
}

func normalizeNewlines(text string) string {
	if !strings.ContainsRune(text, '\r') {
		return text
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n")
}

type diffOpKind uint8

const (
	opEqual diffOpKind = iota
	opDelete
	opInsert
)

type diffOp struct {
	kind diffOpKind
	text string
}

// maxDiffEditDistance bounds Myers trace storage. Above this edit distance we
// fall back to a deterministic whole-block replacement diff.
const maxDiffEditDistance = 2000

func diffOps(a, b []string) []diffOp {
	prefix := 0
	for prefix < len(a) && prefix < len(b) && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(a)-prefix && suffix < len(b)-prefix && a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}
	ops := make([]diffOp, 0, len(a)+len(b))
	for i := range prefix {
		ops = append(ops, diffOp{kind: opEqual, text: a[i]})
	}
	midA := a[prefix : len(a)-suffix]
	midB := b[prefix : len(b)-suffix]
	ops = append(ops, myersOps(midA, midB)...)
	for i := range suffix {
		idx := len(a) - suffix + i
		ops = append(ops, diffOp{kind: opEqual, text: a[idx]})
	}
	return ops
}

func replaceAllOps(a, b []string) []diffOp {
	ops := make([]diffOp, 0, len(a)+len(b))
	for _, text := range a {
		ops = append(ops, diffOp{kind: opDelete, text: text})
	}
	for _, text := range b {
		ops = append(ops, diffOp{kind: opInsert, text: text})
	}
	return ops
}

func myersOps(a, b []string) []diffOp {
	n, m := len(a), len(b)
	if n == 0 && m == 0 {
		return nil
	}
	if n == 0 {
		return replaceAllOps(nil, b)
	}
	if m == 0 {
		return replaceAllOps(a, nil)
	}
	maxD := n + m
	offset := maxD + 1
	v := make([]int, 2*maxD+3)
	trace := make([][]int, 0, minInt(maxD, 64)+1)
	for d := 0; d <= maxD; d++ {
		if d > maxDiffEditDistance {
			return replaceAllOps(a, b)
		}
		snap := make([]int, 2*d+3)
		for k := -d - 1; k <= d+1; k++ {
			snap[k+d+1] = v[offset+k]
		}
		trace = append(trace, snap)
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[offset+k-1] < v[offset+k+1]) {
				x = v[offset+k+1]
			} else {
				x = v[offset+k-1] + 1
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[offset+k] = x
			if x >= n && y >= m {
				return backtrackOps(trace, a, b, d, offset)
			}
		}
	}
	return replaceAllOps(a, b)
}

func backtrackOps(trace [][]int, a, b []string, d, offset int) []diffOp {
	x, y := len(a), len(b)
	rev := make([]diffOp, 0, x+y)
	for d > 0 {
		snap := trace[d]
		k := x - y
		var prevK int
		if k == -d || (k != d && snap[k-1+d+1] < snap[k+1+d+1]) {
			prevK = k + 1
		} else {
			prevK = k - 1
		}
		prevX := snap[prevK+d+1]
		prevY := prevX - prevK
		for x > prevX && y > prevY {
			x--
			y--
			rev = append(rev, diffOp{kind: opEqual, text: a[x]})
		}
		if x == prevX {
			y--
			rev = append(rev, diffOp{kind: opInsert, text: b[y]})
		} else {
			x--
			rev = append(rev, diffOp{kind: opDelete, text: a[x]})
		}
		x, y = prevX, prevY
		d--
	}
	for x > 0 && y > 0 {
		x--
		y--
		rev = append(rev, diffOp{kind: opEqual, text: a[x]})
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
