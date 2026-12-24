package ui

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func pumpUntil(t *testing.T, tt *Tester, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		tt.Pump()
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	tt.Pump()
	if !cond() {
		t.Fatalf("pumpUntil timed out; texts=%v", tt.Texts())
	}
}

func TestAsyncInitialLoadingMemoChainAndSWR(t *testing.T) {
	id := NewSignal(1)
	gate1 := make(chan struct{})
	gate2 := make(chan struct{})
	var calls atomic.Int32
	fetch := func(ctx context.Context, k int) (string, error) {
		n := calls.Add(1)
		if n == 1 {
			<-gate1
		} else {
			<-gate2
		}
		return "u" + string(rune('0'+k)) + "-" + string(rune('0'+n)), nil
	}

	var a *Async[string]
	tt := NewTester(func() {
		Column().Children(func() {
			a = NewAsync(id.Get, fetch)
			m1 := NewMemo(func() string { return a.Get() })
			m2 := NewMemo(func() string { return m1.Get() + "!" })
			Text(m2.Get).Key("memoText") // must not render "!" from zero-value m1 during pending
			Loading(func() { Text("loading").Key("fb") }, func() {
				Text(a.Get).Key("body")
			})
		})
	}, 320, 120)
	defer tt.Engine().Close()

	// Initial load: fallback shown, memo chain never wrote "!" zero-derived text.
	if !a.IsPending() {
		t.Fatal("Async should be pending before fetch completes")
	}
	if !tt.HasText("loading") || tt.FindKey("body") != nil {
		t.Fatalf("Loading did not show fallback on initial load: texts=%v", tt.Texts())
	}
	if tt.HasText("!") {
		t.Fatalf("Memo propagated zero value to Text during pending: %v", tt.Texts())
	}

	close(gate1)
	pumpUntil(t, tt, func() bool { return a.Peek() == "u1-1" })
	tt.Scene()
	if tt.HasText("loading") || !tt.HasText("u1-1") || !tt.HasText("u1-1!") {
		t.Fatalf("after initial resolve texts=%v", tt.Texts())
	}

	// SWR revalidate via Refresh: keeps old value and body while IsPending is true.
	a.Refresh()
	if !a.IsPending() {
		t.Fatal("Refresh did not set pending synchronously on UI thread")
	}
	if a.Get() != "u1-1" || a.Peek() != "u1-1" {
		t.Fatalf("SWR Get during revalidate = %q, want old committed value u1-1", a.Peek())
	}
	tt.Scene()
	if tt.HasText("loading") || !tt.HasText("u1-1") {
		t.Fatalf("SWR Loading replaced body with fallback during revalidate: %v", tt.Texts())
	}
	close(gate2)
	pumpUntil(t, tt, func() bool { return a.Peek() == "u1-2" })
	tt.Scene()
	if !tt.HasText("u1-2") {
		t.Fatalf("SWR updated value not rendered: %v", tt.Texts())
	}
}

func TestAsyncKeyChangeCancelsOldAndDropsLateResults(t *testing.T) {
	id := NewSignal(1)
	gates := map[int]chan struct{}{1: make(chan struct{}), 2: make(chan struct{}), 3: make(chan struct{})}
	ctxs := make(chan context.Context, 8)
	fetch := func(ctx context.Context, k int) (string, error) {
		ctxs <- ctx
		<-gates[k] // deliberately ignores ctx cancellation to simulate late arrival
		return "result-" + string(rune('0'+k)), nil
	}
	var a *Async[string]
	tt := NewTester(func() {
		a = NewAsync(id.Get, fetch)
		Text(a.Get)
	}, 240, 100)
	defer tt.Engine().Close()

	ctx1 := <-ctxs
	id.Set(2)
	ctx2 := <-ctxs
	id.Set(3)
	ctx3 := <-ctxs

	for i, c := range []context.Context{ctx1, ctx2} {
		select {
		case <-c.Done():
		case <-time.After(time.Second):
			t.Fatalf("ctx %d was not cancelled on key change", i+1)
		}
	}
	if ctx3.Err() != nil {
		t.Fatal("latest request ctx cancelled unexpectedly")
	}

	// Complete key 3 first, then late key 1 and 2.
	close(gates[3])
	pumpUntil(t, tt, func() bool { return a.Peek() == "result-3" })
	close(gates[1])
	close(gates[2])
	// Give late results plenty of opportunity to be delivered; they must be discarded.
	deadline := time.Now().Add(80 * time.Millisecond)
	for time.Now().Before(deadline) {
		tt.Pump()
		time.Sleep(2 * time.Millisecond)
	}
	tt.Scene()
	if a.Peek() != "result-3" || !tt.HasText("result-3") {
		t.Fatalf("late stale Async result overwrote latest: peek=%q texts=%v", a.Peek(), tt.Texts())
	}
}

func TestAsyncDisposeOnBranchSwitchCancelsInFlight(t *testing.T) {
	show := NewSignal(true)
	cancelled := make(chan struct{}, 2)
	baseSubs := len(show.dep.subs)
	_ = baseSubs
	keySig := NewSignal(5)
	var a *Async[string]
	tt := NewTester(func() {
		Column().Children(func() {
			Show(show, func() {
				a = NewAsync(keySig.Get, func(ctx context.Context, k int) (string, error) {
					<-ctx.Done()
					cancelled <- struct{}{}
					return "", ctx.Err()
				})
				Text("mounted")
			})
		})
	}, 200, 100)
	defer tt.Engine().Close()
	_ = a

	show.Set(false)
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("branch dispose did not cancel in-flight Async context")
	}
	// Disposing branch unsubscribes Async source effect from keySig.
	if len(keySig.dep.subs) != 0 {
		t.Fatalf("Async source effect leaked subscription after Show removed branch: subs=%d", len(keySig.dep.subs))
	}
}

