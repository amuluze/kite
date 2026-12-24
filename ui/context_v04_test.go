package ui

import (
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestEnginePostIsolatedPerEngineAndClose(t *testing.T) {
	e1 := NewEngine(func() {}, 200, 120)
	e2 := NewEngine(func() {}, 200, 120)
	defer e1.Close()
	defer e2.Close()

	wake1, wake2 := 0, 0
	e1.SetInvalidator(func() { wake1++ })
	e2.SetInvalidator(func() { wake2++ })

	var c1, c2 atomic.Int32
	for i := 0; i < 50; i++ {
		if !e1.Post(func() { c1.Add(1) }) {
			t.Fatal("e1.Post before close returned false")
		}
	}
	if c2.Load() != 0 || wake2 != 0 {
		t.Fatalf("e1.Post woke e2 (wake2=%d)", wake2)
	}
	for i := 0; i < 70; i++ {
		if !e2.Post(func() { c2.Add(1) }) {
			t.Fatal("e2.Post before close returned false")
		}
	}
	if wake1 != 50 || wake2 != 70 {
		t.Fatalf("wake counts = (%d, %d), want (50, 70)", wake1, wake2)
	}

	// e1 drains only its own private queue; e2's 70 items stay queued.
	e1.DrainPosted()
	if c1.Load() != 50 || c2.Load() != 0 {
		t.Fatalf("after e1.DrainPosted: c1=%d c2=%d, want 50,0", c1.Load(), c2.Load())
	}
	e1.Scene(200, 120, 1)
	if c2.Load() != 0 {
		t.Fatalf("e1.Scene executed %d e2 tasks", c2.Load())
	}
	DrainPosted() // global compat drain also leaves e2 private tasks alone
	if c2.Load() != 0 {
		t.Fatalf("global DrainPosted ran %d e2 private tasks", c2.Load())
	}
	e2.DrainPosted()
	if c2.Load() != 70 {
		t.Fatalf("after e2.DrainPosted c2=%d, want 70", c2.Load())
	}

	// Close discards queued work and rejects future Post.
	e1.Post(func() { t.Error("queued task ran after Close") })
	e1.Close()
	e1.DrainPosted()
	if e1.Post(func() {}) {
		t.Fatal("e1.Post after Close returned false")
	}
	if !e2.Post(func() {}) {
		t.Fatal("e2.Post affected by e1.Close")
	}
}

func TestGlobalPostCompatibilityAndEngineDrain(t *testing.T) {
	e1 := NewEngine(func() {}, 200, 120)
	defer e1.Close()
	ran := false
	Post(func() { ran = true })
	e1.DrainPosted()
	if !ran {
		t.Fatal("global Post was not executed by Engine.DrainPosted")
	}
}

func TestCurrentContextAvailabilityAndCleanup(t *testing.T) {
	if CurrentContext() != nil {
		t.Fatal("CurrentContext outside view/effect/event should be nil")
	}
	var viewCtx, effCtx *Context
	cleanups := 0
	sig := NewSignal(0)
	eng := NewEngine(func() {
		viewCtx = CurrentContext()
		NewEffect(func() {
			_ = sig.Get()
			effCtx = CurrentContext()
			CurrentContext().Cleanup(func() { cleanups++ })
		})
	}, 200, 120)
	defer eng.Close()
	eng.Scene(200, 120, 1)
	if viewCtx == nil || viewCtx.Engine() != eng {
		t.Fatalf("viewCtx = %#v, want engine eng", viewCtx)
	}
	if effCtx == nil || effCtx.Engine() != eng {
		t.Fatalf("effCtx = %#v, want engine eng", effCtx)
	}
	sig.Set(1) // effect rerun disposes run scope -> cleanup runs once
	if cleanups != 1 {
		t.Fatalf("Context.Cleanup cleanups = %d, want 1 after effect rerun", cleanups)
	}
	if CurrentContext() != nil {
		t.Fatal("CurrentContext leaked after build/effect")
	}

	posted := false
	if !viewCtx.Post(func() { posted = true }) {
		t.Fatal("viewCtx.Post returned false")
	}
	if posted {
		t.Fatal("Context.Post ran inline")
	}
	eng.DrainPosted()
	if !posted {
		t.Fatal("Context.Post task did not run on owning engine")
	}
	eng.Close()
	if viewCtx.Post(func() {}) {
		t.Fatal("Context.Post after Engine.Close must return false")
	}
}

func TestCurrentContextInsideOnClick(t *testing.T) {
	var clickCtx *Context
	tt := NewTester(func() {
		Column().Children(func() {
			Button("Press").Key("press").OnClick(func() { clickCtx = CurrentContext() })
		})
	}, 240, 120)
	defer tt.Engine().Close()
	n := tt.FindKey("press")
	b := n.Bounds()
	tt.Click(b.X+b.W/2, b.Y+b.H/2)
	if clickCtx == nil || clickCtx.Engine() != tt.Engine() {
		t.Fatalf("OnClick CurrentContext = %#v, want owning engine", clickCtx)
	}
	if CurrentContext() != nil {
		t.Fatal("CurrentContext leaked after OnClick")
	}
}

func TestCrossGoroutineViewBuildPanics(t *testing.T) {
	cond := NewSignal(false)
	eng := NewEngine(func() {
		Show(cond, func() { Text("on") }, func() { Text("off") })
	}, 200, 100)
	eng.Build()

	errCh := make(chan any, 2)
	go func() {
		defer func() { errCh <- recover() }()
		cond.Set(true) // Show rebuild on non-build goroutine
	}()
	select {
	case r := <-errCh:
		s, ok := r.(string)
		if !ok || !strings.Contains(s, "cross-goroutine view construction") {
			t.Fatalf("cross-goroutine Show panic = %v, want cross-goroutine message", r)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cross-goroutine Show check deadlocked")
	}
	cond.Set(true)
	eng.Scene(200, 100, 1) // test goroutine still works

	eng2 := NewEngine(func() {}, 200, 100)
	eng2.Scene(200, 100, 1)
	go func() {
		defer func() { errCh <- recover() }()
		eng2.Root().Children(func() { Text("bad") })
	}()
	select {
	case r := <-errCh:
		s, ok := r.(string)
		if !ok || !strings.Contains(s, "cross-goroutine view construction") {
			t.Fatalf("cross-goroutine Children panic = %v", r)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cross-goroutine Children check deadlocked")
	}
	eng2.Close()
	eng.Close()
}

func TestConcurrentEnginePostRace(t *testing.T) {
	eng := NewEngine(func() {}, 200, 100)
	defer eng.Close()
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				eng.Post(func() {})
			}
		}()
	}
	wg.Wait()
	eng.DrainPosted()
}
