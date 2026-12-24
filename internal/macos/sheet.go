//go:build darwin && !ios

package macos

import (
	"errors"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego/objc"
)

const (
	sheetKindAlert       uint8 = 1
	sheetKindOpen        uint8 = 2
	sheetKindSave        uint8 = 3
	sheetKindCustomModal uint8 = 4
)

// SheetDialogResult is the outcome of an OpenFileSheet or SaveFileSheet call.
// Empty Paths/Path with Err == nil means the user cancelled.
type SheetDialogResult struct {
	Paths []string
	Path  string
	Err   error
}

type pendingSheet struct {
	parent      *Window
	child       *Window // non-nil for custom modal sheets
	childNs     id
	modalObj    id // NSAlert or panel object (owned ref held in releaseRefs)
	kind        uint8
	count       int
	alertCh     chan int
	fileCh      chan SheetDialogResult
	modalDone   func(returnCode int)
	releaseRefs []id
	sheetWin    id // attached sheet NSWindow (used by programmatic tests/dismissal)
}

var (
	sheetMu       sync.Mutex
	sheetSeq      atomic.Uint64
	pendingSheets = map[uintptr]*pendingSheet{}
)

func allocSheetContextID() uintptr {
	for {
		id := uintptr(sheetSeq.Add(1))
		if id == 0 {
			continue
		}
		sheetMu.Lock()
		_, exists := pendingSheets[id]
		sheetMu.Unlock()
		if !exists {
			return id
		}
	}
}

// popPendingSheet removes a pending sheet under lock; returns nil if it was
// already completed or cancelled (guarantees exactly-once completion).
func popPendingSheet(ctxID uintptr) *pendingSheet {
	sheetMu.Lock()
	ps := pendingSheets[ctxID]
	delete(pendingSheets, ctxID)
	sheetMu.Unlock()
	return ps
}

func finishSheetByContext(ctxID uintptr, modalObj id, returnCode int) {
	ps := popPendingSheet(ctxID)
	if ps == nil {
		return
	}
	for _, r := range ps.releaseRefs {
		release(r)
	}
	switch ps.kind {
	case sheetKindAlert:
		idx := alertButtonIndex(returnCode, ps.count)
		ps.alertCh <- idx
		close(ps.alertCh)
	case sheetKindOpen:
		if returnCode != modalResponseOK {
			ps.fileCh <- SheetDialogResult{}
		} else {
			src := modalObj
			if ps.modalObj != 0 {
				src = ps.modalObj
			}
			ps.fileCh <- SheetDialogResult{Paths: dialogPathsFromArray(send(src, "URLs"))}
		}
		close(ps.fileCh)
	case sheetKindSave:
		if returnCode != modalResponseOK {
			ps.fileCh <- SheetDialogResult{}
		} else {
			src := modalObj
			if ps.modalObj != 0 {
				src = ps.modalObj
			}
			path := goString(send(send(src, "URL"), "path"))
			res := SheetDialogResult{}
			if path != "" {
				res.Path = path
				res.Paths = []string{path}
			}
			ps.fileCh <- res
		}
		close(ps.fileCh)
	case sheetKindCustomModal:
		// For custom modal sheets modalObj is the child NSWindow itself.
		if ps.modalDone != nil {
			ps.modalDone(returnCode)
		}
	}
}

// cancelSheetsForWindow finishes any unclosed sheets attached to w (as parent)
// or represented by w (custom modal child sheet window) with cancellation, so
// channels never hang if windows close before the user responds.
func cancelSheetsForWindow(w *Window) {
	if w == nil {
		return
	}
	var toCancel []*pendingSheet
	sheetMu.Lock()
	for id, ps := range pendingSheets {
		if ps.parent == w || (w.ns != 0 && ps.childNs == w.ns) {
			delete(pendingSheets, id)
			toCancel = append(toCancel, ps)
		}
	}
	sheetMu.Unlock()
	for _, ps := range toCancel {
		for _, r := range ps.releaseRefs {
			release(r)
		}
		switch ps.kind {
		case sheetKindAlert:
			ps.alertCh <- -1
			close(ps.alertCh)
		case sheetKindOpen, sheetKindSave:
			ps.fileCh <- SheetDialogResult{}
			close(ps.fileCh)
		case sheetKindCustomModal:
			if ps.modalDone != nil {
				ps.modalDone(0) // confirmed=false; window already closing
			}
		}
	}
}

func (w *Window) validateSheetParent(methodName string) error {
	if w == nil || w.ns == 0 {
		return errors.New("kite: window not available")
	}
	if w.closed.Load() {
		return errors.New("kite: window is closed")
	}
	if !isMainThread() {
		return errors.New("kite: " + methodName + " must be called on the main thread")
	}
	if w.app == nil || w.app.delegate == 0 {
		return errors.New("kite: app delegate not available")
	}
	return nil
}

func beginWindowSheet(parentNs id, delegate id, sheetModalObj id, ctxID uintptr) {
	send(sheetModalObj, "beginSheetModalForWindow:modalDelegate:didEndSelector:contextInfo:",
		uintptr(parentNs), uintptr(delegate), uintptr(sel("kiteSheetDidEnd:returnCode:contextInfo:")), ctxID)
}

