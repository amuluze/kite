package ui

import (
	"fmt"
	"math"
	"slices"
	"testing"
)

func TestSignalMemoEffectAndBatch(t *testing.T) {
	n := NewSignal(1)
	doubled := NewMemo(func() int { return n.Get() * 2 })
	runs := 0
	last := 0
	NewEffect(func() {
		runs++
		last = doubled.Get()
	})
	if runs != 1 || last != 2 {
		t.Fatalf("initial effect: runs=%d last=%d", runs, last)
	}
	n.Set(3)
	if runs != 2 || last != 6 {
		t.Fatalf("after set: runs=%d last=%d", runs, last)
	}
	// Setting an equal value wakes nothing.
	n.Set(3)
	if runs != 2 {
		t.Fatalf("equal set woke effect: runs=%d", runs)
	}
	// Memo that yields the same value stops propagation.
	parity := NewMemo(func() bool { return n.Get()%2 == 0 })
	parityRuns := 0
	NewEffect(func() {
		parityRuns++
		_ = parity.Get()
	})
	before := parityRuns
	n.Set(5) // both odd: parity unchanged, effect is still subscribed to parity only
	if parityRuns != before {
		t.Fatalf("unchanged memo woke downstream effect: %d -> %d", before, parityRuns)
	}
	// Batch coalesces multiple writes.
	runs = 0
	Batch(func() {
		n.Set(7)
		n.Set(9)
		if runs != 0 {
			t.Fatal("effect ran inside batch")
		}
	})
	if runs != 1 {
		t.Fatalf("batch did not coalesce: runs=%d", runs)
	}
}

func TestCounterTester(t *testing.T) {
	count := NewSignal(0)
	view := func() {
		Column().Fill().Pad(20).Gap(12).Children(func() {
			Textf("Count: %d", count).Key("count")
			PrimaryButton("Increment").Key("inc").OnClick(func() {
				count.Update(func(v int) int { return v + 1 })
			})
			Button("Reset").Key("reset").OnClick(func() { count.Set(0) })
		})
	}
	tt := NewTester(view, 320, 240)
	if !tt.HasText("Count: 0") {
		t.Fatalf("initial texts: %v", tt.Texts())
	}
	if !tt.ClickText("Increment") {
		t.Fatal("increment button not found")
	}
	if !tt.HasText("Count: 1") {
		t.Fatalf("after increment texts: %v", tt.Texts())
	}
	tt.ClickKey("inc")
	if !tt.HasText("Count: 2") {
		t.Fatalf("after key click texts: %v", tt.Texts())
	}
	tt.ClickKey("reset")
	if !tt.HasText("Count: 0") {
		t.Fatalf("after reset texts: %v", tt.Texts())
	}
}

func TestLayoutPaddingGapFillAndAlign(t *testing.T) {
	view := func() {
		Column().Fill().Pad(10).Gap(5).Children(func() {
			Row().FillWidth().Height(50).Gap(4).Children(func() {
				Box().Width(20).Height(20)
				Box().Width(30).FillHeight()
			})
			Box().Fill()
		})
	}
	tt := NewTester(view, 300, 200)
	root := tt.Engine().Root()
	col := root.children[0]
	if got := col.abs; got != (Rect{X: 0, Y: 0, W: 300, H: 200}) {
		t.Fatalf("column frame = %+v", got)
	}
	row := col.children[0]
	if row.abs.X != 10 || row.abs.Y != 10 || row.abs.W != 280 || row.abs.H != 50 {
		t.Fatalf("row frame = %+v", row.abs)
	}
	a, b := row.children[0], row.children[1]
	if a.abs.X != 10 || a.abs.Y != 10 || a.abs.W != 20 || a.abs.H != 20 {
		t.Fatalf("a frame = %+v", a.abs)
	}
	if b.abs.X != 10+20+4 || b.abs.W != 30 || b.abs.H != 50 {
		t.Fatalf("b frame = %+v", b.abs)
	}
	c := col.children[1]
	if c.abs.X != 10 || c.abs.Y != 10+50+5 || c.abs.W != 280 {
		t.Fatalf("c frame = %+v", c.abs)
	}
	if c.abs.H != 200-10-50-5-10 {
		// Fill in column shares leftover main axis space.
		t.Fatalf("c height = %v, want %v", c.abs.H, 125.0)
	}
}

// Box is a tiny test helper: an empty container the test sizes with styles.
func Box() *Node { return Column() }

func TestTextInputTypingAndFocus(t *testing.T) {
	name := NewSignal("")
	entered := 0
	view := func() {
		Column().Fill().Pad(10).Gap(8).Children(func() {
			TextInput(name).Key("name").OnSubmit(func() { entered++ })
			Textf("Hello, %s!", name)
		})
	}
	tt := NewTester(view, 320, 200)
	if !tt.ClickKey("name") {
		t.Fatal("input not found")
	}
	if tt.FocusedKey() != "name" {
		t.Fatalf("focused = %q", tt.FocusedKey())
	}
	tt.Type("Ada")
	if name.Peek() != "Ada" {
		t.Fatalf("name = %q", name.Peek())
	}
	if !tt.HasText("Hello, Ada!") {
		t.Fatalf("texts = %v", tt.Texts())
	}
	tt.Press("Backspace")
	if name.Peek() != "Ad" {
		t.Fatalf("after backspace name = %q", name.Peek())
	}
	tt.Press("Enter")
	if entered != 1 {
		t.Fatalf("submit count = %d", entered)
	}
	// Clicking elsewhere removes focus.
	tt.Click(300, 180)
	if tt.FocusedKey() != "" {
		t.Fatalf("focus not cleared: %q", tt.FocusedKey())
	}
}

func TestCheckboxSliderShow(t *testing.T) {
	checked := NewSignal(false)
	volume := NewSignal(25.0)
	view := func() {
		Column().Fill().Pad(10).Gap(8).Children(func() {
			Checkbox(checked, "Mute")
			Slider(volume, 0, 100).Key("slider")
			Textf("Checked: %v", checked)
			Show(checked, func() {
				Text("shown when checked")
			}, func() {
				Text("hidden when unchecked")
			})
		})
	}
	tt := NewTester(view, 320, 220)
	if !tt.HasText("Checked: false") || tt.HasText("shown when checked") || !tt.HasText("hidden when unchecked") {
		t.Fatalf("initial texts = %v", tt.Texts())
	}
	if !tt.ClickText("Mute") {
		t.Fatal("checkbox not found")
	}
	if !checked.Peek() {
		t.Fatal("checkbox did not toggle")
	}
	if !tt.HasText("Checked: true") || !tt.HasText("shown when checked") || tt.HasText("hidden when unchecked") {
		t.Fatalf("after check texts = %v", tt.Texts())
	}
	// Drag slider from left to far right.
	s := tt.FindKey("slider")
	if s == nil {
		t.Fatal("slider missing")
	}
	midY := s.abs.Y + s.abs.H/2
	tt.Drag(s.abs.X+16, midY, s.abs.X+s.abs.W-8, midY)
	if volume.Peek() < 99 {
		t.Fatalf("slider value = %v, want ~100", volume.Peek())
	}
	// Clicking toggle back hides the branch.
	tt.ClickText("Mute")
	if !tt.HasText("hidden when unchecked") {
		t.Fatalf("after uncheck texts = %v", tt.Texts())
	}
}

func TestButtonHoverAndSceneOps(t *testing.T) {
	view := func() {
		Column().Fill().Pad(10).Children(func() {
			PrimaryButton("Go").Key("go").OnClick(func() {})
		})
	}
	tt := NewTester(view, 240, 120)
	op0 := tt.Scene()
	// background of root, hover etc.
	if len(op0.Ops) == 0 {
		t.Fatal("empty scene")
	}
	n := tt.FindKey("go")
	x, y := n.abs.X+n.abs.W/2, n.abs.Y+n.abs.H/2
	tt.Move(x, y)
	if !n.hovered {
		t.Fatal("button not hovered")
	}
	tt.e.HandleMouseDown(x, y, 0)
	if !n.pressed {
		t.Fatal("button not pressed")
	}
	tt.e.HandleMouseUp(x, y, 0)
	if n.pressed || n.hovered != true {
		t.Fatalf("post-click state pressed=%v hovered=%v", n.pressed, n.hovered)
	}
}

func TestReactiveTextStringFormat(t *testing.T) {
	s := NewSignal("x")
	view := func() { Text(fmt.Sprintf("static %s", s.Peek())) }
	tt := NewTester(view, 100, 40)
	if !tt.HasText("static x") {
		t.Fatalf("texts = %v", tt.Texts())
	}
	// Format reads through Get, so it follows the signal inside a computation.
	got := ""
	NewEffect(func() { got = fmt.Sprintf("static %s", s) })
	s.Set("y")
	if got != "static y" {
		t.Fatalf("formatted = %q, want %q", got, "static y")
	}
}

func TestEffectRunsOncePerChange(t *testing.T) {
	// An effect reading a signal and a memo derived from it runs once per
	// change, whichever order the scheduler happens to queue the two in.
	for i := range 200 {
		n := NewSignal(i)
		doubled := NewMemo(func() int { return n.Get() * 2 })
		runs := 0
		NewEffect(func() {
			runs++
			_ = n.Get()
			_ = doubled.Get()
		})
		if runs != 1 {
			t.Fatalf("initial runs = %d, want 1", runs)
		}
		n.Set(i + 1)
		if runs != 2 {
			t.Fatalf("iteration %d: runs = %d, want 2", i, runs)
		}
	}
}

func TestShowBranchDetachesInteraction(t *testing.T) {
	name := NewSignal("")
	show := NewSignal(true)
	view := func() {
		Column().Fill().Children(func() {
			Show(show, func() { TextInput(name).Key("name") })
		})
	}
	tt := NewTester(view, 200, 100)
	if !tt.ClickKey("name") {
		t.Fatal("input not found")
	}
	if tt.FocusedKey() != "name" {
		t.Fatalf("focused = %q", tt.FocusedKey())
	}
	show.Set(false)
	tt.Type("Ada")
	if name.Peek() != "" {
		t.Fatalf("typing reached a removed branch: %q", name.Peek())
	}
	if tt.FocusedKey() != "" {
		t.Fatalf("focus survived the removed branch: %q", tt.FocusedKey())
	}
}

