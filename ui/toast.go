package ui

import (
	"fmt"
	"sync/atomic"
	"time"
)

// Experimental: not covered by the 1.0 frozen API contract.
//
// ToastKind selects the semantic accent of a toast notification.
type ToastKind uint8

// Experimental: not covered by the 1.0 frozen API contract.
//
// Toast kinds and their theme-token accent colors.
const (
	ToastInfo    ToastKind = iota // ThemeAccent accent bar
	ToastSuccess                  // ThemeAccent accent bar (no dedicated success token)
	ToastWarning                  // ThemeText accent bar
	ToastError                    // ThemeError accent bar
)

// Experimental: not covered by the 1.0 frozen API contract.
//
// ToastOptions configures one toast pushed to a Toaster.
type ToastOptions struct {
	// Kind selects the accent token (default ToastInfo).
	Kind ToastKind
	// Duration is the auto-dismiss delay: 0 defaults to 4s, negative durations
	// keep the toast until manually dismissed or cleared.
	Duration time.Duration
}

const (
	toastDefaultDuration = 4 * time.Second
	toastMaxVisible      = 5
	toastRowHeight       = 44.0
	toastStackGap        = 8.0
	toastPanelWidth      = 320.0
	toastScreenMargin    = 16.0
)

type toastItem struct {
	id      string
	message string
	kind    ToastKind
	cancel  func()
}

type toastItemView struct {
	id      string
	message string
	kind    ToastKind
}

var globalToastID atomic.Uint64