func TestAsyncCloseDropsLateResult(t *testing.T) {
	gate := make(chan struct{})
	var a *Async[string]
	eng := NewEngine(func() {
		a = NewAsync(func() int { return 1 }, func(ctx context.Context, k int) (string, error) {
			<-gate
			return "late", nil
		})
	}, 200, 100)
	eng.Scene(200, 100, 1)
	eng.Close()
	close(gate)
	time.Sleep(20 * time.Millisecond)
	eng.DrainPosted()
	DrainPosted()
	if a.Peek() != "" {
		t.Fatalf("Async committed result after Engine.Close: %q", a.Peek())
	}
}

func TestErroredFetchResetRetryFlow(t *testing.T) {
	fail := &atomic.Bool{}
	fail.Store(true)
	id := NewSignal(1)
	fetch := func(ctx context.Context, k int) (string, error) {
		if fail.Load() {
			return "", errors.New("network down")
		}
		return "loaded-ok", nil
	}
	tt := NewTester(func() {
		Column().Children(func() {
			a := NewAsync(id.Get, fetch)
			Errored(func(err error, reset func()) {
				Text("err:" + err.Error()).Key("errText")
				Button("Retry").OnClick(reset).Key("retry")
			}, func() {
				Text(a.Get).Key("bodyText")
			})
		})
	}, 320, 140)
	defer tt.Engine().Close()

	pumpUntil(t, tt, func() bool { return tt.HasText("err:network down") })
	if tt.FindKey("bodyText") != nil {
		t.Fatalf("Errored body still visible in error state: %v", tt.Texts())
	}
	fail.Store(false)
	if !tt.ClickKey("retry") {
		t.Fatal("could not click Retry button inside Errored fallback")
	}
	pumpUntil(t, tt, func() bool { return tt.HasText("loaded-ok") })
	tt.Scene()
	if tt.HasText("err:network down") || !tt.HasText("loaded-ok") {
		t.Fatalf("after Errored reset texts=%v", tt.Texts())
	}
}

func TestErroredCatchesRuntimeUserPanicAndReset(t *testing.T) {
	bad := NewSignal(false)
	tt := NewTester(func() {
		Column().Children(func() {
			Errored(func(err error, reset func()) {
				Text("caught:" + err.Error()).Key("err")
				Button("Fix").OnClick(func() { bad.Set(false); reset() }).Key("fix")
			}, func() {
				Text(func() string {
					if bad.Get() {
						panic("late user panic")
					}
					return "all-ok"
				}).Key("ok")
			})
		})
	}, 360, 140)
	defer tt.Engine().Close()
	if !tt.HasText("all-ok") {
		t.Fatalf("initial body not shown: %v", tt.Texts())
	}
	// User panic in a mounted binding is routed to Errored, NOT panicking Set caller and NOT treated as loading.
	bad.Set(true)
	tt.Scene()
	if !tt.HasText("caught:late user panic") {
		t.Fatalf("Errored did not render runtime panic fallback: %v", tt.Texts())
	}
	if !tt.ClickKey("fix") {
		t.Fatal("click Fix failed")
	}
	tt.Scene()
	if !tt.HasText("all-ok") || tt.HasText("caught:late user panic") {
		t.Fatalf("after Errored reset user panic recovery: %v", tt.Texts())
	}
}

func TestUserPanicWithoutErroredPropagatesAndNotLoading(t *testing.T) {
	bad := NewSignal(false)
	m := NewMemo(func() string {
		if bad.Get() {
			panic("ordinary memo panic")
		}
		return "ok"
	})
	_ = m.Peek()
	mustPanic(t, func() { bad.Set(true); _ = m.Peek() })
	bad.Set(false)
	_ = m.Peek()

	// Loading never catches ordinary panic.
	mustPanic(t, func() {
		_ = NewTester(func() {
			Loading(func() { Text("fb") }, func() { panic("plain panic in Loading body") })
		}, 200, 100)
	})
}

func TestShowConditionHoldsDuringAsyncPending(t *testing.T) {
	id := NewSignal(1)
	gate := make(chan struct{})
	var a *Async[string]
	tt := NewTester(func() {
		Column().Children(func() {
			a = NewAsync(id.Get, func(ctx context.Context, k int) (string, error) {
				<-gate
				return "ready", nil
			})
			Show(func() bool { return a.Get() == "ready" }, func() {
				Text("branch-shown").Key("b")
			})
		})
	}, 200, 100)
	defer tt.Engine().Close()
	if tt.FindKey("b") != nil {
		t.Fatal("Show rendered branch while condition suspended on Async pending")
	}
	close(gate)
	pumpUntil(t, tt, func() bool { return tt.FindKey("b") != nil })
}

func TestConcurrentContextPost100Goroutines(t *testing.T) {
	var ctx *Context
	eng := NewEngine(func() { ctx = CurrentContext() }, 200, 100)
	defer eng.Close()
	eng.Scene(200, 100, 1)
	if ctx == nil {
		t.Fatal("nil Context in view")
	}
	var count int // mutated only inside queued UI callbacks on single draining goroutine
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx.Post(func() { count++ })
		}()
	}
	wg.Wait()
	if count != 0 {
		t.Fatalf("Context.Post executed %d callbacks inline or before drain", count)
	}
	eng.DrainPosted()
	if count != 100 {
		t.Fatalf("executed count = %d, want 100", count)
	}
}
