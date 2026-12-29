package data

import (
	"math"
	"slices"
	"testing"

	"github.com/amuluze/kite/ui"
)

func testNear(t *testing.T, label string, got, want, tol float64) {
	t.Helper()
	if math.IsNaN(got) || math.IsInf(got, 0) || math.Abs(got-want) > tol {
		t.Fatalf("%s = %v, want %v (tol %v)", label, got, want, tol)
	}
}

func testSplitter(t *testing.T, tt *ui.Tester, label string) ui.AXNode {
	t.Helper()
	found := tt.FindAX(ui.AXRoleSplitter, label)
	if len(found) != 1 {
		t.Fatalf("splitter %q count = %d, want 1", label, len(found))
	}
	return found[0]
}

func rectCenter(r ui.Rect) (float64, float64) {
	return r.X + r.W/2, r.Y + r.H/2
}

func TestColumnResizeDragClampKeyboardAndAX(t *testing.T) {
	widths := ui.ListValueFunc([]float64{120, 120, 100})
	var (
		root      *ui.Node
		callbacks [][]float64
	)
	tt := ui.NewTester(func() {
		root = ColumnResize(widths, ColumnResizeOptions{
			Labels:   []string{"Alpha", "Beta", "Gamma"},
			MinWidth: 48,
			Step:     10,
			OnResize: func(ws []float64) {
				callbacks = append(callbacks, append([]float64(nil), ws...))
			},
		})
	}, 460, 200)
	defer tt.Engine().Close()
	tt.Scene()

	rb := root.Bounds()
	testNear(t, "root width", rb.W, 340, 0.01)
	testNear(t, "root height", rb.H, ui.DefaultTheme.Metrics.ControlHeight, 0.01)
	for _, label := range []string{"Alpha", "Beta", "Gamma"} {
		if !tt.HasText(label) {
			t.Fatalf("missing column label %q", label)
		}
	}

	splitAlpha := testSplitter(t, tt, "Resize column Alpha")
	splitBeta := testSplitter(t, tt, "Resize column Beta")
	if got := len(tt.FindAX(ui.AXRoleSplitter, "")); got != 2 {
		t.Fatalf("splitter count = %d, want 2 (no trailing handle on last column)", got)
	}
	if !splitAlpha.Enabled || splitAlpha.Value != "120" {
		t.Fatalf("Alpha splitter AX = %+v, want enabled value 120", splitAlpha)
	}
	if !splitBeta.Enabled || splitBeta.Value != "120" {
		t.Fatalf("Beta splitter AX = %+v, want enabled value 120", splitBeta)
	}

	// Drag Alpha's separator +40: pair redistributes [120 120] -> [160 80].
	ax, ay := rectCenter(splitAlpha.Bounds)
	tt.Drag(ax, ay, ax+40, ay)
	if tt.Engine().PointerCapture() != nil {
		t.Fatal("pointer capture leaked after Alpha drag")
	}
	if got := widths.Peek(); !slices.Equal(got, []float64{160, 80, 100}) {
		t.Fatalf("widths after Alpha drag = %v, want [160 80 100]", got)
	}
	if len(callbacks) != 1 || !slices.Equal(callbacks[0], []float64{160, 80, 100}) {
		t.Fatalf("OnResize after Alpha drag = %v, want [[160 80 100]]", callbacks)
	}
	splitAlpha2 := testSplitter(t, tt, "Resize column Alpha")
	splitBeta2 := testSplitter(t, tt, "Resize column Beta")
	testNear(t, "Alpha handle moved by drag", splitAlpha2.Bounds.X-splitAlpha.Bounds.X, 40, 0.75)
	testNear(t, "Beta handle boundary unchanged", splitBeta2.Bounds.X, splitBeta.Bounds.X, 0.75)
	if splitAlpha2.Value != "160" || splitBeta2.Value != "80" {
		t.Fatalf("AX widths after drag = %q, %q, want 160, 80", splitAlpha2.Value, splitBeta2.Value)
	}

	// Drag Beta's separator far right: Beta grows, Gamma clamps at 48.
	bx, by := rectCenter(splitBeta2.Bounds)
	tt.Drag(bx, by, bx+500, by)
	if got := widths.Peek(); !slices.Equal(got, []float64{160, 132, 48}) {
		t.Fatalf("widths after right clamp = %v, want [160 132 48]", got)
	}
	splitBeta3 := testSplitter(t, tt, "Resize column Beta")
	if splitBeta3.Value != "132" {
		t.Fatalf("Beta AX value after clamp = %q, want 132", splitBeta3.Value)
	}
	if got := len(callbacks); got != 2 {
		t.Fatalf("OnResize call count after right clamp = %d, want 2", got)
	}

	// Drag Beta's separator far left: Beta clamps at 48, Gamma absorbs the pair.
	bx, by = rectCenter(splitBeta3.Bounds)
	tt.Drag(bx, by, bx-500, by)
	if got := widths.Peek(); !slices.Equal(got, []float64{160, 48, 132}) {
		t.Fatalf("widths after left clamp = %v, want [160 48 132]", got)
	}
	if got := len(callbacks); got != 3 {
		t.Fatalf("OnResize call count after left clamp = %d, want 3", got)
	}

	// Drag Alpha's separator far left: Alpha clamps at 48, Beta absorbs the pair.
	splitAlpha3 := testSplitter(t, tt, "Resize column Alpha")
	ax, ay = rectCenter(splitAlpha3.Bounds)
	tt.Drag(ax, ay, ax-500, ay)
	if got := widths.Peek(); !slices.Equal(got, []float64{48, 160, 132}) {
		t.Fatalf("widths after Alpha min clamp = %v, want [48 160 132]", got)
	}
	if got := len(callbacks); got != 4 {
		t.Fatalf("OnResize call count after Alpha min clamp = %d, want 4", got)
	}

	// A drag that stays clamped is a no-op: no signal write, no callback.
	splitAlpha4 := testSplitter(t, tt, "Resize column Alpha")
	ax, ay = rectCenter(splitAlpha4.Bounds)
	tt.Drag(ax, ay, ax-20, ay)
	if got := widths.Peek(); !slices.Equal(got, []float64{48, 160, 132}) {
		t.Fatalf("widths after clamped no-op = %v, want [48 160 132]", got)
	}
	if got := len(callbacks); got != 4 {
		t.Fatalf("clamped no-op fired OnResize: count %d, want 4", got)
	}

	// Focused separators resize with Left/Right (and Home/End extremes).
	if got := tt.FocusedKey(); got != columnResizeHandleKey(0) {
		t.Fatalf("drag should focus Alpha handle, focused = %q", got)
	}
	tt.Press("Right")
	if got := widths.Peek(); !slices.Equal(got, []float64{58, 150, 132}) {
		t.Fatalf("widths after Right = %v, want [58 150 132]", got)
	}
	tt.Press("Left")
	if got := widths.Peek(); !slices.Equal(got, []float64{48, 160, 132}) {
		t.Fatalf("widths after Left = %v, want [48 160 132]", got)
	}
	beforeCount := len(callbacks)
	tt.Press("Left")
	if got := widths.Peek(); !slices.Equal(got, []float64{48, 160, 132}) {
		t.Fatalf("widths after clamped Left = %v, want [48 160 132]", got)
	}
	if len(callbacks) != beforeCount {
		t.Fatalf("clamped Left fired OnResize: count %d, want %d", len(callbacks), beforeCount)
	}

	tt.Press("Tab")
	if got := tt.FocusedKey(); got != columnResizeHandleKey(1) {
		t.Fatalf("Tab should focus Beta handle, focused = %q", got)
	}
	tt.Press("Home")
	if got := widths.Peek(); !slices.Equal(got, []float64{48, 48, 244}) {
		t.Fatalf("widths after Home = %v, want [48 48 244]", got)
	}
	tt.Press("End")
	if got := widths.Peek(); !slices.Equal(got, []float64{48, 244, 48}) {
		t.Fatalf("widths after End = %v, want [48 244 48]", got)
	}

	// AX increment/decrement route through the separator's OnKey handler.
	eng := tt.Engine()
	target := testSplitter(t, tt, "Resize column Alpha").Target()
	if !eng.AccessibilityNodeAction(target, "increment") {
		t.Fatal("AX increment on Alpha separator failed")
	}
	if got := widths.Peek(); !slices.Equal(got, []float64{58, 234, 48}) {
		t.Fatalf("widths after AX increment = %v, want [58 234 48]", got)
	}
	if !eng.AccessibilityNodeAction(target, "decrement") {
		t.Fatal("AX decrement on Alpha separator failed")
	}
	if got := widths.Peek(); !slices.Equal(got, []float64{48, 244, 48}) {
		t.Fatalf("widths after AX decrement = %v, want [48 244 48]", got)
	}

	// External signal writes update layout and AX immediately.
	widths.Set([]float64{80, 140, 100})
	tt.Scene()
	testNear(t, "root width after external set", root.Bounds().W, 320, 0.01)
	if got := testSplitter(t, tt, "Resize column Alpha").Value; got != "80" {
		t.Fatalf("Alpha AX after external set = %q, want 80", got)
	}
	if got := testSplitter(t, tt, "Resize column Beta").Value; got != "140" {
		t.Fatalf("Beta AX after external set = %q, want 140", got)
	}

	// Semantic theme token paints update with the engine theme.
	eng.SetTheme(ui.DarkTheme)
	tt.Scene()
	foundDarkSurface := false
	for _, op := range tt.Scene().Ops {
		if op.Kind == ui.OpRect && op.Color == ui.DarkTheme.Surface {
			foundDarkSurface = true
			break
		}
	}
	if !foundDarkSurface {
		t.Fatal("dark theme surface token was not painted for ColumnResize")
	}
}