func TestShowRebuildKeepsOneOwner(t *testing.T) {
	show := NewSignal(true)
	var branch *Node
	view := func() {
		Column().Fill().Children(func() {
			branch = Show(show, func() { Text("on") }, func() { Text("off") })
		})
	}
	NewTester(view, 200, 100)
	for i := range 50 {
		show.Set(i%2 == 1)
	}
	if got := len(branch.owner.children); got != 1 {
		t.Fatalf("branch owners = %d, want 1", got)
	}
}

func TestFillChildDoesNotInflateAutoParent(t *testing.T) {
	view := func() {
		Column().Fill().Children(func() {
			Column().Children(func() {
				Text("a")
				Row().FillHeight()
			})
			Text("b").Key("b")
		})
	}
	tt := NewTester(view, 200, 100)
	b := tt.FindKey("b")
	if b == nil {
		t.Fatal("second sibling not found")
	}
	if b.abs.Y+b.abs.H > 100 {
		t.Fatalf("fill child inflated its auto parent: %+v", b.abs)
	}
}

func TestSceneReusesTwoBuffers(t *testing.T) {
	color := NewSignal(DefaultTheme.Text)
	tt := NewTester(func() {
		Column().Fill().Children(func() { Text("a").Foreground(color) })
	}, 200, 100)
	first := tt.Scene()
	if len(first.Ops) == 0 {
		t.Fatal("empty scene")
	}
	snapshot := append([]Op(nil), first.Ops...)
	color.Set(DefaultTheme.Muted)
	second := tt.Scene()
	if &first.Ops[0] == &second.Ops[0] {
		t.Fatal("dirty scenes share one buffer")
	}
	if !slices.Equal(first.Ops, snapshot) {
		t.Fatal("the held scene changed while the next one was built")
	}
	color.Set(DefaultTheme.Text)
	third := tt.Scene()
	if &third.Ops[0] != &first.Ops[0] {
		t.Fatal("the third scene did not reuse the first scene's buffer")
	}
}

func TestCleanSceneReusesCachedScene(t *testing.T) {
	tt := NewTester(func() {
		Column().Fill().Children(func() { Text("a") })
	}, 200, 100)
	first := tt.Scene()
	second := tt.Scene()
	if len(first.Ops) == 0 || &first.Ops[0] != &second.Ops[0] {
		t.Fatal("clean Scene call rebuilt instead of reusing the cached scene")
	}
	if !slices.Equal(first.Ops, second.Ops) {
		t.Fatal("clean Scene call changed the display list")
	}
}

func TestPaintOnlyStyleSkipsLayout(t *testing.T) {
	color := NewSignal(DefaultTheme.Text)
	disabled := NewSignal(false)
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Text("A").Key("label").Foreground(color).Style(Disabled(disabled))
		})
	}, 160, 80)
	eng := tt.Engine()
	gen := eng.layoutGen
	color.Set(DefaultTheme.Muted)
	scene := tt.Scene()
	if eng.layoutGen != gen {
		t.Fatalf("color change reran layout: gen %d -> %d", gen, eng.layoutGen)
	}
	if !sceneHasKindColor(scene, OpText, DefaultTheme.Muted) {
		t.Fatal("color change not painted")
	}
	disabled.Set(true)
	tt.Scene()
	if eng.layoutGen != gen {
		t.Fatalf("disabled change reran layout: gen %d -> %d", gen, eng.layoutGen)
	}
}

func TestIncrementalLayoutSkipsCleanSubtrees(t *testing.T) {
	left := NewSignal("a")
	tt := NewTester(func() {
		Column().Fill().Gap(4).Children(func() {
			Column().Key("left").Children(func() {
				Textf("%s", left).Key("left-text")
			})
			Column().Key("right").Children(func() {
				for i := 0; i < 8; i++ {
					Textf("row %d", i).Key(fmt.Sprintf("r%d", i))
				}
			})
		})
	}, 240, 300)
	eng := tt.Engine()
	fullVisits := eng.layoutVisits
	if fullVisits < 10 {
		t.Fatalf("initial layout visits = %d, want >= 10", fullVisits)
	}
	gen := eng.layoutGen
	left.Set("a much longer label")
	tt.Scene()
	if eng.layoutGen <= gen {
		t.Fatal("text change did not run incremental layout")
	}
	if eng.layoutVisits >= fullVisits {
		t.Fatalf("incremental visits = %d, full = %d; clean subtree was visited", eng.layoutVisits, fullVisits)
	}
	if !tt.HasText("a much longer label") {
		t.Fatalf("texts after layout = %v", tt.Texts())
	}
}

func TestIncrementalLayoutShiftsSiblings(t *testing.T) {
	left := NewSignal("a")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Row().Key("row").Gap(8).Children(func() {
				Text(left).Key("left")
				Text("right").Key("right")
			})
		})
	}, 300, 100)
	right := tt.FindKey("right")
	before := right.Bounds()
	left.Set("aaaaa")
	tt.Scene()
	after := tt.FindKey("right").Bounds()
	if after.X <= before.X {
		t.Fatalf("right sibling X = %v, want > %v", after.X, before.X)
	}
	if after.Y != before.Y || after.W != before.W || after.H != before.H {
		t.Fatalf("right sibling rect changed unexpectedly: %v -> %v", before, after)
	}
}

func TestScrollUpdateTranslatesChildren(t *testing.T) {
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Scroll().Key("scroll").Fill().Align(AlignStretch).Children(func() {
				Column().Gap(4).Children(func() {
					for i := 0; i < 20; i++ {
						Textf("scroll row %d", i).Key(fmt.Sprintf("s%d", i))
					}
				})
			})
		})
	}, 220, 80)
	eng := tt.Engine()
	row := tt.FindKey("s0")
	before := row.Bounds()
	scroll := tt.FindKey("scroll")
	scroll.ScrollTo(12)
	tt.Scene()
	after := tt.FindKey("s0").Bounds()
	if after.Y != before.Y-12 {
		t.Fatalf("translated row Y = %v, want %v", after.Y, before.Y-12)
	}
	if eng.layoutVisits > 3 {
		t.Fatalf("scroll translation visited %d nodes, want only root/scroll", eng.layoutVisits)
	}
}

func TestResizeRewrapsCleanText(t *testing.T) {
	tt := NewTester(func() {
		Column().Fill().Pad(10).Children(func() {
			Wrap("one two three four five six seven eight").Key("wrap")
		})
	}, 320, 160)
	wrap := tt.FindKey("wrap")
	before := wrap.Bounds().H
	tt.Resize(120, 160)
	tt.Scene()
	after := tt.FindKey("wrap").Bounds().H
	if after <= before {
		t.Fatalf("resized wrap height = %v, want > %v", after, before)
	}
}

func TestLayoutStyleRelayouts(t *testing.T) {
	size := NewSignal(14.0)
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Text("A").Key("label").Style(FontSize(size))
		})
	}, 160, 80)
	eng := tt.Engine()
	label := tt.FindKey("label")
	before := label.Bounds().H
	gen := eng.layoutGen
	size.Set(24)
	tt.Scene()
	if eng.layoutGen <= gen {
		t.Fatalf("font size change did not rerun layout: gen %d -> %d", gen, eng.layoutGen)
	}
	if after := tt.FindKey("label").Bounds().H; after <= before {
		t.Fatalf("font size change height %v -> %v, want increase", before, after)
	}
}

func TestOnClickOnAnyNode(t *testing.T) {
	labelClicks, boxClicks, innerClicks := 0, 0, 0
	view := func() {
		Column().Fill().Children(func() {
			Text("label").Key("label").OnClick(func() { labelClicks++ })
			Column().Key("box").Height(80).OnClick(func() { boxClicks++ }).Children(func() {
				Button("inner").Key("inner").OnClick(func() { innerClicks++ })
			})
		})
	}
	tt := NewTester(view, 200, 140)
	if !tt.ClickKey("label") {
		t.Fatal("label not found")
	}
	if labelClicks != 1 {
		t.Fatalf("label clicks = %d, want 1", labelClicks)
	}
	// The deepest clickable node wins: the box does not also fire.
	if !tt.ClickKey("inner") {
		t.Fatal("inner button not found")
	}
	if innerClicks != 1 || boxClicks != 0 {
		t.Fatalf("inner=%d box=%d, want 1 and 0", innerClicks, boxClicks)
	}
	// A press released outside the node is not a click.
	box := tt.FindKey("box")
	if box == nil {
		t.Fatal("box not found")
	}
	tt.e.HandleMouseDown(box.abs.X+2, box.abs.Y+box.abs.H-2, 0)
	tt.e.HandleMouseUp(box.abs.X+box.abs.W+50, box.abs.Y+box.abs.H-2, 0)
	if boxClicks != 0 {
		t.Fatalf("release outside counted as a click: %d", boxClicks)
	}
	// The box itself, below its button, reports the click.
	tt.Click(box.abs.X+2, box.abs.Y+box.abs.H-2)
	if boxClicks != 1 {
		t.Fatalf("box clicks = %d, want 1", boxClicks)
	}
}

// rectColor returns the fill of the rect op at r, if the scene has one.
func rectColor(s Scene, r Rect) (Color, bool) {
	for _, op := range s.Ops {
		if op.Kind == OpRect && op.Rect == r {
			return op.Color, true
		}
	}
	return Color{}, false
}

