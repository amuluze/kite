//go:build darwin && !ios

package macos

import (
	"unicode/utf16"

	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

func utf16Units(runes []rune) uint {
	n := uint(0)
	for _, r := range runes {
		n += uint(utf16.RuneLen(r))
	}
	return n
}

func utf16Prefix(runes []rune, count int) uint {
	count = max(0, min(count, len(runes)))
	return utf16Units(runes[:count])
}

func runeAtUTF16(runes []rune, unit uint) int {
	for i, r := range runes {
		if unit == 0 {
			return i
		}
		n := uint(utf16.RuneLen(r))
		if unit < n {
			return i
		}
		unit -= n
	}
	return len(runes)
}

func clampRuneRange(a, b, n int) (start, end int) {
	if a < 0 {
		a = 0
	}
	if a > n {
		a = n
	}
	if b < 0 {
		b = 0
	}
	if b > n {
		b = n
	}
	if a > b {
		return b, a
	}
	return a, b
}

// keyEventForSelector maps AppKit's text system command selectors to Kite
// key events when an input method interprets a key.
func keyEventForSelector(cmd objc.SEL) (ui.KeyEvent, bool) {
	switch cmd {
	case sel("insertNewline:"), sel("insertNewlineIgnoringFieldEditor:"):
		return ui.KeyEvent{Key: "Enter"}, true
	case sel("insertTab:"), sel("insertBacktab:"):
		return ui.KeyEvent{Key: "Tab"}, true
	case sel("deleteBackward:"), sel("deleteWordBackward:"), sel("deleteToBeginningOfLine:"):
		return ui.KeyEvent{Key: "Backspace"}, true
	case sel("deleteForward:"), sel("deleteWordForward:"):
		return ui.KeyEvent{Key: "Delete"}, true
	case sel("moveLeft:"), sel("moveBackward:"):
		return ui.KeyEvent{Key: "Left"}, true
	case sel("moveRight:"), sel("moveForward:"):
		return ui.KeyEvent{Key: "Right"}, true
	case sel("moveUp:"):
		return ui.KeyEvent{Key: "Up"}, true
	case sel("moveDown:"):
		return ui.KeyEvent{Key: "Down"}, true
	case sel("moveToBeginningOfLine:"), sel("moveToBeginningOfDocument:"):
		return ui.KeyEvent{Key: "Home"}, true
	case sel("moveToEndOfLine:"), sel("moveToEndOfDocument:"):
		return ui.KeyEvent{Key: "End"}, true
	case sel("cancelOperation:"):
		return ui.KeyEvent{Key: "Escape"}, true
	}
	return ui.KeyEvent{}, false
}