// AlertSheet presents a non-blocking window-modal NSAlert sheet and immediately
// returns a buffered channel (capacity 1) that receives the selected button
// index (0-based) or -1 on cancel, then closes. Never runs a nested run loop.
func (w *Window) AlertSheet(spec AlertSpec) (<-chan int, error) {
	if err := w.validateSheetParent("AlertSheet"); err != nil {
		return nil, err
	}
	alert, count := buildAlert(spec) // retained +1 from alloc/init
	ch := make(chan int, 1)
	ps := &pendingSheet{
		parent:      w,
		modalObj:    alert,
		kind:        sheetKindAlert,
		count:       count,
		alertCh:     ch,
		releaseRefs: []id{alert},
	}
	ctxID := allocSheetContextID()
	sheetMu.Lock()
	pendingSheets[ctxID] = ps
	sheetMu.Unlock()
	beginWindowSheet(w.ns, w.app.delegate, alert, ctxID)
	ps.sheetWin = send(alert, "window")
	return ch, nil
}

func dialogSpecToOpenPanel(spec DialogSpec) id {
	panel := send(class("NSOpenPanel"), "openPanel")
	if panel == 0 {
		return 0
	}
	retain(panel)
	configureDialogPanel(panel, spec)
	send(panel, "setCanChooseFiles:", 1)
	send(panel, "setCanChooseDirectories:", boolArg(spec.AllowDirectories))
	send(panel, "setAllowsMultipleSelection:", boolArg(spec.AllowMultiple))
	return panel
}

func dialogSpecToSavePanel(spec DialogSpec) id {
	panel := send(class("NSSavePanel"), "savePanel")
	if panel == 0 {
		return 0
	}
	retain(panel)
	configureDialogPanel(panel, spec)
	send(panel, "setCanCreateDirectories:", boolArg(spec.CanCreateDirectories))
	return panel
}

// OpenDialogSheet shows an NSOpenPanel attached as a non-blocking sheet and
// returns a buffered channel receiving one SheetDialogResult then closed.
func (w *Window) OpenDialogSheet(spec DialogSpec) (<-chan SheetDialogResult, error) {
	if err := w.validateSheetParent("OpenDialogSheet"); err != nil {
		return nil, err
	}
	panel := dialogSpecToOpenPanel(spec)
	if panel == 0 {
		return nil, errors.New("kite: NSOpenPanel creation failed")
	}
	ch := make(chan SheetDialogResult, 1)
	ps := &pendingSheet{parent: w, modalObj: panel, kind: sheetKindOpen, fileCh: ch, releaseRefs: []id{panel}}
	ctxID := allocSheetContextID()
	sheetMu.Lock()
	pendingSheets[ctxID] = ps
	sheetMu.Unlock()
	blk := objc.NewBlock(func(_ objc.Block, response int) {
		finishSheetByContext(ctxID, panel, int(response))
	})
	send(panel, "beginSheetModalForWindow:completionHandler:", uintptr(w.ns), uintptr(blk))
	blk.Release() // panel copied the block during beginSheet call.
	return ch, nil
}

// SaveDialogSheet shows an NSSavePanel attached as a non-blocking sheet.
func (w *Window) SaveDialogSheet(spec DialogSpec) (<-chan SheetDialogResult, error) {
	if err := w.validateSheetParent("SaveDialogSheet"); err != nil {
		return nil, err
	}
	panel := dialogSpecToSavePanel(spec)
	if panel == 0 {
		return nil, errors.New("kite: NSSavePanel creation failed")
	}
	ch := make(chan SheetDialogResult, 1)
	ps := &pendingSheet{parent: w, modalObj: panel, kind: sheetKindSave, fileCh: ch, releaseRefs: []id{panel}}
	ctxID := allocSheetContextID()
	sheetMu.Lock()
	pendingSheets[ctxID] = ps
	sheetMu.Unlock()
	blk := objc.NewBlock(func(_ objc.Block, response int) {
		finishSheetByContext(ctxID, panel, int(response))
	})
	send(panel, "beginSheetModalForWindow:completionHandler:", uintptr(w.ns), uintptr(blk))
	blk.Release()
	return ch, nil
}

// OpenFormModal creates a child window backed by a KiteView running cb's UI
// engine and presents it as a non-blocking window-modal sheet on w. When
// closed, modalDone is called once with returnCode (1 = confirmed) and the
// child window is closed by the caller inside modalDone if still open.
func (w *Window) OpenFormModal(opts WindowOptions, cb Callbacks, modalDone func(returnCode int)) (*Window, error) {
	if err := w.validateSheetParent("OpenFormModal"); err != nil {
		return nil, err
	}
	opts.Resizable = false
	child, err := w.app.newWindow(opts, cb, false)
	if err != nil {
		return nil, err
	}
	var doneOnce sync.Once
	done := modalDone
	wrapped := func(rc int) {
		doneOnce.Do(func() {
			done(rc)
		})
	}
	ps := &pendingSheet{
		parent:    w,
		child:     child,
		childNs:   child.ns,
		modalObj:  child.ns,
		kind:      sheetKindCustomModal,
		modalDone: wrapped,
	}
	ctxID := allocSheetContextID()
	sheetMu.Lock()
	pendingSheets[ctxID] = ps
	sheetMu.Unlock()
	blk := objc.NewBlock(func(_ objc.Block, response int) {
		finishSheetByContext(ctxID, child.ns, int(response))
	})
	send(w.ns, "beginSheet:completionHandler:", uintptr(child.ns), uintptr(blk))
	blk.Release()
	return child, nil
}

// EndModalSheet ends a sheet presented via OpenFormModal (or AlertSheet when
// given sheet window) with returnCode (1 = confirm, 0 = cancel) without
// blocking the caller. AppKit invokes kiteSheetDidEnd: on completion.
func (w *Window) EndModalSheet(child *Window, returnCode int) {
	if w == nil || w.closed.Load() || child == nil || child.ns == 0 {
		return
	}
	send(w.ns, "endSheet:returnCode:", uintptr(child.ns), uintptr(returnCode))
}
