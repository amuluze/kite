package code

import (
	"fmt"
	"strings"

	"github.com/amuluze/kite/ui"
)

// MergeLineKind classifies one line in a three-way merge result.
type MergeLineKind int

const (
	// MergeContext marks a base line unchanged by both sides.
	MergeContext MergeLineKind = iota
	// MergeAppliedCurrent marks a line contributed only by current.
	MergeAppliedCurrent
	// MergeAppliedIncoming marks a line contributed only by incoming.
	MergeAppliedIncoming
	// MergeAppliedBoth marks a line both sides changed identically.
	MergeAppliedBoth
	// MergeConflictBase marks a base line inside a conflict block.
	MergeConflictBase
	// MergeConflictCurrent marks a current line inside a conflict block.
	MergeConflictCurrent
	// MergeConflictIncoming marks an incoming line inside a conflict block.
	MergeConflictIncoming
)

// MergeChoice selects one side (or both) when resolving a
// conflict block.
type MergeChoice int

const (
	// MergeCurrent keeps the current (ours) side of a conflict.
	MergeCurrent MergeChoice = iota
	// MergeIncoming keeps the incoming (theirs) side of a conflict.
	MergeIncoming
	// MergeBoth keeps current lines followed by incoming lines.
	MergeBoth
)

// MergeLine is one content line in a MergeResult. Conflict is the
// zero-based conflict index, or -1 for non-conflict lines.
type MergeLine struct {
	Kind     MergeLineKind
	Text     string
	Conflict int
}

// MergeConflict describes one overlapping region both sides
// changed differently. Base, Current and Incoming hold the normalized lines for
// the conflicted region in their respective side.
type MergeConflict struct {
	Index    int
	Base     []string
	Current  []string
	Incoming []string
}

// MergeResult is the deterministic line-level result of
// MergeText. Lines contains every content line in merged order (conflict blocks
// appear as Base, Current then Incoming entries tagged with Conflict); Conflicts
// lists conflict blocks in order; Text is the clean merged text when Conflicts
// is empty, otherwise the diff3-style text with "<<<<<<< current",
// "||||||| base", "=======", ">>>>>>> incoming" markers.
type MergeResult struct {
	Lines     []MergeLine
	Conflicts []MergeConflict
	Text      string
}

// MergeOptions configures CodeMerge.
type MergeOptions struct {
	// Height fixes the scroll viewport height in points; values <= 0 use 240.
	Height float64
	// OnAccept, when non-nil, makes conflict blocks render Accept current,
	// Accept incoming and Accept both buttons that call it with the conflict
	// index and chosen side. When nil conflict blocks render read-only markers.
	OnAccept func(conflict int, choice MergeChoice)
}

