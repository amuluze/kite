package ui

import (
	"fmt"
	"strings"
	"unicode"
)

// handleListTypeahead jumps selection to a visible item matching the typed
// prefix while opt-in list typeahead is active. It shares Engine's 700ms prefix
// buffer with Select typeahead and applies selection through the exact same
// commit path as arrow/PageUp/PageDown navigation.
func (ls *listState[T, K]) handleListTypeahead(text string) bool {
	if ls == nil || ls.n == nil || ls.n.engine == nil || ls.n.effectiveDisabled() {
		return false
	}
	count := len(ls.items)
	if count == 0 || text == "" || strings.TrimSpace(text) != text {
		return false
	}
	for _, r := range text {
		if !unicode.IsPrint(r) {
			return false
		}
	}

	e := ls.n.engine
	now := e.now()
	if e.typeaheadNode != ls.n || now.Sub(e.typeaheadAt) >= selectTypeaheadTimeout {
		e.typeaheadBuf = ""
	}
	e.typeaheadNode = ls.n
	e.typeaheadAt = now

	nextBuf := e.typeaheadBuf + strings.ToLower(text)
	prefix := nextBuf
	if len([]rune(nextBuf)) > 1 && allRunesSame(nextBuf) {
		prefix = string([]rune(nextBuf)[0])
	}

	copyFn := ls.rowCopyTextFunc()
	labelOf := func(v T) string {
		if copyFn != nil {
			return copyFn(v)
		}
		return fmt.Sprint(v)
	}

	cur := ls.selSig.Peek()
	start := 0
	if cur >= 0 && cur < count {
		start = (cur + 1) % count
	}
	for step := 0; step < count; step++ {
		idx := (start + step) % count
		if strings.HasPrefix(strings.ToLower(labelOf(ls.items[idx])), prefix) {
			e.typeaheadBuf = prefix
			return ls.commitListKeyboardSelection(idx, false)
		}
	}
	e.typeaheadBuf = ""
	return false
}
