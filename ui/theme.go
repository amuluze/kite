package ui

import (
	"math"
	"sync"
	"weak"
)

// ThemeMetrics holds the semantic typography, radius, spacing and control size
// tokens. FontSizeBody, FontSizeCaption, FontSizeTitle, ControlHeight and
// RowHeight fall back to their built-in positive defaults when <= 0; radii and
// spacing accept 0. LineHeight is the minimum line box height in points for Wrap
// and TextArea (0 means automatic ceil(ascent+descent)).
type ThemeMetrics struct {
	FontSizeBody    float64
	FontSizeCaption float64
	FontSizeTitle   float64

	RadiusSmall   float64
	RadiusControl float64
	RadiusLarge   float64

	SpaceXS float64
	SpaceSM float64
	SpaceMD float64
	SpaceLG float64

	ControlHeight float64
	RowHeight     float64
	LineHeight    float64
}

const (
	defaultFontSizeBody    = 14.0
	defaultFontSizeCaption = 12.0
	defaultFontSizeTitle   = 26.0
	defaultRadiusSmall     = 4.0
	defaultRadiusControl   = 6.0
	defaultRadiusLarge     = 10.0
	defaultSpaceXS         = 4.0
	defaultSpaceSM         = 8.0
	defaultSpaceMD         = 14.0
	defaultSpaceLG         = 24.0
	defaultControlHeight   = 28.0
	defaultRowHeight       = 30.0
)

func defaultThemeMetrics() ThemeMetrics {
	return ThemeMetrics{
		FontSizeBody:    defaultFontSizeBody,
		FontSizeCaption: defaultFontSizeCaption,
		FontSizeTitle:   defaultFontSizeTitle,
		RadiusSmall:     defaultRadiusSmall,
		RadiusControl:   defaultRadiusControl,
		RadiusLarge:     defaultRadiusLarge,
		SpaceXS:         defaultSpaceXS,
		SpaceSM:         defaultSpaceSM,
		SpaceMD:         defaultSpaceMD,
		SpaceLG:         defaultSpaceLG,
		ControlHeight:   defaultControlHeight,
		RowHeight:       defaultRowHeight,
	}
}

func positiveMetric(v, fallback float64) float64 {
	if v <= 0 || v != v {
		return fallback
	}
	return v
}

func nonNegativeMetric(v float64) float64 {
	if v < 0 || v != v {
		return 0
	}
	return v
}

func normalizeMetrics(m ThemeMetrics) ThemeMetrics {
	m.FontSizeBody = positiveMetric(m.FontSizeBody, defaultFontSizeBody)
	m.FontSizeCaption = positiveMetric(m.FontSizeCaption, defaultFontSizeCaption)
	m.FontSizeTitle = positiveMetric(m.FontSizeTitle, defaultFontSizeTitle)
	m.ControlHeight = positiveMetric(m.ControlHeight, defaultControlHeight)
	m.RowHeight = positiveMetric(m.RowHeight, defaultRowHeight)
	m.RadiusSmall = nonNegativeMetric(m.RadiusSmall)
	m.RadiusControl = nonNegativeMetric(m.RadiusControl)
	m.RadiusLarge = nonNegativeMetric(m.RadiusLarge)
	m.SpaceXS = nonNegativeMetric(m.SpaceXS)
	m.SpaceSM = nonNegativeMetric(m.SpaceSM)
	m.SpaceMD = nonNegativeMetric(m.SpaceMD)
	m.SpaceLG = nonNegativeMetric(m.SpaceLG)
	m.LineHeight = nonNegativeMetric(m.LineHeight)
	return m
}

// Theme holds the semantic color tokens and metrics components use when their
// style leaves a property unset. DefaultTheme and DarkTheme provide the
// built-in pair; SetTheme swaps them at runtime, while Engine.SetTheme targets
// one engine.
type Theme struct {
	Background Color
	Surface    Color
	SurfaceAlt Color

	Text     Color
	Muted    Color
	OnAccent Color

	Accent        Color
	AccentHover   Color
	AccentPressed Color

	Border    Color
	Hover     Color
	Pressed   Color
	Field     Color
	Track     Color
	Focus     Color
	CheckMark Color
	Error     Color

	Metrics ThemeMetrics
}

// DefaultTheme is a light system-like theme.
var DefaultTheme = Theme{
	Background:    Hex("#ffffff"),
	Surface:       Hex("#f5f5f7"),
	SurfaceAlt:    Hex("#e8e8ed"),
	Text:          Hex("#1d1d1f"),
	Muted:         Hex("#6e6e73"),
	OnAccent:      Hex("#ffffff"),
	Accent:        Hex("#007aff"),
	AccentHover:   Hex("#147efb"),
	AccentPressed: Hex("#0062cc"),
	Border:        Hex("#d2d2d7"),
	Hover:         Hex("#e5e5ea"),
	Pressed:       Hex("#d1d1d6"),
	Field:         Hex("#ffffff"),
	Track:         Hex("#d2d2d7"),
	Focus:         Hex("#007aff"),
	CheckMark:     Hex("#ffffff"),
	Error:         Hex("#d70015"),
	Metrics:       defaultThemeMetrics(),
}

