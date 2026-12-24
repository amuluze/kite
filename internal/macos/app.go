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
	nsWindowStyleTitled          = 1 << 0
	nsWindowStyleClosable        = 1 << 1
	nsWindowStyleMiniaturizable  = 1 << 2
	nsWindowStyleResizable       = 1 << 3
	nsWindowStyleFullSizeContent = 1 << 15
	nsBackingStoreBuffered       = 2
	nsViewWidthSizable           = 1 << 1
	nsViewHeightSizable          = 1 << 4
	trackingMouseEnteredExited   = 0x01
	trackingMouseMoved           = 0x02
	trackingActiveInActiveApp    = 0x40
	trackingInVisibleRect        = 0x200
)

// Callbacks connect a native window to the UI engine.
type Callbacks struct {
	OnPaint          func(ctx uintptr, width, height, scale float64)
	OnWake           func()
	OnScroll         func(x, y, dx, dy float64)
	OnWindowDragAt   func(x, y float64, event uintptr) bool
	OnFilesDragMove  func(x, y float64) bool
	OnFilesDragExit  func()
	OnFilesDrop      func(x, y float64, paths []string) bool
	OnMouseMove      func(x, y float64)
	OnCursorKind     func(x, y float64) ui.CursorKind
	OnMouseDown      func(x, y float64, clickCount int, mods ui.Modifiers)
	OnRightMouseDown func(x, y float64, event uintptr)
	OnMouseUp        func(x, y float64)
	OnMouseLeave     func()
	OnMenuAction     func(action ui.MenuAction)
	OnCanMenuAction  func(action ui.MenuAction) bool
	OnKey            func(ev ui.KeyEvent)
	// OnModifiers is called on AppKit flagsChanged: with the new held modifier flags.
	OnModifiers  func(mods ui.Modifiers)
	OnAXSnapshot func() []ui.AXNode
	OnAXAction   func(index int, action string) bool
	// OnAXNodeAction dispatches AX actions by stable node ref instead of snapshot
	// index; preferred over OnAXAction when non-nil. For "setValue", value holds text.
	OnAXNodeAction func(node *ui.Node, action, value string) bool
	// OnFocusLoss fires when the content view resigns first responder or window resigns key.
	OnFocusLoss         func()
	OnTextState         func() (text string, caret, anchor int, marked string, ok bool)
	OnIMEText           func() (string, bool)
	OnIMERanges         func() (marked, selected ui.TextRange, ok bool)
	OnCharIndexForPoint func(x, y float64) uint
	OnSetMarkedText     func(text string, selected, replacement ui.TextRange)
	OnUnmarkText        func()
	OnInsertText        func(text string, replacement ui.TextRange)
	OnCaretRect         func() (x, y, w, h float64, ok bool)
	OnAppearanceChange  func(dark bool)
	OnShouldClose       func() bool
	OnClose             func()
}

