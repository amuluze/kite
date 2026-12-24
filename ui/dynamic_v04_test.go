package ui

import (
	"slices"
	"testing"
)

func nodeWithKey(root *Node, key string) *Node {
	var found *Node
	traverse(root, func(n *Node) {
		if found == nil && n.key == key {
			found = n
		}
	})
	return found
}

func TestDynamicOnRebuildsOnlyOnKeyChangeAndDisposesOldOwner(t *testing.T) {
	id := NewSignal("a")
	other := NewSignal(0)
	builds := 0
	cleanups := 0
	tt := NewTester(func() {
		Column().Children(func() {
			DynamicOn(func() string {
				_ = other.Get()
				return id.Get()
			}, func(k string) {
				builds++
				OnCleanup(func() { cleanups++ })
				Text("tab:" + k).Key("tab")
			})
		})
	}, 300, 100)
	defer tt.Engine().Close()
	if builds != 1 || cleanups != 0 || !tt.HasText("tab:a") {
		t.Fatalf("initial DynamicOn: builds=%d cleanups=%d texts=%v", builds, cleanups, tt.Texts())
	}
	firstNode := tt.FindKey("tab")
	other.Set(1) // key func reruns, key() still "a" -> must NOT rebuild
	if builds != 1 || tt.FindKey("tab") != firstNode {
		t.Fatalf("DynamicOn rebuilt on unchanged key: builds=%d", builds)
	}
	id.Set("b")
	tt.Scene()
	if builds != 2 || cleanups != 1 || !tt.HasText("tab:b") || tt.HasText("tab:a") {
		t.Fatalf("after key change: builds=%d cleanups=%d texts=%v", builds, cleanups, tt.Texts())
	}
	if firstNode == nil || !firstNode.detached {
		t.Fatal("old DynamicOn branch node not marked detached")
	}
}

func TestDynamicTracksDirectReadsNotChildBindings(t *testing.T) {
	tab := NewSignal(0)
	count := NewSignal(0)
	builds := 0
	tt := NewTester(func() {
		Column().Children(func() {
			Dynamic(func() {
				t := tab.Get() // direct read in fn frame -> tracks
				builds++
				if t == 0 {
					Text("First").Key("view")
				} else {
					Text("Second").Key("view")
				}
				Textf("count=%d", count) // internal binding child effect -> must not rebuild Dynamic
			})
		})
	}, 300, 100)
	defer tt.Engine().Close()
	n0 := tt.FindKey("view")
	count.Set(1)
	tt.Scene()
	if builds != 1 || tt.FindKey("view") != n0 || !tt.HasText("count=1") {
		t.Fatalf("Dynamic rebuilt due to child binding or failed text: builds=%d has=%v", builds, tt.HasText("count=1"))
	}
	tab.Set(1)
	tt.Scene()
	if builds != 2 || !tt.HasText("Second") {
		t.Fatalf("Dynamic did not rebuild on direct read change: builds=%d texts=%v", builds, tt.Texts())
	}
}

func TestDynamicOnPanicPreservesOldBranchAndContext(t *testing.T) {
	keySig := NewSignal("ok")
	val := NewSignal(1)
	fail := true
	builds := 0
	tt := NewTester(func() {
		Column().Children(func() {
			DynamicOn(keySig.Get, func(k string) {
				builds++
				Text("branch:" + k).Key("branch")
				Textf("val=%d", val)
				if k == "bad" && fail {
					Text("partial").Key("partial")
					panic("dynamic build boom")
				}
			})
		})
	}, 300, 100)
	defer tt.Engine().Close()
	oldBranch := tt.FindKey("branch")
	beforeBuilder, beforeOwner := curBuilder, currentOwner

	mustPanic(t, func() { keySig.Set("bad") })
	if curBuilder != beforeBuilder || currentOwner != beforeOwner {
		t.Fatal("DynamicOn panic left builder/owner context corrupted")
	}
	if tt.FindKey("branch") != oldBranch || tt.FindKey("partial") != nil || !tt.HasText("branch:ok") {
		t.Fatalf("DynamicOn panic did not preserve old branch: branchPtrMatch=%v texts=%v", tt.FindKey("branch") == oldBranch, tt.Texts())
	}
	// Old branch binding still alive and working.
	val.Set(42)
	tt.Scene()
	if !tt.HasText("val=42") {
		t.Fatalf("old branch binding died after failed DynamicOn switch: texts=%v", tt.Texts())
	}
	// Next switch to a working key succeeds and cleans up old branch once.
	fail = false
	keySig.Set("good")
	tt.Scene()
	if !tt.HasText("branch:good") || tt.HasText("branch:ok") || builds != 3 {
		t.Fatalf("DynamicOn recovery failed: builds=%d texts=%v", builds, tt.Texts())
	}
}

func TestDynamicOnFuncWithNonComparableKey(t *testing.T) {
	src := NewSignalFunc([]int{1, 2}, slices.Equal)
	builds := 0
	tt := NewTester(func() {
		Column().Children(func() {
			DynamicOnFunc(src.Get, func(a, b []int) bool { return slices.Equal(a, b) }, func(k []int) {
				builds++
				Textf("len=%d last=%d", len(k), k[len(k)-1]).Key("out")
			})
		})
	}, 300, 100)
	defer tt.Engine().Close()
	n0 := tt.FindKey("out")
	src.Set([]int{1, 2}) // same by equal
	tt.Scene()
	if builds != 1 || tt.FindKey("out") != n0 {
		t.Fatalf("DynamicOnFunc rebuilt for equal key: builds=%d", builds)
	}
	src.Set([]int{1, 2, 3})
	tt.Scene()
	if builds != 2 || !tt.HasText("len=3 last=3") {
		t.Fatalf("DynamicOnFunc did not rebuild for new key: builds=%d texts=%v", builds, tt.Texts())
	}
}
