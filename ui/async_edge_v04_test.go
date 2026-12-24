package ui

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAsyncKeyChangeDoesNotShowPreviousKeyData(t *testing.T) {
	id := NewSignal(1)
	gate2 := make(chan struct{})
	fetch := func(ctx context.Context, k int) (string, error) {
		if k == 1 {
			return "data-for-1", nil
		}
		<-gate2
		return "data-for-2", nil
	}
	var a *Async[string]
	tt := NewTester(func() {
		Column().Children(func() {
			a = NewAsync(id.Get, fetch)
			Loading(func() { Text("loading-new").Key("loading") }, func() {
				Text(a.Get).Key("body")
			})
		})
	}, 300, 100)
	defer tt.Engine().Close()

	pumpUntil(t, tt, func() bool { return a.Peek() == "data-for-1" })
	tt.Scene()
	if !tt.HasText("data-for-1") {
		t.Fatalf("initial value not shown: %v", tt.Texts())
	}

	id.Set(2)
	tt.Scene()
	if a.Peek() != "" || !a.IsPending() {
		t.Fatalf("key change kept previous key value: peek=%q pending=%v", a.Peek(), a.IsPending())
	}
	if tt.HasText("data-for-1") || !tt.HasText("loading-new") {
		t.Fatalf("key change showed stale key data instead of loading: %v", tt.Texts())
	}
	close(gate2)
	pumpUntil(t, tt, func() bool { return a.Peek() == "data-for-2" })
	tt.Scene()
	if !tt.HasText("data-for-2") || tt.HasText("loading-new") {
		t.Fatalf("key 2 result not rendered: %v", tt.Texts())
	}
}

func TestErroredWithAsyncInsideBodyResetRetries(t *testing.T) {
	var fail atomic.Bool
	fail.Store(true)
	tt := NewTester(func() {
		Column().Children(func() {
			Errored(func(err error, reset func()) {
				Text("E:" + err.Error())
				Button("Retry").OnClick(reset).Key("retryBtn")
			}, func() {
				a := NewAsync(func() int { return 7 }, func(ctx context.Context, k int) (string, error) {
					if fail.Load() {
						return "", errors.New("inner fail")
					}
					return "inner ok", nil
				})
				Text(a.Get)
			})
		})
	}, 320, 140)
	defer tt.Engine().Close()
	pumpUntil(t, tt, func() bool { return tt.HasText("E:inner fail") })

	// Retry while fetch still failing -> fallback must stay and show updated error.
	tt.ClickKey("retryBtn")
	pumpUntil(t, tt, func() bool { return tt.HasText("E:inner fail") })

	fail.Store(false)
	tt.ClickKey("retryBtn")
	pumpUntil(t, tt, func() bool { return tt.HasText("inner ok") })
	tt.Scene()
	if !tt.HasText("inner ok") || tt.HasText("E:inner fail") {
		t.Fatalf("inner Async Errored reset failed: %v", tt.Texts())
	}
}

func TestErroredCatchesDynamicRebuildPanic(t *testing.T) {
	keySig := NewSignal("a")
	tt := NewTester(func() {
		Column().Children(func() {
			Errored(func(err error, reset func()) {
				Text("caught-dyn:" + err.Error())
				Button("Reset").OnClick(reset).Key("dynReset")
			}, func() {
				DynamicOn(keySig.Get, func(k string) {
					if k == "bad" {
						panic("dyn bad key")
					}
					Text("K:" + k)
				})
			})
		})
	}, 320, 140)
	defer tt.Engine().Close()
	if !tt.HasText("K:a") {
		t.Fatalf("initial Dynamic not shown: %v", tt.Texts())
	}
	keySig.Set("bad") // Dynamic rollback re-panics -> routed to outer Errored
	tt.Scene()
	if !tt.HasText("caught-dyn:dyn bad key") {
		t.Fatalf("outer Errored did not catch Dynamic rebuild panic: %v", tt.Texts())
	}
	keySig.Set("c")
	tt.ClickKey("dynReset")
	tt.Scene()
	if !tt.HasText("K:c") {
		t.Fatalf("after Dynamic Errored reset body not restored: %v", tt.Texts())
	}
}

