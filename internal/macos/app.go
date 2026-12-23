//go:build darwin && !ios

package macos

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

const (
	nsWindowStyleTitled         = 1 << 0
	nsWindowStyleClosable       = 1 << 1
	nsWindowStyleMiniaturizable = 1 << 2
	nsWindowStyleResizable      = 1 << 3
	nsBackingStoreBuffered      = 2
	nsViewWidthSizable          = 1 << 1
	nsViewHeightSizable         = 1 << 4
	trackingMouseEnteredExited  = 0x01
	trackingMouseMoved          = 0x02
	trackingActiveInActiveApp   = 0x40
	trackingInVisibleRect       = 0x200
)

// Callbacks connect a native window to the UI engine.
type Callbacks struct {
	OnPaint            func(ctx uintptr, width, height, scale float64)
	OnWake             func()
	OnScroll           func(x, y, dx, dy float64)
	OnMouseMove        func(x, y float64)
	OnMouseDown        func(x, y float64, clickCount int, mods ui.Modifiers)
	OnRightMouseDown   func(x, y float64, event uintptr)
	OnMouseUp          func(x, y float64)
	OnMouseLeave       func()
	OnMenuAction       func(action ui.MenuAction)
	OnKey              func(ev ui.KeyEvent)
	OnTextState        func() (text string, caret, anchor int, marked string, ok bool)
	OnSetMarkedText    func(text string)
	OnUnmarkText       func()
	OnInsertText       func(text string)
	OnCaretRect        func() (x, y, w, h float64, ok bool)
	OnAppearanceChange func(dark bool)
	OnClose            func()
}

// WindowOptions configures a native window.
type WindowOptions struct {
	Title      string
	Width      int
	Height     int
	Resizable  bool
	Background ui.Color
}

// App is the native macOS application. Create it on the main goroutine.
type App struct {
	app      id
	delegate id

	mu       sync.Mutex
	windows  []*Window
	started  bool
	menuTags []int
}

var (
	activeApp       *App
	nativeClassOnce sync.Once
	windowStates    sync.Map // map[uintptr]*Window keyed by NSWindow pointer
)

func registerNativeClasses() {
	nativeClassOnce.Do(func() {
		registerViewClass()
		registerClass("KiteAppDelegate", "NSObject",
			[]string{"NSApplicationDelegate", "NSWindowDelegate"},
			[]objc.MethodDef{
				method("applicationDidFinishLaunching:", func(self id, _ objc.SEL, notification id) {
					if a := activeApp; a != nil {
						a.showWindows()
					}
				}),
				method("applicationShouldTerminateAfterLastWindowClosed:", func(self id, _ objc.SEL, sender id) bool {
					return true
				}),
				method("kiteMenuItemAction:", func(self id, _ objc.SEL, sender id) {
					runMenuItemAction(sender)
				}),
				method("windowDidResize:", func(self id, _ objc.SEL, notification id) {
					if w := lookupWindowByNotification(notification); w != nil {
						w.Invalidate()
					}
				}),
				// Moving to a display with another scale changes what a point
				// covers; redraw so the content is not left at the old density.
				method("windowDidChangeBackingProperties:", func(self id, _ objc.SEL, notification id) {
					if w := lookupWindowByNotification(notification); w != nil {
						w.Invalidate()
					}
				}),
				method("windowWillClose:", func(self id, _ objc.SEL, notification id) {
					if w := lookupWindowByNotification(notification); w != nil {
						if w.closed.CompareAndSwap(false, true) {
							if w.state != nil && w.state.callbacks.OnClose != nil {
								w.state.callbacks.OnClose()
							}
						}
						w.forget()
					}
				}),
			})
	})
}

func lookupWindowByNotification(notification id) *Window {
	if notification == 0 {
		return nil
	}
	win := send(notification, "object")
	if win == 0 {
		return nil
	}
	if w, ok := windowStates.Load(uintptr(win)); ok {
		return w.(*Window)
	}
	return nil
}

