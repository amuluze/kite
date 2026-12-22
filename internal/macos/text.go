//go:build darwin && !ios

package macos

import (
	"sync"

	"github.com/amuluze/kite/ui"
)

// TextMeasurer implements ui.TextMeasurer with CoreText, giving layouts on
// macOS the same glyph advances the renderer draws.
type TextMeasurer struct{}

func (TextMeasurer) Measure(text string, size float64, weight ui.FontWeight) ui.TextMetrics {
	var m ui.TextMetrics
	withPool(func() {
		line := lineFor(text, size, weight, ui.ColorWhite)
		if line == 0 {
			return
		}
		var ascent, descent, leading float64
		width := ctLineBounds(line, &ascent, &descent, &leading)
		m = ui.TextMetrics{Width: width, Ascent: ascent, Descent: descent}
	})
	return m
}

func weightValue(w ui.FontWeight) float64 {
	switch w {
	case ui.WeightMedium:
		return 0.23
	case ui.WeightSemibold:
		return 0.3
	case ui.WeightBold:
		return 0.4
	default:
		return 0.0
	}
}

// lineKey identifies a glyph line: its text, font and color.
type lineKey struct {
	text   string
	size   float64
	weight ui.FontWeight
	color  ui.Color
}

// fontKey identifies a system font instance.
type fontKey struct {
	size, weight float64
}

const (
	maxLineCache = 256
	maxFontCache = 64
)

var (
	lineMu    sync.Mutex
	lineCache = map[lineKey]uintptr{}

	fontMu    sync.Mutex
	fontCache = map[fontKey]id{}
)

// lineFor returns a CTLine owned by the cache, which callers must not
// release. A line is immutable, so text that did not change reuses one line
// across frames instead of rebuilding its string, attributes and glyphs on
// every draw. The cache is dropped whole at maxLineCache, which keeps typing
// in a text field from growing it without limit.
func lineFor(text string, size float64, weight ui.FontWeight, color ui.Color) uintptr {
	k := lineKey{text: text, size: size, weight: weight, color: color}
	lineMu.Lock()
	defer lineMu.Unlock()
	if line, ok := lineCache[k]; ok {
		return line
	}
	line := makeLine(text, size, weight, color)
	if line == 0 {
		return 0
	}
	if len(lineCache) >= maxLineCache {
		for _, old := range lineCache {
			cfRelease(old)
		}
		clear(lineCache)
	}
	lineCache[k] = line
	return line
}

// cachedFont returns an NSFont owned by the cache. Fonts are immutable and
// few, so one instance serves every line that shares size and weight.
func cachedFont(size, weight float64) id {
	k := fontKey{size: size, weight: weight}
	fontMu.Lock()
	defer fontMu.Unlock()
	if f, ok := fontCache[k]; ok {
		return f
	}
	if len(fontCache) >= maxFontCache {
		for _, old := range fontCache {
			release(old)
		}
		clear(fontCache)
	}
	f := retain(nsFont(size, weight))
	fontCache[k] = f
	return f
}

// makeLine creates a retained CoreText line for text. The caller releases it.
func makeLine(text string, size float64, weight ui.FontWeight, color ui.Color) uintptr {
	if size <= 0 {
		size = 14
	}
	str := nsString(text)
	attrs := alloc("NSMutableDictionary")
	font := cachedFont(size, weightValue(weight))
	col := nsColor(color)
	msgSetObjectForKey(attrs, sel("setObject:forKey:"), font, nsFontAttrName)
	msgSetObjectForKey(attrs, sel("setObject:forKey:"), col, nsColorAttrName)
	attrStr := msgInitAttrString(send(class("NSAttributedString"), "alloc"), sel("initWithString:attributes:"), str, attrs)
	line := ctLineCreate(uintptr(attrStr))
	release(attrStr)
	release(attrs)
	release(str)
	return line
}
