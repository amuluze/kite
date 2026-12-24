package ui

import (
	"strings"
	"time"
	"unicode"
)

const selectTypeaheadTimeout = 700 * time.Millisecond

func (e *Engine) clearTypeahead(n *Node) {
	if e.typeaheadNode == nil || n == nil || e.typeaheadNode == n {
		e.typeaheadNode = nil
		e.typeaheadBuf = ""
	}
}

func (e *Engine) now() time.Time {
	if e.nowFn != nil {
		return e.nowFn()
	}
	return time.Now()
}

// selectTypeahead selects the next option matching a keyboard prefix while a
// Select is focused. Repeated presses of the same single character cycle
// through options starting with that character; distinct characters extend a
// multi-character prefix within selectTypeaheadTimeout.
func (e *Engine) selectTypeahead(n *Node, text string) bool {
	if n == nil || n.kind != kindSelect || n.effectiveDisabled() || len(n.options) == 0 {
		return false
	}
	if text == "" || strings.TrimSpace(text) != text {
		return false
	}
	for _, r := range text {
		if !unicode.IsPrint(r) {
			return false
		}
	}

	now := e.now()
	// Window is [0, selectTypeaheadTimeout): elapsed >= 700ms starts a fresh
	// prefix buffer so deterministic virtual clocks hit the boundary at 700ms.
	if e.typeaheadNode != n || now.Sub(e.typeaheadAt) >= selectTypeaheadTimeout {
		e.typeaheadBuf = ""
	}
	e.typeaheadNode = n
	e.typeaheadAt = now

	nextBuf := e.typeaheadBuf + strings.ToLower(text)
	prefix := nextBuf
	if len([]rune(nextBuf)) > 1 && allRunesSame(nextBuf) {
		prefix = string([]rune(nextBuf)[0])
	}

	match := func(label string) bool {
		return strings.HasPrefix(strings.ToLower(label), prefix)
	}

	// Always advance from the current selection and wrap around; a single
	// unique match still resolves back to its own index on the wrap pass.
	count := len(n.options)
	start := (n.selectedIndex + 1) % count
	for step := 0; step < count; step++ {
		idx := (start + step) % count
		if match(n.options[idx]) {
			e.typeaheadBuf = prefix
			e.selectOptionIndex(n, idx)
			return true
		}
	}
	e.typeaheadBuf = ""
	return false
}

func allRunesSame(s string) bool {
	runes := []rune(s)
	if len(runes) == 0 {
		return false
	}
	for _, r := range runes[1:] {
		if r != runes[0] {
			return false
		}
	}
	return true
}