// MergeText performs a deterministic line-based three-way merge of
// base, current (ours) and incoming (theirs). Newlines are normalized to LF
// first. Same-input semantics are exact: if current and incoming match, the
// result is that text with no conflicts; if base matches current the result is
// incoming; if base matches incoming the result is current. Otherwise changes
// on non-overlapping base regions are auto-applied, identical overlapping
// changes are applied once, and overlapping different changes (including
// different insertions at the same base position) become conflict blocks.
// Empty text has zero lines; a trailing newline keeps the final empty line.
func MergeText(base, current, incoming string) MergeResult {
	baseN := normalizeNewlines(base)
	curN := normalizeNewlines(current)
	incN := normalizeNewlines(incoming)

	if curN == incN {
		return cleanMergeResult(curN)
	}
	if baseN == curN {
		return cleanMergeResult(incN)
	}
	if baseN == incN {
		return cleanMergeResult(curN)
	}

	baseLines := splitCodeLines(baseN)
	curLines := splitCodeLines(curN)
	incLines := splitCodeLines(incN)
	curHunks := diffHunks(baseLines, curLines)
	incHunks := diffHunks(baseLines, incLines)

	var lines []MergeLine
	var conflicts []MergeConflict
	pos := 0
	i, j := 0, 0
	for i < len(curHunks) || j < len(incHunks) {
		nextStart := len(baseLines)
		if i < len(curHunks) && curHunks[i].start < nextStart {
			nextStart = curHunks[i].start
		}
		if j < len(incHunks) && incHunks[j].start < nextStart {
			nextStart = incHunks[j].start
		}
		if pos < nextStart {
			for _, text := range baseLines[pos:nextStart] {
				lines = append(lines, MergeLine{Kind: MergeContext, Text: text, Conflict: -1})
			}
			pos = nextStart
		}
		if i < len(curHunks) && j < len(incHunks) && hunksOverlap(curHunks[i], incHunks[j]) {
			ciEnd, iiEnd, start, end := mergeCluster(curHunks, i, incHunks, j)
			curRegion := buildRegion(curHunks[i:ciEnd], baseLines, start, end)
			incRegion := buildRegion(incHunks[j:iiEnd], baseLines, start, end)
			if equalStrings(curRegion, incRegion) {
				for _, text := range curRegion {
					lines = append(lines, MergeLine{Kind: MergeAppliedBoth, Text: text, Conflict: -1})
				}
			} else {
				conflictIdx := len(conflicts)
				baseRegion := append([]string(nil), baseLines[start:end]...)
				currentRegion := append([]string(nil), curRegion...)
				incomingRegion := append([]string(nil), incRegion...)
				conflicts = append(conflicts, MergeConflict{
					Index:    conflictIdx,
					Base:     baseRegion,
					Current:  currentRegion,
					Incoming: incomingRegion,
				})
				for _, text := range baseRegion {
					lines = append(lines, MergeLine{Kind: MergeConflictBase, Text: text, Conflict: conflictIdx})
				}
				for _, text := range currentRegion {
					lines = append(lines, MergeLine{Kind: MergeConflictCurrent, Text: text, Conflict: conflictIdx})
				}
				for _, text := range incomingRegion {
					lines = append(lines, MergeLine{Kind: MergeConflictIncoming, Text: text, Conflict: conflictIdx})
				}
			}
			pos = end
			i, j = ciEnd, iiEnd
			continue
		}
		useCurrent := false
		if i < len(curHunks) && j < len(incHunks) {
			useCurrent = hunkBefore(curHunks[i], incHunks[j])
		} else {
			useCurrent = i < len(curHunks)
		}
		if useCurrent {
			h := curHunks[i]
			for _, text := range h.lines {
				lines = append(lines, MergeLine{Kind: MergeAppliedCurrent, Text: text, Conflict: -1})
			}
			if h.end > pos {
				pos = h.end
			}
			i++
		} else {
			h := incHunks[j]
			for _, text := range h.lines {
				lines = append(lines, MergeLine{Kind: MergeAppliedIncoming, Text: text, Conflict: -1})
			}
			if h.end > pos {
				pos = h.end
			}
			j++
		}
	}
	if pos < len(baseLines) {
		for _, text := range baseLines[pos:] {
			lines = append(lines, MergeLine{Kind: MergeContext, Text: text, Conflict: -1})
		}
	}

	return MergeResult{
		Lines:     lines,
		Conflicts: conflicts,
		Text:      joinMergeLines(lines, conflicts),
	}
}

func cleanMergeResult(text string) MergeResult {
	lines := splitCodeLines(text)
	resultLines := make([]MergeLine, 0, len(lines))
	for _, line := range lines {
		resultLines = append(resultLines, MergeLine{Kind: MergeContext, Text: line, Conflict: -1})
	}
	return MergeResult{Lines: resultLines, Text: text}
}

// Resolve applies one MergeChoice per conflict in order and returns
// the resolved merged text. It reports false (and an empty string) when the
// number of choices does not equal len(Conflicts), when any choice is not
// MergeCurrent, MergeIncoming or MergeBoth, or when the result data is
// inconsistent. Resolve is valid for conflict-free results with zero choices.
func (r MergeResult) Resolve(choices []MergeChoice) (string, bool) {
	if len(choices) != len(r.Conflicts) {
		return "", false
	}
	for _, choice := range choices {
		if choice != MergeCurrent && choice != MergeIncoming && choice != MergeBoth {
			return "", false
		}
	}
	seen := make([]bool, len(r.Conflicts))
	var out []string
	for _, line := range r.Lines {
		if line.Conflict < 0 {
			out = append(out, line.Text)
			continue
		}
		idx := line.Conflict
		if idx >= len(r.Conflicts) {
			return "", false
		}
		if seen[idx] {
			continue
		}
		seen[idx] = true
		conflict := r.Conflicts[idx]
		switch choices[idx] {
		case MergeCurrent:
			out = append(out, conflict.Current...)
		case MergeIncoming:
			out = append(out, conflict.Incoming...)
		case MergeBoth:
			out = append(out, conflict.Current...)
			out = append(out, conflict.Incoming...)
		}
	}
	for _, ok := range seen {
		if !ok {
			return "", false
		}
	}
	return strings.Join(out, "\n"), true
}

