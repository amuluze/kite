package ui

import (
	"fmt"
	"testing"
)

type stressItem struct {
	ID    int
	Label string
}

func TestReactiveSubscriptionLeakFreeUnderShowAndEachChurn(t *testing.T) {
	globalStr := NewSignal("v0")
	globalBool := NewSignal(false)
	globalFloat := NewSignal(10.0)
	showBranch := NewSignal(true)
	items := NewSignalFunc([]stressItem{{1, "a"}, {2, "b"}, {3, "c"}}, nil)

	tt := NewTester(func() {
		// Persistent bindings outside dynamic branches (baseline subscriber count).
		Textf("Global: %s", globalStr)
		Checkbox(globalBool, "Global")
		Slider(globalFloat, 0, 100)

		Each(items, func(it stressItem) int { return it.ID }, func(it stressItem) {
			Column().Children(func() {
				// Bind rows only to static item data so globalStr subscriber count
				// depends solely on Show mount state.
				Textf("Item %d %s", it.ID, it.Label)
			})
		})
		Show(showBranch, func() {
			Column().Gap(4).Children(func() {
				TextInput(globalStr).Placeholder("branch").FontSize(func() float64 {
					_ = globalBool.Get()
					return 14
				})
				Slider(globalFloat, 0, 100).Step(2)
				Switch(globalBool, "Branch switch")
				Checkbox(globalBool, "Branch check").Style(Disabled(func() bool { return len(globalStr.Get()) == 0 }))
			})
		})
	}, 420, 360)
	eng := tt.Engine()
	tt.Scene()

	// Unmount Show branch and verify exact baseline subscriber count (1 persistent).
	showBranch.Set(false)
	tt.Scene()
	const offSubs = 1
	const onSubs = 3
	if got := len(globalStr.dep.subs); got != offSubs {
		t.Fatalf("initial Show-off globalStr subs = %d, want %d", got, offSubs)
	}

	// Mount/unmount branch 200 times with heavy signal updates inside and outside.
	for cycle := 0; cycle < 200; cycle++ {
		showBranch.Set(true)
		globalStr.Set(fmt.Sprintf("cycle-%d", cycle))
		globalBool.Set(cycle%2 == 0)
		globalFloat.Set(float64(cycle % 100))

		// Churn Each list: reorder, insert new keys, remove old keys, mutate label values.
		next := make([]stressItem, 0, 6)
		for j := 0; j < 5; j++ {
			id := (cycle*3 + j) % 12
			next = append(next, stressItem{ID: id, Label: fmt.Sprintf("L%d-%d", id, cycle%4)})
		}
		items.Set(next)
		tt.Scene()

		showBranch.Set(false)
		tt.Scene()
		if got := len(globalStr.dep.subs); got != offSubs {
			t.Fatalf("cycle %d leaked globalStr subscribers after unmounting Show: got %d, want fixed baseline %d", cycle, got, offSubs)
		}
		// Remount and verify exact on-count (never grows across remounts).
		showBranch.Set(true)
		tt.Scene()
		if got := len(globalStr.dep.subs); got != onSubs {
			t.Fatalf("cycle %d Show-on globalStr subs = %d, want %d (leaked old branch subscriptions)", cycle, got, onSubs)
		}
		showBranch.Set(false)
		tt.Scene()
	}

	// Ensure each persistent Each node does not accumulate dead row child owners:
	// dispose all dynamic content by closing engine -> all external signals drop to 0 subscribers.
	eng.Close()
	for name, n := range map[string]int{
		"globalStr":   len(globalStr.dep.subs),
		"globalBool":  len(globalBool.dep.subs),
		"globalFloat": len(globalFloat.dep.subs),
	} {
		if n != 0 {
			t.Fatalf("after Engine.Close, %s still has %d subscribers (leak)", name, n)
		}
	}
}

