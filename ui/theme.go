package ui

import (
	"sync"
	"weak"
)

// Theme holds the semantic color tokens components use when their style leaves
// a property unset. DefaultTheme and DarkTheme provide the built-in pair;
// SetTheme swaps them at runtime, while Engine.SetTheme targets one engine.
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
	}
	return Color{}
}

// SetTheme replaces the process default theme for new elements and repaints
// existing live engines that have not pinned a theme via Engine.SetTheme.
// Engines explicitly themed with Engine.SetTheme keep their pinned theme.
func SetTheme(t Theme) {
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
	cp := t
	return &cp
}

func snapshotTheme(t Theme) *Theme {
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

func (n *Node) applyTheme(th *Theme) {
	if n == nil || th == nil {
		return
	}
	n.theme = th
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
