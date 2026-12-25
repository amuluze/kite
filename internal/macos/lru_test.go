package macos

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestLRUCacheEvictsOnlyLeastRecentlyUsed(t *testing.T) {
	c := newLRUCache[string](4)
	released := map[uintptr]int{}
	var releaseMu sync.Mutex
	onEvict := func(v uintptr) {
		releaseMu.Lock()
		released[v]++
		releaseMu.Unlock()
	}
	nextVal := uintptr(100)
	buildFor := func(k string) func() uintptr {
		return func() uintptr { nextVal++; return nextVal }
	}

	v1 := c.getOrAdd("a", buildFor("a"), onEvict)
	v2 := c.getOrAdd("b", buildFor("b"), onEvict)
	v3 := c.getOrAdd("c", buildFor("c"), onEvict)
	v4 := c.getOrAdd("d", buildFor("d"), onEvict)
	// MRU -> LRU: d, c, b, a. Touch "a" so LRU becomes "b".
	if got, ok := c.get("a"); !ok || got != v1 {
		t.Fatalf("expected cache hit on a, got %d ok=%v", got, ok)
	}
	_ = v2

	// Adding "e" evicts only "b"; a, c, d survive with identical handles.
	v5 := c.getOrAdd("e", buildFor("e"), onEvict)
	if c.len() != 4 {
		t.Fatalf("cache size = %d, want bounded 4", c.len())
	}
	if _, ok := c.get("b"); ok {
		t.Fatal("least-recently-used key b was not evicted")
	}
	if released[v2] != 1 {
		t.Fatalf("evicted handle v2 released %d times, want exactly once", released[v2])
	}
	for k, want := range map[string]uintptr{"a": v1, "c": v3, "d": v4, "e": v5} {
		got, ok := c.get(k)
		if !ok || got != want {
			t.Fatalf("key %s = (%d,%v), want cached (%d,true)", k, got, ok, want)
		}
	}
	c.reset(onEvict)
	// reset must release every surviving cached handle exactly once as well.
	if c.len() != 0 {
		t.Fatalf("len after reset = %d, want 0", c.len())
	}
	totalReleases := 0
	for _, n := range released {
		totalReleases += n
		if n != 1 {
			t.Fatalf("handle released %d times, want exactly 1 (no double release)", n)
		}
	}
	if totalReleases != 5 {
		t.Fatalf("total released handles = %d, want 5 (all built handles accounted for)", totalReleases)
	}
}

func TestLRUCacheConcurrentMissConvergesAndZeroLeak(t *testing.T) {
	const capSize = 16
	c := newLRUCache[int](capSize)
	var builds atomic.Int64
	var releases atomic.Int64
	onEvict := func(uintptr) { releases.Add(1) }
	build := func() uintptr {
		// Build serialized counter without lock via atomic — returns unique nonzero handle per build.
		n := builds.Add(1)
		return uintptr(n * 10) // never 0 for n >= 1
	}

	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(seed int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				key := (i*7 + seed*3) % 32
				v := c.getOrAdd(key, build, onEvict)
				if v == 0 {
					t.Errorf("got zero handle")
					return
				}
			}
		}(g)
	}
	wg.Wait()
	if got := c.len(); got > capSize {
		t.Fatalf("cache size %d exceeded capacity %d under concurrency", got, capSize)
	}
	// Invariant: every built handle is either currently cached or released exactly once.
	c.reset(onEvict)
	if int(builds.Load()) != int(releases.Load()) {
		t.Fatalf("handle leak/double-release: built=%d released=%d", builds.Load(), releases.Load())
	}
}

func TestLRUCacheConcurrentSameKeySingleSharedHandle(t *testing.T) {
	c := newLRUCache[string](8)
	var builds atomic.Int64
	var releases atomic.Int64
	const workers = 16
	results := make([]uintptr, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx] = c.getOrAdd("same-key", func() uintptr {
				return uintptr(builds.Add(1))
			}, func(uintptr) { releases.Add(1) })
		}(i)
	}
	wg.Wait()
	want := results[0]
	if want == 0 {
		t.Fatal("zero handle returned")
	}
	for i, got := range results {
		if got != want {
			t.Fatalf("worker %d got handle %d, want shared handle %d (fmt=%s)", i, got, want, fmt.Sprint(want))
		}
	}
	c.reset(func(uintptr) { releases.Add(1) })
	if int(builds.Load()) != int(releases.Load()) {
		t.Fatalf("built %d handles but released %d (duplicate unused builds must be released)", builds.Load(), releases.Load())
	}
}