func TestEachRowOwnersDoNotAccumulateOnRepeatedRebuilds(t *testing.T) {
	rowSig := NewSignal(1.0)
	items := NewSignalFunc([]stressItem{{1, "a"}, {2, "b"}}, nil)
	tt := NewTester(func() {
		Each(items, func(it stressItem) int { return it.ID }, func(it stressItem) {
			flag := NewSignal(true)
			Text(it.Label)
			Slider(rowSig, 0, 100) // one rowSig binding per row
			Show(flag, func() { Text("inner " + it.Label) })
		}).Key("list")
	}, 320, 240)
	tt.Scene()

	container := tt.FindKey("list")
	if container == nil || container.owner == nil {
		t.Fatal("Each dynamic container not found")
	}
	baseOwners := len(container.owner.children)
	if baseOwners != 2 {
		t.Fatalf("expected 2 initial row owners on parent owner, got %d", baseOwners)
	}
	rowSubsBefore := len(rowSig.dep.subs)
	if rowSubsBefore != 2 {
		t.Fatalf("expected 2 initial row slider bindings on rowSig, got %d", rowSubsBefore)
	}

	for c := 0; c < 150; c++ {
		// Change label of every item -> all rows rebuilt (old row owners disposed).
		items.Set([]stressItem{{1, fmt.Sprintf("a%d", c)}, {2, fmt.Sprintf("b%d", c)}})
		tt.Scene()
		if got := len(container.owner.children); got != baseOwners {
			t.Fatalf("iteration %d: container.owner.children grew to %d, want %d (dead row owners retained)", c, got, baseOwners)
		}
		if got := len(rowSig.dep.subs); got != rowSubsBefore {
			t.Fatalf("iteration %d: rebuilt rows leaked rowSig subscribers: got %d, want %d", c, got, rowSubsBefore)
		}
	}
	tt.Engine().Close()
	if len(rowSig.dep.subs) != 0 {
		t.Fatalf("rowSig still has %d subscribers after engine close", len(rowSig.dep.subs))
	}
}

func TestRemovingBranchMidPressOrMidDragCancelsPendingActions(t *testing.T) {
	showBranch := NewSignal(true)
	clicks := 0
	sigVal := NewSignal(20.0)

	tt := NewTester(func() {
		Column().Children(func() {
			Button("Keep").Key("keep")
			Show(showBranch, func() {
				Button("Doomed").Key("doomed").OnClick(func() { clicks++ })
				Slider(sigVal, 0, 100).Key("sl")
				TextInput(NewSignal("hi")).Key("in")
			})
		})
	}, 320, 260)
	eng := tt.Engine()
	tt.Scene()

	// 1. Press button, remove branch before mouse up -> OnClick must NOT fire on release.
	b := tt.FindKey("doomed").Bounds()
	eng.HandleMouseDown(b.X+b.W/2, b.Y+b.H/2, 0)
	showBranch.Set(false)
	tt.Scene()
	eng.HandleMouseUp(b.X+b.W/2, b.Y+b.H/2, 0)
	if clicks != 0 {
		t.Fatalf("button removed while pressed fired OnClick on release: %d", clicks)
	}
	if eng.pressed != nil {
		t.Fatal("engine still holds pressed pointer after branch removal")
	}

	// 2. Drag slider, remove branch mid-drag, mouse up/move safely no-ops without further value writes.
	showBranch.Set(true)
	tt.Scene()
	sb := tt.FindKey("sl").Bounds()
	eng.HandleMouseDown(sb.X+sb.W-4, sb.Y+sb.H/2, 0)
	showBranch.Set(false)
	tt.Scene()
	valAfterUnmount := sigVal.Peek()
	eng.HandleMouseMove(sb.X+10, sb.Y+sb.H/2)
	eng.HandleMouseUp(sb.X+10, sb.Y+sb.H/2, 0)
	if sigVal.Peek() != valAfterUnmount {
		t.Fatalf("slider value changed after branch removed mid-drag: %v -> %v", valAfterUnmount, sigVal.Peek())
	}

	// 3. Focused text input removed via Show: focus cleared, typing affects nothing.
	showBranch.Set(true)
	tt.Scene()
	tt.ClickKey("in")
	if eng.focused == nil {
		t.Fatal("expected input focused after ClickKey")
	}
	showBranch.Set(false)
	tt.Scene()
	if eng.focused != nil {
		t.Fatal("focused pointer not cleared when focused node detached by Show")
	}
	tt.Type("ghost")
}