// DarkTheme is a dark system-like theme.
var DarkTheme = Theme{
	Background:    Hex("#1e1e1e"),
	Surface:       Hex("#2a2a2c"),
	SurfaceAlt:    Hex("#3a3a3c"),
	Text:          Hex("#f5f5f7"),
	Muted:         Hex("#98989d"),
	OnAccent:      Hex("#ffffff"),
	Accent:        Hex("#0a84ff"),
	AccentHover:   Hex("#409cff"),
	AccentPressed: Hex("#006edb"),
	Border:        Hex("#48484a"),
	Hover:         Hex("#3a3a3c"),
	Pressed:       Hex("#48484a"),
	Field:         Hex("#2c2c2e"),
	Track:         Hex("#48484a"),
	Focus:         Hex("#0a84ff"),
	CheckMark:     Hex("#ffffff"),
	Error:         Hex("#ff453a"),
	Metrics:       defaultThemeMetrics(),
}

// ThemeColor names a semantic color token that resolves against the active
// engine theme at paint time, so it follows runtime theme changes.
type ThemeColor uint8

const (
	ThemeBackground ThemeColor = iota
	ThemeSurface
	ThemeSurfaceAlt
	ThemeText
	ThemeMuted
	ThemeOnAccent
	ThemeAccent
	ThemeAccentHover
	ThemeAccentPressed
	ThemeBorder
	ThemeHover
	ThemePressed
	ThemeField
	ThemeTrack
	ThemeFocus
	ThemeCheckMark
	ThemeError
	ThemeSuccess
	ThemeWarning
)

func (th *Theme) color(t ThemeColor) Color {
	if th == nil {
		th = activeThemeSnapshot()
	}
	switch t {
	case ThemeBackground:
		return th.Background
	case ThemeSurface:
		return th.Surface
	case ThemeSurfaceAlt:
		return th.SurfaceAlt
	case ThemeText:
		return th.Text
	case ThemeMuted:
		return th.Muted
	case ThemeOnAccent:
		return th.OnAccent
	case ThemeAccent:
		return th.Accent
	case ThemeAccentHover:
		return th.AccentHover
	case ThemeAccentPressed:
		return th.AccentPressed
	case ThemeBorder:
		return th.Border
	case ThemeHover:
		return th.Hover
	case ThemePressed:
		return th.Pressed
	case ThemeField:
		return th.Field
	case ThemeTrack:
		return th.Track
	case ThemeFocus:
		return th.Focus
	case ThemeCheckMark:
		return th.CheckMark
	case ThemeError:
		return th.Error
	case ThemeSuccess:
		if themeBackgroundIsDark(th) {
			return Hex("#3fb950")
		}
		return Hex("#1a7f37")
	case ThemeWarning:
		if themeBackgroundIsDark(th) {
			return Hex("#d29922")
		}
		return Hex("#9a6700")
	}
	return Color{}
}