func TestClickableNodeHoverAndPressedColors(t *testing.T) {
	view := func() {
		Column().Fill().Children(func() {
			Text("label").Key("label").OnClick(func() {})
			Button("plain").Key("plain")
		})
	}
	tt := NewTester(view, 200, 100)
	n := tt.FindKey("label")
	if n == nil {
		t.Fatal("label not found")
	}
	x, y := n.abs.X+n.abs.W/2, n.abs.Y+n.abs.H/2
	if c, ok := rectColor(tt.Scene(), n.abs); ok {
		t.Fatalf("idle clickable node painted a background: %+v", c)
	}
	tt.Move(x, y)
	if c, ok := rectColor(tt.Scene(), n.abs); !ok || c != DefaultTheme.Hover {
		t.Fatalf("hover fill = %+v (painted %v), want Hover %+v", c, ok, DefaultTheme.Hover)
	}
	tt.e.HandleMouseDown(x, y, 0)
	if c, ok := rectColor(tt.Scene(), n.abs); !ok || c != DefaultTheme.Pressed {
		t.Fatalf("pressed fill = %+v (painted %v), want Pressed %+v", c, ok, DefaultTheme.Pressed)
	}
	tt.e.HandleMouseUp(x, y, 0)

	// Buttons keep their own pair, and the accent pair stays primary-only.
	b := tt.FindKey("plain")
	tt.Move(b.abs.X+b.abs.W/2, b.abs.Y+b.abs.H/2)
	if c, ok := rectColor(tt.Scene(), b.abs); !ok || c != DefaultTheme.Hover {
		t.Fatalf("button hover fill = %+v (painted %v), want Hover %+v", c, ok, DefaultTheme.Hover)
	}
	tt2 := NewTester(func() {
		Column().Fill().Children(func() { PrimaryButton("go").Key("go").OnClick(func() {}) })
	}, 200, 100)
	g := tt2.FindKey("go")
	tt2.Move(g.abs.X+g.abs.W/2, g.abs.Y+g.abs.H/2)
	if c, ok := rectColor(tt2.Scene(), g.abs); !ok || c != DefaultTheme.AccentHover {
		t.Fatalf("primary hover fill = %+v (painted %v), want AccentHover %+v", c, ok, DefaultTheme.AccentHover)
	}
}

// countingMeasurer reports a fixed width and counts how often it is asked.
type countingMeasurer struct {
	calls int
	width float64
}

func (m *countingMeasurer) Measure(text string, size float64, weight FontWeight) TextMetrics {
	m.calls++
	return TextMetrics{Width: m.width, Ascent: size * 0.8, Descent: size * 0.2}
}

func TestTextMeasureCache(t *testing.T) {
	e := NewEngine(func() { Text("Kite") }, 200, 100)
	m := &countingMeasurer{width: 40}
	e.SetTextMeasurer(m)
	if got := e.measureText("Kite", 14, WeightRegular); got.Width != 40 {
		t.Fatalf("width = %v, want 40", got.Width)
	}
	calls := m.calls
	if got := e.measureText("Kite", 14, WeightRegular); got.Width != 40 || m.calls != calls {
		t.Fatalf("repeat measure: width=%v calls %d -> %d", got.Width, calls, m.calls)
	}
	// Another font is another measurement.
	if got := e.measureText("Kite", 20, WeightRegular); got.Width != 40 || m.calls != calls+1 {
		t.Fatalf("new size: width=%v calls %d -> %d", got.Width, calls, m.calls)
	}
	// Repainting unchanged text reuses the cached metrics.
	e.Scene(200, 100, 1)
	painted := m.calls
	e.Scene(200, 100, 1)
	if m.calls != painted {
		t.Fatalf("repaint re-measured: %d -> %d", painted, m.calls)
	}
	// A new measurer must not read the old one's metrics.
	next := &countingMeasurer{width: 90}
	e.SetTextMeasurer(next)
	if got := e.measureText("Kite", 14, WeightRegular); got.Width != 90 || next.calls != 1 {
		t.Fatalf("after swap: width=%v calls=%d, want 90 and 1", got.Width, next.calls)
	}
}

func TestEffectSelfWriteSchedulesRerun(t *testing.T) {
	s := NewSignal(0)
	runs := 0
	NewEffect(func() {
		v := s.Get()
		runs++
		if v < 3 {
			s.Set(v + 1)
		}
	})
	if runs != 4 || s.Peek() != 3 {
		t.Fatalf("self-writing effect: runs=%d value=%d, want 4 and 3", runs, s.Peek())
	}
}

func TestEffectWriteDefersDependentUntilItFinishes(t *testing.T) {
	b := NewSignal(0)
	var log []string
	NewEffect(func() {
		_ = b.Get()
		log = append(log, "reader")
	})
	log = nil
	NewEffect(func() {
		log = append(log, "writer-start")
		b.Set(1)
		log = append(log, "writer-end")
	})
	want := []string{"writer-start", "writer-end", "reader"}
	if !slices.Equal(log, want) {
		t.Fatalf("write order = %v, want %v", log, want)
	}
}

func TestBindWriteReadsAreNotTracked(t *testing.T) {
	a := NewSignal(0)
	b := NewSignal(0)
	reads, writes := 0, 0
	Bind(func() int {
		reads++
		return a.Get()
	}, func(int) {
		writes++
		_ = b.Get()
	})
	if reads != 1 || writes != 1 {
		t.Fatalf("initial bind: reads=%d writes=%d", reads, writes)
	}
	b.Set(5)
	if reads != 1 || writes != 1 {
		t.Fatalf("write-side read tracked: reads=%d writes=%d", reads, writes)
	}
	a.Set(1)
	if reads != 2 || writes != 2 {
		t.Fatalf("read-side update missed: reads=%d writes=%d", reads, writes)
	}
}

func TestEffectPanicRestoresScheduler(t *testing.T) {
	s := NewSignal(0)
	runs, panics := 0, 0
	NewEffect(func() {
		v := s.Get()
		runs++
		if v < 0 {
			panics++
			panic("boom")
		}
	})
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		s.Set(-1)
	}()
	if runs != 2 || panics != 1 {
		t.Fatalf("after panic: runs=%d panics=%d, want 2 and 1", runs, panics)
	}
	s.Set(1)
	if runs != 3 {
		t.Fatalf("effect did not recover after panic: runs=%d, want 3", runs)
	}
}

func TestMemoWithoutReadersStaysLazy(t *testing.T) {
	s := NewSignal(0)
	computes := 0
	m := NewMemo(func() int {
		computes++
		return s.Get() * 2
	})
	if got := m.Peek(); got != 0 || computes != 1 {
		t.Fatalf("initial peek: value=%d computes=%d", got, computes)
	}
	s.Set(5)
	if computes != 1 {
		t.Fatalf("memo computed with no readers: computes=%d, want 1", computes)
	}
	if got := m.Peek(); got != 10 || computes != 2 {
		t.Fatalf("lazy peek after set: value=%d computes=%d", got, computes)
	}
	seen := 0
	eff := NewEffect(func() { seen = m.Get() })
	s.Set(6)
	if computes != 3 || seen != 12 {
		t.Fatalf("with reader: computes=%d seen=%d, want 3 and 12", computes, seen)
	}
	eff.Stop()
	s.Set(7)
	if computes != 3 {
		t.Fatalf("memo computed after its last reader stopped: computes=%d, want 3", computes)
	}
	if got := m.Peek(); got != 14 || computes != 4 {
		t.Fatalf("final peek: value=%d computes=%d, want 14 and 4", got, computes)
	}
}

func TestMemoNilEqualRecomputes(t *testing.T) {
	s := NewSignal(0)
	m := NewMemoFunc(func() int { return s.Get() }, nil)
	if got := m.Peek(); got != 0 {
		t.Fatalf("initial = %d", got)
	}
	s.Set(1)
	if got := m.Peek(); got != 1 {
		t.Fatalf("after set = %d", got)
	}
}

func TestReactiveStyleLayersKeepDeclarationOrder(t *testing.T) {
	red, green, blue := RGB(255, 0, 0), RGB(0, 255, 0), RGB(0, 0, 255)
	sig := NewSignal(red)
	view := func() {
		Column().Fill().Children(func() {
			Column().Key("box").Width(100).Height(50).Background(sig).Background(blue)
		})
	}
	tt := NewTester(view, 300, 200)
	box := tt.FindKey("box")
	if c, ok := rectColor(tt.Scene(), box.abs); !ok || c != blue {
		t.Fatalf("initial background = %+v (painted %v), want %+v", c, ok, blue)
	}
	sig.Set(green)
	if c, ok := rectColor(tt.Scene(), box.abs); !ok || c != blue {
		t.Fatalf("earlier reactive layer overrode later attr: %+v (painted %v), want %+v", c, ok, blue)
	}

	sig2 := NewSignal(blue)
	view2 := func() {
		Column().Fill().Children(func() {
			Column().Key("box").Width(100).Height(50).Background(red).Background(sig2)
		})
	}
	tt2 := NewTester(view2, 300, 200)
	box2 := tt2.FindKey("box")
	sig2.Set(green)
	if c, ok := rectColor(tt2.Scene(), box2.abs); !ok || c != green {
		t.Fatalf("later reactive layer not applied: %+v (painted %v), want %+v", c, ok, green)
	}
}

func TestThemeColorTokensMatchFields(t *testing.T) {
	th := Theme{
		Background: RGB(1, 2, 3), Surface: RGB(4, 5, 6), SurfaceAlt: RGB(7, 8, 9),
		Text: RGB(10, 11, 12), Muted: RGB(13, 14, 15), OnAccent: RGB(16, 17, 18),
		Accent: RGB(19, 20, 21), AccentHover: RGB(22, 23, 24), AccentPressed: RGB(25, 26, 27),
		Border: RGB(28, 29, 30), Hover: RGB(31, 32, 33), Pressed: RGB(34, 35, 36),
		Field: RGB(37, 38, 39), Track: RGB(40, 41, 42), Focus: RGB(43, 44, 45),
		CheckMark: RGB(46, 47, 48), Error: RGB(49, 50, 51),
	}
	cases := []struct {
		token ThemeColor
		field Color
	}{
		{ThemeBackground, th.Background}, {ThemeSurface, th.Surface}, {ThemeSurfaceAlt, th.SurfaceAlt},
		{ThemeText, th.Text}, {ThemeMuted, th.Muted}, {ThemeOnAccent, th.OnAccent},
		{ThemeAccent, th.Accent}, {ThemeAccentHover, th.AccentHover}, {ThemeAccentPressed, th.AccentPressed},
		{ThemeBorder, th.Border}, {ThemeHover, th.Hover}, {ThemePressed, th.Pressed},
		{ThemeField, th.Field}, {ThemeTrack, th.Track}, {ThemeFocus, th.Focus},
		{ThemeCheckMark, th.CheckMark}, {ThemeError, th.Error},
	}
	for _, tc := range cases {
		if got := th.color(tc.token); got != tc.field {
			t.Fatalf("ThemeColor %d = %+v, want %+v", tc.token, got, tc.field)
		}
	}
}

