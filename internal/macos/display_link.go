//go:build darwin && !ios

package macos

import (
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/amuluze/kite/ui"
)

// CVDisplayLink display-clock integration.
//
// Thread & memory safety contract:
//   - The single C callback trampoline is created once per process via
//     purego.NewCallback (NewCallback trampolines are never freed and capped at
//     ~2000 per process, so per-window or per-start creation is forbidden).
//   - The C `context` is a monotonic integer token, never a Go pointer. Boxes are
//     looked up in cvBoxes (sync.Map) by token on the callback thread, and the
//     lookup does not hold any lock while postFn runs.
//   - CVDisplayLink output callbacks run on a CoreVideo real-time thread. They
//     never call into ui methods or ObjC view setters directly: they only
//     increment an atomic counter, coalesce with an atomic CAS on pending, and
//     call box.postFn which posts onto Engine.Post (mutex queue + async wake).
//   - CVDisplayLink create/start/stop/release run on the UI/main thread. close()
//     marks closed first, deletes the token from cvBoxes, then stops and releases
//     the native reference so an in-flight callback either sees closed or finds
//     the engine already closed via Engine.Post returning false.
var (
	cvOnce          sync.Once
	cvLoadErr       error
	cvCallbackCFunc uintptr

	cvCreateActiveFn func(out *uintptr) int32
	cvPeriodFn       func(link uintptr) float64

	cvSetCallbackAddr      uintptr
	cvStartAddr            uintptr
	cvStopAddr             uintptr
	cvReleaseAddr          uintptr
	cvCreateForDisplayAddr uintptr
	cgMainDisplayIDAddr    uintptr

	cvNextToken atomic.Uint64 // 1-based monotonic tokens, never passed as pointers
	cvBoxes     sync.Map      // map[uintptr]*cvDisplayLinkBox
)

func loadCVDisplayLink() error {
	load()
	cvOnce.Do(func() {
		h, err := purego.Dlopen("/System/Library/Frameworks/CoreVideo.framework/CoreVideo", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			cvLoadErr = fmt.Errorf("load CoreVideo.framework: %w", err)
			return
		}
		sym := func(name string) (uintptr, bool) {
			p, err := purego.Dlsym(h, name)
			if err != nil || p == 0 {
				cvLoadErr = fmt.Errorf("missing symbol %s: %v", name, err)
				return 0, false
			}
			return p, true
		}
		pCreate, ok := sym("CVDisplayLinkCreateWithActiveCGDisplays")
		if !ok {
			return
		}
		if cvSetCallbackAddr, ok = sym("CVDisplayLinkSetOutputCallback"); !ok {
			return
		}
		if cvStartAddr, ok = sym("CVDisplayLinkStart"); !ok {
			return
		}
		if cvStopAddr, ok = sym("CVDisplayLinkStop"); !ok {
			return
		}
		if cvReleaseAddr, ok = sym("CVDisplayLinkRelease"); !ok {
			return
		}
		if cvCreateForDisplayAddr, ok = sym("CVDisplayLinkCreateWithCGDisplay"); !ok {
			return
		}
		if cgMainAddr, err := purego.Dlsym(libCG, "CGMainDisplayID"); err == nil && cgMainAddr != 0 {
			cgMainDisplayIDAddr = cgMainAddr
		} else if h, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY|purego.RTLD_GLOBAL); err == nil {
			if cgMainAddr, err := purego.Dlsym(h, "CGMainDisplayID"); err == nil {
				cgMainDisplayIDAddr = cgMainAddr
			}
		}
		pPeriod, ok := sym("CVDisplayLinkGetActualOutputVideoRefreshPeriod")
		if !ok {
			return
		}
		purego.RegisterFunc(&cvCreateActiveFn, pCreate)
		purego.RegisterFunc(&cvPeriodFn, pPeriod)
		cvCallbackCFunc = purego.NewCallback(cvOutputCallbackC)
	})
	return cvLoadErr
}

func cvOutputCallbackC(_, _, _, _, _, context uintptr) uintptr {
	return runCVDisplayLinkCallback(context)
}

// runCVDisplayLinkCallback is the pure Go core of the C output callback so it
// can be tested concurrently with -race without CoreVideo's real-time thread.
func runCVDisplayLinkCallback(token uintptr) uintptr {
	v, ok := cvBoxes.Load(token)
	if !ok {
		return 0
	}
	b := v.(*cvDisplayLinkBox)
	if b.closed.Load() {
		return 0
	}
	b.rawTicks.Add(1)
	if b.pending.CompareAndSwap(false, true) {
		fn := b.postFn
		if fn == nil || !fn() {
			b.pending.Store(false)
		}
	}
	return 0
}