// joinMergeLines renders lines with each conflict block expanded to diff3-style
// markers for unresolved conflicts in MergeResult.Text.
func joinMergeLines(lines []MergeLine, conflicts []MergeConflict) string {
	seen := make([]bool, len(conflicts))
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if line.Conflict < 0 || line.Conflict >= len(conflicts) {
			out = append(out, line.Text)
			continue
		}
		if seen[line.Conflict] {
			continue
		}
		seen[line.Conflict] = true
		conflict := conflicts[line.Conflict]
		out = append(out, "<<<<<<< current")
		out = append(out, conflict.Current...)
		out = append(out, "||||||| base")
		out = append(out, conflict.Base...)
		out = append(out, "=======")
		out = append(out, conflict.Incoming...)
		out = append(out, ">>>>>>> incoming")
	}
	return strings.Join(out, "\n")
}

// CodeMerge returns a scrollable three-way merge view for base,
// current and incoming. Non-conflicting changes render with a "+" marker and
// success stripe, context lines with a muted space marker, and conflict blocks
// with warning styling and explicit "<<<<<<< current", "||||||| base",
// "=======" and ">>>>>>> incoming" markers. When MergeOptions.OnAccept is nil
// the view is read-only; when set, each conflict block also renders Accept
// current, Accept incoming and Accept both buttons whose clicks report the
// conflict index and choice to OnAccept. Identical inputs collapse to their
// shared content without conflicts; an empty merged result with non-empty
// inputs renders "Merged result is empty", while all-empty inputs render
// "No differences". The returned node is a vertically scrolling container.
func CodeMerge(base, current, incoming string, opts ...MergeOptions) *ui.Node {
	var o MergeOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	result := MergeText(base, current, incoming)
	root := codeScroll(o.Height, "Code merge")
	if len(result.Lines) == 0 {
		message := "Merged result is empty"
		if normalizeNewlines(base) == "" && normalizeNewlines(current) == "" && normalizeNewlines(incoming) == "" {
			message = "No differences"
		}
		root.Children(func() {
			emptyCodeRow(message)
		})
		return root
	}
	metrics := ui.DefaultTheme.Metrics
	markerW := codeFontSize() + metrics.SpaceXS
	renderedConflicts := make([]bool, len(result.Conflicts))
	root.Children(func() {
		for _, line := range result.Lines {
			if line.Conflict >= 0 {
				idx := line.Conflict
				if idx < len(renderedConflicts) && !renderedConflicts[idx] {
					renderedConflicts[idx] = true
					renderConflictBlock(result.Conflicts[idx], o.OnAccept, markerW)
				}
				continue
			}
			renderMergeLine(line, markerW)
		}
	})
	return root
}

func renderMergeLine(line MergeLine, markerW float64) {
	marker := " "
	markerColor := ui.ThemeMuted
	background := ui.ThemeField
	stripe := ui.ThemeField
	if line.Kind != MergeContext {
		marker = "+"
		markerColor = ui.ThemeSuccess
		background = ui.ThemeSurface
		stripe = ui.ThemeSuccess
	}
	codeRow(background, func() {
		stripeCell(stripe)
		markerNode := textCell(marker, markerW, markerColor, ui.TextStart)
		markerNode.Bold()
		textCell(line.Text, 0, ui.ThemeText, ui.TextStart)
	})
}