// themeBackgroundIsDark reports whether th.Background has a low relative
// luminance, so semantic tokens can pick a readable light or dark variant.
func themeBackgroundIsDark(th *Theme) bool {
	if th == nil {
		return false
	}
	linear := func(c float64) float64 {
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	c := th.Background
	lum := 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
	return lum < 0.5
}

// SetTheme replaces the process default theme for new elements and updates
// existing live engines that have not pinned a theme via Engine.SetTheme.
// Color-only changes repaint without relayout; Metrics changes also re-layout.
// Engines explicitly themed with Engine.SetTheme keep their pinned theme.
func SetTheme(t Theme) {
	t.Metrics = normalizeMetrics(t.Metrics)
	DefaultTheme = t
	broadcastThemeSnapshot(snapshotTheme(t))
}

var (
	themeSnapshotBase Theme
	themeSnapshotCur  *Theme

	themeEnginesMu sync.Mutex
	themeEngines   []weak.Pointer[Engine]
)

func newThemeSnapshot(t Theme) *Theme {
	t.Metrics = normalizeMetrics(t.Metrics)
	cp := t
	return &cp
}

func snapshotTheme(t Theme) *Theme {
	t.Metrics = normalizeMetrics(t.Metrics)
	themeSnapshotBase = t
	themeSnapshotCur = newThemeSnapshot(t)
	return themeSnapshotCur
}

func registerThemeEngine(e *Engine) {
	if e == nil {
		return
	}
	themeEnginesMu.Lock()
	themeEngines = append(themeEngines, weak.Make(e))
	themeEnginesMu.Unlock()
}

func broadcastThemeSnapshot(th *Theme) {
	themeEnginesMu.Lock()
	ptrs := themeEngines
	live := make([]weak.Pointer[Engine], 0, len(ptrs))
	engines := make([]*Engine, 0, len(ptrs))
	for _, p := range ptrs {
		if e := p.Value(); e != nil {
			live = append(live, p)
			engines = append(engines, e)
		}
	}
	themeEngines = live
	themeEnginesMu.Unlock()
	for _, e := range engines {
		// Engines explicitly themed with Engine.SetTheme keep their chosen theme;
		// un-pinned engines continue to follow the process default.
		if !e.themeExplicit {
			e.setThemeSnapshot(th)
		}
	}
}

// activeThemeSnapshot returns one shared immutable snapshot of DefaultTheme
// until DefaultTheme changes, so every element keeps the tokens it was built
// with while later elements see later writes.
func activeThemeSnapshot() *Theme {
	if themeSnapshotCur == nil || DefaultTheme != themeSnapshotBase {
		return snapshotTheme(DefaultTheme)
	}
	return themeSnapshotCur
}

func (n *Node) resolvedTheme() *Theme {
	if n != nil && n.theme != nil {
		return n.theme
	}
	return activeThemeSnapshot()
}

type colorSetting struct {
	set     bool
	token   ThemeColor
	isToken bool
}

func defaultThemeBackground(n *Node, th *Theme) Color {
	switch n.kind {
	case kindRoot:
		return th.Background
	case kindButton:
		if n.primary {
			return th.Accent
		}
		return th.SurfaceAlt
	case kindTextInput, kindTextArea, kindSelect:
		return th.Field
	case kindColorPicker:
		return th.Surface
	case kindDivider:
		return th.Border
	}
	return ColorClear
}

func defaultThemeForeground(n *Node, th *Theme) Color {
	if n.kind == kindButton && n.primary {
		return th.OnAccent
	}
	return th.Text
}

func defaultThemeBorderColor(n *Node, th *Theme) Color {
	if n.kind == kindTextInput || n.kind == kindTextArea || n.kind == kindSelect || n.kind == kindColorPicker {
		return th.Border
	}
	return ColorClear
}

func defaultThemeFontSize(th *Theme) float64 {
	if th != nil && th.Metrics.FontSizeBody > 0 {
		return th.Metrics.FontSizeBody
	}
	return defaultFontSizeBody
}

func nodeDefaultFontSize(n *Node, th *Theme) float64 {
	if n != nil && n.inter != nil && th != nil {
		switch n.inter.roles.fontRole {
		case 1:
			return th.Metrics.FontSizeCaption
		case 2:
			return th.Metrics.FontSizeTitle
		}
	}
	return defaultThemeFontSize(th)
}

func defaultThemeRadius(kind Kind, th *Theme) float64 {
	if th == nil {
		th = activeThemeSnapshot()
	}
	switch kind {
	case kindButton, kindTextInput, kindTextArea, kindSelect:
		return th.Metrics.RadiusControl
	}
	return 0
}

func (n *Node) applyTheme(th *Theme) {
	if n == nil || th == nil {
		return
	}
	n.theme = th
	if !n.hasStyleProp(stylePropFontSize) {
		n.st.FontSize = nodeDefaultFontSize(n, th)
	}
	if !n.hasStyleProp(stylePropRadius) {
		if n.inter != nil && n.inter.roles.radiusLarge {
			n.st.Radius = th.Metrics.RadiusLarge
		} else {
			n.st.Radius = defaultThemeRadius(n.kind, th)
		}
	}
	if n.inter != nil {
		if n.inter.roles.gapSpaceXS && !n.hasStyleProp(stylePropGap) {
			n.st.Gap = th.Metrics.SpaceXS
		}
		if n.inter.roles.marginBottomLG && !n.hasStyleProp(stylePropMarginBottom) {
			n.st.MarginBottom = th.Metrics.SpaceLG
		}
		if n.inter.roles.paddingYSpaceXS {
			if !n.hasStyleProp(stylePropPaddingTop) {
				n.st.PaddingTop = th.Metrics.SpaceXS
			}
			if !n.hasStyleProp(stylePropPaddingBottom) {
				n.st.PaddingBottom = th.Metrics.SpaceXS
			}
		}
	}
	if n.kind == kindButton {
		if !n.hasStyleProp(stylePropPaddingLeft) {
			n.st.PaddingLeft = th.Metrics.SpaceMD
		}
		if !n.hasStyleProp(stylePropPaddingRight) {
			n.st.PaddingRight = th.Metrics.SpaceMD
		}
	}
	if n.background.set {
		if n.background.isToken {
			n.st.Background = th.color(n.background.token)
		}
	} else {
		n.st.Background = defaultThemeBackground(n, th)
	}
	if n.foreground.set {
		if n.foreground.isToken {
			n.st.Foreground = th.color(n.foreground.token)
		}
	} else if n.inter != nil && n.inter.roles.errorFg {
		n.st.Foreground = th.Error
	} else {
		n.st.Foreground = defaultThemeForeground(n, th)
	}
	if n.borderColor.set {
		if n.borderColor.isToken {
			n.st.BorderColor = th.color(n.borderColor.token)
		}
	} else {
		n.st.BorderColor = defaultThemeBorderColor(n, th)
	}
}