// Experimental: not covered by the 1.0 frozen API contract.
//
// Toaster manages a stack of toast notifications rendered together in one
// non-modal bottom-right window overlay while at least one toast is present.
// It is safe to call with a nil receiver. Methods follow the same UI-thread
// calling model as Signal.Set: call Push, Dismiss, Clear and Count on the UI
// thread (or dispatch via Engine.Post). Close may be called more than once.
type Toaster struct {
	e        *Engine
	owner    *owner
	items    []toastItem
	viewsSig *Signal[[]toastItemView]
	panel    *Node
	closed   bool
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// NewToaster creates a Toaster bound to host's engine and owner scope. Disposing
// host.owner automatically calls Close, removing any open toast overlay and
// cancelling timers. A nil host (or host without an engine/owner) returns an
// already-closed toaster whose methods are safe no-ops (Push returns "").
func NewToaster(host *Node) *Toaster {
	t := &Toaster{viewsSig: NewSignalFunc[[]toastItemView](nil, nil)}
	if host == nil || host.engine == nil || host.owner == nil {
		t.closed = true
		return t
	}
	t.e = host.engine
	t.owner = host.owner
	registerOwnerCleanup(host.owner, func() { t.Close() })
	return t
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// Push adds a toast to the bottom (newest end) of the stack and returns its
// unique non-empty id. Only opts[0] is read when present. Duration 0 uses 4s,
// negative Duration disables auto-dismissal, and positive Duration schedules
// automatic Dismiss via the engine clock (compatible with Tester virtual
// clocks). When more than 5 toasts are active, the oldest (top) entry is evicted
// and its timer cancelled. After Close or for a nil/empty toaster, Push returns
// "". Call on the UI thread.
func (t *Toaster) Push(message string, opts ...ToastOptions) string {
	if t == nil || t.closed || t.e == nil || t.e.closed.Load() {
		return ""
	}
	var o ToastOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	d := o.Duration
	if d == 0 {
		d = toastDefaultDuration
	}
	id := fmt.Sprintf("toast-%d", globalToastID.Add(1))
	t.items = append(t.items, toastItem{id: id, message: message, kind: o.Kind})
	if len(t.items) > toastMaxVisible {
		oldest := t.items[0]
		if oldest.cancel != nil {
			oldest.cancel()
		}
		t.items = append([]toastItem(nil), t.items[1:]...)
	}
	if d > 0 {
		cancel := t.e.scheduleUIDelay(d, func() {
			t.Dismiss(id)
		})
		for i := range t.items {
			if t.items[i].id == id {
				t.items[i].cancel = cancel
				break
			}
		}
	}
	t.syncOverlay()
	return id
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// Dismiss removes the toast with the given id, cancels its auto-dismiss timer
// and returns true; it returns false when id is unknown, already dismissed or
// the toaster has closed. Removing the last toast unmounts the overlay panel so
// overlayLayer has no residual toaster panel. Call on the UI thread.
func (t *Toaster) Dismiss(id string) bool {
	if t == nil || t.closed {
		return false
	}
	for i := range t.items {
		if t.items[i].id != id {
			continue
		}
		if t.items[i].cancel != nil {
			t.items[i].cancel()
		}
		t.items = append(t.items[:i:i], t.items[i+1:]...)
		t.syncOverlay()
		return true
	}
	return false
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// Clear dismisses every active toast, cancels all timers and unmounts the toast
// overlay. The toaster remains usable for later Push calls (unlike Close). Safe
// to call repeatedly; call on the UI thread.
func (t *Toaster) Clear() {
	if t == nil {
		return
	}
	for i := range t.items {
		if t.items[i].cancel != nil {
			t.items[i].cancel()
		}
	}
	t.items = nil
	if t.closed || t.e == nil {
		return
	}
	t.syncOverlay()
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// Count returns the number of currently active toasts (0 for a nil or closed
// toaster). Call on the UI thread.
func (t *Toaster) Count() int {
	if t == nil || t.closed {
		return 0
	}
	return len(t.items)
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// Close permanently unloads the toaster: it cancels all timers, clears all
// toasts and unmounts the overlay. It is idempotent and also runs automatically
// when the host owner is disposed. Subsequent Push calls return "" and Dismiss
// returns false. Safe to call on a nil receiver.
func (t *Toaster) Close() {
	if t == nil || t.closed {
		return
	}
	t.closed = true
	for i := range t.items {
		if t.items[i].cancel != nil {
			t.items[i].cancel()
		}
	}
	t.items = nil
	if t.panel != nil && t.e != nil && t.e.isOverlayOpen(t.panel) {
		t.e.dismissOverlay(t.panel, overlayDismissProgrammatic)
	}
	t.panel = nil
}

func (t *Toaster) syncOverlay() {
	if t.closed || t.e == nil || t.e.closed.Load() {
		return
	}
	var views []toastItemView
	for _, it := range t.items {
		views = append(views, toastItemView{id: it.id, message: it.message, kind: it.kind})
	}
	done := derivedWriteScope()
	t.viewsSig.Set(views)
	done()
	if len(t.items) == 0 {
		if t.panel != nil && t.e.isOverlayOpen(t.panel) {
			t.e.dismissOverlay(t.panel, overlayDismissProgrammatic)
		}
		t.panel = nil
	} else if t.panel == nil || !t.e.isOverlayOpen(t.panel) {
		t.mountOverlay()
	}
	t.e.markLayoutDirty()
	t.e.invalidateNow()
}

func (t *Toaster) mountOverlay() {
	e := t.e
	if e == nil || e.closed.Load() {
		return
	}
	position := func(_ Rect, winW, winH float64, panel *Node) Rect {
		count := t.Count()
		w := min(toastPanelWidth, max(0, winW-2*toastScreenMargin))
		contentH := float64(count)*toastRowHeight + float64(max(0, count-1))*toastStackGap
		h := min(contentH+panel.padY(), max(0, winH-2*toastScreenMargin))
		x := max(0, winW-w-toastScreenMargin)
		y := max(0, winH-h-toastScreenMargin)
		return Rect{X: x, Y: y, W: max(0, w), H: max(0, h)}
	}
	onDismiss := func(_ overlayDismissReason) {
		t.panel = nil
		if t.closed {
			return
		}
		// If the host owner or engine is tearing down, drop timers without touching
		// reactive signals that may also be in disposal.
		for i := range t.items {
			if t.items[i].cancel != nil {
				t.items[i].cancel()
			}
		}
		t.items = nil
	}
	build := func() {
		radius := t.hostThemeRadius()
		panel := Column().Gap(toastStackGap).Align(AlignStretch)
		panel.Key("ui-toaster-panel")
		panel.Children(func() {
			Each(t.viewsSig, func(v toastItemView) string { return v.id }, func(v toastItemView) {
				Row().FillWidth().Height(toastRowHeight).Background(ThemeSurface).
					Border(1, ThemeBorder).Radius(radius).Align(AlignCenter).PadXY(10, 0).Gap(8).
					Children(func() {
						Row().Width(4).Height(20).Radius(2).Background(toastKindToken(v.kind))
						Text(v.message).Foreground(ThemeText).Key("ui-toast-item")
						Spacer()
						Button("✕").Key("ui-toast-dismiss-"+v.id).PadXY(8, 2).
							OnClick(func() { t.Dismiss(v.id) })
					})
			})
		})
	}
	p := e.mountOverlay(nil, t.owner, position, onDismiss, build)
	if p == nil {
		t.panel = nil
		return
	}
	t.panel = p
	if entry := p.inter.overlayEntry; entry != nil {
		entry.modal = false
		entry.dismissOnOutside = false
		entry.dismissOnEscape = false
		entry.dismissOnBlur = false
	}
}

func (t *Toaster) hostThemeRadius() float64 {
	if t.e != nil && t.e.theme != nil {
		return t.e.theme.Metrics.RadiusControl
	}
	return activeThemeSnapshot().Metrics.RadiusControl
}

func toastKindToken(k ToastKind) ThemeColor {
	switch k {
	case ToastError:
		return ThemeError
	case ToastWarning:
		return ThemeText
	default: // ToastInfo and ToastSuccess use the accent token.
		return ThemeAccent
	}
}