type cvDisplayLinkBox struct {
	token     uintptr
	ref       uintptr // CVDisplayLinkRef; main thread only
	displayID uint32  // CGDirectDisplayID; 0 = active displays
	running   bool    // main thread only
	initErr   error

	closed   atomic.Bool
	pending  atomic.Bool
	rawTicks atomic.Uint64 // vsync callbacks observed (diagnostics & idle tests)
	postFn   func() bool
}

func newCVDisplayLinkBox(postFn func() bool) *cvDisplayLinkBox {
	token := uintptr(cvNextToken.Add(1))
	b := &cvDisplayLinkBox{token: token, postFn: postFn, initErr: loadCVDisplayLink()}
	cvBoxes.Store(token, b)
	return b
}

func cvBoxCount() int {
	n := 0
	cvBoxes.Range(func(_, _ any) bool { n++; return true })
	return n
}

// start creates (if needed) and starts the native link. Idempotent on main thread.
func (b *cvDisplayLinkBox) start() {
	if b == nil || b.closed.Load() || b.running || b.initErr != nil {
		return
	}
	if b.ref == 0 {
		var ref uintptr
		var ret uintptr
		dispID := b.displayID
		if dispID == 0 && cgMainDisplayIDAddr != 0 {
			if idVal, _, _ := purego.SyscallN(cgMainDisplayIDAddr); idVal != 0 {
				dispID = uint32(idVal)
			}
		}
		// Prefer explicit CGDirectDisplayID creation (CreateWithActiveCGDisplays
		// can return kCVReturnInvalidArgument on newer macOS). Retry transient
		// WindowServer contention a bounded 3 times, then legacy active fallback.
		for attempt := 0; attempt < 3 && ref == 0; attempt++ {
			ref = 0
			if dispID != 0 {
				ret, _, _ = purego.SyscallN(cvCreateForDisplayAddr, uintptr(dispID), uintptr(unsafe.Pointer(&ref)))
			}
			if ref == 0 {
				ret = uintptr(cvCreateActiveFn(&ref))
			}
		}
		if ref == 0 {
			b.initErr = fmt.Errorf("CVDisplayLink create failed (displayID=%d, CVReturn=%d)", b.displayID, ret)
			return
		}
		purego.SyscallN(cvSetCallbackAddr, ref, cvCallbackCFunc, b.token)
		b.ref = ref
	}
	purego.SyscallN(cvStartAddr, b.ref)
	b.running = true
}

// stop stops callbacks from the native link without releasing it. Idempotent.
func (b *cvDisplayLinkBox) stop() {
	if b == nil {
		return
	}
	if b.running && b.ref != 0 {
		purego.SyscallN(cvStopAddr, b.ref)
	}
	b.running = false
	b.pending.Store(false)
}

// rebindDisplay moves the link to a different CGDirectDisplayID while preserving
// its running state. Must be called on the main thread; 0 means active displays.
func (b *cvDisplayLinkBox) rebindDisplay(displayID uint32) {
	if b == nil || b.closed.Load() || b.displayID == displayID {
		return
	}
	wasRunning := b.running
	b.stop()
	if b.ref != 0 {
		purego.SyscallN(cvReleaseAddr, b.ref)
		b.ref = 0
	}
	b.displayID = displayID
	if wasRunning {
		b.start()
	}
}

// actualRefreshPeriod returns the display link's current output video refresh
// period in seconds (0 if not created).
func (b *cvDisplayLinkBox) actualRefreshPeriod() float64 {
	if b == nil || b.ref == 0 {
		return 0
	}
	return cvPeriodFn(b.ref)
}

// close is idempotent and safe to call on main thread: marks closed, stops and
// unregisters token before releasing the native link handle.
func (b *cvDisplayLinkBox) close() {
	if b == nil || !b.closed.CompareAndSwap(false, true) {
		return
	}
	b.stop()
	b.postFn = nil
	cvBoxes.Delete(b.token)
	if b.ref != 0 {
		purego.SyscallN(cvReleaseAddr, b.ref)
		b.ref = 0
	}
}

