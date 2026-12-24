package ui

import "unicode/utf16"

// GCB class codes match internal/tools/gen_grapheme's mapping.
const (
	gbOther uint8 = iota
	gbCR
	gbLF
	gbControl
	gbExtend
	gbZWJ
	gbSpacingMark
	gbPrepend
	gbRegionalIndicator
	gbL
	gbV
	gbT
	gbLV
	gbLVT
)

const (
	inCBNone uint8 = iota
	inCBConsonant
	inCBExtend
	inCBLinker
)

type graphemePropRange struct {
	lo, hi rune
	cls    uint8
}

type graphemeRange struct {
	lo, hi rune
}

func lookupPropClass(ranges []graphemePropRange, r rune) uint8 {
	lo, hi := 0, len(ranges)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		m := ranges[mid]
		if r < m.lo {
			hi = mid
		} else if r > m.hi {
			lo = mid + 1
		} else {
			return m.cls
		}
	}
	return 0
}

func gcbOf(r rune) uint8  { return lookupPropClass(graphemeBreakRanges[:], r) }
func inCBOf(r rune) uint8 { return lookupPropClass(inCBPropRanges[:], r) }

func isExtendedPictographic(r rune) bool {
	lo, hi := 0, len(extendedPictographicRanges)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		m := extendedPictographicRanges[mid]
		if r < m.lo {
			hi = mid
		} else if r > m.hi {
			lo = mid + 1
		} else {
			return true
		}
	}
	return false
}

const (
	incbStateNone uint8 = iota
	incbStateConsonant
	incbStateSawLinker
)

// graphemeScanState tracks O(1) left context for UAX #29 extended grapheme
// cluster rules GB3–GB13 (Unicode 16.0.0). All offsets are rune indices.
type graphemeScanState struct {
	prevGCB         uint8
	riBefore        int
	incbState       uint8
	extPictChain    bool // suffix ending at previous rune matches ExtPict Extend*
	zwjAfterExtPict bool // previous rune is ZWJ preceded by ExtPict Extend*
}

func (s *graphemeScanState) breakBefore(r rune) bool {
	pa, pb := s.prevGCB, gcbOf(r)
	switch {
	case pa == gbCR && pb == gbLF: // GB3
		return false
	case pa == gbCR || pa == gbLF || pa == gbControl: // GB4
		return true
	case pb == gbCR || pb == gbLF || pb == gbControl: // GB5
		return true
	case pa == gbL && (pb == gbL || pb == gbV || pb == gbLV || pb == gbLVT): // GB6
		return false
	case (pa == gbLV || pa == gbV) && (pb == gbV || pb == gbT): // GB7
		return false
	case (pa == gbLVT || pa == gbT) && pb == gbT: // GB8
		return false
	case pb == gbExtend || pb == gbZWJ: // GB9
		return false
	case pb == gbSpacingMark: // GB9a
		return false
	case pa == gbPrepend: // GB9b
		return false
	case inCBOf(r) == inCBConsonant && s.incbState == incbStateSawLinker: // GB9c
		return false
	case isExtendedPictographic(r) && s.zwjAfterExtPict: // GB11
		return false
	case pa == gbRegionalIndicator && pb == gbRegionalIndicator: // GB12/13
		return s.riBefore%2 == 0
	default: // GB999
		return true
	}
}

func (s *graphemeScanState) consume(r rune) {
	pb := gcbOf(r)
	prevExtChain := s.extPictChain
	s.zwjAfterExtPict = pb == gbZWJ && prevExtChain
	if isExtendedPictographic(r) {
		s.extPictChain = true
	} else if pb != gbExtend {
		s.extPictChain = false
	}

	switch inCBOf(r) {
	case inCBConsonant:
		s.incbState = incbStateConsonant
	case inCBLinker:
		if s.incbState == incbStateConsonant || s.incbState == incbStateSawLinker {
			s.incbState = incbStateSawLinker
		}
	case inCBExtend:
		// Keep current InCB chain state unchanged.
	default:
		s.incbState = incbStateNone
	}

	if pb == gbRegionalIndicator {
		s.riBefore++
	} else {
		s.riBefore = 0
	}
	s.prevGCB = pb
}