func TestLoadingBodyHiddenBranchDisposedWithParentScope(t *testing.T) {
	show := NewSignal(true)
	src := NewSignal("v")
	baseSubs := len(src.dep.subs)
	tt := NewTester(func() {
		Column().Children(func() {
			Show(show, func() {
				Loading(func() { Text("fb") }, func() {
					Text(src.Get)
					Text(src.Get)
				})
			})
		})
	}, 260, 100)
	defer tt.Engine().Close()
	if len(src.dep.subs) <= baseSubs {
		t.Fatalf("Loading body did not subscribe to src: %d", len(src.dep.subs))
	}
	show.Set(false)
	if len(src.dep.subs) != baseSubs {
		t.Fatalf("hidden body bindings leaked subscriptions after Show removed Loading: got %d want %d", len(src.dep.subs), baseSubs)
	}
}

func TestZeroValueStoreUsable(t *testing.T) {
	var s Store[int]
	if s.Peek() != 0 {
		t.Fatal("zero Store initial Peek != 0")
	}
	runs := 0
	e := NewEffect(func() { runs++; _ = s.Get() })
	defer e.Stop()
	s.Set(3)
	s.Update(func(v *int) { *v = 4 })
	if runs != 3 || s.Peek() != 4 {
		t.Fatalf("zero Store writes failed: runs=%d peek=%d", runs, s.Peek())
	}
}

func TestAsyncConcurrentContextPostAndKeyChurnRace(t *testing.T) {
	id := NewSignal(0)
	var ctx *Context
	eng := NewEngine(func() {
		ctx = CurrentContext()
		_ = NewAsync(id.Get, func(c context.Context, k int) (int, error) {
			time.Sleep(time.Millisecond)
			return k, nil
		})
	}, 200, 100)
	defer eng.Close()
	eng.Scene(200, 100, 1)

	var wg sync.WaitGroup
	// 100 concurrent Context.Post producers while main thread churns keys.
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				ctx.Post(func() {})
			}
		}()
	}
	for k := 0; k < 40; k++ {
		id.Set(k)
		eng.DrainPosted()
	}
	wg.Wait()
	eng.DrainPosted()
}

func TestAsyncRefreshFromBackgroundGoroutineAutoPosts(t *testing.T) {
	var calls atomic.Int32
	allow := make(chan struct{})
	fetch := func(ctx context.Context, k int) (string, error) {
		n := calls.Add(1)
		if n > 1 {
			<-allow
		}
		return "v" + string(rune('0'+n)), nil
	}
	var a *Async[string]
	tt := NewTester(func() {
		a = NewAsync(func() int { return 1 }, fetch)
		Text(a.Get)
	}, 200, 100)
	defer tt.Engine().Close()
	pumpUntil(t, tt, func() bool { return a.Peek() == "v1" })

	// Call Refresh directly from a background goroutine: auto-posts to engine.
	done := make(chan struct{})
	go func() {
		a.Refresh()
		close(done)
	}()
	<-done
	// Refresh should have queued onto engine (not run on background goroutine);
	// drain synchronously on test (build) goroutine to start second fetch.
	tt.Engine().DrainPosted()
	if !a.IsPending() || a.Peek() != "v1" {
		t.Fatalf("background Refresh not applied via engine queue: pending=%v peek=%q", a.IsPending(), a.Peek())
	}
	close(allow)
	pumpUntil(t, tt, func() bool { return a.Peek() == "v2" })
}

