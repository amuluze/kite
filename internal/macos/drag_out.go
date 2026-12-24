//go:build darwin && !ios

package macos

import (
	"errors"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const nsDragOperationCopy uint = 1 // NSDragOperationCopy — files offered for copy, never moved/deleted.

var (
	dragOutMsgOnce   sync.Once
	msgSetDragFrameC func(obj id, s objc.SEL, r NSRect, contents id)
)

func loadDragOutMsgs() {
	dragOutMsgOnce.Do(func() {
		load()
		purego.RegisterFunc(&msgSetDragFrameC, msgSendAddr)
	})
}

// ValidateDragOutPaths checks file drag-out path arguments. Pure Go helper
// usable for tests without an AppKit event loop.
func ValidateDragOutPaths(paths []string) error {
	if len(paths) == 0 {
		return errors.New("kite: StartFileDrag requires at least one file path")
	}
	for _, p := range paths {
		if p == "" {
			return errors.New("kite: StartFileDrag file paths must be non-empty strings")
		}
	}
	return nil
}

// buildFileDragItems constructs an NSArray of NSDraggingItem for the given file
// URLs with native workspace icons and optional text label component.
// Caller is responsible for releasing the returned NSArray (+1 retained).
func buildFileDragItems(paths []string, previewText string) (id, error) {
	if err := ValidateDragOutPaths(paths); err != nil {
		return 0, err
	}
	loadDragOutMsgs()
	arr := send(class("NSMutableArray"), "array")
	retain(arr)

	var blocks []objc.Block
	withPool(func() {
		for _, p := range paths {
			s := nsString(p)
			u := send(class("NSURL"), "fileURLWithPath:", uintptr(s))
			release(s)
			if u == 0 {
				continue
			}
			item := send(send(class("NSDraggingItem"), "alloc"), "initWithPasteboardWriter:", uintptr(u))
			if item == 0 {
				continue
			}
			if previewText == "" {
				ws := send(class("NSWorkspace"), "sharedWorkspace")
				ps := nsString(p)
				icon := send(ws, "iconForFile:", uintptr(ps))
				release(ps)
				msgSetDragFrameC(item, sel("setDraggingFrame:contents:"), NSRect{Size: NSSize{Width: 64, Height: 64}}, icon)
			} else {
				msgSetDragFrameC(item, sel("setDraggingFrame:contents:"), NSRect{Size: NSSize{Width: 180, Height: 28}}, id(0))
				capturedText := previewText
				blk := objc.NewBlock(func(_ objc.Block) id {
					components := send(class("NSMutableArray"), "array")
					lblComp := send(class("NSDraggingImageComponent"), "draggingImageComponentWithKey:", uintptr(dragLabelComponentKey()))
					if lblComp != 0 {
						ts := nsString(capturedText)
						tf := send(class("NSTextField"), "labelWithString:", uintptr(ts))
						release(ts)
						if tf != 0 {
							send(lblComp, "setContents:", uintptr(tf))
						}
						msgSetRect(lblComp, sel("setFrame:"), NSRect{Size: NSSize{Width: 180, Height: 24}})
						send(components, "addObject:", uintptr(lblComp))
					}
					// components is autoreleased, standard ObjC return convention.
					return components
				})
				blocks = append(blocks, blk)
				// imageComponentsProvider is a copy property: it retains a copy of the block.
				send(item, "setImageComponentsProvider:", uintptr(blk))
			}
			send(arr, "addObject:", uintptr(item))
			release(item)
		}
	})
	// Drop our local +1 block refs after all items copied their providers.
	for _, b := range blocks {
		b.Release()
	}
	return arr, nil
}

func dragLabelComponentKey() id {
	return frameworkConst(libAppKit, "NSDraggingImageComponentLabelKey")
}

// StartFileDrag begins a native NSDraggingSession from this window's last
// mouse press event for the given file paths, using workspace file icons (or a
// text label preview when previewText is non-empty). Offered operation is
// NSDragOperationCopy so source files are never moved/deleted by a drop.
func (w *Window) StartFileDrag(paths []string, previewText string) error {
	if w == nil || w.closed.Load() || w.ns == 0 || w.view == 0 {
		return errors.New("kite: window is closed")
	}
	if !isMainThread() {
		return errors.New("kite: StartFileDrag must be called on the main thread")
	}
	if err := ValidateDragOutPaths(paths); err != nil {
		return err
	}
	ev := w.lastMouseEventSnapshot()
	if ev == 0 {
		return errors.New("kite: StartFileDrag requires a mouse press event in the window (call from pointer press handler)")
	}
	items, err := buildFileDragItems(paths, previewText)
	if err != nil {
		return err
	}
	defer release(items)
	session := send(w.view, "beginDraggingSessionWithItems:event:source:", uintptr(items), uintptr(ev), uintptr(w.view))
	if session == 0 {
		return errors.New("kite: NSView beginDraggingSessionWithItems returned nil session")
	}
	return nil
}

func (w *Window) rememberMouseEvent(ev id) {
	if w == nil || ev == 0 || !isMainThread() {
		return
	}
	retain(ev)
	w.mouseEvMu.Lock()
	old := w.lastMouseDownEv
	w.lastMouseDownEv = ev
	w.mouseEvMu.Unlock()
	if old != 0 {
		release(old)
	}
}

func (w *Window) lastMouseEventSnapshot() id {
	w.mouseEvMu.Lock()
	defer w.mouseEvMu.Unlock()
	return w.lastMouseDownEv
}

func (w *Window) releaseMouseEvent() {
	w.mouseEvMu.Lock()
	old := w.lastMouseDownEv
	w.lastMouseDownEv = 0
	w.mouseEvMu.Unlock()
	if old != 0 {
		release(old)
	}
}