func TestThemeRuntimeRethemesExistingEngines(t *testing.T) {
	old := DefaultTheme
	defer SetTheme(old)
	SetTheme(old)

	checked := NewSignal(false)
	volume := NewSignal(50.0)
	view := func() {
		Column().Fill().Children(func() {
			PrimaryButton("go").Key("go")
			Checkbox(checked, "check").Key("check")
			Slider(volume, 0, 100).Key("slider")
		})
	}
	tt := NewTester(view, 240, 160)
	btn := tt.FindKey("go")
	if c, ok := rectColor(tt.Scene(), btn.abs); !ok || c != old.Accent {
		t.Fatalf("initial primary = %+v (painted %v), want %+v", c, ok, old.Accent)
	}
	x, y := btn.abs.X+btn.abs.W/2, btn.abs.Y+btn.abs.H/2
	tt.Move(x, y)
	if c, ok := rectColor(tt.Scene(), btn.abs); !ok || c != old.AccentHover {
		t.Fatalf("initial primary hover = %+v (painted %v), want %+v", c, ok, old.AccentHover)
	}
	gen := tt.Engine().layoutGen
	SetTheme(DarkTheme)
	scene := tt.Scene()
	if tt.Engine().layoutGen != gen {
		t.Fatal("global theme change reran layout")
	}
	if c, ok := rectColor(scene, btn.abs); !ok || c != DarkTheme.AccentHover {
		t.Fatalf("existing hovered primary = %+v (painted %v), want dark %+v", c, ok, DarkTheme.AccentHover)
	}
	if !sceneHasRectColor(scene, 18, 18, DarkTheme.Field) {
		t.Fatal("existing checkbox box did not follow the new theme")
	}
	if !sceneHasRectColor(scene, -1, 4, DarkTheme.Track) {
		t.Fatal("existing slider track did not follow the new theme")
	}
	if !sceneHasRectColor(scene, 240, 160, DarkTheme.Background) {
		t.Fatal("existing root background did not follow the new theme")
	}

	tt2 := NewTester(view, 240, 160)
	btn2 := tt2.FindKey("go")
	if c, ok := rectColor(tt2.Scene(), btn2.abs); !ok || c != DarkTheme.Accent {
		t.Fatalf("new primary = %+v (painted %v), want dark %+v", c, ok, DarkTheme.Accent)
	}
	if !sceneHasRectColor(tt2.Scene(), 18, 18, DarkTheme.Field) {
		t.Fatal("new checkbox box did not use the dark theme")
	}
	if !sceneHasRectColor(tt2.Scene(), -1, 4, DarkTheme.Track) {
		t.Fatal("new slider track did not use the dark theme")
	}
}

func TestGenericThemeColorAttrs(t *testing.T) {
	old := DefaultTheme
	defer SetTheme(old)
	SetTheme(old)
	tt := NewTester(func() {
		Column().Fill().Style(Background(ThemeSurface)).Children(func() {
			Text("x").Key("x").Style(Foreground(ThemeMuted))
			Column().Key("box").Style(Background(ThemeSurfaceAlt), Border(1, ThemeBorder))
		})
	}, 200, 100)
	tt.Engine().SetTheme(DarkTheme)
	scene := tt.Scene()
	if !sceneHasColor(scene, DarkTheme.Surface) {
		t.Fatal("Background(ThemeSurface) did not follow the dark theme")
	}
	if !sceneHasKindColor(scene, OpText, DarkTheme.Muted) {
		t.Fatal("Foreground(ThemeMuted) did not follow the dark theme")
	}
	if !sceneHasKindColor(scene, OpStrokeRect, DarkTheme.Border) {
		t.Fatal("Border(1, ThemeBorder) did not follow the dark theme")
	}
}

func TestThemeTokensAndExplicitOverrides(t *testing.T) {
	old := DefaultTheme
	defer SetTheme(old)
	SetTheme(old)
	custom := NewSignal(RGB(12, 34, 56))
	show := NewSignal(false)
	tt := NewTester(func() {
		Column().Fill().Background(ThemeSurface).Children(func() {
			Text("token").Key("token").Foreground(ThemeMuted)
			Text("fixed").Key("fixed").Foreground(old.Accent)
			Text("reactive").Key("reactive").Foreground(custom)
			PrimaryButton("go").Key("go")
			Show(show, func() { PrimaryButton("late").Key("late") })
		})
	}, 240, 180)
	eng := tt.Engine()
	gen := eng.layoutGen
	eng.SetTheme(DarkTheme)
	scene := tt.Scene()
	if DefaultTheme != old {
		t.Fatal("Engine.SetTheme changed the global default theme")
	}
	if eng.layoutGen != gen {
		t.Fatal("Engine.SetTheme reran layout")
	}
	if !sceneHasKindColor(scene, OpText, DarkTheme.Muted) {
		t.Fatal("ThemeMuted token did not resolve to the dark theme")
	}
	if !sceneHasKindColor(scene, OpText, old.Accent) {
		t.Fatal("explicit foreground color was overwritten by theming")
	}
	if !sceneHasKindColor(scene, OpText, RGB(12, 34, 56)) {
		t.Fatal("reactive foreground binding was overwritten by theming")
	}
	if !sceneHasColor(scene, DarkTheme.Surface) {
		t.Fatal("ThemeSurface token did not resolve to the dark theme")
	}
	goBtn := tt.FindKey("go")
	if c, ok := rectColor(scene, goBtn.abs); !ok || c != DarkTheme.Accent {
		t.Fatalf("engine-themed primary = %+v (painted %v), want dark %+v", c, ok, DarkTheme.Accent)
	}
	custom.Set(RGB(65, 43, 21))
	scene = tt.Scene()
	if !sceneHasKindColor(scene, OpText, RGB(65, 43, 21)) {
		t.Fatal("reactive foreground stopped updating after theme change")
	}
	show.Set(true)
	scene = tt.Scene()
	late := tt.FindKey("late")
	if late == nil {
		t.Fatal("late Show branch not built")
	}
	if c, ok := rectColor(scene, late.abs); !ok || c != DarkTheme.Accent {
		t.Fatalf("late primary = %+v (painted %v), want dark %+v", c, ok, DarkTheme.Accent)
	}
}

func sceneHasRectColor(s Scene, w, h float64, color Color) bool {
	for _, op := range s.Ops {
		if op.Kind == OpRect && (w < 0 || op.Rect.W == w) && op.Rect.H == h && op.Color == color {
			return true
		}
	}
	return false
}

func TestStackAlignStretchAndJustify(t *testing.T) {
	view := func() {
		Stack().Width(240).Height(120).Align(AlignStretch).Justify(JustifyCenter).Children(func() {
			Column().Key("child").Height(50)
		})
	}
	tt := NewTester(view, 300, 200)
	child := tt.FindKey("child")
	if child.abs.W != 240 || child.abs.H != 50 || child.abs.Y != 35 {
		t.Fatalf("stack stretch child = %+v, want W=240 H=50 Y=35", child.abs)
	}
}

func TestAutoParentFillChildrenKeepNaturalSize(t *testing.T) {
	view := func() {
		Column().Fill().Children(func() {
			Column().Key("parent").Children(func() {
				Column().Key("small").Height(FillDim).Children(func() { Text("a") })
				Column().Key("large").Height(FillDim).Children(func() { Column().Height(100) })
			})
		})
	}
	tt := NewTester(view, 200, 300)
	small, large := tt.FindKey("small"), tt.FindKey("large")
	if small.abs.H >= 50 || large.abs.H != 100 {
		t.Fatalf("auto parent fills: small=%+v large=%+v, want natural heights", small.abs, large.abs)
	}
}

func TestPostRunsOnPumpInOrder(t *testing.T) {
	tt := NewTester(func() {}, 10, 10)
	var order []string
	if !Post(func() { order = append(order, "a") }) {
		t.Fatal("Post rejected work")
	}
	Post(func() {
		order = append(order, "b")
		Post(func() { order = append(order, "c") })
	})
	if len(order) != 0 {
		t.Fatalf("Post ran inline: %v", order)
	}
	tt.Pump()
	if want := []string{"a", "b", "c"}; !slices.Equal(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
}

func TestPostFromGoroutineRunsOnPump(t *testing.T) {
	label := NewSignal(0)
	view := func() { Textf("%d", label).Key("label") }
	tt := NewTester(view, 120, 40)
	posted := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		Post(func() {
			label.Set(7)
			close(posted)
		})
	}()
	<-done
	select {
	case <-posted:
		t.Fatal("posted work ran on the background goroutine")
	default:
	}
	tt.Pump()
	<-posted
	if !tt.HasText("7") {
		t.Fatalf("scene did not reflect posted update: %v", tt.Texts())
	}
}

func TestEnginePostAndClose(t *testing.T) {
	count := NewSignal(0)
	view := func() { Textf("%d", count).Key("count") }
	tt := NewTester(view, 100, 40)
	eng := tt.Engine()
	if !eng.Post(func() { count.Set(1) }) {
		t.Fatal("Engine.Post rejected work before close")
	}
	tt.Pump()
	if got := tt.FindKey("count").text; got != "1" {
		t.Fatalf("after pump text=%q, want 1", got)
	}
	eng.Close()
	if eng.Post(func() { count.Set(2) }) {
		t.Fatal("Engine.Post accepted work after close")
	}
	count.Set(2)
	if got := tt.FindKey("count").text; got != "1" {
		t.Fatalf("binding survived Engine.Close: text=%q", got)
	}
}