func TestErroredRetryAgainWhilePendingCancelsStaleFetch(t *testing.T) {
	var calls atomic.Int32
	started2 := make(chan struct{})
	gate2 := make(chan struct{})

	tt := NewTester(func() {
		Column().Children(func() {
			Errored(func(err error, reset func()) {
				Text("E:" + err.Error())
				Button("Retry").OnClick(reset).Key("retryBtn")
			}, func() {
				a := NewAsync(func() int { return 1 }, func(ctx context.Context, k int) (string, error) {
					n := calls.Add(1)
					switch n {
					case 1:
						return "", errors.New("first fail")
					case 2:
						// Old slow attempt: deliberately ignore ctx cancellation and
						// return stale content when the test releases gate2.
						close(started2)
						<-gate2
						return "stale-two", nil
					default:
						return "fresh-three", nil
					}
				})
				Text(a.Get)
			})
		})
	}, 320, 140)
	defer tt.Engine().Close()
	pumpUntil(t, tt, func() bool { return tt.HasText("E:first fail") })

	// Retry 1: starts slow attempt #2 which ignores cancellation.
	if !tt.ClickKey("retryBtn") {
		t.Fatal("first Retry click did not hit button")
	}
	select {
	case <-started2:
	case <-time.After(2 * time.Second):
		t.Fatal("fetch attempt 2 did not start")
	}
	tt.Pump()

	// Retry 2 while retry 1 is still in flight (b.failedAsync already consumed
	// by retry 1, b.retrySources holds the live source). Must trigger a new
	// refresh (attempt 3) instead of clearing b.retrySources and dropping retry.
	tt.Pump()
	if !tt.ClickKey("retryBtn") {
		t.Fatal("second Retry click during pending retry did not hit button")
	}
	close(gate2) // release stale attempt #2; its result must be discarded by generation

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && !tt.HasText("fresh-three") {
		tt.Pump()
		time.Sleep(time.Millisecond)
	}
	tt.Pump()
	if !tt.HasText("fresh-three") || tt.HasText("stale-two") || tt.HasText("E:first fail") {
		t.Fatalf("double reset while pending did not settle on fresh attempt: texts=%v calls=%d", tt.Texts(), calls.Load())
	}
	if calls.Load() != 3 {
		t.Fatalf("expected exactly 3 fetch attempts (initial, retry1, retry2), got %d", calls.Load())
	}
}

func TestLoadingOuterErroredInnerEndToEnd(t *testing.T) {
	fail := &atomic.Bool{}
	fail.Store(true)
	tt := NewTester(func() {
		Column().Children(func() {
			a := NewAsync(func() int { return 1 }, func(ctx context.Context, k int) (string, error) {
				if fail.Load() {
					return "", errors.New("first failed")
				}
				return "final content", nil
			})
			Loading(func() { Text("outer-loading") }, func() {
				Errored(func(err error, reset func()) {
					Text("inner-error:" + err.Error())
					Button("Retry").OnClick(reset).Key("retry")
				}, func() {
					Text(a.Get)
				})
			})
		})
	}, 340, 140)
	defer tt.Engine().Close()

	pumpUntil(t, tt, func() bool { return tt.HasText("inner-error:first failed") })
	if tt.HasText("outer-loading") {
		t.Fatalf("outer Loading still shown after inner Errored took over: %v", tt.Texts())
	}
	fail.Store(false)
	if !tt.ClickKey("retry") {
		t.Fatal("click Retry in inner Errored failed")
	}
	pumpUntil(t, tt, func() bool { return tt.HasText("final content") })
	if tt.HasText("outer-loading") || tt.HasText("inner-error:first failed") {
		t.Fatalf("nested Loading/Errored did not settle on final body: %v", tt.Texts())
	}
}

func TestAsyncErrAndIsPendingReactiveReads(t *testing.T) {
	allow := &atomic.Bool{}
	a := NewAsync(func() int { return 1 }, func(ctx context.Context, k int) (string, error) {
		if !allow.Load() {
			return "", errors.New("boom-err")
		}
		return "done", nil
	})
	errRuns, pendRuns := 0, 0
	var lastErr error
	var pend bool
	e1 := NewEffect(func() { errRuns++; lastErr = a.Err() })
	defer e1.Stop()
	e2 := NewEffect(func() { pendRuns++; pend = a.IsPending() })
	defer e2.Stop()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && a.Err() == nil {
		DrainPosted()
		time.Sleep(time.Millisecond)
	}
	if a.Err() == nil || a.Err().Error() != "boom-err" || pend || lastErr == nil || errRuns < 2 || pendRuns < 2 {
		t.Fatalf("after failure: err=%v pend=%v lastErr=%v errRuns=%d pendRuns=%d", a.Err(), pend, lastErr, errRuns, pendRuns)
	}
	allow.Store(true)
	a.Refresh()
	if !a.IsPending() {
		t.Fatal("Refresh did not set IsPending")
	}
	for time.Now().Before(deadline.Add(2*time.Second)) && a.Peek() != "done" {
		DrainPosted()
		time.Sleep(time.Millisecond)
	}
	if a.Peek() != "done" || a.Err() != nil || a.IsPending() {
		t.Fatalf("after refresh success: peek=%q err=%v pending=%v", a.Peek(), a.Err(), a.IsPending())
	}
}