func graphemeBoundariesOfRunes(runes []rune) []int {
	if len(runes) == 0 {
		return []int{0}
	}
	out := make([]int, 1, len(runes)/2+2)
	out[0] = 0
	var sc graphemeScanState
	for i, r := range runes {
		if i > 0 && sc.breakBefore(r) {
			out = append(out, i)
		}
		sc.consume(r)
	}
	out = append(out, len(runes))
	return out
}

// localGraphemeSegmentStart returns an index <= caret that is guaranteed to be
// a grapheme boundary (start of text, or a Control/CR/LF boundary before it), so
// scanner state starting fresh at that index is exact.
func localGraphemeSegmentStart(runes []rune, caret int) int {
	if caret > len(runes) {
		caret = len(runes)
	}
	if caret < 0 {
		caret = 0
	}
	i := caret - 1
	for i > 0 {
		c := gcbOf(runes[i])
		if c == gbControl || c == gbCR || c == gbLF {
			return i
		}
		i--
	}
	return 0
}

// prevGraphemeBoundary returns the largest grapheme boundary strictly less than
// caret (rune index). Callers use it for Left arrow and Backspace.
func prevGraphemeBoundary(runes []rune, caret int) int {
	if caret <= 0 {
		return 0
	}
	if caret > len(runes) {
		caret = len(runes)
	}
	segStart := localGraphemeSegmentStart(runes, caret)
	prev := segStart
	var sc graphemeScanState
	for i := segStart; i < caret; i++ {
		r := runes[i]
		if i > segStart && sc.breakBefore(r) {
			prev = i
		}
		sc.consume(r)
	}
	return prev
}

// nextGraphemeBoundary returns the smallest grapheme boundary strictly greater
// than caret (rune index). Callers use it for Right arrow and forward Delete.
func nextGraphemeBoundary(runes []rune, caret int) int {
	if caret < 0 {
		caret = 0
	}
	if caret >= len(runes) {
		return len(runes)
	}
	segStart := localGraphemeSegmentStart(runes, caret)
	var sc graphemeScanState
	for i := segStart; i < caret; i++ {
		sc.consume(runes[i])
	}
	for i := caret; i < len(runes); i++ {
		if i > caret && sc.breakBefore(runes[i]) {
			return i
		}
		sc.consume(runes[i])
	}
	return len(runes)
}

// snapGraphemeBoundaryDown rounds a rune index down to the grapheme cluster
// start containing it (or returns it unchanged when it is already a boundary).
func snapGraphemeBoundaryDown(runes []rune, caret int) int {
	if caret <= 0 {
		return 0
	}
	if caret >= len(runes) {
		return len(runes)
	}
	segStart := localGraphemeSegmentStart(runes, caret)
	last := segStart
	var sc graphemeScanState
	for i := segStart; i <= caret; i++ {
		r := runes[i]
		if i > segStart {
			if sc.breakBefore(r) {
				last = i
			}
			if i == caret {
				return last
			}
		}
		sc.consume(r)
	}
	return last
}

// snapGraphemeBoundaryUp rounds a rune index up to the nearest grapheme boundary
// (or returns it unchanged when already on one).
func snapGraphemeBoundaryUp(runes []rune, caret int) int {
	if caret <= 0 {
		return 0
	}
	if caret >= len(runes) {
		return len(runes)
	}
	segStart := localGraphemeSegmentStart(runes, caret)
	var sc graphemeScanState
	for i := segStart; i < caret; i++ {
		sc.consume(runes[i])
	}
	// At position caret: compute whether a boundary exists before runes[caret].
	if sc.breakBefore(runes[caret]) {
		return caret
	}
	return nextGraphemeBoundary(runes, caret)
}

