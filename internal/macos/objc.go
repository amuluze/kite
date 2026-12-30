//go:build darwin && !ios

// Package macos implements Kite's native macOS backend with purego: AppKit,
// CoreGraphics and CoreText are reached through the Objective-C runtime and
// dynamic symbol loading, with no cgo.
package macos

import (
	"fmt"
	"runtime"
	"strings"
	"structs"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

type id = objc.ID

// NSPoint, NSSize and NSRect mirror the Foundation geometry structs.
type NSPoint struct {
	_    structs.HostLayout
	X, Y float64
}

type NSSize struct {
	_             structs.HostLayout
	Width, Height float64
}

type NSRect struct {
	_      structs.HostLayout
	Origin NSPoint
	Size   NSSize
}

// NSRange mirrors Foundation's NSRange; NSTextInputClient ranges count UTF-16
// units.
type NSRange struct {
	_                structs.HostLayout
	Location, Length uint
}

const nsNotFound = uint(1<<63 - 1)

// cgRect is a flat CGRect/NSRect returned to AppKit from Go methods.
type cgRect struct {
	_          structs.HostLayout
	X, Y, W, H float64
}

var (
	libFoundation, libAppKit, libCG, libCT, libCF uintptr
	msgSendAddr, msgSendStretAddr                 uintptr
	poolPushFn, poolPopFn                         uintptr
	mainNPFn                                      uintptr
	cgSaveGStateAddr, cgRestoreGStateAddr         uintptr
	cgStrokePathAddr, cgFillPathAddr, cgClipAddr  uintptr
	cgAddPathAddr, cgEndTransparencyLayerAddr     uintptr
	cgPathReleaseAddr, cfReleaseAddr              uintptr
	loadOnce                                      sync.Once

	selMu    sync.RWMutex
	selCache = map[string]objc.SEL{}
	clsCache = map[string]id{}

	// Typed objc_msgSend variants for floating point and aggregate returns or
	// arguments, which cannot travel through the integer-only SyscallN path.
	msgSendFloat           func(obj id, sel objc.SEL) float64
	msgInitRect            func(obj id, sel objc.SEL, r NSRect) id
	msgSetRect             func(obj id, sel objc.SEL, r NSRect)
	msgRect                func(obj id, sel objc.SEL) NSRect
	msgInitWindow          func(obj id, sel objc.SEL, r NSRect, style, backing uintptr, deferFlag bool) id
	msgInitTracking        func(obj id, sel objc.SEL, r NSRect, options uintptr, owner, info id) id
	msgSetSize             func(obj id, sel objc.SEL, s NSSize)
	msgPoint               func(obj id, sel objc.SEL) NSPoint
	msgConvertPoint        func(obj id, sel objc.SEL, p NSPoint, view id) NSPoint
	msgPopUpMenu           func(obj id, sel objc.SEL, item id, loc NSPoint, view id)
	msgConvertRectToView   func(obj id, sel objc.SEL, r NSRect, view id) NSRect
	msgConvertRectToScreen func(obj id, sel objc.SEL, r NSRect) NSRect
	msgSetColor            func(obj id, sel objc.SEL, c id)
	msgColor               func(cls id, sel objc.SEL, r, g, b, a float64) id
	msgFont                func(cls id, sel objc.SEL, size, weight float64) id
	msgFontMono            func(cls id, sel objc.SEL, size, weight float64) id
	msgSetTitle            func(obj id, sel objc.SEL, title id)
	msgSetObjectForKey     func(obj id, sel objc.SEL, val, key id)
	msgInitAttrString      func(obj id, sel objc.SEL, str id, attrs id) id
	msgInitWithBytes       func(obj id, sel objc.SEL, bytes uintptr, length uintptr, encoding uintptr) id
	msgUShort              func(obj id, sel objc.SEL) uint16
	msgUint                func(obj id, sel objc.SEL) uintptr
	msgRetain              func(obj id, sel objc.SEL) id

	// CoreGraphics / CoreText / CoreFoundation functions.
	cgSetRGBFillColor   func(ctx uintptr, r, g, b, a float64)
	cgSetRGBStrokeColor func(ctx uintptr, r, g, b, a float64)
	cgSetLineWidth      func(ctx uintptr, w float64)
	cgSetLineCap        func(ctx uintptr, cap int32)
	cgFillRect          func(ctx uintptr, r NSRect)
	cgClipToRect        func(ctx uintptr, r NSRect)
	cgMoveToPoint       func(ctx uintptr, x, y float64)
	cgAddLineToPoint    func(ctx uintptr, x, y float64)
	cgPathCreateRounded func(rect NSRect, cornerW, cornerH float64, transform unsafe.Pointer) uintptr
	cgSetTextPosition   func(ctx uintptr, x, y float64)
	ctLineCreate        func(attrStr uintptr) uintptr
	ctLineBounds        func(line uintptr, ascent, descent, leading *float64) float64
	ctLineDraw          func(line uintptr, ctx uintptr)
	nsFontAttrName      id
)

// Pure pointer/integer-argument CoreGraphics and CoreFoundation entry points
// bound via purego.SyscallN instead of reflect.MakeFunc (2x faster in microbench
// and half the per-call heap allocations). Functions carrying float64 or
// NSRect/NSPoint arguments must stay on typed RegisterLibFunc because SyscallN
// cannot pass mixed integer and float ABI registers.
func cgSaveGState(ctx uintptr)           { purego.SyscallN(cgSaveGStateAddr, ctx) }
func cgRestoreGState(ctx uintptr)        { purego.SyscallN(cgRestoreGStateAddr, ctx) }
func cgStrokePath(ctx uintptr)           { purego.SyscallN(cgStrokePathAddr, ctx) }
func cgFillPath(ctx uintptr)             { purego.SyscallN(cgFillPathAddr, ctx) }
func cgClip(ctx uintptr)                 { purego.SyscallN(cgClipAddr, ctx) }
func cgAddPath(ctx uintptr, p uintptr)   { purego.SyscallN(cgAddPathAddr, ctx, p) }
func cgEndTransparencyLayer(ctx uintptr) { purego.SyscallN(cgEndTransparencyLayerAddr, ctx) }
func cgPathRelease(path uintptr)         { purego.SyscallN(cgPathReleaseAddr, path) }
func cfRelease(ref uintptr)              { purego.SyscallN(cfReleaseAddr, ref) }

const nsUTF8StringEncoding = 4

func mustDlopen(path string) uintptr {
	h, err := purego.Dlopen(path, purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		panic(fmt.Sprintf("kite: cannot load %s: %v", path, err))
	}
	return h
}

func mustSym(lib uintptr, name string) uintptr {
	p, err := purego.Dlsym(lib, name)
	if err != nil {
		panic(fmt.Sprintf("kite: cannot find symbol %s: %v", name, err))
	}
	return p
}

// msgSendForStructResult picks the ObjC trampoline matching purego's SysV struct
// return rule (purego struct_amd64.go and purego/objc.Send): on x86_64 results
// larger than 16 bytes are returned through a hidden sret pointer via
// objc_msgSend_stret, while smaller structs and all arm64 structs use objc_msgSend.
func msgSendForStructResult(size uintptr) uintptr {
	if runtime.GOARCH == "amd64" && size > 16 {
		return msgSendStretAddr
	}
	return msgSendAddr
}

// EnsureLoaded initializes purego framework bindings without creating or
// touching NSApplication. Safe on any goroutine for CoreText-only callers.
func EnsureLoaded() { load() }

func load() {
	loadOnce.Do(func() {
		libFoundation = mustDlopen("/System/Library/Frameworks/Foundation.framework/Foundation")
		libAppKit = mustDlopen("/System/Library/Frameworks/AppKit.framework/AppKit")
		libCG = mustDlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics")
		libCT = mustDlopen("/System/Library/Frameworks/CoreText.framework/CoreText")
		libCF = mustDlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation")

		msgSendAddr = mustSym(purego.RTLD_DEFAULT, "objc_msgSend")
		if runtime.GOARCH == "amd64" {
			// objc_msgSend_stret exists on x86_64 ObjC only (arm64 uses objc_msgSend
			// with x8 indirect result registers).
			msgSendStretAddr = mustSym(purego.RTLD_DEFAULT, "objc_msgSend_stret")
		}
		poolPushFn = mustSym(purego.RTLD_DEFAULT, "objc_autoreleasePoolPush")
		poolPopFn = mustSym(purego.RTLD_DEFAULT, "objc_autoreleasePoolPop")
		mainNPFn = mustSym(purego.RTLD_DEFAULT, "pthread_main_np")
		cgSaveGStateAddr = mustSym(libCG, "CGContextSaveGState")
		cgRestoreGStateAddr = mustSym(libCG, "CGContextRestoreGState")
		cgStrokePathAddr = mustSym(libCG, "CGContextStrokePath")
		cgFillPathAddr = mustSym(libCG, "CGContextFillPath")
		cgClipAddr = mustSym(libCG, "CGContextClip")
		cgAddPathAddr = mustSym(libCG, "CGContextAddPath")
		cgEndTransparencyLayerAddr = mustSym(libCG, "CGContextEndTransparencyLayer")
		cgPathReleaseAddr = mustSym(libCG, "CGPathRelease")
		cfReleaseAddr = mustSym(libCF, "CFRelease")

		purego.RegisterFunc(&msgSendFloat, msgSendAddr)
		purego.RegisterFunc(&msgInitRect, msgSendAddr)
		purego.RegisterFunc(&msgSetRect, msgSendAddr)
		purego.RegisterFunc(&msgRect, msgSendForStructResult(unsafe.Sizeof(NSRect{})))
		purego.RegisterFunc(&msgInitWindow, msgSendAddr)
		purego.RegisterFunc(&msgInitTracking, msgSendAddr)
		purego.RegisterFunc(&msgSetSize, msgSendAddr)
		purego.RegisterFunc(&msgPoint, msgSendAddr)
		purego.RegisterFunc(&msgConvertPoint, msgSendAddr)
		purego.RegisterFunc(&msgPopUpMenu, msgSendAddr)
		purego.RegisterFunc(&msgConvertRectToView, msgSendForStructResult(unsafe.Sizeof(NSRect{})))
		purego.RegisterFunc(&msgConvertRectToScreen, msgSendForStructResult(unsafe.Sizeof(NSRect{})))
		purego.RegisterFunc(&msgSetColor, msgSendAddr)
		purego.RegisterFunc(&msgColor, msgSendAddr)
		purego.RegisterFunc(&msgFont, msgSendAddr)
		purego.RegisterFunc(&msgFontMono, msgSendAddr)
		purego.RegisterFunc(&msgSetTitle, msgSendAddr)
		purego.RegisterFunc(&msgSetObjectForKey, msgSendAddr)
		purego.RegisterFunc(&msgInitAttrString, msgSendAddr)
		purego.RegisterFunc(&msgInitWithBytes, msgSendAddr)
		purego.RegisterFunc(&msgUShort, msgSendAddr)
		purego.RegisterFunc(&msgUint, msgSendAddr)
		purego.RegisterFunc(&msgRetain, msgSendAddr)

		purego.RegisterLibFunc(&cgSetRGBFillColor, libCG, "CGContextSetRGBFillColor")
		purego.RegisterLibFunc(&cgSetRGBStrokeColor, libCG, "CGContextSetRGBStrokeColor")
		purego.RegisterLibFunc(&cgSetLineWidth, libCG, "CGContextSetLineWidth")
		purego.RegisterLibFunc(&cgSetLineCap, libCG, "CGContextSetLineCap")
		purego.RegisterLibFunc(&cgFillRect, libCG, "CGContextFillRect")
		purego.RegisterLibFunc(&cgClipToRect, libCG, "CGContextClipToRect")
		purego.RegisterLibFunc(&cgMoveToPoint, libCG, "CGContextMoveToPoint")
		purego.RegisterLibFunc(&cgAddLineToPoint, libCG, "CGContextAddLineToPoint")
		purego.RegisterLibFunc(&cgPathCreateRounded, libCG, "CGPathCreateWithRoundedRect")
		purego.RegisterLibFunc(&cgSetTextPosition, libCG, "CGContextSetTextPosition")

		purego.RegisterLibFunc(&ctLineCreate, libCT, "CTLineCreateWithAttributedString")
		purego.RegisterLibFunc(&ctLineBounds, libCT, "CTLineGetTypographicBounds")
		purego.RegisterLibFunc(&ctLineDraw, libCT, "CTLineDraw")

		nsFontAttrName = frameworkConst(libAppKit, "NSFontAttributeName")
		// Owned for the process lifetime: this attribute name is not a temporary.
		if nsFontAttrName == 0 {
			nsFontAttrName = nsString("NSFont")
		}
		loadPrimitiveCGFuncs()
	})
}

func frameworkConst(lib uintptr, name string) id {
	p, err := purego.Dlsym(lib, name)
	if err != nil {
		return 0
	}
	return **(**id)(unsafe.Pointer(&p))
}

func sel(name string) objc.SEL {
	selMu.RLock()
	s, ok := selCache[name]
	selMu.RUnlock()
	if ok {
		return s
	}
	s = objc.RegisterName(name)
	selMu.Lock()
	selCache[name] = s
	selMu.Unlock()
	return s
}

func class(name string) id {
	selMu.RLock()
	c, ok := clsCache[name]
	selMu.RUnlock()
	if ok {
		return c
	}
	c = id(objc.GetClass(name))
	if c == 0 {
		panic("kite: Objective-C class not found: " + name)
	}
	selMu.Lock()
	clsCache[name] = c
	selMu.Unlock()
	return c
}

func objcClass(class objc.Class) id { return id(class) }

func alloc(className string) id {
	return send(send(class(className), "alloc"), "init")
}

// send sends an Objective-C message whose arguments are integers or object
// pointers. Callers must convert object references with uintptr(...).
//
//go:uintptrescapes
func send(obj id, selector string, args ...uintptr) id {
	return sendSel(obj, sel(selector), args...)
}

//go:uintptrescapes
func sendSel(obj id, s objc.SEL, args ...uintptr) id {
	var a [12]uintptr
	a[0], a[1] = uintptr(obj), uintptr(s)
	n := copy(a[2:], args)
	r, _, _ := purego.SyscallN(msgSendAddr, a[:n+2]...)
	return id(r)
}

// releaseOnMainThread releases obj on the main run loop's next turn, which
// lets callers hand back an object AppKit is still using.
func releaseOnMainThread(obj id) {
	if obj != 0 {
		send(obj, "performSelectorOnMainThread:withObject:waitUntilDone:",
			uintptr(sel("release")), 0, 0)
	}
}

func sendBool(obj id, selector string, args ...uintptr) bool {
	return byte(send(obj, selector, args...)) != 0
}

func sendInt(obj id, selector string, args ...uintptr) int {
	return int(send(obj, selector, args...))
}

func retain(obj id) id {
	if obj == 0 {
		return 0
	}
	return msgRetain(obj, sel("retain"))
}

func release(obj id) {
	if obj != 0 {
		send(obj, "release")
	}
}

func withPool(fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool, _, _ := purego.SyscallN(poolPushFn)
	defer purego.SyscallN(poolPopFn, pool)
	fn()
}

func isMainThread() bool {
	r, _, _ := purego.SyscallN(mainNPFn)
	return int32(r) != 0
}

// nsString returns a string the caller owns and must release, the empty
// string included: +[NSString string] is autoreleased, and releasing it here
// would over-release it when the pool drains.
func nsString(s string) id {
	if s == "" {
		return send(send(class("NSString"), "alloc"), "init")
	}
	b := unsafe.StringData(s)
	str := msgInitWithBytes(send(class("NSString"), "alloc"), sel("initWithBytes:length:encoding:"),
		uintptr(unsafe.Pointer(b)), uintptr(len(s)), nsUTF8StringEncoding)
	runtime.KeepAlive(s)
	return str
}

func goString(str id) string {
	if str == 0 {
		return ""
	}
	p := send(str, "UTF8String")
	if p == 0 {
		return ""
	}
	n := sendInt(str, "lengthOfBytesUsingEncoding:", nsUTF8StringEncoding)
	if n <= 0 {
		return ""
	}
	return string(unsafe.Slice(*(**byte)(unsafe.Pointer(&p)), n))
}

func appearanceNameDark(name string) bool {
	return strings.Contains(name, "Dark")
}

func darkAppearance(obj id) bool {
	if obj == 0 {
		return false
	}
	appearance := send(obj, "effectiveAppearance")
	if appearance == 0 {
		return false
	}
	return appearanceNameDark(goString(send(appearance, "name")))
}

func nsColor(c ui.Color) id {
	return msgColor(class("NSColor"), sel("colorWithSRGBRed:green:blue:alpha:"), c.R, c.G, c.B, c.A)
}

func nsFont(size float64, weight float64) id {
	return msgFont(class("NSFont"), sel("systemFontOfSize:weight:"), size, weight)
}

func nsMonospacedFont(size float64, weight float64) id {
	return msgFontMono(class("NSFont"), sel("monospacedSystemFontOfSize:weight:"), size, weight)
}

func registerClass(name, super string, protocols []string, methods []objc.MethodDef) id {
	if c := objc.GetClass(name); c != 0 {
		return id(c)
	}
	var ps []*objc.Protocol
	for _, p := range protocols {
		if proto := objc.GetProtocol(p); proto != nil {
			ps = append(ps, proto)
		}
	}
	c, err := objc.RegisterClass(name, objc.GetClass(super), ps, nil, methods)
	if err != nil {
		panic(fmt.Sprintf("kite: cannot register class %s: %v", name, err))
	}
	return id(c)
}

func method(selector string, fn any) objc.MethodDef {
	return objc.MethodDef{Cmd: sel(selector), Fn: fn}
}
