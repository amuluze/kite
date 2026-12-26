//go:build darwin && !ios

package macos

import (
	"sync"

	"github.com/amuluze/kite/ui"
)

// TextMeasurer implements ui.TextMeasurer with CoreText, giving layouts on
// macOS the same glyph advances the renderer draws. Lines carry no foreground
// color attribute, so the same CTLine serves every draw color.
type TextMeasurer struct{}

func (TextMeasurer) Measure(text string, size float64, weight ui.FontWeight) ui.TextMetrics {
	return measureLine(text, size, weight, false)
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// MeasureMonospace measures text with the system monospaced font, matching
// what OpTextMono draws.
func (TextMeasurer) MeasureMonospace(text string, size float64, weight ui.FontWeight) ui.TextMetrics {
	return measureLine(text, size, weight, true)
}

func measureLine(text string, size float64, weight ui.FontWeight, mono bool) ui.TextMetrics {
	var m ui.TextMetrics
	withPool(func() {
		line := lineForMode(text, size, weight, mono)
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

// lineKey identifies a glyph line by text, size and weight — deliberately NOT
// color, so recoloring text hits the same cached CTLine and never creates a
// second cache entry. Foreground color is applied via CGContextSetRGBFillColor
// at draw time.
type lineKey struct {
	text   string
	size   float64
	weight ui.FontWeight
	mono   bool
}

// fontKey identifies a system font instance.
type fontKey struct {
	size, weight float64
	mono         bool
}

const (
	// maxLineCache bounds retained CTLine handles in the LRU. 2048 comfortably
	// covers dense 4K/5K screens of Diff lines and table cells while keeping
	// memory bounded; eviction drops only the single least-recently-used entry.
	maxLineCache = 2048
	maxFontCache = 128
)

var (
	lineCache = newLRUCache[lineKey](maxLineCache)

	fontMu    sync.Mutex
	fontCache = map[fontKey]id{}
)

// lineFor returns a CTLine owned by the cache, which callers must not
// release. A line is immutable, so text that did not change reuses one line
// across frames instead of rebuilding its string, attributes and glyphs on
// every draw. A bounded LRU evicts only the least-recently-used entry so
// working sets larger than small thresholds never thrash the whole cache.
func lineFor(text string, size float64, weight ui.FontWeight) uintptr {
	return lineForMode(text, size, weight, false)
}

func lineForMode(text string, size float64, weight ui.FontWeight, mono bool) uintptr {
	k := lineKey{text: text, size: size, weight: weight, mono: mono}
	return lineCache.getOrAdd(k, func() uintptr {
		return makeLine(text, size, weight, mono)
	}, func(old uintptr) {
		cfRelease(old)
	})
}

// cachedFont returns an NSFont owned by the cache. Fonts are immutable and
// few, so one instance serves every line that shares size, weight and family.
func cachedFont(size, weight float64, mono bool) id {
	k := fontKey{size: size, weight: weight, mono: mono}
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
	f := retain(fontFor(size, weight, mono))
	fontCache[k] = f
	return f
}

func fontFor(size, weight float64, mono bool) id {
	if mono {
		return nsMonospacedFont(size, weight)
	}
	return nsFont(size, weight)
}

// makeLine creates a retained colorless CoreText line for text. The caller releases it.
// Omitting NSForegroundColorAttributeName makes CTLineDraw use the context's
// current fill color at draw time.
func makeLine(text string, size float64, weight ui.FontWeight, mono bool) uintptr {
	if size <= 0 {
		size = 14
	}
	str := nsString(text)
	attrs := alloc("NSMutableDictionary")
	font := cachedFont(size, weightValue(weight), mono)
	msgSetObjectForKey(attrs, sel("setObject:forKey:"), font, nsFontAttrName)
	// Tell CoreText to take the foreground color from the CGContext fill color
	// at draw time (without storing a concrete color in the line's attributes).
	if ctForegroundFromContextAttr != 0 && cfBoolTrueVal != 0 {
		msgSetObjectForKey(attrs, sel("setObject:forKey:"), cfBoolTrueVal, ctForegroundFromContextAttr)
	}
	attrStr := msgInitAttrString(send(class("NSAttributedString"), "alloc"), sel("initWithString:attributes:"), str, attrs)
	line := ctLineCreate(uintptr(attrStr))
	release(attrStr)
	release(attrs)
	release(str)
	return line
}
