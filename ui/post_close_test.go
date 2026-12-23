package ui

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestPostConcurrentProducersPerProducerFIFOAndExactlyOnce(t *testing.T) {
	DrainPosted() // drain any leftovers from earlier tests

	const producers = 24
	const perProducer = 150
	type tag struct{ g, seq int }
	var mu sync.Mutex
	executed := make([]tag, 0, producers*perProducer)
	var inlinePosts int32

	var wg sync.WaitGroup
	for g := 0; g < producers; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for seq := 0; seq < perProducer; seq++ {
				ok := Post(func() {
					mu.Lock()
					executed = append(executed, tag{id, seq})
					mu.Unlock()
				})
				if !ok {
					atomic.AddInt32(&inlinePosts, 1)
				}
			}
		}(g)
	}
	// Pump concurrently on a single consumer goroutine while producers enqueue.
	done := make(chan struct{})
	consumerDone := make(chan struct{})
	go func() {
		defer close(consumerDone)
		for {
			select {
			case <-done:
				DrainPosted()
				return
			default:
				DrainPosted()
			}
		}
	}()
	wg.Wait()
	close(done)
	<-consumerDone // join consumer so no concurrent drain or append is still running
	mu.Lock()
	totalExec := len(executed)
	mu.Unlock()

	if atomic.LoadInt32(&inlinePosts) != 0 {
		t.Fatalf("Post returned false for %d non-nil callbacks", inlinePosts)
	}
	if totalExec != producers*perProducer {
		t.Fatalf("executed count = %d, want %d (lost or duplicated posts)", totalExec, producers*perProducer)
	}
	perG := make([][]int, producers)
	mu.Lock()
	for _, tg := range executed {
		perG[tg.g] = append(perG[tg.g], tg.seq)
	}
	mu.Unlock()
	for g := 0; g < producers; g++ {
		seqs := perG[g]
		if len(seqs) != perProducer {
			t.Fatalf("producer %d executed %d items", g, len(seqs))
		}
		for i, s := range seqs {
			if i != s {
				t.Fatalf("producer %d order violated at position %d: got seq %d", g, i, s)
			}
		}
	}
	if Post(nil) {
		t.Fatal("Post(nil) should return false")
	}

	// Reentrant Post from inside a drained callback must run in same drain pass without deadlock.
	order := []int{}
	Post(func() {
		order = append(order, 1)
		Post(func() { order = append(order, 3) })
		DrainPosted() // reentrant DrainPosted must be a safe no-op
		order = append(order, 2)
	})
	DrainPosted()
	if len(order) != 3 || order[0] != 1 || order[1] != 2 || order[2] != 3 {
		t.Fatalf("reentrant Post order = %v, want [1 2 3]", order)
	}
}

func TestEngineCloseRejectsQueuedAndFuturePostsAndInputsAndClearsDrags(t *testing.T) {
	sig := NewSignal(10.0)
	clicks := 0
	eng := NewEngine(func() {
		Column().Children(func() {
			Button("Go").Key("btn").OnClick(func() { clicks++ })
			Slider(sig, 0, 100).Key("sl")
			Select([]string{"a", "b"}, NewSignal("a")).Key("sel").Width(140)
			TextInput(NewSignal("hello")).Key("in").Width(160)
			RichText(LinkSpan("link", func() { clicks++ })).Key("rt").Width(200)
		})
	}, 320, 320)
	eng.Scene(320, 320, 1)

	// Populate several drag pointers via real interactions, leaving them non-nil on Close.
	bBtn := findBounds(eng.root, "btn")
	eng.HandleMouseDown(bBtn.X+bBtn.W/2, bBtn.Y+bBtn.H/2, 0) // leaves e.pressed non-nil
	// Release then start slider drag and text drag to populate state:
	eng.HandleMouseUp(bBtn.X+bBtn.W/2, bBtn.Y+bBtn.H/2, 0)
	clicksBeforeClose := clicks // clicking Go increments 1

	// Start text input selection drag (populates dragText + focused):
	inB := findBounds(eng.root, "in")
	eng.HandleMouseDown(inB.X+20, inB.Y+10, 0)
	// Simulate remaining non-nil pointers for fields that require multi-pointer setup:
	eng.dragLinkNode = eng.root
	eng.dragLinkSpan = 0
	eng.roSelDrag = eng.root
	eng.scrollDrag = eng.root
	eng.dragSelect = findByKind(eng.root, kindSelect)

	// Enqueue via e.Post right before Close with no input/layout drain in between:
	// the queued callback must NOT run once Close happens.
	ranAfterClose := false
	if !eng.Post(func() { ranAfterClose = true }) {
		t.Fatal("Engine.Post before Close should return true")
	}
	eng.Close()
	DrainPosted()

	if ranAfterClose {
		t.Fatal("Engine.Post closure queued before Close executed after Close")
	}
	if eng.Post(func() {}) {
		t.Fatal("Engine.Post after Close must return false")
	}
	if eng.dragText != nil || eng.dragSlider != nil || eng.dragPicker != nil || eng.dragSelect != nil || eng.dragLinkNode != nil ||
		eng.roSelDrag != nil || eng.scrollDrag != nil || eng.pressed != nil || eng.focused != nil || eng.textSelMode != 0 {
		t.Fatalf("Engine.Close left non-nil interaction state: %+v", eng)
	}

	// Closed engine ignores all pointer/keyboard/scroll/IME input (no new callbacks or value changes).
	valBefore := sig.Peek()
	eng.HandleMouseDown(bBtn.X+bBtn.W/2, bBtn.Y+bBtn.H/2, 0)
	eng.HandleMouseUp(bBtn.X+bBtn.W/2, bBtn.Y+bBtn.H/2, 0)
	slB := findBounds(eng.root, "sl")
	eng.HandleScrollDelta(slB.X+10, slB.Y+10, 0, 40)
	eng.HandleKey(KeyEvent{Key: "Right"})
	eng.HandleText("typed")
	eng.CommitText("committed")
	eng.SetMarkedText("预")
	if clicks != clicksBeforeClose || sig.Peek() != valBefore {
		t.Fatalf("closed engine processed input: clicks %d -> %d, sig %v -> %v", clicksBeforeClose, clicks, valBefore, sig.Peek())
	}
	if eng.focused != nil || eng.pressed != nil {
		t.Fatal("closed engine re-acquired focus or pressed state from input events")
	}
	eng.Close() // idempotent second Close
}

func findBounds(root *Node, key string) Rect {
	var out Rect
	traverse(root, func(n *Node) {
		if n.key == key {
			out = n.Bounds()
		}
	})
	return out
}

func findByKind(root *Node, kind Kind) *Node {
	var out *Node
	traverse(root, func(n *Node) {
		if out == nil && n.kind == kind {
			out = n
		}
	})
	return out
}
