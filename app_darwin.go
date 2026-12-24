//go:build darwin && !ios

package kite

import (
	"errors"
	"sync/atomic"

	"github.com/amuluze/kite/internal/macos"
	"github.com/amuluze/kite/ui"
)

// App is a native macOS application. Create it on the main goroutine; Run
// blocks until the app terminates.
type App struct {
	app *macos.App
}

// Window is a native window running a ui.Engine.
type Window struct {
	eng          *ui.Engine
	native       *macos.Window
	minWidth     int
	minHeight    int
	mode         ThemeMode
	customBg     bool
	titleBarMode TitleBarStyle
	closed       atomic.Bool
}

// NewApp initializes the macOS application and installs its delegate. It
// must be called on the main goroutine.
func NewApp() *App {
	return &App{app: macos.NewApp()}
}

// NewWindow creates a window that runs view once and renders its UI. Call it
// on the main goroutine before Run, or after the app has started.
func themeForMode(mode ThemeMode, dark bool) ui.Theme {
	switch mode {
	case ThemeLight:
		return ui.DefaultTheme
	case ThemeDark:
		return ui.DarkTheme
	default:
		if dark {
			return ui.DarkTheme
		}
		return ui.DefaultTheme
	}
}

func (a *App) NewWindow(cfg Config, view func()) (*Window, error) {
	if cfg.Width <= 0 {
		cfg.Width = 720
	}
	if cfg.Height <= 0 {
		cfg.Height = 480
	}
	if cfg.MinWidth > 0 && cfg.Width < cfg.MinWidth {
		cfg.Width = cfg.MinWidth
	}
	if cfg.MinHeight > 0 && cfg.Height < cfg.MinHeight {
		cfg.Height = cfg.MinHeight
	}
	if view == nil {
		view = func() {}
	}
	initial := themeForMode(cfg.ThemeMode, a.app.IsDark())
	bg := cfg.Background
	if bg.A == 0 {
		bg = initial.Background
	}

	eng := ui.NewEngine(view, cfg.Width, cfg.Height)
	eng.SetTheme(initial)
	eng.SetTextMeasurer(macos.TextMeasurer{})
	eng.SetClipboard(macos.Pasteboard{})
	eng.SetURLOpener(func(raw string) { macos.OpenURL(raw) })
	if cfg.Background.A > 0 {
		eng.Root().Style(ui.Background(cfg.Background))
	}

	var native *macos.Window
	var rootW *Window
	applyAppearance := func(dark bool) {
		if currentWindowMode(cfg.ThemeMode, rootW) != ThemeSystem {
			return
		}
		th := themeForMode(ThemeSystem, dark)
		eng.SetTheme(th)
		if native != nil && cfg.Background.A == 0 {
			native.SetBackground(th.Background)
		}
	}
	cb := macos.Callbacks{
		OnPaint: func(ctx uintptr, width, height, scale float64) {
			scene := eng.Scene(width, height, scale)
			macos.PaintScene(ctx, width, height, scene)
		},
		OnWake:       func() { eng.DrainPosted() },
		OnScroll:     func(x, y, dx, dy float64) { eng.HandleScrollDelta(x, y, dx, dy) },
		OnMouseMove:  func(x, y float64) { eng.HandleMouseMove(x, y) },
		OnCursorKind: func(x, y float64) ui.CursorKind { return eng.CursorKindAt(x, y) },
		OnMouseDown: func(x, y float64, clickCount int, mods ui.Modifiers) {
			eng.HandleMouseDownWithMods(x, y, 0, clickCount, mods)
		},
		OnFilesDragMove: func(x, y float64) bool {
			return eng.HandleFilesDragMove(x, y)
		},
		OnFilesDragExit: func() { eng.HandleFilesDragExit() },
		OnFilesDrop:     eng.HandleDropFiles,
		OnWindowDragAt: func(x, y float64, ev uintptr) bool {
			if !eng.WindowDragAt(x, y) || native == nil {
				return false
			}
			native.PerformWindowDrag(ev)
			return true
		},
		OnRightMouseDown: func(x, y float64, event uintptr) {
			items := eng.ContextMenuAt(x, y)
			if len(items) == 0 || native == nil {
				return
			}
			native.ShowContextMenu(event, nativeMenuItems(items,
				func(action ui.MenuAction) { eng.PerformMenuAction(action) },
				eng.CanPerformMenuAction))
		},
		OnMouseUp: func(x, y float64) { eng.HandleMouseUp(x, y, 0) },
		OnMouseLeave: func() {
			eng.HandleMouseLeave()
		},
		OnMenuAction:    func(action ui.MenuAction) { eng.PerformMenuAction(action) },
		OnCanMenuAction: eng.CanPerformMenuAction,
		OnKey:           func(ev ui.KeyEvent) { eng.HandleKey(ev) },
		OnModifiers:     func(mods ui.Modifiers) { eng.HandleModifiers(mods) },
		OnTextState: func() (string, int, int, string, bool) {
			return eng.FocusedTextState()
		},
		OnIMEText: func() (string, bool) {
			return eng.FocusedIMEText()
		},
		OnCharIndexForPoint: func(x, y float64) uint {
			return eng.CharacterIndexForPoint(x, y)
		},
		OnIMERanges:     eng.FocusedIMERanges,
		OnSetMarkedText: eng.SetMarkedTextRange,
		OnUnmarkText:    func() { eng.UnmarkText() },
		OnInsertText:    eng.CommitTextRange,
		OnAXSnapshot:    eng.AccessibilitySnapshot,
		OnAXNodeAction: func(node *ui.Node, action, value string) bool {
			if action == "setValue" {
				return eng.AccessibilityNodeAction(node, action, value)
			}
			return eng.AccessibilityNodeAction(node, action)
		},
		OnFocusLoss: func() { eng.HandleFocusLoss() },
		OnCaretRect: func() (float64, float64, float64, float64, bool) {
			r, ok := eng.FocusedCaretRect()
			return r.X, r.Y, r.W, r.H, ok
		},
		OnAppearanceChange: applyAppearance,
		OnShouldClose: func() bool {
			if cfg.OnShouldClose == nil {
				return true
			}
			return cfg.OnShouldClose()
		},
		OnClose: func() {
			eng.Close()
			if rootW != nil {
				rootW.closed.Store(true)
			}
			if cfg.OnClosed != nil {
				cfg.OnClosed()
			}
		},
	}

	nw, err := a.app.NewWindow(macos.WindowOptions{
		Title:          cfg.Title,
		Width:          cfg.Width,
		Height:         cfg.Height,
		MinWidth:       cfg.MinWidth,
		MinHeight:      cfg.MinHeight,
		TitleBarHidden: cfg.TitleBarStyle == TitleBarHidden,
		Resizable:      cfg.Resizable,
		Background:     bg,
	}, cb)
	if err != nil {
		return nil, err
	}
	native = nw
	eng.SetSelectPopupHandler(func(anchor ui.Rect, current int, options []string) (int, bool) {
		if native == nil {
			return 0, false
		}
		return native.ShowSelectMenu(anchor, options, current)
	})
	switch cfg.ThemeMode {
	case ThemeDark:
		native.SetAppearance(true, false)
	case ThemeLight:
		native.SetAppearance(false, false)
	}
	w := &Window{
		eng:          eng,
		native:       native,
		minWidth:     max(0, cfg.MinWidth),
		minHeight:    max(0, cfg.MinHeight),
		mode:         cfg.ThemeMode,
		customBg:     cfg.Background.A != 0,
		titleBarMode: cfg.TitleBarStyle,
	}
	if cfg.ThemeMode == ThemeSystem {
		applyAppearance(native.IsDark())
	}
	rootW = w
	eng.SetInvalidator(native.Invalidate)
	return w, nil
}