func TestColumnResizeDisabledAndFailurePaths(t *testing.T) {
	widths := ui.ListValueFunc([]float64{120, 120, 100})
	disabled := ui.NewSignal(true)
	count := 0
	tt := ui.NewTester(func() {
		ColumnResize(widths, ColumnResizeOptions{
			Labels:   []string{"Alpha", "Beta", "Gamma"},
			MinWidth: 48,
			Step:     10,
			Disabled: disabled,
			OnResize: func([]float64) { count++ },
		})
	}, 460, 200)
	defer tt.Engine().Close()
	tt.Scene()

	// Disabled from the start: no Tab focus, no pointer capture, no AX action.
	tt.Press("Tab")
	if got := tt.FocusedKey(); got != "" {
		t.Fatalf("disabled ColumnResize focused %q", got)
	}
	split := testSplitter(t, tt, "Resize column Alpha")
	if split.Enabled {
		t.Fatal("disabled splitter reported AX Enabled true")
	}
	cx, cy := rectCenter(split.Bounds)
	tt.Drag(cx, cy, cx+40, cy)
	if tt.Engine().PointerCapture() != nil {
		t.Fatal("disabled ColumnResize captured the pointer")
	}
	if got := widths.Peek(); !slices.Equal(got, []float64{120, 120, 100}) {
		t.Fatalf("disabled drag changed widths: %v", got)
	}
	if count != 0 {
		t.Fatalf("disabled drag fired OnResize %d times", count)
	}
	if tt.Engine().AccessibilityNodeAction(split.Target(), "increment") {
		t.Fatal("disabled splitter accepted AX increment")
	}
	tt.Press("Right")
	if got := widths.Peek(); !slices.Equal(got, []float64{120, 120, 100}) {
		t.Fatalf("disabled key changed widths: %v", got)
	}

	// Re-enable: Tab reaches the first separator and keys/drag work again.
	disabled.Set(false)
	tt.Scene()
	tt.Press("Tab")
	if got := tt.FocusedKey(); got != columnResizeHandleKey(0) {
		t.Fatalf("re-enabled Tab focused %q, want Alpha handle", got)
	}
	tt.Press("Right")
	if got := widths.Peek(); !slices.Equal(got, []float64{130, 110, 100}) {
		t.Fatalf("re-enabled Right changed widths to %v", got)
	}
	if count != 1 {
		t.Fatalf("re-enabled key OnResize count = %d, want 1", count)
	}

	// Disabling mid-drag releases capture and blocks further movement.
	split = testSplitter(t, tt, "Resize column Alpha")
	cx, cy = rectCenter(split.Bounds)
	eng := tt.Engine()
	eng.HandleMouseMove(cx, cy)
	eng.HandleMouseDown(cx, cy, 0)
	if eng.PointerCapture() != split.Target() {
		t.Fatalf("drag did not capture splitter: %p vs %p", eng.PointerCapture(), split.Target())
	}
	disabled.Set(true)
	tt.Scene()
	if eng.PointerCapture() != nil {
		t.Fatal("disabling did not release pointer capture")
	}
	eng.HandleMouseMove(cx+40, cy)
	tt.Scene()
	if got := widths.Peek(); !slices.Equal(got, []float64{130, 110, 100}) {
		t.Fatalf("move after disable changed widths: %v", got)
	}

	// Constructor failure paths.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("ColumnResize(nil) should panic")
			}
		}()
		ColumnResize(nil)
	}()
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("unsupported Disabled option should panic")
			}
		}()
		tt2 := ui.NewTester(func() {
			ColumnResize(ui.ListValueFunc([]float64{60, 60}), ColumnResizeOptions{Disabled: "yes"})
		}, 200, 80)
		_ = tt2
	}()
}