// NewApp initializes NSApplication and installs Kite's delegate. It locks the
// calling goroutine to the main thread, as AppKit requires.
func NewApp() *App {
	runtime.LockOSThread()
	load()
	registerNativeClasses()
	a := &App{}
	a.app = send(class("NSApplication"), "sharedApplication")
	send(a.app, "setActivationPolicy:", 0) // NSApplicationActivationPolicyRegular
	send(class("NSWindow"), "setAllowsAutomaticWindowTabbing:", 0)
	a.delegate = alloc("KiteAppDelegate")
	send(a.app, "setDelegate:", uintptr(a.delegate))
	activeApp = a
	return a
}

// IsDark reports whether the application's effective appearance is dark.
func (a *App) IsDark() bool {
	if a == nil || a.app == 0 {
		return false
	}
	return darkAppearance(a.app)
}

// NewWindow creates a native window with a KiteView content view. It must be
// called on the main thread.
func (a *App) NewWindow(opts WindowOptions, cb Callbacks) (*Window, error) {
	if a == nil || a.app == 0 {
		return nil, errors.New("kite: macOS app not initialized")
	}
	if !isMainThread() {
		return nil, errors.New("kite: NewWindow must be called on the main thread")
	}
	if opts.Width <= 0 {
		opts.Width = 480
	}
	if opts.Height <= 0 {
		opts.Height = 320
	}
	if opts.Background.A == 0 {
		opts.Background = ui.DefaultTheme.Background
	}
	if opts.Title == "" {
		opts.Title = "Kite"
	}

	style := uintptr(nsWindowStyleTitled | nsWindowStyleClosable | nsWindowStyleMiniaturizable)
	if opts.Resizable {
		style |= nsWindowStyleResizable
	}
	rect := NSRect{Size: NSSize{Width: float64(opts.Width), Height: float64(opts.Height)}}
	win := msgInitWindow(
		send(class("NSWindow"), "alloc"),
		sel("initWithContentRect:styleMask:backing:defer:"),
		rect, style, nsBackingStoreBuffered, false)
	if win == 0 {
		return nil, errors.New("kite: NSWindow creation failed")
	}
	send(win, "setReleasedWhenClosed:", 0)
	title := nsString(opts.Title)
	msgSetTitle(win, sel("setTitle:"), title)
	release(title)
	msgSetColor(win, sel("setBackgroundColor:"), nsColor(opts.Background))
	send(win, "setAcceptsMouseMovedEvents:", 1)

	view := msgInitRect(send(class("KiteView"), "alloc"), sel("initWithFrame:"), rect)
	if view == 0 {
		release(win) // allocated above, and nothing else owns it
		return nil, errors.New("kite: KiteView creation failed")
	}
	send(view, "setAutoresizingMask:", nsViewWidthSizable|nsViewHeightSizable)
	// Hover tracking over the visible view rect.
	options := uintptr(trackingMouseEnteredExited | trackingMouseMoved | trackingActiveInActiveApp | trackingInVisibleRect)
	tracking := msgInitTracking(
		send(class("NSTrackingArea"), "alloc"),
		sel("initWithRect:options:owner:userInfo:"),
		NSRect{}, options, view, 0)
	send(view, "addTrackingArea:", uintptr(tracking))
	release(tracking)

	send(win, "setContentView:", uintptr(view))
	send(win, "setDelegate:", uintptr(a.delegate))
	send(win, "makeFirstResponder:", uintptr(view))
	send(win, "center")

	w := &Window{app: a, ns: win, view: view, state: &viewState{callbacks: cb}}
	w.state.window = w
	viewStates.Store(uintptr(view), w.state)
	windowStates.Store(uintptr(win), w)

	a.mu.Lock()
	a.windows = append(a.windows, w)
	started := a.started
	a.mu.Unlock()
	if started {
		w.show()
	}
	return w, nil
}

