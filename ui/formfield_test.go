package ui

import (
	"testing"
)

func formFieldAXForTarget(snap []AXNode, target *Node) (AXNode, bool) {
	for _, ax := range snap {
		if ax.Target() == target {
			return ax, true
		}
	}
	return AXNode{}, false
}

func formFieldTextOp(t *testing.T, s Scene, text string) Op {
	t.Helper()
	for _, op := range s.Ops {
		if op.Kind == OpText && op.Text == text {
			return op
		}
	}
	t.Fatalf("scene text op %q not found in %d ops", text, len(s.Ops))
	return Op{}
}

func TestTitleThemeAndExplicitFontSize(t *testing.T) {
	var defT, fixedT *Node
	tt := NewTester(func() {
		Column().Children(func() {
			defT = Title("Heading")
			fixedT = Title("Fixed").FontSize(20)
		})
	}, 300, 200)
	defer tt.Engine().Close()

	th := tt.Engine().theme
	if defT.st.FontSize != th.Metrics.FontSizeTitle || defT.st.FontWeight != WeightBold {
		t.Fatalf("initial Title style: size=%v weight=%v", defT.st.FontSize, defT.st.FontWeight)
	}
	updated := *th
	updated.Metrics.FontSizeTitle = 34
	updated.Metrics.FontSizeCaption = 13
	tt.Engine().SetTheme(updated)
	if defT.st.FontSize != 34 {
		t.Fatalf("Title did not follow SetTheme FontSizeTitle: %v", defT.st.FontSize)
	}
	if fixedT.st.FontSize != 20 {
		t.Fatalf("explicit FontSize(20) overridden: %v", fixedT.st.FontSize)
	}
}

func TestFormFieldLayoutHelpAndMetricsTheme(t *testing.T) {
	th := DefaultTheme
	th.Metrics.SpaceXS = 4
	th.Metrics.SpaceLG = 20
	th.Metrics.FontSizeCaption = 12
	var defF, fixedF, lbl *Node
	tt := NewTester(func() {
		Column().Children(func() {
			defF = FormField("Name", Text("ctrl")).Key("ff")
			fixedF = FormField("Other", nil).Gap(10).Margin(0)
			lbl = defF.children[0]
		})
	}, 300, 240)
	defer tt.Engine().Close()
	tt.Engine().SetTheme(th)

	if defF.st.Gap != 4 || defF.st.MarginBottom != 20 {
		t.Fatalf("FormField default metrics: gap=%v marginBottom=%v", defF.st.Gap, defF.st.MarginBottom)
	}
	if lbl.st.FontSize != 12 || lbl.st.Foreground != th.Muted {
		t.Fatalf("label caption/muted mismatch: size=%v color=%+v want=%+v", lbl.st.FontSize, lbl.st.Foreground, th.Muted)
	}
	if fixedF.st.Gap != 10 || fixedF.st.MarginBottom != 0 {
		t.Fatalf("explicit Gap/Margin overridden: gap=%v mb=%v", fixedF.st.Gap, fixedF.st.MarginBottom)
	}

	th.Metrics.SpaceXS = 9
	th.Metrics.SpaceLG = 31
	th.Metrics.FontSizeCaption = 15
	tt.Engine().SetTheme(th)
	if defF.st.Gap != 9 || defF.st.MarginBottom != 31 {
		t.Fatalf("SetTheme metrics not applied to FormField: gap=%v mb=%v", defF.st.Gap, defF.st.MarginBottom)
	}
	if lbl.st.FontSize != 15 {
		t.Fatalf("SetTheme caption metric not applied to label: %v", lbl.st.FontSize)
	}
	if fixedF.st.Gap != 10 || fixedF.st.MarginBottom != 0 {
		t.Fatalf("SetTheme overwrote explicit Gap/Margin: %v %v", fixedF.st.Gap, fixedF.st.MarginBottom)
	}

	if defF.FieldHelp("hint").FieldHelp("") != defF || !tt.HasText("Name") || tt.HasText("hint") {
		t.Fatalf("unexpected help visibility: %v", tt.Texts())
	}
	defF.FieldHelp("helpful hint")
	tt.Scene()
	if !tt.HasText("helpful hint") {
		t.Fatal("FieldHelp text did not appear")
	}
	var helpNode *Node
	traverse(tt.Engine().Root(), func(nd *Node) {
		if helpNode == nil && nd.kind == kindText && nd.text == "helpful hint" {
			helpNode = nd
		}
	})
	if helpNode == nil || helpNode.st.FontSize != 15 || helpNode.st.Foreground != th.Muted {
		t.Fatalf("help text style mismatch: %+v", helpNode)
	}
	// Reactive signal help and superseding earlier string binding.
	hs := NewSignal("sig help")
	defF.FieldHelp(hs)
	tt.Scene()
	if !tt.HasText("sig help") {
		t.Fatal("signal FieldHelp did not appear")
	}
	defF.FieldHelp("")
	tt.Scene()
	if tt.HasText("helpful hint") || tt.HasText("sig help") {
		t.Fatal("clearing FieldHelp left stale text")
	}
	hs.Set("late help")
	tt.Scene()
	if tt.HasText("late help") {
		t.Fatal("older FieldHelp signal overwrote newer empty binding")
	}
}