func TestNodeBoundsExposed(t *testing.T) {
	view := func() {
		Column().Fill().Pad(10).Children(func() {
			Column().Key("box").Width(120).Height(40)
		})
	}
	tt := NewTester(view, 200, 100)
	b := tt.FindKey("box").Bounds()
	if b.X != 10 || b.Y != 10 || b.W != 120 || b.H != 40 {
		t.Fatalf("bounds = %+v, want {10 10 120 40}", b)
	}
}

func TestEachKeyedReuseReorderAndRebuild(t *testing.T) {
	type item struct {
		ID    int
		Label string
	}
	items := NewSignalFunc([]item{{ID: 1, Label: "a"}, {ID: 2, Label: "b"}}, slices.Equal)
	var built []int
	nodes := make(map[int]*Node)
	view := func() {
		Column().Fill().Children(func() {
			Each(items, func(v item) int { return v.ID }, func(v item) {
				built = append(built, v.ID)
				nodes[v.ID] = Text(v.Label).Key(fmt.Sprintf("item-%d", v.ID))
			})
		})
	}
	tt := NewTester(view, 240, 200)
	if want := []int{1, 2}; !slices.Equal(built, want) {
		t.Fatalf("initial builds = %v, want %v", built, want)
	}
	row1, row2 := nodes[1], nodes[2]
	items.Set([]item{{ID: 2, Label: "b"}, {ID: 1, Label: "a2"}, {ID: 3, Label: "c"}})
	if want := []int{1, 2, 1, 3}; !slices.Equal(built, want) {
		t.Fatalf("after update builds = %v, want %v", built, want)
	}
	if nodes[2] != row2 {
		t.Fatal("unchanged keyed row was rebuilt")
	}
	if nodes[1] == row1 {
		t.Fatal("changed item under the same key reused its row")
	}
	if row1.Bounds() != (Rect{}) {
		t.Fatalf("detached row bounds = %+v, want zero", row1.Bounds())
	}
	if got, want := tt.Texts(), []string{"b", "a2", "c"}; !slices.Equal(got, want) {
		t.Fatalf("texts = %v, want %v", got, want)
	}
	y2, y1, y3 := nodes[2].Bounds().Y, nodes[1].Bounds().Y, nodes[3].Bounds().Y
	if !(y2 < y1 && y1 < y3) {
		t.Fatalf("row order Y = %v, %v, %v; want 2 before 1 before 3", y2, y1, y3)
	}
	items.Set(nil)
	tt.Pump()
	if got := tt.Texts(); len(got) != 0 {
		t.Fatalf("texts after clear = %v, want empty", got)
	}
	if row2.Bounds() != (Rect{}) {
		t.Fatalf("removed row bounds = %+v, want zero", row2.Bounds())
	}
}

func TestEachReactiveSourceAndRowDisposal(t *testing.T) {
	all := []string{"a", "b", "c"}
	showAll := NewSignal(false)
	count := NewSignal(0)
	made := 0
	view := func() {
		Column().Fill().Children(func() {
			Each(func() []string {
				if showAll.Get() {
					return all
				}
				return all[:1]
			}, func(s string) string { return s }, func(s string) {
				made++
				Column().Key("row-" + s).Children(func() {
					Text(s)
					Textf("%d", count)
				})
			})
		})
	}
	tt := NewTester(view, 240, 200)
	if made != 1 {
		t.Fatalf("initial rows = %d, want 1", made)
	}
	showAll.Set(true)
	tt.Pump()
	if made != 3 {
		t.Fatalf("rows after expand = %d, want 3", made)
	}
	if got, want := tt.Texts(), []string{"a", "0", "b", "0", "c", "0"}; !slices.Equal(got, want) {
		t.Fatalf("expanded texts = %v, want %v", got, want)
	}
	showAll.Set(false)
	tt.Pump()
	count.Set(1)
	tt.Pump()
	if got, want := tt.Texts(), []string{"a", "1"}; !slices.Equal(got, want) {
		t.Fatalf("after shrink texts = %v, want %v", got, want)
	}
	if tt.FindKey("row-b") != nil {
		t.Fatal("removed row is still in the tree")
	}
}

func TestEachPlainSliceBuildsOnce(t *testing.T) {
	view := func() {
		Column().Fill().Children(func() {
			Each([]string{"x", "y"}, func(s string) string { return s }, func(s string) {
				Text(s)
			})
		})
	}
	tt := NewTester(view, 160, 120)
	if got, want := tt.Texts(), []string{"x", "y"}; !slices.Equal(got, want) {
		t.Fatalf("texts = %v, want %v", got, want)
	}
}

func TestScrollOffsetsClipsAndSticks(t *testing.T) {
	show := NewSignal(false)
	view := func() {
		Column().Fill().Children(func() {
			Scroll().Key("scroll").Fill().Gap(10).Children(func() {
				Column().Key("first").Height(60)
				Column().Key("second").Height(60)
				Show(show, func() {
					Column().Key("third").Height(60)
				})
			})
		})
	}
	tt := NewTester(view, 200, 100)
	scroll := tt.FindKey("scroll")
	first, second := tt.FindKey("first"), tt.FindKey("second")
	if scroll.ScrollOffset() != 0 || first.Bounds().Y != 0 || second.Bounds().Y != 70 {
		t.Fatalf("initial scroll=%v first=%+v second=%+v", scroll.ScrollOffset(), first.Bounds(), second.Bounds())
	}
	scene := tt.Scene()
	clips := 0
	unclips := 0
	for _, op := range scene.Ops {
		switch op.Kind {
		case OpClip:
			clips++
			if op.Rect != scroll.contentRect() {
				t.Fatalf("clip rect = %+v, want %+v", op.Rect, scroll.contentRect())
			}
		case OpUnclip:
			unclips++
		}
	}
	if clips != 1 || unclips != 1 {
		t.Fatalf("clip ops = %d/%d, want 1/1", clips, unclips)
	}

	// The hidden Show is a layout-transparent fragment: when empty it adds
	// neither height nor an extra Gap, so scrollMax is (60+10+60)-100 = 30.
	scroll.ScrollToBottom()
	tt.Scene()
	if got := scroll.ScrollOffset(); got != 30 {
		t.Fatalf("bottom offset = %v, want 30", got)
	}
	if got := first.Bounds().Y; got != -30 {
		t.Fatalf("first Y at bottom = %v, want -30", got)
	}
	show.Set(true)
	tt.Scene()
	if got := scroll.ScrollOffset(); got != 100 {
		t.Fatalf("follow offset = %v, want 100", got)
	}
	if got := tt.FindKey("third").Bounds().Y; got != 40 {
		t.Fatalf("third Y at bottom = %v, want 40", got)
	}

	if !tt.ScrollKey("scroll", -20) {
		t.Fatal("ScrollKey returned false")
	}
	if got := scroll.ScrollOffset(); got != 80 {
		t.Fatalf("wheel up offset = %v, want 80", got)
	}
	show.Set(false)
	tt.Scene()
	if got := scroll.ScrollOffset(); got != 30 {
		t.Fatalf("clamped offset = %v, want 30 (hidden Show contributes no height or gap)", got)
	}
}

func TestWrapWrapsWordsCJKAndNewlines(t *testing.T) {
	view := func() {
		Column().Width(60).Children(func() {
			Wrap("aaa bbb ccc").Key("w1")
			Wrap("中文测试").Key("w2").Width(30)
			Wrap("x\ny").Key("w3")
		})
	}
	tt := NewTester(view, 200, 150)
	w1, w2, w3 := tt.FindKey("w1"), tt.FindKey("w2"), tt.FindKey("w3")
	if w1.Bounds().H != 30 || w2.Bounds().H != 30 || w3.Bounds().H != 30 {
		t.Fatalf("heights w1=%+v w2=%+v w3=%+v, want 30 each", w1.Bounds(), w2.Bounds(), w3.Bounds())
	}
	if w2.Bounds().W != 30 {
		t.Fatalf("w2 width = %v, want 30", w2.Bounds().W)
	}
	want := []string{"aaa bbb", "ccc", "中文", "测试", "x", "y"}
	if got := tt.Texts(); !slices.Equal(got, want) {
		t.Fatalf("wrapped texts = %v, want %v", got, want)
	}
}

func TestWrapReactiveAndCenter(t *testing.T) {
	txt := NewSignal("one two three")
	view := func() {
		Column().Fill().Children(func() {
			Center().Fill().Key("center").Children(func() {
				Wrap(txt).Key("wrap").Width(40)
			})
		})
	}
	tt := NewTester(view, 200, 100)
	b := tt.FindKey("wrap").Bounds()
	if b.W != 40 || b.H != 45 || b.X != 80 || b.Y != 27.5 {
		t.Fatalf("initial wrap bounds = %+v, want {80 27.5 40 45}", b)
	}
	if got, want := tt.Texts(), []string{"one", "two", "three"}; !slices.Equal(got, want) {
		t.Fatalf("initial wrapped texts = %v, want %v", got, want)
	}
	txt.Set("tiny")
	tt.Pump()
	b = tt.FindKey("wrap").Bounds()
	if b.W != 40 || b.H != 15 || b.X != 80 || b.Y != 42.5 {
		t.Fatalf("updated wrap bounds = %+v, want {80 42.5 40 15}", b)
	}
	if got, want := tt.Texts(), []string{"tiny"}; !slices.Equal(got, want) {
		t.Fatalf("updated wrapped texts = %v, want %v", got, want)
	}
}

func TestCenterChain(t *testing.T) {
	view := func() {
		Column().Fill().Children(func() {
			Column().Fill().Center().Children(func() {
				Column().Key("box").Width(40).Height(20)
			})
		})
	}
	tt := NewTester(view, 200, 100)
	if b := tt.FindKey("box").Bounds(); b.X != 80 || b.Y != 40 || b.W != 40 || b.H != 20 {
		t.Fatalf("centered box = %+v, want {80 40 40 20}", b)
	}
}