// ---------------------------------------------------------------------------
// Public coordinate conversion helpers
//
// Kite text widgets store internal caret/selection positions as rune indices
// (0..len([]rune(text))). IME TextRange and CharacterIndexForPoint use UTF-16
// code-unit indices (NSTextInputClient). Grapheme indices count UAX #29 extended
// grapheme clusters (0..GraphemeCount(text)). These pure functions convert at
// the boundaries without mixing units inside a single index parameter.
// ---------------------------------------------------------------------------

// UTF16IndexFromRuneIndex converts a rune index in text (clamped to
// [0, GraphemeCount runes total], i.e. len([]rune(text))) to its UTF-16 code-unit
// offset for NSTextInputClient (TextRange, replacementRange, selectedRange).
// Boundary positions map back exactly via RuneIndexFromUTF16Index.
func UTF16IndexFromRuneIndex(text string, runeIndex int) int {
	runes := []rune(text)
	if runeIndex <= 0 {
		return 0
	}
	if runeIndex > len(runes) {
		runeIndex = len(runes)
	}
	u := 0
	for _, r := range runes[:runeIndex] {
		w := utf16.RuneLen(r)
		if w < 1 {
			w = 1
		}
		u += w
	}
	return u
}

// RuneIndexFromUTF16Index converts a UTF-16 code-unit index in text (as used by
// IME TextRange / CharacterIndexForPoint) to a rune index. A UTF-16 index that
// falls in the middle of a surrogate pair (astral rune) rounds down to that
// rune's start so the result never splits a surrogate pair. Values are clamped
// to [0, len([]rune(text))].
func RuneIndexFromUTF16Index(text string, utf16Index int) int {
	if utf16Index <= 0 {
		return 0
	}
	runes := []rune(text)
	u := 0
	for i, r := range runes {
		w := utf16.RuneLen(r)
		if w < 1 {
			w = 1
		}
		if u+w > utf16Index {
			return i
		}
		u += w
	}
	return len(runes)
}

// GraphemeCount returns the number of extended grapheme clusters (UAX #29) in
// text. A grapheme cluster index ranges over [0, GraphemeCount(text)) for
// clusters and [0, GraphemeCount(text)] for boundaries.
func GraphemeCount(text string) int {
	runes := []rune(text)
	if len(runes) == 0 {
		return 0
	}
	count := 1
	var sc graphemeScanState
	for i, r := range runes {
		if i > 0 && sc.breakBefore(r) {
			count++
		}
		sc.consume(r)
	}
	return count
}

// RuneIndexAtGraphemeIndex returns the rune index (0..len([]rune(text))) of the
// start of grapheme cluster graphemeIndex, or len([]rune(text)) when
// graphemeIndex == GraphemeCount(text). Out-of-range values clamp to [0, runeLen].
func RuneIndexAtGraphemeIndex(text string, graphemeIndex int) int {
	if graphemeIndex <= 0 {
		return 0
	}
	runes := []rune(text)
	g := 0
	var sc graphemeScanState
	for i, r := range runes {
		if i > 0 && sc.breakBefore(r) {
			g++
			if g == graphemeIndex {
				return i
			}
		}
		sc.consume(r)
	}
	return len(runes)
}

// GraphemeIndexAtRuneIndex returns the 0-based grapheme cluster index containing
// runeIndex (a position between runes at a boundary is the start of that next
// cluster, matching Left/Right navigation), clamped to
// [0, GraphemeCount(text)]. Interior rune positions of a cluster map to that
// cluster's ordinal.
func GraphemeIndexAtRuneIndex(text string, runeIndex int) int {
	runes := []rune(text)
	if runeIndex <= 0 || len(runes) == 0 {
		return 0
	}
	if runeIndex >= len(runes) {
		// Count clusters at the end boundary.
		g := 1
		var sc graphemeScanState
		for i, r := range runes {
			if i > 0 && sc.breakBefore(r) {
				g++
			}
			sc.consume(r)
		}
		return g
	}
	curG := 0
	var sc graphemeScanState
	for i := 0; i <= runeIndex; i++ {
		r := runes[i]
		if i > 0 && sc.breakBefore(r) {
			curG++
		}
		if i == runeIndex {
			return curG
		}
		sc.consume(r)
	}
	return curG
}