// WindowOptions configures a native window.
type WindowOptions struct {
	Title          string
	Width          int
	Height         int
	MinWidth       int
	MinHeight      int
	Resizable      bool
	Background     ui.Color
	TitleBarHidden bool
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
				method("validateMenuItem:", func(self id, _ objc.SEL, item id) bool {
					return validateMenuItemEnabled(item)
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
				method("windowDidResignKey:", func(self id, _ objc.SEL, notification id) {
					if w := lookupWindowByNotification(notification); w != nil && w.state != nil && w.state.callbacks.OnFocusLoss != nil {
						w.state.callbacks.OnFocusLoss()
					}
				}),
				method("windowShouldClose:", func(self id, _ objc.SEL, sender id) bool {
					w, ok := windowStates.Load(uintptr(sender))
					if !ok || sender == 0 {
						return true
					}
					return w.(*Window).shouldClose()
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
	if opts.TitleBarHidden {
		style |= nsWindowStyleFullSizeContent
	}
	wMinW, wMinH := minDimensions(opts.MinWidth, opts.MinHeight)
	opts.Width, opts.Height = clampMinDimensions(opts.Width, opts.Height, wMinW, wMinH)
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
	msgSetSize(win, sel("setContentMinSize:"), NSSize{Width: float64(wMinW), Height: float64(wMinH)})
	if opts.TitleBarHidden {
		applyNativeTitleBarMode(win, true)
	}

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
	registerViewDragTypes(view)
	send(win, "setDelegate:", uintptr(a.delegate))
	send(win, "makeFirstResponder:", uintptr(view))
	send(win, "center")

	w := &Window{app: a, ns: win, view: view, minWidth: wMinW, minHeight: wMinH, state: &viewState{callbacks: cb}}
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
	app       *App
	ns        id
	view      id
	state     *viewState
	minWidth  int
	minHeight int
	// closed is set on the main thread and read from any goroutine that
	// invalidates or closes the window.
	closed  atomic.Bool
	closing atomic.Bool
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
		// Keep accessibilityChildren's cached AX objects and the engine's AX
		// snapshot target slice in lockstep before VoiceOver queries again,
		// rather than waiting for the next drawRect.
		if w.state != nil {
			w.state.axCacheValid = false
		}
		send(w.view, "setNeedsDisplay:", 1)
		return
	}
	send(w.view, "performSelectorOnMainThread:withObject:waitUntilDone:",
		uintptr(sel("kiteInvalidate:")), 0, 0)
}

// Resize sets the window's content size in points (clamped to minimum size).
// Call on the main thread.
func (w *Window) Resize(width, height int) {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return
	}
	width, height = clampMinDimensions(width, height, w.minWidth, w.minHeight)
	msgSetSize(w.ns, sel("setContentSize:"), NSSize{Width: float64(width), Height: float64(height)})
}

func minDimensions(width, height int) (int, int) {
	return max(0, width), max(0, height)
}

func clampMinDimensions(width, height, minW, minH int) (int, int) {
	if minW > 0 && width < minW {
		width = minW
	}
	if minH > 0 && height < minH {
		height = minH
	}
	return width, height
}

// SetMinSize updates the minimum content size in points (negative values are
// treated as 0). Call on the main thread.
func (w *Window) SetMinSize(width, height int) {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return
	}
	w.minWidth, w.minHeight = minDimensions(width, height)
	msgSetSize(w.ns, sel("setContentMinSize:"), NSSize{Width: float64(w.minWidth), Height: float64(w.minHeight)})
}

func (w *Window) shouldClose() bool {
	if w == nil || w.closed.Load() {
		return false
	}
	if w.state == nil || w.state.callbacks.OnShouldClose == nil {
		return true
	}
	if !w.closing.CompareAndSwap(false, true) {
		return false
	}
	defer w.closing.Store(false)
	return w.state.callbacks.OnShouldClose()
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

func applyNativeTitleBarMode(ns id, hidden bool) {
	if ns == 0 {
		return
	}
	if hidden {
		send(ns, "setTitleVisibility:", 1) // NSWindowTitleHidden
		send(ns, "setTitlebarAppearsTransparent:", 1)
	} else {
		send(ns, "setTitleVisibility:", 0) // NSWindowTitleVisible
		send(ns, "setTitlebarAppearsTransparent:", 0)
	}
}

// SetTitleBarStyle switches the native window between a standard title bar
// (hidden=false) and a transparent, hidden-title full-size content view with
// traffic lights (hidden=true) at runtime on the main thread.
func (w *Window) SetTitleBarStyle(hidden bool) {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return
	}
	mask := sendInt(w.ns, "styleMask")
	if hidden {
		mask |= int(nsWindowStyleFullSizeContent)
	} else {
		mask &^= int(nsWindowStyleFullSizeContent)
	}
	send(w.ns, "setStyleMask:", uintptr(mask))
	applyNativeTitleBarMode(w.ns, hidden)
	w.Invalidate()
}

// SetAppearance sets the NSWindow native chrome appearance: dark Aqua or light
// Aqua when followSystem is false, or nil (system default) when followSystem is
// true. Call on the main thread.
func (w *Window) SetAppearance(dark bool, followSystem bool) {
	if w == nil || w.closed.Load() || w.ns == 0 {
		return
	}
	if followSystem {
		send(w.ns, "setAppearance:", 0)
		return
	}
	name := "NSAppearanceNameAqua"
	if dark {
		name = "NSAppearanceNameDarkAqua"
	}
	withPool(func() {
		ns := nsString(name)
		ap := send(class("NSAppearance"), "appearanceNamed:", uintptr(ns))
		release(ns)
		if ap != 0 {
			send(w.ns, "setAppearance:", uintptr(ap))
		}
	})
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
	cleanupViewAX(w.state)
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