func currentWindowMode(initial ThemeMode, w *Window) ThemeMode {
	if w != nil {
		return w.mode
	}
	return initial
}

// SetThemeMode switches both the window's UI theme and its native NSWindow
// appearance (title bar, native menus/popups) at runtime on the main thread.
// For ThemeSystem the native window appearance is reset to nil so macOS drives
// system light/dark changes, and the UI theme is applied immediately.
func (w *Window) SetThemeMode(mode ThemeMode) {
	if w == nil || w.native == nil || w.closed.Load() {
		return
	}
	w.mode = mode
	switch mode {
	case ThemeDark:
		w.native.SetAppearance(true, false)
		w.eng.SetTheme(ui.DarkTheme)
		if !w.customBg {
			w.native.SetBackground(ui.DarkTheme.Background)
		}
	case ThemeLight:
		w.native.SetAppearance(false, false)
		w.eng.SetTheme(ui.DefaultTheme)
		if !w.customBg {
			w.native.SetBackground(ui.DefaultTheme.Background)
		}
	default:
		w.native.SetAppearance(true, true)
		th := themeForMode(ThemeSystem, w.native.IsDark())
		w.eng.SetTheme(th)
		if !w.customBg {
			w.native.SetBackground(th.Background)
		}
	}
}

// ThemeMode returns the window's current theme mode. Call it on the main goroutine.
func (w *Window) ThemeMode() ThemeMode {
	if w == nil {
		return ThemeSystem
	}
	return w.mode
}