func (a *App) showWindows() {
	a.mu.Lock()
	ws := append([]*Window(nil), a.windows...)
	a.mu.Unlock()
	if len(ws) == 0 {
		return
	}
	for _, w := range ws {
		if !w.closed.Load() {
			w.show()
		}
	}
	send(a.app, "activateIgnoringOtherApps:", 1)
}

// Run starts the AppKit event loop and blocks until the app terminates.
func (a *App) Run() error {
	if a == nil || a.app == 0 {
		return errors.New("kite: macOS app not initialized")
	}
	if !isMainThread() {
		return errors.New("kite: Run must be called on the main thread")
	}
	a.mu.Lock()
	a.started = true
	a.mu.Unlock()
	a.showWindows()
	send(a.app, "run")
	return nil
}

// Quit terminates the application, delivering termination on the main thread
// when called elsewhere.
func (a *App) Quit() {
	if a == nil || a.app == 0 {
		return
	}
	if isMainThread() {
		send(a.app, "terminate:", 0)
		return
	}
	send(a.app, "performSelectorOnMainThread:withObject:waitUntilDone:",
		uintptr(sel("terminate:")), 0, 0)
}

// Window is a native macOS window backed by a KiteView.
type Window struct {
	app   *App
	ns    id
	view  id
	state *viewState
	// closed is set on the main thread and read from any goroutine that
	// invalidates or closes the window.
	closed atomic.Bool
}

func (w *Window) show() {
	if w == nil || w.closed.Load() {
		return
	}
	send(w.ns, "makeKeyAndOrderFront:", 0)
	send(w.ns, "makeFirstResponder:", uintptr(w.view))
}

// Invalidate asks AppKit to redraw the view on the main thread.
func (w *Window) Invalidate() {
	if w == nil || w.closed.Load() || w.view == 0 {
		return
	}
	if isMainThread() {
		send(w.view, "setNeedsDisplay:", 1)
		return
	}
	send(w.view, "performSelectorOnMainThread:withObject:waitUntilDone:",
		uintptr(sel("kiteInvalidate:")), 0, 0)
}

// Resize sets the window's content size in points. Call on the main thread.
func (w *Window) Resize(width, height int) {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return
	}
	msgSetSize(w.ns, sel("setContentSize:"), NSSize{Width: float64(width), Height: float64(height)})
}

// IsDark reports whether the window's effective appearance is dark.
func (w *Window) IsDark() bool {
	if w == nil || w.closed.Load() || w.view == 0 {
		return false
	}
	return darkAppearance(w.view)
}

// SetBackground updates the native window background. Call on the main thread.
func (w *Window) SetBackground(c ui.Color) {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return
	}
	msgSetColor(w.ns, sel("setBackgroundColor:"), nsColor(c))
}

// SetTitle changes the window title. Call on the main thread.
func (w *Window) SetTitle(title string) {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return
	}
	s := nsString(title)
	msgSetTitle(w.ns, sel("setTitle:"), s)
	release(s)
}

// Close closes the native window.
func (w *Window) Close() {
	if w == nil || w.ns == 0 || w.closed.Load() {
		return
	}
	send(w.ns, "close")
}

// forget drops a closed window's registry entries, so its state and its slot
// in the app's window list do not outlive it, and hands the window and view
// back to AppKit.
func (w *Window) forget() {
	if w == nil {
		return
	}
	viewStates.Delete(uintptr(w.view))
	windowStates.Delete(uintptr(w.ns))
	// AppKit is still closing the window, so releasing it here would free
	// objects it is using. The main run loop releases both on its next turn;
	// Kite holds the only references, since the window is not released when
	// closed.
	releaseOnMainThread(w.view)
	releaseOnMainThread(w.ns)
	a := w.app
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, x := range a.windows {
		if x == w {
			a.windows = append(a.windows[:i:i], a.windows[i+1:]...)
			break
		}
	}
}
