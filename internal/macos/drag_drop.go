//go:build darwin && !ios

package macos

import (
	"net/url"
	"strings"
)

const (
	pboardTypeFilenames = "NSFilenamesPboardType"
	pboardTypeFileURL   = "public.file-url"
)

// registerViewDragTypes enables AppKit file dragging onto the KiteView.
func registerViewDragTypes(view id) {
	if view == 0 {
		return
	}
	withPool(func() {
		arr := send(class("NSMutableArray"), "array")
		for _, typ := range []string{pboardTypeFilenames, pboardTypeFileURL} {
			s := nsString(typ)
			send(arr, "addObject:", uintptr(s))
			release(s)
		}
		send(view, "registerForDraggedTypes:", uintptr(arr))
	})
}

func fileURLStringToPath(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if !strings.Contains(s, "://") {
		return s
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	return u.Path
}

func filePathsFromPasteboard(pb id) []string {
	if pb == 0 {
		return nil
	}
	var paths []string
	withPool(func() {
		// Primary: official pasteboard item reader for file NSURL objects (handles
		// real Finder drags, multiple URLs, and sandbox-scoped items cleanly).
		classes := send(class("NSArray"), "arrayWithObject:", uintptr(class("NSURL")))
		items := send(pb, "readObjectsForClasses:options:", uintptr(classes), 0)
		if items != 0 {
			for i := 0; i < sendInt(items, "count"); i++ {
				item := send(items, "objectAtIndex:", uintptr(i))
				if item == 0 {
					continue
				}
				var p string
				if sendBool(item, "isKindOfClass:", uintptr(class("NSURL"))) {
					p = goString(send(item, "path"))
				} else if sendBool(item, "isKindOfClass:", uintptr(class("NSString"))) {
					p = fileURLStringToPath(goString(item))
				}
				if p != "" {
					paths = append(paths, p)
				}
			}
		}
		if len(paths) > 0 {
			return
		}
		// Fallback: legacy NSFilenamesPboardType property list of path strings.
		key := nsString(pboardTypeFilenames)
		arr := send(pb, "propertyListForType:", uintptr(key))
		release(key)
		if arr != 0 {
			for i := 0; i < sendInt(arr, "count"); i++ {
				item := send(arr, "objectAtIndex:", uintptr(i))
				if item != 0 && sendBool(item, "isKindOfClass:", uintptr(class("NSString"))) {
					if p := goString(item); p != "" {
						paths = append(paths, p)
					}
				}
			}
		}
	})
	return paths
}

func draggingViewPoint(self, sender id) (float64, float64) {
	loc := msgPoint(sender, sel("draggingLocation"))
	vp := msgConvertPoint(self, sel("convertPoint:fromView:"), loc, 0)
	return vp.X, vp.Y
}

func nativeFilesDragMove(self, sender id) uintptr {
	st := lookupView(self)
	if st == nil || st.callbacks.OnFilesDragMove == nil || sender == 0 {
		return 0 // NSDragOperationNone
	}
	x, y := draggingViewPoint(self, sender)
	if st.callbacks.OnFilesDragMove(x, y) {
		return 1 // NSDragOperationCopy
	}
	return 0
}

func nativeFilesDragExit(self, sender id) {
	st := lookupView(self)
	if st != nil && st.callbacks.OnFilesDragExit != nil {
		st.callbacks.OnFilesDragExit()
	}
}

func nativePerformFileDrop(self, sender id) bool {
	st := lookupView(self)
	if st == nil || st.callbacks.OnFilesDrop == nil || sender == 0 {
		return false
	}
	x, y := draggingViewPoint(self, sender)
	pb := send(sender, "draggingPasteboard")
	paths := filePathsFromPasteboard(pb)
	if len(paths) == 0 {
		if st.callbacks.OnFilesDragExit != nil {
			st.callbacks.OnFilesDragExit()
		}
		return false
	}
	return st.callbacks.OnFilesDrop(x, y, paths)
}
