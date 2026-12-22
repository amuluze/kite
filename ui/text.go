package ui

// TextMeasurer measures a single line of text in points, returning its
// advance width and ascent/descent from the baseline.
type TextMetrics struct {
	Width   float64
	Ascent  float64
	Descent float64
}

// TextMeasurer measures text with a platform text engine. The UI package has
// a deterministic fallback used by the headless tester; the macOS backend
// supplies a CoreText measurer.
type TextMeasurer interface {
	Measure(text string, size float64, weight FontWeight) TextMetrics
}

// heuristicMeasurer is used when no platform measurer is installed, keeping
// tests deterministic across machines.
type heuristicMeasurer struct{}

func (heuristicMeasurer) Measure(text string, size float64, weight FontWeight) TextMetrics {
	var w float64
	for _, r := range text {
		if r >= 0x2E80 {
			w += size
		} else if r == ' ' {
			w += size * 0.28
		} else if r >= '0' && r <= '9' {
			w += size * 0.56
		} else {
			w += size * 0.52
		}
	}
	if weight == WeightBold || weight == WeightSemibold {
		w *= 1.02
	}
	return TextMetrics{Width: w, Ascent: size * 0.8, Descent: size * 0.2}
}

// maxTextCache bounds the engine's measurement cache. Text that changes on
// every keystroke would otherwise grow it without limit, so at the bound the
// engine drops the whole cache instead of tracking ages.
const maxTextCache = 512

// textKey identifies one measurement: a string in one font.
type textKey struct {
	text   string
	size   float64
	weight FontWeight
}

// measureText returns the metrics of a single line, caching them. Layout
// measures a node more than once per pass and painting measures every text op
// of every frame, while a platform measurer builds a glyph line per call.
func (e *Engine) measureText(text string, size float64, weight FontWeight) TextMetrics {
	k := textKey{text: text, size: size, weight: weight}
	if m, ok := e.textCache[k]; ok {
		return m
	}
	m := e.textMeasure
	if m == nil {
		m = heuristicMeasurer{}
	}
	v := m.Measure(text, size, weight)
	if e.textCache == nil {
		e.textCache = make(map[textKey]TextMetrics)
	} else if len(e.textCache) >= maxTextCache {
		clear(e.textCache)
	}
	e.textCache[k] = v
	return v
}