func TestTextAreaMultiLineEditingAndNavigation(t *testing.T) {
	text := NewSignal("abc\ndef")
	submitted := 0
	view := func() {
		Column().Fill().Children(func() {
			TextArea(text).Key("area").Width(120).Height(60).OnSubmit(func() { submitted++ })
		})
	}
	tt := NewTester(view, 200, 120)
	area := tt.FindKey("area")
	if !tt.ClickKey("area") {
		t.Fatal("ClickKey failed")
	}
	if area.text != "abc\ndef" {
		t.Fatalf("initial text = %q", area.text)
	}
	// Focus places the caret at the end; Home moves to the current line start.
	tt.Press("Home")
	tt.Type("X")
	if got := text.Peek(); got != "abc\nXdef" {
		t.Fatalf("after home+X: %q", got)
	}
	tt.Press("Up")
	tt.Type("Y")
	if got := text.Peek(); got != "aYbc\nXdef" {
		t.Fatalf("after up+Y: %q", got)
	}
	tt.Press("Down")
	tt.Type("Z")
	if got := text.Peek(); got != "aYbc\nXdZef" {
		t.Fatalf("after down+Z: %q", got)
	}
	tt.Press("Enter")
	if got := text.Peek(); got != "aYbc\nXdZ\nef" {
		t.Fatalf("after enter: %q", got)
	}
	tt.Press("Backspace")
	if got := text.Peek(); got != "aYbc\nXdZef" {
		t.Fatalf("after backspace: %q", got)
	}
	if submitted != 0 {
		t.Fatalf("plain Enter submitted: %d", submitted)
	}
	tt.Engine().HandleKey(KeyEvent{Key: "Enter", Mods: ModCmd})
	tt.Scene()
	if submitted != 1 || text.Peek() != "aYbc\nXdZef" {
		t.Fatalf("Cmd+Enter: submitted=%d text=%q", submitted, text.Peek())
	}
	clips, unclips := 0, 0
	for _, op := range tt.Scene().Ops {
		switch op.Kind {
		case OpClip:
			clips++
		case OpUnclip:
			unclips++
		}
	}
	if clips != 1 || unclips != 1 {
		t.Fatalf("textarea clip ops = %d/%d, want 1/1", clips, unclips)
	}
}

func TestTextAreaScrollsToCaretAndNaturalHeight(t *testing.T) {
	text := NewSignal("l1\nl2\nl3\nl4\nl5")
	view := func() {
		Column().Fill().Children(func() {
			TextArea(text).Key("area").Width(200).Height(45)
		})
	}
	tt := NewTester(view, 240, 120)
	tt.Press("Tab")
	area := tt.FindKey("area")
	if got := area.ScrollOffset(); got != 44 {
		t.Fatalf("caret at end scroll = %v, want 44", got)
	}
	for range 4 {
		tt.Press("Up")
	}
	if got := area.ScrollOffset(); got != 0 {
		t.Fatalf("caret back at top scroll = %v, want 0", got)
	}

	auto := NewSignal("one\ntwo\nthree\nfour\nfive")
	viewAuto := func() {
		Column().Fill().Children(func() {
			TextArea(auto).Key("auto").Width(160)
		})
	}
	tt2 := NewTester(viewAuto, 200, 200)
	h1 := tt2.FindKey("auto").Bounds().H
	auto.Set("one\ntwo\nthree\nfour\nfive\nsix\nseven")
	tt2.Pump()
	h2 := tt2.FindKey("auto").Bounds().H
	if h2-h1 != 30 {
		t.Fatalf("auto textarea height grew by %v, want 30 (2 extra lines)", h2-h1)
	}
}

type memoryClipboard struct{ text string }

func (c *memoryClipboard) ReadText() string   { return c.text }
func (c *memoryClipboard) WriteText(s string) { c.text = s }

func sceneHasColor(s Scene, color Color) bool {
	for _, op := range s.Ops {
		if op.Color == color {
			return true
		}
	}
	return false
}

func sceneHasKindColor(s Scene, kind OpKind, color Color) bool {
	for _, op := range s.Ops {
		if op.Kind == kind && op.Color == color {
			return true
		}
	}
	return false
}

func mustPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	fn()
}

func TestButtonKeyboardActivationAndFocusRing(t *testing.T) {
	clicks := 0
	view := func() {
		Column().Fill().Pad(10).Gap(8).Children(func() {
			Button("Save").Key("save").OnClick(func() { clicks++ })
			TextInput(NewSignal("")).Key("name")
		})
	}
	tt := NewTester(view, 240, 120)
	tt.Press("Tab")
	if tt.FocusedKey() != "save" {
		t.Fatalf("first Tab focused %q, want save", tt.FocusedKey())
	}
	if !sceneHasKindColor(tt.Scene(), OpStrokeRect, DefaultTheme.Focus) {
		t.Fatal("focused button has no focus ring")
	}
	tt.Press("Enter")
	if clicks != 1 {
		t.Fatalf("Enter click count = %d, want 1", clicks)
	}
	tt.Type(" ")
	if clicks != 2 {
		t.Fatalf("Space click count = %d, want 2", clicks)
	}
	tt.Press("Tab")
	if tt.FocusedKey() != "name" {
		t.Fatalf("Tab focused %q, want name", tt.FocusedKey())
	}
	tt.PressWithMods("Tab", ModShift)
	if tt.FocusedKey() != "save" {
		t.Fatalf("Shift+Tab focused %q, want save", tt.FocusedKey())
	}
	clicks = 0
	tt.ClickKey("name")
	tt.ClickKey("save")
	if tt.FocusedKey() != "save" || clicks != 1 {
		t.Fatalf("click focus=%q clicks=%d, want save and 1", tt.FocusedKey(), clicks)
	}
}

func TestPrimaryButtonFocusRingUsesOnAccent(t *testing.T) {
	view := func() {
		Column().Fill().Pad(10).Children(func() {
			PrimaryButton("Go").Key("go").OnClick(func() {})
		})
	}
	tt := NewTester(view, 200, 100)
	tt.Press("Tab")
	if tt.FocusedKey() != "go" {
		t.Fatalf("Tab focused %q, want go", tt.FocusedKey())
	}
	scene := tt.Scene()
	if !sceneHasKindColor(scene, OpStrokeRect, DefaultTheme.OnAccent) {
		t.Fatal("focused primary button has no OnAccent focus ring")
	}
	if sceneHasKindColor(scene, OpStrokeRect, DefaultTheme.Focus) {
		t.Fatal("focused primary button focus ring blends into Accent background")
	}
}

func TestDisabledControls(t *testing.T) {
	disabled := NewSignal(false)
	checked := NewSignal(false)
	volume := NewSignal(25.0)
	name := NewSignal("seed")
	clicks, submits, staticClicks := 0, 0, 0
	view := func() {
		Column().Fill().Pad(10).Gap(8).Children(func() {
			PrimaryButton("Go").Key("go").Style(Disabled(disabled)).OnClick(func() { clicks++ })
			TextInput(name).Key("in").Style(Disabled(disabled)).OnSubmit(func() { submits++ })
			Checkbox(checked, "Mute").Key("mute").Style(Disabled(disabled))
			Slider(volume, 0, 100).Key("slider").Style(Disabled(disabled))
			Button("Static").Key("static").Disabled().OnClick(func() { staticClicks++ })
		})
	}
	tt := NewTester(view, 320, 260)
	if !tt.ClickKey("in") {
		t.Fatal("ClickKey input failed")
	}
	tt.Type("A")
	tt.Press("Enter")
	if name.Peek() != "seedA" || submits != 1 {
		t.Fatalf("before disable name=%q submits=%d", name.Peek(), submits)
	}
	disabled.Set(true)
	tt.Pump()
	if tt.FocusedKey() != "" {
		t.Fatalf("focus survived disabling: %q", tt.FocusedKey())
	}
	tt.ClickKey("go")
	if clicks != 0 {
		t.Fatalf("disabled click fired: %d", clicks)
	}
	if tt.ClickText("Go") {
		t.Fatal("ClickText found a disabled button")
	}
	tt.ClickKey("in")
	tt.Type("X")
	tt.Press("Enter")
	if name.Peek() != "seedA" || submits != 1 {
		t.Fatalf("disabled input changed name=%q submits=%d", name.Peek(), submits)
	}
	tt.ClickKey("mute")
	if checked.Peek() {
		t.Fatal("disabled checkbox toggled")
	}
	tt.ClickKey("slider")
	if volume.Peek() != 25 {
		t.Fatalf("disabled slider changed to %v", volume.Peek())
	}
	tt.ClickKey("static")
	if staticClicks != 0 {
		t.Fatalf("statically disabled button fired: %d", staticClicks)
	}
	scene := tt.Scene()
	goBtn := tt.FindKey("go")
	if c, ok := rectColor(scene, goBtn.abs); !ok || c != DefaultTheme.SurfaceAlt {
		t.Fatalf("disabled primary background = %+v (painted %v), want %+v", c, ok, DefaultTheme.SurfaceAlt)
	}
	if !sceneHasKindColor(scene, OpText, DefaultTheme.Muted) {
		t.Fatal("disabled controls did not paint muted text")
	}
	tt.Press("Tab")
	if tt.FocusedKey() != "" {
		t.Fatalf("Tab focused disabled control %q", tt.FocusedKey())
	}
	disabled.Set(false)
	tt.Pump()
	tt.ClickKey("go")
	if clicks != 1 {
		t.Fatalf("re-enabled click = %d, want 1", clicks)
	}
	tt.ClickKey("in")
	tt.Type("!")
	if name.Peek() != "seedA!" {
		t.Fatalf("re-enabled input = %q", name.Peek())
	}
}

func TestHexRejectsMalformed(t *testing.T) {
	valid := []struct {
		in   string
		want Color
	}{
		{in: "#ff0000", want: RGBA(255, 0, 0, 255)},
		{in: "#00FF80C0", want: RGBA(0, 255, 128, 192)},
	}
	for _, tc := range valid {
		if got := Hex(tc.in); got != tc.want {
			t.Fatalf("Hex(%q) = %+v, want %+v", tc.in, got, tc.want)
		}
	}
	for _, in := range []string{"", "ffffff", "#12345", "#gggggg", "#12345g", "#1234567", "#12345678g", "#123456789"} {
		if got := Hex(in); got != ColorClear {
			t.Fatalf("Hex(%q) = %+v, want clear", in, got)
		}
	}
}