func TestColumnResizeSingleColumnAndNarrowPair(t *testing.T) {
	// A single column has no separators and cannot be dragged.
	widths := ui.ListValueFunc([]float64{90})
	var root *ui.Node
	tt := ui.NewTester(func() {
		root = ColumnResize(widths, ColumnResizeOptions{Labels: []string{"Only"}, MinWidth: 40})
	}, 300, 120)
	defer tt.Engine().Close()
	tt.Scene()
	if got := len(tt.FindAX(ui.AXRoleSplitter, "")); got != 0 {
		t.Fatalf("single column rendered %d separators, want 0", got)
	}
	if !tt.HasText("Only") {
		t.Fatal("single column label missing")
	}
	tt.Press("Tab")
	if tt.FocusedKey() != "" {
		t.Fatalf("single column unexpectedly focused %q", tt.FocusedKey())
	}
	tt.Drag(root.Bounds().X+85, root.Bounds().Y+10, root.Bounds().X+40, root.Bounds().Y+10)
	if got := widths.Peek(); !slices.Equal(got, []float64{90}) {
		t.Fatalf("single column drag changed widths: %v", got)
	}
	tt.Engine().Close()

	// Empty widths render an empty control without panicking.
	empty := ui.ListValueFunc([]float64{})
	tt2 := ui.NewTester(func() {
		root = ColumnResize(empty, ColumnResizeOptions{MinWidth: 40})
	}, 300, 120)
	defer tt2.Engine().Close()
	tt2.Scene()
	if got := len(tt2.FindAX(ui.AXRoleSplitter, "")); got != 0 {
		t.Fatalf("empty columns rendered %d separators", got)
	}
	if root.Bounds().W != 0 {
		t.Fatalf("empty columns width = %v, want 0", root.Bounds().W)
	}

	// Pair narrower than two minima: the minimum wins for both columns.
	narrow := ui.ListValueFunc([]float64{20, 20})
	tt3 := ui.NewTester(func() {
		root = ColumnResize(narrow, ColumnResizeOptions{
			Labels:   []string{"Left", "Right"},
			MinWidth: 40,
			Step:     10,
		})
	}, 300, 120)
	defer tt3.Engine().Close()
	tt3.Scene()
	split := testSplitter(t, tt3, "Resize column Left")
	cx, cy := rectCenter(split.Bounds)
	tt3.Drag(cx, cy, cx+10, cy)
	if got := narrow.Peek(); !slices.Equal(got, []float64{40, 40}) {
		t.Fatalf("narrow pair clamp = %v, want [40 40]", got)
	}
}
