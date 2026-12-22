//go:build darwin && !ios

package kite

import (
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
	eng    *ui.Engine
	native *macos.Window
}

// NewApp initializes the macOS application and installs its delegate. It
// must be called on the main goroutine.
func NewApp() *App {
	return &App{app: macos.NewApp()}
}

// NewWindow creates a window that runs view once and renders its UI. Call it
// on the main goroutine before Run, or after the app has started.
func (a *App) NewWindow(cfg Config, view func()) (*Window, error) {
	if cfg.Width <= 0 {
		cfg.Width = 720
	}
	if cfg.Height <= 0 {
		cfg.Height = 480
	}
	if cfg.Background.A == 0 {
		cfg.Background = ui.DefaultTheme.Background
	}
	if view == nil {
		view = func() {}
	}

	eng := ui.NewEngine(view, cfg.Width, cfg.Height)
	eng.SetTextMeasurer(macos.TextMeasurer{})
	eng.SetClipboard(macos.Pasteboard{})
	eng.Root().Style(ui.Background(cfg.Background))

	cb := macos.Callbacks{
		OnPaint: func(ctx uintptr, width, height, scale float64) {
			scene := eng.Scene(width, height, scale)
			macos.PaintScene(ctx, width, height, scene)
		},
		OnWake:      func() { ui.DrainPosted() },
		OnScroll:    func(x, y, dy float64) { eng.HandleScroll(x, y, dy) },
		OnMouseMove: func(x, y float64) { eng.HandleMouseMove(x, y) },
		OnMouseDown: func(x, y float64) { eng.HandleMouseDown(x, y, 0) },
		OnMouseUp:   func(x, y float64) { eng.HandleMouseUp(x, y, 0) },
		OnMouseLeave: func() {
			eng.HandleMouseLeave()
		},
		OnKey: func(ev ui.KeyEvent) { eng.HandleKey(ev) },
		OnTextState: func() (string, int, int, string, bool) {
			return eng.FocusedTextState()
		},
		OnSetMarkedText: func(text string) { eng.SetMarkedText(text) },
		OnUnmarkText:    func() { eng.UnmarkText() },
		OnInsertText:    func(text string) { eng.CommitText(text) },
		OnCaretRect: func() (float64, float64, float64, float64, bool) {
			r, ok := eng.FocusedCaretRect()
			return r.X, r.Y, r.W, r.H, ok
		},
		OnClose: func() { eng.Close() },
	}

	native, err := a.app.NewWindow(macos.WindowOptions{
		Title:      cfg.Title,
		Width:      cfg.Width,
		Height:     cfg.Height,
		Resizable:  cfg.Resizable,
		Background: cfg.Background,
	}, cb)
	if err != nil {
		return nil, err
	}
	w := &Window{eng: eng, native: native}
	eng.SetInvalidator(native.Invalidate)
	return w, nil
}

// Run starts the AppKit event loop and blocks until the app terminates.
func (a *App) Run() error { return a.app.Run() }

// Quit asks the application to terminate.
func (a *App) Quit() { a.app.Quit() }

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
	if w == nil || w.native == nil {
		return
	}
	w.native.Resize(width, height)
	w.eng.Resize(float64(width), float64(height))
}

// SetTitle changes the window title. Call it on the main goroutine.
func (w *Window) SetTitle(title string) {
	if w == nil || w.native == nil {
		return
	}
	w.native.SetTitle(title)
}

// Close closes the window. Call it on the main goroutine.
func (w *Window) Close() {
	if w == nil || w.native == nil {
		return
	}
	w.native.Close()
}