func TestBuilderContextPanicRestore(t *testing.T) {
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Column().Key("parent").Children(func() { Text("before") })
		})
	}, 200, 100)
	parent := tt.FindKey("parent")
	if parent == nil {
		t.Fatal("parent not found")
	}
	beforeBuilder, beforeOwner := curBuilder, currentOwner
	mustPanic(t, func() {
		parent.Children(func() { panic("children boom") })
	})
	if curBuilder != beforeBuilder || currentOwner != beforeOwner {
		t.Fatal("Children panic left builder context corrupted")
	}
	parent.Children(func() { Text("after").Key("after") })
	if tt.FindKey("after") == nil {
		t.Fatal("builder context unusable after Children panic recovery")
	}
}

func TestDynamicPanicRollback(t *testing.T) {
	t.Run("show", func(t *testing.T) {
		show := NewSignal(false)
		fail := false
		tt := NewTester(func() {
			Column().Fill().Children(func() {
				Show(show, func() {
					Text("on").Key("on")
					if fail {
						panic("show render")
					}
				}, func() {
					Text("off").Key("off")
				})
			})
		}, 200, 100)
		if tt.FindKey("off") == nil {
			t.Fatal("initial false branch missing")
		}
		beforeBuilder, beforeOwner := curBuilder, currentOwner
		fail = true
		mustPanic(t, func() { show.Set(true) })
		if curBuilder != beforeBuilder || currentOwner != beforeOwner {
			t.Fatal("Show panic left builder context corrupted")
		}
		if tt.FindKey("on") != nil {
			t.Fatal("Show panic left a partial new child attached")
		}
		fail = false
		show.Set(false)
		tt.Scene()
		if tt.FindKey("off") == nil || tt.FindKey("on") != nil {
			t.Fatal("Show did not retry after panic")
		}
		show.Set(true)
		tt.Scene()
		if tt.FindKey("on") == nil || tt.FindKey("off") != nil {
			t.Fatal("Show did not render true branch after recovery")
		}
	})
	t.Run("each", func(t *testing.T) {
		items := NewSignalFunc([]string{"a"}, slices.Equal)
		fail := false
		tt := NewTester(func() {
			Column().Fill().Children(func() {
				Each(items, func(s string) string { return s }, func(s string) {
					Text("row:" + s).Key("row:" + s)
					if fail && s == "b" {
						panic("row boom")
					}
				})
			})
		}, 200, 100)
		if tt.FindKey("row:a") == nil {
			t.Fatal("initial row missing")
		}
		beforeBuilder, beforeOwner := curBuilder, currentOwner
		fail = true
		mustPanic(t, func() { items.Set([]string{"c", "b"}) })
		if curBuilder != beforeBuilder || currentOwner != beforeOwner {
			t.Fatal("Each panic left builder context corrupted")
		}
		if tt.FindKey("row:a") == nil || tt.FindKey("row:c") != nil || tt.FindKey("row:b") != nil {
			t.Fatal("Each panic did not roll back new rows")
		}
		fail = false
		items.Set([]string{"a", "c", "b"})
		tt.Scene()
		if got, want := tt.Texts(), []string{"row:a", "row:c", "row:b"}; !slices.Equal(got, want) {
			t.Fatalf("after Each recovery texts = %v, want %v", got, want)
		}
	})
}

func TestMemoPanicRetries(t *testing.T) {
	source := NewSignal(1)
	computes := 0
	fail := true
	m := NewMemo(func() int {
		computes++
		v := source.Get()
		if fail && v == 2 {
			panic("memo boom")
		}
		return v * 2
	})
	if got := m.Peek(); got != 2 || computes != 1 {
		t.Fatalf("initial peek = %d computes=%d", got, computes)
	}
	source.Set(2)
	mustPanic(t, func() { _ = m.Get() })
	if computes != 2 {
		t.Fatalf("panic recompute count = %d, want 2", computes)
	}
	fail = false
	if got := m.Get(); got != 4 || computes != 3 {
		t.Fatalf("retry value=%d computes=%d, want 4 and 3", got, computes)
	}
}

func TestTextInputMouseCaretAndDragSelection(t *testing.T) {
	text := NewSignal("abcdef")
	tt := NewTester(func() {
		Column().Fill().Pad(20).Children(func() {
			TextInput(text).Key("in").Width(200)
		})
	}, 260, 100)
	clip := &memoryClipboard{}
	tt.Engine().SetClipboard(clip)
	in := tt.FindKey("in")
	cr := in.contentRect()
	midY := cr.Y + cr.H/2
	w := func(s string) float64 {
		return tt.e.measureText(s, in.st.FontSize, in.st.FontWeight).Width
	}
	tt.Click(cr.X+w("ab")+1, midY)
	if tt.FocusedKey() != "in" || in.caret != 2 || in.selAnchor != 2 {
		t.Fatalf("click caret=%d anchor=%d focus=%q, want 2,2,in", in.caret, in.selAnchor, tt.FocusedKey())
	}
	tt.Type("X")
	if text.Peek() != "abXcdef" {
		t.Fatalf("typed at clicked caret = %q, want abXcdef", text.Peek())
	}

	text.Set("abcdef")
	tt.Drag(cr.X+w("a")+1, midY, cr.X+w("abcd")+1, midY)
	if in.selAnchor != 1 || in.caret != 4 {
		t.Fatalf("drag selection anchor=%d caret=%d, want 1,4", in.selAnchor, in.caret)
	}
	tt.PressWithMods("c", ModCmd)
	if clip.text != "bcd" {
		t.Fatalf("dragged copy = %q, want bcd", clip.text)
	}
	tt.Type("Z")
	if text.Peek() != "aZef" {
		t.Fatalf("typed over drag selection = %q, want aZef", text.Peek())
	}
}

func TestTextAreaMouseCaretAndDragSelection(t *testing.T) {
	text := NewSignal("one\ntwo\nthree")
	tt := NewTester(func() {
		Column().Fill().Pad(20).Children(func() {
			TextArea(text).Key("area").Width(200).Height(120)
		})
	}, 260, 160)
	clip := &memoryClipboard{}
	tt.Engine().SetClipboard(clip)
	area := tt.FindKey("area")
	cr := area.contentRect()
	m := tt.e.measureText("x", area.st.FontSize, area.st.FontWeight)
	lineH := math.Ceil(m.Ascent + m.Descent)
	w := func(s string) float64 {
		return tt.e.measureText(s, area.st.FontSize, area.st.FontWeight).Width
	}
	tt.Click(cr.X+w("tw")+1, cr.Y+lineH*1.5)
	if tt.FocusedKey() != "area" || area.caret != 6 || area.selAnchor != 6 {
		t.Fatalf("area click caret=%d anchor=%d focus=%q, want 6,6,area", area.caret, area.selAnchor, tt.FocusedKey())
	}
	tt.Type("X")
	if text.Peek() != "one\ntwXo\nthree" {
		t.Fatalf("typed text = %q, want one\\ntwXo\\nthree", text.Peek())
	}

	text.Set("one\ntwo\nthree")
	tt.Drag(cr.X+w("t")+1, cr.Y+lineH*1.5, cr.X+w("thr")+1, cr.Y+lineH*2.5)
	if area.selAnchor != 5 || area.caret != 11 {
		t.Fatalf("area drag selection anchor=%d caret=%d, want 5,11", area.selAnchor, area.caret)
	}
	tt.PressWithMods("c", ModCmd)
	if clip.text != "wo\nthr" {
		t.Fatalf("area dragged copy = %q, want wo\\nthr", clip.text)
	}
	tt.Type("Z")
	if text.Peek() != "one\ntZee" {
		t.Fatalf("area typed over selection = %q, want one\\ntZee", text.Peek())
	}
}

func TestCheckboxSliderKeyboardFocus(t *testing.T) {
	checked := NewSignal(false)
	volume := NewSignal(50.0)
	tt := NewTester(func() {
		Column().Fill().Pad(10).Gap(8).Children(func() {
			Checkbox(checked, "Mute").Key("mute")
			Slider(volume, 0, 100).Key("volume")
			Button("Save").Key("save")
		})
	}, 260, 200)
	tt.Press("Tab")
	if tt.FocusedKey() != "mute" {
		t.Fatalf("first Tab focused %q, want mute", tt.FocusedKey())
	}
	if !sceneHasKindColor(tt.Scene(), OpStrokeRect, DefaultTheme.Focus) {
		t.Fatal("focused checkbox has no focus ring")
	}
	tt.Type(" ")
	if !checked.Peek() {
		t.Fatal("Space did not toggle checkbox")
	}
	tt.e.HandleKey(KeyEvent{Text: " ", Repeat: true})
	if !checked.Peek() {
		t.Fatal("repeated Space toggled checkbox")
	}
	tt.Press("Tab")
	if tt.FocusedKey() != "volume" {
		t.Fatalf("second Tab focused %q, want volume", tt.FocusedKey())
	}
	if !sceneHasKindColor(tt.Scene(), OpStrokeRect, DefaultTheme.Focus) {
		t.Fatal("focused slider has no focus ring")
	}
	tt.Press("Right")
	if got := volume.Peek(); got != 51 {
		t.Fatalf("Right volume = %v, want 51", got)
	}
	tt.Press("Left")
	if got := volume.Peek(); got != 50 {
		t.Fatalf("Left volume = %v, want 50", got)
	}
	tt.Press("Up")
	if got := volume.Peek(); got != 51 {
		t.Fatalf("Up volume = %v, want 51", got)
	}
	tt.Press("Down")
	if got := volume.Peek(); got != 50 {
		t.Fatalf("Down volume = %v, want 50", got)
	}
	tt.Press("End")
	if got := volume.Peek(); got != 100 {
		t.Fatalf("End volume = %v, want 100", got)
	}
	tt.Press("Right")
	if got := volume.Peek(); got != 100 {
		t.Fatalf("Right at max = %v, want 100", got)
	}
	tt.Press("Home")
	if got := volume.Peek(); got != 0 {
		t.Fatalf("Home volume = %v, want 0", got)
	}
	tt.Press("PageUp")
	if got := volume.Peek(); got != 10 {
		t.Fatalf("PageUp volume = %v, want 10", got)
	}
	tt.Press("PageDown")
	if got := volume.Peek(); got != 0 {
		t.Fatalf("PageDown volume = %v, want 0", got)
	}
	tt.Press("Tab")
	if tt.FocusedKey() != "save" {
		t.Fatalf("third Tab focused %q, want save", tt.FocusedKey())
	}
	tt.PressWithMods("Tab", ModShift)
	if tt.FocusedKey() != "volume" {
		t.Fatalf("Shift+Tab focused %q, want volume", tt.FocusedKey())
	}
	tt.ClickKey("mute")
	if checked.Peek() || tt.FocusedKey() != "mute" {
		t.Fatalf("checkbox click checked=%v focus=%q, want false and mute", checked.Peek(), tt.FocusedKey())
	}
	tt.ClickKey("volume")
	if tt.FocusedKey() != "volume" {
		t.Fatalf("slider click focus=%q, want volume", tt.FocusedKey())
	}
}

