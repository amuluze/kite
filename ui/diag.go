package ui

import (
	"runtime"
	"strconv"
	"strings"
)

// testerDiagnostics records reactive-model diagnostics for NewTester engines
// only (nil on production NewEngine engines). Report-only: recording never
// changes scheduling, signal values or panic behavior.
type testerDiagnostics struct {
	untracked    []string
	ownedWrites  []string
	staticEffect []string
	allowWrite   int
}

type remakeRecord struct {
	kind    string
	initial bool
	nodes   int
}

// derivedEffect runs an internal derived-state bridge Effect whose own signal
// writes and Peek snapshots are intentional plumbing rather than user code.
func derivedEffect(fn func()) *Effect {
	return NewEffect(func() {
		done := derivedWriteScope()
		defer done()
		fn()
	})
}

// derivedWriteScope marks an intentional derived-state bridge Effect body so
// its internal signal writes and Peek snapshots are not reported as user
// OwnedWrites/Untracked mistakes. Returns an idempotent end function.
func derivedWriteScope() func() {
	e := curEngine
	if e == nil || e.diag == nil {
		return func() {}
	}
	e.diag.allowWrite++
	done := false
	return func() {
		if !done {
			done = true
			e.diag.allowWrite--
		}
	}
}

func diagCallerSite() string {
	pcs := make([]uintptr, 24)
	n := runtime.Callers(3, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	for {
		f, more := frames.Next()
		isInternalUI := strings.HasSuffix(f.File, ".go") && !strings.HasSuffix(f.File, "_test.go") &&
			(strings.HasSuffix(f.File, "/ui/reactive.go") || strings.HasSuffix(f.File, "/ui/diag.go"))
		if !isInternalUI && f.File != "" && !strings.HasPrefix(f.Function, "runtime.") {
			return f.File + ":" + strconv.Itoa(f.Line)
		}
		if !more {
			return "unknown"
		}
	}
}

func noteUntrackedPeek() {
	if current == nil {
		return
	}
	e := curEngine
	if e == nil || e.diag == nil || e.diag.allowWrite > 0 {
		return
	}
	e.diag.untracked = append(e.diag.untracked, "untracked Peek inside computation at "+diagCallerSite())
}

func noteSignalSet() {
	if current == nil && curBuilder == nil {
		return
	}
	e := curEngine
	if e == nil || e.diag == nil || e.diag.allowWrite > 0 {
		return
	}
	kind := "computation/effect"
	if current == nil {
		kind = "view build"
	}
	e.diag.ownedWrites = append(e.diag.ownedWrites, "Signal.Set in "+kind+" at "+diagCallerSite())
}

func noteStaticEffect(c *computation, completed bool) {
	if c == nil || !completed || c.asyncSuspended || len(c.seen) != 0 {
		return
	}
	e := c.lifeOwner.engine
	if e == nil || e.diag == nil {
		return
	}
	e.diag.staticEffect = append(e.diag.staticEffect, "NewEffect with zero reactive dependencies at "+diagCallerSite())
}
