//go:build darwin && !ios

package kite

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"sync"

	"github.com/amuluze/kite/internal/macos"
	"github.com/amuluze/kite/ui"
)

// StartFileDrag begins a native file drag-out session (NSDraggingSession) for
// paths from this window's most recent mouse press. Offered drops are copy-only
// so source files are never moved or deleted. Call from a pointer press handler
// on the main thread; returns an error for empty paths, no prior mouse press, or
// a closed window.
func (w *Window) StartFileDrag(paths []string) error {
	if !w.windowShellReady() {
		return errors.New("kite: window is closed")
	}
	return w.native.StartFileDrag(append([]string(nil), paths...), "")
}

// StartFileDragWithPreview is like StartFileDrag but renders a custom text
// preview label in the drag item's visual rather than only file icons.
func (w *Window) StartFileDragWithPreview(paths []string, previewText string) error {
	if !w.windowShellReady() {
		return errors.New("kite: window is closed")
	}
	return w.native.StartFileDrag(append([]string(nil), paths...), previewText)
}

// PickColor opens the non-blocking system color panel (NSColorPanel) with
// initial color and invokes onChange on the main thread whenever the color
// changes. The color panel closes independently of the parent window unless
// dismissed by the user; onChange is cleared if w closes. Pass a non-nil onChange.
func (w *Window) PickColor(initial ui.Color, onChange func(ui.Color)) error {
	if !w.windowShellReady() {
		return errors.New("kite: window is closed")
	}
	return w.native.PickColor(initial, onChange)
}

func (w *Window) windowShellReady() bool {
	return w != nil && w.native != nil && !w.closed.Load()
}

// Position returns the window's top-left position in primary-screen
// top-left screen points.
func (w *Window) Position() (int, int) {
	if !w.windowShellReady() {
		return 0, 0
	}
	x, y := w.native.Position()
	return int(math.Round(x)), int(math.Round(y))
}

// SetPosition moves the window frame's top-left corner to (x, y) in
// primary-screen top-left screen points. Call on the main thread.
func (w *Window) SetPosition(x, y int) {
	if !w.windowShellReady() {
		return
	}
	_ = w.native.SetPosition(float64(x), float64(y))
}

// Size returns the window's current content size in points.
func (w *Window) Size() (int, int) {
	if !w.windowShellReady() {
		return 0, 0
	}
	cw, ch := w.native.ContentSize()
	return int(math.Round(cw)), int(math.Round(ch))
}

// SetSize sets the window's content size (clamped to minimum size). It is an
// alias for Resize. Call on the main thread.
func (w *Window) SetSize(width, height int) {
	w.Resize(width, height)
}

// Center centers the window on its current screen. Call on the main thread.
func (w *Window) Center() {
	if !w.windowShellReady() {
		return
	}
	w.native.Center()
}

// Minimize miniaturizes the window to the Dock. Call on the main thread.
func (w *Window) Minimize() {
	if !w.windowShellReady() {
		return
	}
	w.native.Minimize()
}

// Zoom toggles the window's zoomed state. Call on the main thread.
func (w *Window) Zoom() {
	if !w.windowShellReady() {
		return
	}
	w.native.Zoom()
}

// IsFullscreen reports whether NSWindowStyleMaskFullScreen is set.
func (w *Window) IsFullscreen() bool {
	return w.windowShellReady() && w.native.IsFullscreen()
}

// SetFullscreen enters or leaves macOS native full screen. Call on the main thread.
func (w *Window) SetFullscreen(full bool) {
	if !w.windowShellReady() {
		return
	}
	_ = w.native.SetFullscreen(full)
}

// SetAlwaysOnTop sets the window to the floating window level (always on top)
// or back to the normal level.
func (w *Window) SetAlwaysOnTop(on bool) {
	if !w.windowShellReady() {
		return
	}
	_ = w.native.SetAlwaysOnTop(on)
}

// SetOpacity sets window-level alpha in [0, 1] (distinct from Node.Opacity).
func (w *Window) SetOpacity(alpha float64) {
	if !w.windowShellReady() {
		return
	}
	_ = w.native.SetOpacity(alpha)
}