// Run starts the AppKit event loop and blocks until the app terminates.
func (a *App) Run() error { return a.app.Run() }

// Quit asks the application to terminate.
func (a *App) Quit() { a.app.Quit() }

// SetMenu replaces the macOS application menu bar. Call it on the main thread
// after NewApp. The first Menu occupies the macOS application menu position;
// passing no menus installs an empty main menu. Menu callbacks run on the main
// thread. Nested MenuItem.Items create submenus.
func (a *App) SetMenu(menus ...Menu) error {
	if a == nil || a.app == nil {
		return errors.New("kite: app not initialized")
	}
	dispatch := func(action ui.MenuAction) { a.app.PerformMenuAction(action) }
	validate := func(action ui.MenuAction) bool { return a.app.CanPerformMenuAction(action) }
	specs := make([]macos.MenuSpec, len(menus))
	for i, m := range menus {
		specs[i] = macos.MenuSpec{Title: m.Title, Items: nativeMenuItems(m.Items, dispatch, validate)}
	}
	return a.app.SetMenu(specs)
}

func nativeMenuItems(items []MenuItem, dispatch func(ui.MenuAction), validate func(ui.MenuAction) bool) []macos.MenuItemSpec {
	if items == nil {
		return nil
	}
	out := make([]macos.MenuItemSpec, len(items))
	for i, item := range items {
		onClick := item.OnClick
		var validateFn func() bool
		if item.Action != ui.MenuActionNone {
			action := item.Action
			if dispatch != nil {
				onClick = func() { dispatch(action) }
			}
			if validate != nil {
				validateFn = func() bool { return validate(action) }
			}
		}
		out[i] = macos.MenuItemSpec{
			Title:     item.Title,
			Shortcut:  item.Shortcut,
			Modifiers: item.Modifiers,
			Checked:   item.Checked,
			Disabled:  item.Disabled,
			Separator: item.Separator,
			Items:     nativeMenuItems(item.Items, dispatch, validate),
			OnClick:   onClick,
			Validate:  validateFn,
		}
	}
	return out
}

// Run builds a single-window app from cfg and view and runs it until it
// closes. It must be called on the main goroutine.
func Run(cfg Config, view func()) error {
	a := NewApp()
	if _, err := a.NewWindow(cfg, view); err != nil {
		return err
	}
	return a.Run()
}

// Engine returns the window's UI engine.
func (w *Window) Engine() *ui.Engine { return w.eng }

// Resize changes the window content size in points. Call it on the main
// goroutine: it writes engine state the draw pass reads.
func (w *Window) Resize(width, height int) {
	if w == nil || w.native == nil || w.closed.Load() {
		return
	}
	width = max(width, w.minWidth)
	height = max(height, w.minHeight)
	w.native.Resize(width, height)
	w.eng.Resize(float64(width), float64(height))
}

