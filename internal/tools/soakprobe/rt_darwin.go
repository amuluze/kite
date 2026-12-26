//go:build darwin && !ios

package main

import (
	"runtime"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func runtimeLock() { runtime.LockOSThread() }

func pidSelf() int {
	sym, _ := purego.Dlsym(purego.RTLD_DEFAULT, "getpid")
	var f func() int32
	purego.RegisterFunc(&f, sym)
	return int(f())
}

func runLoopSlice(sec float64) {
	ptr, _ := purego.Dlsym(purego.RTLD_DEFAULT, "objc_msgSend")
	var msgI func(uintptr, uintptr, uintptr) uintptr
	purego.RegisterFunc(&msgI, ptr)
	var msgF func(uintptr, uintptr, float64) uintptr
	purego.RegisterFunc(&msgF, ptr)
	rl := msgI(uintptr(objc.GetClass("NSRunLoop")), uintptr(objc.RegisterName("currentRunLoop")), 0)
	d := msgF(uintptr(objc.GetClass("NSDate")), uintptr(objc.RegisterName("dateWithTimeIntervalSinceNow:")), sec)
	msgI(rl, uintptr(objc.RegisterName("runUntilDate:")), d)
}