// EnableDisplayClock attaches eng's transition and smooth-scroll external frame
// clock to this window's CVDisplayLink. While enabled, ui suppresses its 16ms
// AfterFunc timers for those animations; CVDisplayLink callbacks only post work
// onto eng's queue and never touch ui state off the main thread.
func (w *Window) EnableDisplayClock(eng *ui.Engine) {
	if w == nil || eng == nil || w.closed.Load() || w.frameClock != nil {
		return
	}
	var b *cvDisplayLinkBox
	b = newCVDisplayLinkBox(func() bool {
		return eng.Post(func() {
			b.pending.Store(false)
			if b.closed.Load() || w.closed.Load() {
				return
			}
			eng.TickExternalFrame()
		})
	})
	b.displayID = windowDisplayID(w.ns)
	w.frameClock = b
	eng.SetExternalFrameClockHandler(func(active bool) {
		w.setFrameClockDemand(active)
	})
}

// windowDisplayID returns the CGDirectDisplayID of a NSWindow's current screen
// (0 if the window has no screen yet).
func windowDisplayID(ns id) uint32 {
	if ns == 0 {
		return 0
	}
	screen := send(ns, "screen")
	if screen == 0 {
		return 0
	}
	desc := send(screen, "deviceDescription")
	if desc == 0 {
		return 0
	}
	num := send(desc, "objectForKey:", uintptr(nsString("NSScreenNumber")))
	if num == 0 {
		return 0
	}
	return uint32(send(num, "unsignedIntValue"))
}

func (w *Window) updateDisplayClockScreen() {
	if w == nil || w.frameClock == nil {
		return
	}
	w.frameClock.rebindDisplay(windowDisplayID(w.ns))
}

func (w *Window) setFrameClockDemand(active bool) {
	if w == nil {
		return
	}
	w.frameClockWanted = active
	w.syncDisplayClockRun()
}

func (w *Window) syncDisplayClockRun() {
	if w == nil || w.frameClock == nil {
		return
	}
	canRun := w.frameClockWanted && !w.closed.Load() && w.ns != 0 &&
		sendBool(w.ns, "isVisible") && !sendBool(w.ns, "isMiniaturized")
	if canRun {
		w.frameClock.start()
	} else {
		w.frameClock.stop()
	}
}

// IsDisplayClockRunning reports whether the window's CVDisplayLink is running.
// Call on the main thread.
func (w *Window) IsDisplayClockRunning() bool {
	return w != nil && w.frameClock != nil && w.frameClock.running
}

// HasDisplayClock reports whether a CVDisplayLink controller is attached to this
// window. Call on the main thread.
func (w *Window) HasDisplayClock() bool {
	return w != nil && w.frameClock != nil
}

// DisplayClockWanted reports whether the attached engine currently demands active
// animation frames. This demand is independent of window visibility: a hidden
// window records demand true but keeps CVDisplayLink paused until shown.
func (w *Window) DisplayClockWanted() bool {
	return w != nil && w.frameClock != nil && w.frameClockWanted
}

func (w *Window) displayClockRawTicks() uint64 {
	if w == nil || w.frameClock == nil {
		return 0
	}
	return w.frameClock.rawTicks.Load()
}

// DisplayClockRawTicks returns cumulative native CVDisplayLink callbacks observed.
// Used by internal soakprobe to prove vsync delivery and zero idle ticks.
func (w *Window) DisplayClockRawTicks() uint64 {
	return w.displayClockRawTicks()
}

// DisplayClockIsRunning reports whether CVDisplayLink is currently started.
func (w *Window) DisplayClockIsRunning() bool {
	return w != nil && w.frameClock != nil && w.frameClock.running
}

// DisplayClockDebugState returns a compact diagnostic snapshot for test failure
// messages and troubleshooting on headless/virtual CI displays.
func (w *Window) DisplayClockDebugState() string {
	if w == nil {
		return "<nil window>"
	}
	var vis, mini bool
	if w.ns != 0 {
		vis = sendBool(w.ns, "isVisible")
		mini = sendBool(w.ns, "isMiniaturized")
	}
	if w.frameClock == nil {
		return fmt.Sprintf("frameClock=nil wanted=%v vis=%v mini=%v closed=%v ns=%x", w.frameClockWanted, vis, mini, w.closed.Load(), uintptr(w.ns))
	}
	return fmt.Sprintf("wanted=%v running=%v ref=%d initErr=%v displayID=%d rawTicks=%d vis=%v mini=%v closed=%v ns=%x",
		w.frameClockWanted, w.frameClock.running, w.frameClock.ref, w.frameClock.initErr, w.frameClock.displayID, w.frameClock.rawTicks.Load(), vis, mini, w.closed.Load(), uintptr(w.ns))
}

func (w *Window) closeDisplayClock() {
	if w == nil {
		return
	}
	w.frameClockWanted = false
	if w.frameClock != nil {
		w.frameClock.close()
		w.frameClock = nil
	}
}
