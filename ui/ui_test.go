package ui

import (
	"fmt"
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
	tt := NewTester(func() {
		Column().Fill().Children(func() { Text("a") })
	}, 200, 100)
	first := tt.Scene()
	if len(first.Ops) == 0 {
		t.Fatal("empty scene")
	}
	snapshot := append([]Op(nil), first.Ops...)
	second := tt.Scene()
	if &first.Ops[0] == &second.Ops[0] {
		t.Fatal("consecutive scenes share one buffer")
	}
	if !slices.Equal(first.Ops, snapshot) {
		t.Fatal("the held scene changed while the next one was built")
	}
	third := tt.Scene()
	if &third.Ops[0] != &first.Ops[0] {
		t.Fatal("the third scene did not reuse the first scene's buffer")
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
