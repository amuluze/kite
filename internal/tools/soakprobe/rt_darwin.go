//go:build darwin && !ios

package main

import (
	"runtime"
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// lockMainThread locks the calling goroutine to the initial OS main thread
// (pthread_main_np != 0). Go's scheduler can start runtime.main on a non-main M
// when fakecgo threads are created early, so retry unlock/yield/lock until on
// the main pthread before macos.NewApp's guard runs.
func lockMainThread() {
	sym, _ := purego.Dlsym(purego.RTLD_DEFAULT, "pthread_main_np")
	var mainNP func() int32
	purego.RegisterFunc(&mainNP, sym)
	runtime.LockOSThread()
	for mainNP() == 0 {
		runtime.UnlockOSThread()
		time.Sleep(time.Millisecond)
		runtime.LockOSThread()
	}
}

var (
	rlMsgOnce sync.Once
	rlMsgI    func(uintptr, uintptr, uintptr) uintptr
	rlMsgF    func(uintptr, uintptr, float64) uintptr
)

func runLoopSlice(sec float64) {
	rlMsgOnce.Do(func() {
		ptr, _ := purego.Dlsym(purego.RTLD_DEFAULT, "objc_msgSend")
		purego.RegisterFunc(&rlMsgI, ptr)
		purego.RegisterFunc(&rlMsgF, ptr)
	})
	rl := rlMsgI(uintptr(objc.GetClass("NSRunLoop")), uintptr(objc.RegisterName("currentRunLoop")), 0)
	d := rlMsgF(uintptr(objc.GetClass("NSDate")), uintptr(objc.RegisterName("dateWithTimeIntervalSinceNow:")), sec)
	rlMsgI(rl, uintptr(objc.RegisterName("runUntilDate:")), d)
}

func pidSelf() int {
	sym, _ := purego.Dlsym(purego.RTLD_DEFAULT, "getpid")
	var f func() int32
	purego.RegisterFunc(&f, sym)
	return int(f())
}