func TestTextInputSelectionAndClipboard(t *testing.T) {
	text := NewSignal("")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextInput(text).Key("in").FillWidth()
		})
	}, 240, 60)
	clip := &memoryClipboard{}
	tt.Engine().SetClipboard(clip)
	if !tt.ClickKey("in") {
		t.Fatal("ClickKey failed")
	}
	tt.Type("hello world")
	tt.PressWithMods("Home", ModShift)
	if !sceneHasColor(tt.Scene(), DefaultTheme.Accent.WithAlpha(0.25)) {
		t.Fatal("selected text has no highlight")
	}
	tt.PressWithMods("c", ModCmd)
	if clip.text != "hello world" {
		t.Fatalf("copied %q, want %q", clip.text, "hello world")
	}
	tt.PressWithMods("x", ModCmd)
	if got := text.Peek(); got != "" {
		t.Fatalf("after cut text = %q, want empty", got)
	}
	tt.PressWithMods("v", ModCmd)
	if got := text.Peek(); got != "hello world" {
		t.Fatalf("after paste text = %q, want %q", got, "hello world")
	}
	tt.PressWithMods("a", ModCmd)
	tt.Type("new")
	if got := text.Peek(); got != "new" {
		t.Fatalf("select-all replace text = %q, want new", got)
	}
	clip.text = "a\nb"
	tt.PressWithMods("a", ModCmd)
	tt.PressWithMods("v", ModCmd)
	if got := text.Peek(); got != "a b" {
		t.Fatalf("single-line paste normalized to %q, want %q", got, "a b")
	}
	tt.Press("End")
	tt.PressWithMods("Left", ModShift)
	tt.Type("Z")
	if got := text.Peek(); got != "a Z" {
		t.Fatalf("shift-left replace text = %q, want %q", got, "a Z")
	}
}

func TestTextInputCompositionAndCommit(t *testing.T) {
	text := NewSignal("hello")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextInput(text).Key("in").FillWidth()
		})
	}, 240, 60)
	if !tt.ClickKey("in") {
		t.Fatal("ClickKey failed")
	}
	eng := tt.Engine()
	eng.SetMarkedText("中")
	tt.Scene()
	if !tt.HasText("hello中") {
		t.Fatalf("preedit not painted: %v", tt.Texts())
	}
	if txt, caret, anchor, marked, ok := eng.FocusedTextState(); !ok || txt != "hello" || caret != 5 || anchor != 5 || marked != "中" {
		t.Fatalf("state = %q %d %d %q %v", txt, caret, anchor, marked, ok)
	}
	eng.SetMarkedText("中文")
	tt.Scene()
	if !tt.HasText("hello中文") {
		t.Fatalf("preedit update not painted: %v", tt.Texts())
	}
	if _, ok := eng.FocusedCaretRect(); !ok {
		t.Fatal("FocusedCaretRect failed")
	}
	eng.CommitText("中文")
	tt.Scene()
	if text.Peek() != "hello中文" || !tt.HasText("hello中文") {
		t.Fatalf("commit text=%q painted=%v", text.Peek(), tt.Texts())
	}
	// A composition replaces the current selection visually and on commit.
	text.Set("abc")
	tt.PressWithMods("a", ModCmd)
	eng.SetMarkedText("你")
	tt.Scene()
	if !tt.HasText("你") || tt.HasText("abc你") {
		t.Fatalf("preedit over selection = %v", tt.Texts())
	}
	eng.CommitText("你")
	tt.Scene()
	if text.Peek() != "你" {
		t.Fatalf("commit over selection = %q, want 你", text.Peek())
	}
}

func TestTextAreaCompositionAndUnmark(t *testing.T) {
	text := NewSignal("abc\ndef")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextArea(text).Key("area").Width(180).Height(70)
		})
	}, 220, 100)
	if !tt.ClickKey("area") {
		t.Fatal("ClickKey failed")
	}
	tt.PressWithMods("Home", ModShift)
	eng := tt.Engine()
	eng.SetMarkedText("中")
	tt.Scene()
	if got, want := tt.Texts(), []string{"abc", "中"}; !slices.Equal(got, want) {
		t.Fatalf("preedit lines = %v, want %v", got, want)
	}
	eng.CommitText("中")
	tt.Scene()
	if text.Peek() != "abc\n中" {
		t.Fatalf("commit = %q, want %q", text.Peek(), "abc\n中")
	}
	eng.SetMarkedText("x")
	eng.UnmarkText()
	tt.Scene()
	if got, want := tt.Texts(), []string{"abc", "中"}; !slices.Equal(got, want) {
		t.Fatalf("unmark display = %v, want %v", got, want)
	}
	if text.Peek() != "abc\n中" {
		t.Fatalf("unmark changed text: %q", text.Peek())
	}
}

func TestTextAreaFocusLossAndEmptyCommitRelayout(t *testing.T) {
	text := NewSignal("a\nb")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextArea(text).Key("area").Width(180).Height(45)
			Button("Done").Key("done")
		})
	}, 220, 120)
	if !tt.ClickKey("area") {
		t.Fatal("ClickKey area failed")
	}
	eng := tt.Engine()
	area := tt.FindKey("area")
	tt.PressWithMods("a", ModCmd)
	eng.SetMarkedText("1\n2\n3\n4\n5")
	tt.Scene()
	if got := area.ScrollOffset(); got == 0 {
		t.Fatal("long preedit did not scroll TextArea")
	}
	gen := eng.layoutGen
	tt.ClickKey("done")
	tt.Scene()
	if got := area.ScrollOffset(); got != 0 {
		t.Fatalf("focus loss scroll = %v, want 0", got)
	}
	if eng.layoutGen <= gen {
		t.Fatal("focus loss clearing preedit did not invalidate layout")
	}
	if got, want := tt.Texts(), []string{"a", "b", "Done"}; !slices.Equal(got, want) {
		t.Fatalf("after focus loss texts = %v, want %v", got, want)
	}

	if !tt.ClickKey("area") {
		t.Fatal("ClickKey area failed")
	}
	tt.PressWithMods("a", ModCmd)
	eng.SetMarkedText("1\n2\n3\n4\n5")
	tt.Scene()
	if got := area.ScrollOffset(); got == 0 {
		t.Fatal("second long preedit did not scroll TextArea")
	}
	gen = eng.layoutGen
	eng.CommitText("")
	tt.Scene()
	if got := area.ScrollOffset(); got != 0 {
		t.Fatalf("empty commit scroll = %v, want 0", got)
	}
	if eng.layoutGen <= gen {
		t.Fatal("empty commit clearing preedit did not invalidate layout")
	}
	if text.Peek() != "a\nb" {
		t.Fatalf("empty commit changed text to %q", text.Peek())
	}
}

func TestTextAreaSelectionAndClipboard(t *testing.T) {
	text := NewSignal("abc\ndef")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextArea(text).Key("area").Width(180).Height(70)
		})
	}, 220, 100)
	clip := &memoryClipboard{}
	tt.Engine().SetClipboard(clip)
	if !tt.ClickKey("area") {
		t.Fatal("ClickKey failed")
	}
	tt.PressWithMods("Home", ModShift)
	tt.PressWithMods("c", ModCmd)
	if clip.text != "def" {
		t.Fatalf("copied %q, want def", clip.text)
	}
	tt.PressWithMods("x", ModCmd)
	if got := text.Peek(); got != "abc\n" {
		t.Fatalf("after cut = %q, want %q", got, "abc\n")
	}
	clip.text = "1\n2"
	tt.PressWithMods("v", ModCmd)
	if got := text.Peek(); got != "abc\n1\n2" {
		t.Fatalf("after multiline paste = %q", got)
	}
	tt.PressWithMods("a", ModCmd)
	tt.Type("x")
	tt.Type("y")
	tt.PressWithMods("Left", ModShift)
	tt.Type("Z")
	if got := text.Peek(); got != "xZ" {
		t.Fatalf("shift-left replace = %q, want xZ", got)
	}
}

func TestScrollHitTestingRespectsViewport(t *testing.T) {
	clicks := 0
	view := func() {
		Column().Fill().Children(func() {
			Scroll().Key("scroll").Fill().Align(AlignStretch).Children(func() {
				Column().Key("top").Height(40).OnClick(func() { clicks++ })
				Column().Key("bottom").Height(200)
			})
		})
	}
	tt := NewTester(view, 200, 100)
	tt.Click(10, 20)
	if clicks != 1 {
		t.Fatalf("visible click count = %d, want 1", clicks)
	}
	scroll := tt.FindKey("scroll")
	scroll.ScrollTo(80)
	tt.Scene()
	tt.Click(10, -50)
	if clicks != 1 {
		t.Fatalf("click outside scroll viewport was dispatched: count=%d", clicks)
	}
	if top := tt.FindKey("top"); top.Bounds() != (Rect{X: 0, Y: -80, W: 200, H: 40}) {
		t.Fatalf("scrolled bounds = %+v", top.Bounds())
	}
}