// SetTitleBarStyle switches between TitleBarDefault and TitleBarHidden
// (transparent full-size content view with hidden title and visible traffic
// lights) at runtime. Call it on the main goroutine.
func (w *Window) SetTitleBarStyle(style TitleBarStyle) {
	if w == nil || w.native == nil || w.closed.Load() {
		return
	}
	if style != TitleBarHidden {
		style = TitleBarDefault
	}
	w.titleBarMode = style
	w.native.SetTitleBarStyle(style == TitleBarHidden)
}

// TitleBarStyle returns the window's current title bar style. Call it on the
// main goroutine.
func (w *Window) TitleBarStyle() TitleBarStyle {
	if w == nil {
		return TitleBarDefault
	}
	return w.titleBarMode
}

// SetMinSize updates the window's minimum content size in points. Non-positive
// dimensions reset that axis to 0. Call it on the main goroutine.
func (w *Window) SetMinSize(width, height int) {
	if w == nil || w.native == nil || w.closed.Load() {
		return
	}
	w.minWidth = max(0, width)
	w.minHeight = max(0, height)
	w.native.SetMinSize(width, height)
}

// SetTitle changes the window title. Call it on the main goroutine.
func (w *Window) SetTitle(title string) {
	if w == nil || w.native == nil {
		return
	}
	w.native.SetTitle(title)
}

// Alert shows a synchronous, application-modal native NSAlert on the main
// thread and returns the selected button index (0 for the first button), or -1
// if the modal session was cancelled without choosing a button. The call
// blocks in AppKit's modal event loop until the alert closes. Empty Buttons
// default to a single "OK" button.
func (w *Window) Alert(opts AlertOptions) (int, error) {
	if w == nil || w.native == nil {
		return -1, errors.New("kite: window not available")
	}
	if w.closed.Load() {
		return -1, errors.New("kite: window is closed")
	}
	buttons := append([]string(nil), opts.Buttons...)
	return w.native.Alert(macos.AlertSpec{
		Title:   opts.Title,
		Message: opts.Message,
		Buttons: buttons,
		Style:   alertStyleValue(opts.Style),
	})
}

// OpenFile shows a modal native NSOpenPanel on the main thread and returns the
// selected file paths. If the user cancels, it returns (nil, nil). Must run on
// the main thread.
func (w *Window) OpenFile(opts FileDialogOptions) ([]string, error) {
	if w == nil || w.native == nil || w.closed.Load() {
		return nil, errors.New("kite: window not available")
	}
	paths, ok, err := w.native.OpenDialog(macos.DialogSpec{
		Title:            opts.Title,
		Message:          opts.Message,
		Prompt:           opts.Prompt,
		Directory:        opts.Directory,
		FileName:         opts.FileName,
		Extensions:       append([]string(nil), opts.Extensions...),
		AllowMultiple:    opts.AllowMultiple,
		AllowDirectories: opts.AllowDirectories,
	})
	if err != nil || !ok {
		return nil, err
	}
	return paths, nil
}

// SaveFile shows a modal native NSSavePanel on the main thread and returns the
// chosen destination path. If the user cancels, it returns ("", nil). Must run
// on the main thread.
func (w *Window) SaveFile(opts FileDialogOptions) (string, error) {
	if w == nil || w.native == nil || w.closed.Load() {
		return "", errors.New("kite: window not available")
	}
	path, ok, err := w.native.SaveDialog(macos.DialogSpec{
		Title:                opts.Title,
		Message:              opts.Message,
		Prompt:               opts.Prompt,
		Directory:            opts.Directory,
		FileName:             opts.FileName,
		Extensions:           append([]string(nil), opts.Extensions...),
		CanCreateDirectories: opts.CanCreateDirectories,
	})
	if err != nil || !ok {
		return "", err
	}
	return path, nil
}

func alertStyleValue(style AlertStyle) uintptr {
	switch style {
	case AlertWarning:
		return 0
	case AlertCritical:
		return 2
	default:
		return 1
	}
}

// Close closes the window programmatically, bypassing OnShouldClose; OnClosed
// still runs. Call it on the main goroutine.
func (w *Window) Close() {
	if w == nil || w.native == nil || w.closed.Load() {
		return
	}
	w.native.Close()
}
