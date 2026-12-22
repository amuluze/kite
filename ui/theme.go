package ui

// Theme holds the semantic color tokens components use when their style leaves
// a property unset. Set it before building views, or call SetTheme to swap.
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

// SetTheme replaces the default theme for elements built afterwards. Existing
// elements keep the theme snapshot resolved when they were built; rebuild
// views to apply a theme change.
func SetTheme(t Theme) {
	DefaultTheme = t
	snapshotTheme(t)
}

var (
	themeSnapshotBase Theme
	themeSnapshotCur  *Theme
)

func snapshotTheme(t Theme) *Theme {
	cp := t
	themeSnapshotBase = t
	themeSnapshotCur = &cp
	return themeSnapshotCur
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