// Show orders the window front without activating the application.
func (w *Window) Show() {
	if !w.windowShellReady() {
		return
	}
	w.native.Show()
}

// Hide hides the window with orderOut (does not close it).
func (w *Window) Hide() {
	if !w.windowShellReady() {
		return
	}
	w.native.Hide()
}

// Focus makes the window key and front and focuses its content view.
func (w *Window) Focus() {
	if !w.windowShellReady() {
		return
	}
	w.native.Focus()
}

// SaveWindowFrame writes the window's current outer frame (in Cocoa bottom-left
// screen points, JSON fields x/y/width/height) as JSON to the exact file path
// supplied by the caller. Kite never writes to user preference directories or
// creates missing parent directories on its own.
func (w *Window) SaveWindowFrame(path string) error {
	if !w.windowShellReady() {
		return errors.New("kite: window is closed")
	}
	if path == "" {
		return errors.New("kite: SaveWindowFrame requires a non-empty file path")
	}
	fr := w.native.FrameScreen()
	data, err := json.Marshal(frameRect{X: fr.Origin.X, Y: fr.Origin.Y, W: fr.Size.Width, H: fr.Size.Height})
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// RestoreWindowFrame reads a window frame JSON file written by SaveWindowFrame
// and applies it. If the saved frame no longer overlaps any NSScreen.visibleFrame
// (for example after unplugging a display), the window is centered on a visible
// screen with size clamped to the screen and minimum size bounds. Returns an
// error for empty path, missing/unreadable file or malformed JSON.
func (w *Window) RestoreWindowFrame(path string) error {
	if !w.windowShellReady() {
		return errors.New("kite: window is closed")
	}
	if path == "" {
		return errors.New("kite: RestoreWindowFrame requires a non-empty file path")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var saved frameRect
	if err := json.Unmarshal(data, &saved); err != nil {
		return errors.New("kite: invalid window frame JSON: " + err.Error())
	}
	vframes := w.native.VisibleScreenFrames()
	vis := make([]frameRect, 0, len(vframes))
	for _, r := range vframes {
		vis = append(vis, frameRect{X: r.Origin.X, Y: r.Origin.Y, W: r.Size.Width, H: r.Size.Height})
	}
	plan := restoreFramePlan(saved, vis, float64(max(1, w.minWidth)), float64(max(1, w.minHeight)))
	nsr := macos.NSRect{
		Origin: macos.NSPoint{X: plan.X, Y: plan.Y},
		Size:   macos.NSSize{Width: plan.W, Height: plan.H},
	}
	if err := w.native.SetFrameScreen(nsr); err != nil {
		return err
	}
	cw, ch := w.native.ContentSize()
	w.eng.Resize(cw, ch)
	w.native.Invalidate()
	return nil
}

// AlertSheet presents opts as a non-blocking window-modal NSAlert sheet
// attached to w. It returns immediately with a buffered channel (capacity 1)
// that receives the chosen button index (0-based) or -1 if cancelled, then
// closes. It never blocks the caller's goroutine or enters a nested run loop.
// If w closes before the sheet finishes, the channel receives -1 and closes.
func (w *Window) AlertSheet(opts AlertOptions) (<-chan int, error) {
	if !w.windowShellReady() {
		return nil, errors.New("kite: window is closed")
	}
	buttons := append([]string(nil), opts.Buttons...)
	return w.native.AlertSheet(macos.AlertSpec{
		Title:   opts.Title,
		Message: opts.Message,
		Buttons: buttons,
		Style:   alertStyleValue(opts.Style),
	})
}

// OpenFileSheet presents an NSOpenPanel attached as a non-blocking sheet on w.
// The returned buffered channel receives one FileSheetResult (empty Paths with
// nil Err on cancel) and is then closed. Call on the main thread.
func (w *Window) OpenFileSheet(opts FileDialogOptions) (<-chan FileSheetResult, error) {
	if !w.windowShellReady() {
		return nil, errors.New("kite: window is closed")
	}
	nch, err := w.native.OpenDialogSheet(macos.DialogSpec{
		Title:            opts.Title,
		Message:          opts.Message,
		Prompt:           opts.Prompt,
		Directory:        opts.Directory,
		FileName:         opts.FileName,
		Extensions:       append([]string(nil), opts.Extensions...),
		AllowMultiple:    opts.AllowMultiple,
		AllowDirectories: opts.AllowDirectories,
	})
	if err != nil {
		return nil, err
	}
	out := make(chan FileSheetResult, 1)
	go func() {
		r := <-nch
		out <- FileSheetResult{Paths: r.Paths, Path: r.Path, Err: r.Err}
		close(out)
	}()
	return out, nil
}

// SaveFileSheet presents an NSSavePanel attached as a non-blocking sheet on w.
// The returned buffered channel receives one FileSheetResult (empty Path with
// nil Err on cancel) and is then closed. Call on the main thread.
func (w *Window) SaveFileSheet(opts FileDialogOptions) (<-chan FileSheetResult, error) {
	if !w.windowShellReady() {
		return nil, errors.New("kite: window is closed")
	}
	nch, err := w.native.SaveDialogSheet(macos.DialogSpec{
		Title:                opts.Title,
		Message:              opts.Message,
		Prompt:               opts.Prompt,
		Directory:            opts.Directory,
		FileName:             opts.FileName,
		Extensions:           append([]string(nil), opts.Extensions...),
		CanCreateDirectories: opts.CanCreateDirectories,
	})
	if err != nil {
		return nil, err
	}
	out := make(chan FileSheetResult, 1)
	go func() {
		r := <-nch
		out <- FileSheetResult{Paths: r.Paths, Path: r.Path, Err: r.Err}
		close(out)
	}()
	return out, nil
}

func (w *Window) parentThemeSnapshot() ui.Theme {
	return themeForMode(w.mode, w.native.IsDark())
}

// ShowFormModal creates a child window with its own ui.Engine running a form
// containing opts.View plus Cancel/Confirm buttons, and presents it as a
// non-blocking window-modal sheet on w. Escape or Cancel closes with
// confirmed=false; Enter (without Shift) or Confirm closes with confirmed=true.
// When the modal closes its child ui.Engine is closed, disposing its v0.1 owner
// tree. Must be called on the main thread.
func (w *Window) ShowFormModal(opts FormModalOptions) (*FormModalHandle, error) {
	if !w.windowShellReady() {
		return nil, errors.New("kite: window is closed")
	}
	width, height := opts.Width, opts.Height
	if width <= 0 {
		width = 420
	}
	if height <= 0 {
		height = 260
	}
	title := opts.Title
	if title == "" {
		title = "Dialog"
	}

	doneCh := make(chan bool, 1)
	var finishOnce sync.Once
	var ending bool
	var childNative *macos.Window
	var childEng *ui.Engine

	// requestClose initiates ending the sheet with returnCode 1/0; AppKit then
	// invokes kiteSheetDidEnd: which delivers the result via deliverResult.
	var deliverResult func(bool)
	requestClose := func(confirmed bool) {
		if childNative == nil || childNative.Closed() || ending {
			return
		}
		ending = true
		code := 0
		if confirmed {
			code = 1
		}
		w.native.EndModalSheet(childNative, code)
	}
	deliverResult = func(confirmed bool) {
		finishOnce.Do(func() {
			doneCh <- confirmed
			close(doneCh)
			if opts.OnClose != nil {
				opts.OnClose(confirmed)
			}
			if childNative != nil && !childNative.Closed() {
				childNative.Close() // triggers OnClose -> childEng.Close() + forget()
			}
		})
	}

	viewFn := formModalView(opts, requestClose)
	childEng = ui.NewEngine(viewFn, width, height)
	childEng.SetTheme(w.parentThemeSnapshot())
	childEng.SetTextMeasurer(macos.TextMeasurer{})
	childEng.SetClipboard(macos.Pasteboard{})
	childEng.SetURLOpener(func(raw string) { macos.OpenURL(raw) })
	if w.customBg {
		// Leave background to window background for dialog sheets.
	}

	cb := macos.Callbacks{
		OnPaint: func(ctx uintptr, width, height, scale float64) {
			scene := childEng.Scene(width, height, scale)
			macos.PaintScene(ctx, width, height, scene)
		},
		OnWake:      func() { childEng.DrainPosted() },
		OnScroll:    func(x, y, dx, dy float64) { childEng.HandleScrollDelta(x, y, dx, dy) },
		OnMouseMove: func(x, y float64) { childEng.HandleMouseMove(x, y) },
		OnCursorKind: func(x, y float64) ui.CursorKind {
			return childEng.CursorKindAt(x, y)
		},
		OnMouseDown: func(x, y float64, clickCount int, mods ui.Modifiers) {
			childEng.HandleMouseDownWithMods(x, y, 0, clickCount, mods)
		},
		OnRightMouseDown: func(x, y float64, event uintptr) {
			items := childEng.ContextMenuAt(x, y)
			if len(items) == 0 || childNative == nil {
				return
			}
			childNative.ShowContextMenu(event, nativeMenuItems(items,
				func(action ui.MenuAction) { childEng.PerformMenuAction(action) },
				childEng.CanPerformMenuAction))
		},
		OnMouseUp:    func(x, y float64) { childEng.HandleMouseUp(x, y, 0) },
		OnMouseLeave: func() { childEng.HandleMouseLeave() },
		OnMenuAction: func(action ui.MenuAction) { childEng.PerformMenuAction(action) },
		OnCanMenuAction: func(action ui.MenuAction) bool {
			return childEng.CanPerformMenuAction(action)
		},
		OnKey:       func(ev ui.KeyEvent) { childEng.HandleKey(ev) },
		OnModifiers: func(mods ui.Modifiers) { childEng.HandleModifiers(mods) },
		OnTextState: func() (string, int, int, string, bool) {
			return childEng.FocusedTextState()
		},
		OnIMEText: func() (string, bool) { return childEng.FocusedIMEText() },
		OnCharIndexForPoint: func(x, y float64) uint {
			return childEng.CharacterIndexForPoint(x, y)
		},
		OnIMERanges:     childEng.FocusedIMERanges,
		OnSetMarkedText: childEng.SetMarkedTextRange,
		OnUnmarkText:    func() { childEng.UnmarkText() },
		OnInsertText:    childEng.CommitTextRange,
		OnAXSnapshot:    childEng.AccessibilitySnapshot,
		OnAXNodeAction: func(node *ui.Node, action, value string) bool {
			if action == "setValue" {
				return childEng.AccessibilityNodeAction(node, action, value)
			}
			return childEng.AccessibilityNodeAction(node, action)
		},
		OnFocusLoss: func() { childEng.CancelActiveGestures() },
		OnCaretRect: func() (float64, float64, float64, float64, bool) {
			r, ok := childEng.FocusedCaretRect()
			return r.X, r.Y, r.W, r.H, ok
		},
		OnClose: func() {
			childEng.Close()
		},
	}

	cn, err := w.native.OpenFormModal(macos.WindowOptions{
		Title:      title,
		Width:      width,
		Height:     height,
		Background: w.parentThemeSnapshot().Background,
	}, cb, func(rc int) {
		deliverResult(rc == 1)
	})
	if err != nil {
		childEng.Close()
		return nil, err
	}
	childNative = cn
	childEng.SetInvalidator(cn.Invalidate)
	childEng.SetSelectPopupHandler(func(anchor ui.Rect, current int, options []string) (int, bool) {
		if childNative == nil {
			return 0, false
		}
		return childNative.ShowSelectMenu(anchor, options, current)
	})
	// Initial paint/layout for form modal sizing.
	_ = childEng.Scene(float64(width), float64(height), 1)

	h := &FormModalHandle{
		closeCancelFn: func() { requestClose(false) },
		doneCh:        doneCh,
		eng:           childEng,
	}
	return h, nil
}