func renderConflictBlock(conflict MergeConflict, onAccept func(int, MergeChoice), markerW float64) {
	warningBackground := ui.ThemeSurfaceAlt
	addBlockRow := func(marker, text string, markerColor ui.ThemeColor, textColor ui.ThemeColor) {
		codeRow(warningBackground, func() {
			stripeCell(ui.ThemeWarning)
			markerNode := textCell(marker, markerW, markerColor, ui.TextStart)
			markerNode.Bold()
			textCell(text, 0, textColor, ui.TextStart)
		})
	}
	addBlockRow("<", "<<<<<<< current", ui.ThemeWarning, ui.ThemeWarning)
	for _, text := range conflict.Current {
		addBlockRow("!", text, ui.ThemeWarning, ui.ThemeText)
	}
	addBlockRow("<", "||||||| base", ui.ThemeWarning, ui.ThemeMuted)
	for _, text := range conflict.Base {
		addBlockRow(" ", text, ui.ThemeMuted, ui.ThemeMuted)
	}
	addBlockRow("=", "=======", ui.ThemeWarning, ui.ThemeWarning)
	for _, text := range conflict.Incoming {
		addBlockRow("!", text, ui.ThemeWarning, ui.ThemeText)
	}
	addBlockRow(">", ">>>>>>> incoming", ui.ThemeWarning, ui.ThemeWarning)
	if onAccept == nil {
		return
	}
	index := conflict.Index
	metrics := ui.DefaultTheme.Metrics
	row := ui.Row().
		FillWidth().
		Height(codeRowHeight()).
		Gap(metrics.SpaceSM).
		PadXY(metrics.SpaceSM, 0).
		Background(ui.ThemeSurface)
	row.Children(func() {
		ui.Button("Accept current").
			Key(fmt.Sprintf("kite-code-merge-%d-current", index)).
			OnClick(func() { onAccept(index, MergeCurrent) })
		ui.Button("Accept incoming").
			Key(fmt.Sprintf("kite-code-merge-%d-incoming", index)).
			OnClick(func() { onAccept(index, MergeIncoming) })
		ui.Button("Accept both").
			Key(fmt.Sprintf("kite-code-merge-%d-both", index)).
			OnClick(func() { onAccept(index, MergeBoth) })
	})
}

type mergeHunk struct {
	start int
	end   int
	lines []string
}

func diffHunks(base, side []string) []mergeHunk {
	ops := diffOps(base, side)
	baseIdx := 0
	var hunks []mergeHunk
	for i := 0; i < len(ops); {
		if ops[i].kind == opEqual {
			baseIdx++
			i++
			continue
		}
		start := baseIdx
		var lines []string
		for i < len(ops) && ops[i].kind != opEqual {
			if ops[i].kind == opDelete {
				baseIdx++
			} else {
				lines = append(lines, ops[i].text)
			}
			i++
		}
		hunks = append(hunks, mergeHunk{start: start, end: baseIdx, lines: lines})
	}
	return hunks
}

func hunksOverlap(a, b mergeHunk) bool {
	aInsert := a.start == a.end
	bInsert := b.start == b.end
	if aInsert && bInsert {
		return a.start == b.start
	}
	if aInsert {
		return b.start < a.start && a.start < b.end
	}
	if bInsert {
		return a.start < b.start && b.start < a.end
	}
	return a.start < b.end && b.start < a.end
}

func hunkBefore(a, b mergeHunk) bool {
	if a.start != b.start {
		return a.start < b.start
	}
	aInsert := a.start == a.end
	return aInsert && b.start != b.end
}

func overlapCluster(h mergeHunk, start, end int) bool {
	if start == end {
		return h.start == start && h.end == h.start
	}
	if h.start == h.end {
		return start < h.start && h.start < end
	}
	return h.start < end && h.end > start
}

func mergeCluster(cur []mergeHunk, i int, inc []mergeHunk, j int) (ciEnd, iiEnd, start, end int) {
	start = minInt(cur[i].start, inc[j].start)
	end = maxInt(cur[i].end, inc[j].end)
	ciEnd, iiEnd = i, j
	for {
		grew := false
		for ciEnd < len(cur) && overlapCluster(cur[ciEnd], start, end) {
			if cur[ciEnd].start < start {
				start = cur[ciEnd].start
			}
			if cur[ciEnd].end > end {
				end = cur[ciEnd].end
			}
			ciEnd++
			grew = true
		}
		for iiEnd < len(inc) && overlapCluster(inc[iiEnd], start, end) {
			if inc[iiEnd].start < start {
				start = inc[iiEnd].start
			}
			if inc[iiEnd].end > end {
				end = inc[iiEnd].end
			}
			iiEnd++
			grew = true
		}
		if !grew {
			break
		}
	}
	return ciEnd, iiEnd, start, end
}

func buildRegion(hunks []mergeHunk, base []string, start, end int) []string {
	var out []string
	pos := start
	for _, h := range hunks {
		if h.start > pos {
			stop := minInt(h.start, end)
			if stop > pos {
				out = append(out, base[pos:stop]...)
			}
		}
		out = append(out, h.lines...)
		if h.end > pos {
			pos = h.end
		}
	}
	if pos < end {
		out = append(out, base[pos:end]...)
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