func TestFormFieldErrorColorMarkerAXHintAndGeneration(t *testing.T) {
	errSig := NewSignal("")
	oldSig := NewSignal("stale one")
	var ff, ctrl *Node
	tt := NewTester(func() {
		Column().Children(func() {
			ctrl = TextInput(NewSignal("")).AccessibilityHint("original hint")
			ff = FormField("Email", ctrl).FieldError(oldSig)
		})
	}, 360, 240)
	defer tt.Engine().Close()

	eng := tt.Engine()
	th := ff.resolvedTheme()
	if !tt.HasText("stale one") {
		t.Fatal("initial signal error not displayed")
	}
	// Replace binding with a new signal; old signal must no longer win.
	ff.FieldError(errSig)
	errSig.Set("must be valid email")
	tt.Scene()
	if !tt.HasText("must be valid email") || !tt.HasText("!") {
		t.Fatalf("error text or marker missing: %v", tt.Texts())
	}
	oldSig.Set("changed stale value")
	tt.Scene()
	if tt.HasText("changed stale value") || tt.HasText("stale one") {
		t.Fatal("superseded FieldError signal overwrote current error")
	}
	if !tt.HasText("must be valid email") {
		t.Fatal("current error disappeared after stale signal update")
	}

	op := formFieldTextOp(t, tt.Scene(), "must be valid email")
	if op.Color != th.Error || op.FontSize != th.Metrics.FontSizeCaption {
		t.Fatalf("error text op color/size mismatch: color=%+v want=%+v size=%v", op.Color, th.Error, op.FontSize)
	}
	formFieldTextOp(t, tt.Scene(), "!")

	ax, ok := formFieldAXForTarget(eng.AccessibilitySnapshot(), ctrl)
	if !ok || ax.Hint != "must be valid email" {
		t.Fatalf("control AX hint = %+v (found=%v), want error hint", ax, ok)
	}

	// Error color follows SetTheme when token not explicitly frozen.
	custom := *th
	custom.Error = Hex("#123456")
	eng.SetTheme(custom)
	if got := formFieldTextOp(t, tt.Scene(), "must be valid email"); got.Color != custom.Error {
		t.Fatalf("SetTheme error color not reflected: %+v want %+v", got.Color, custom.Error)
	}

	// Clearing restores original hint and hides error row and marker.
	errSig.Set("")
	tt.Scene()
	if tt.HasText("must be valid email") || tt.HasText("!") {
		t.Fatal("cleared error still rendered")
	}
	if ax, _ := formFieldAXForTarget(eng.AccessibilitySnapshot(), ctrl); ax.Hint != "original hint" {
		t.Fatalf("cleared error did not restore original hint: %q", ax.Hint)
	}

	// Func-backed FieldError works as well.
	ff.FieldError(func() string { return "fn error" })
	tt.Scene()
	if !tt.HasText("fn error") {
		t.Fatal("func FieldError not shown")
	}
}

func TestFormFieldNilControlNonFormFieldAndLeakSafety(t *testing.T) {
	show := NewSignal(false)
	errSig := NewSignal("leaky?")
	var eng *Engine
	tt := NewTester(func() {
		Column().Children(func() {
			FormField("NilControl", nil).FieldError("no control error")
			Box().FieldHelp("ignored help").FieldError("ignored err")
			Show(show, func() {
				FormField("Toggle", TextInput(NewSignal(""))).
					FieldHelp("toggle help").
					FieldError(errSig)
			})
		})
	}, 360, 300)
	defer tt.Engine().Close()
	eng = tt.Engine()

	tt.Scene()
	if !tt.HasText("no control error") || tt.HasText("ignored help") || tt.HasText("ignored err") {
		t.Fatalf("nil control / non-FormField behavior mismatch: %v", tt.Texts())
	}
	// Warm up Show mounts once so lazy caches stabilize, then measure baseline.
	show.Set(true)
	tt.Scene()
	show.Set(false)
	tt.Scene()
	base := eng.Diagnostics()
	for range 12 {
		show.Set(true)
		tt.Scene()
		show.Set(false)
		tt.Scene()
	}
	after := eng.Diagnostics()
	if after.Owners != base.Owners || after.Computations != base.Computations ||
		after.Cleanups != base.Cleanups || after.MountedNodes != base.MountedNodes {
		t.Fatalf("FormField inside Show leaked resources: base=%+v after=%+v", base, after)
	}
}
