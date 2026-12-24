package ui

import "testing"

func TestThemeMetricsDefaultsAndExplicitOverrides(t *testing.T) {
	orig := DefaultTheme
	defer SetTheme(orig)

	tt := NewTester(func() {
		Column().Children(func() {
			Text("plain").Key("plainText")
			Text("explicit").FontSize(20).Key("explicitText")
			Button("OK").Key("btn")
			Button("FixedRadius").Radius(11).Key("btnRad")
			Checkbox(NewSignal(false), "check").Key("chk")
			Tabs([]string{"One", "Two"}, nil).Key("tabs")
			Wrap("a\nb").Key("wrap")
			TextArea(NewSignal("a\nb\nc")).Key("ta")
		})
	}, 400, 400)

	th := DefaultTheme
	th.Metrics.FontSizeBody = 18
	th.Metrics.SpaceSM = 12
	th.Metrics.SpaceMD = 20
	th.Metrics.RadiusControl = 9
	th.Metrics.RadiusSmall = 2
	th.Metrics.ControlHeight = 40
	th.Metrics.RowHeight = 36
	th.Metrics.LineHeight = 24

	genBefore := tt.Engine().layoutGen
	tt.Engine().SetTheme(th)
	tt.Scene()
	if tt.Engine().layoutGen <= genBefore {
		t.Fatal("SetTheme with changed Metrics did not run layout")
	}

	plain, explicit := tt.FindKey("plainText"), tt.FindKey("explicitText")
	if plain.st.FontSize != 18 || plain.Bounds().H != 18 {
		t.Fatalf("plain Text metrics font size/bounds = %v/%v, want 18/18", plain.st.FontSize, plain.Bounds())
	}
	if explicit.st.FontSize != 20 {
		t.Fatalf("explicit FontSize(20) overwritten by SetTheme: got %v", explicit.st.FontSize)
	}

	btn := tt.FindKey("btn")
	assertNear(t, "button ControlHeight floor", btn.Bounds().H, 40)
	assertNear(t, "button SpaceMD horizontal padding", btn.st.PaddingLeft, 20)
	assertNear(t, "button RadiusControl", btn.st.Radius, 9)
	if btn.st.FontSize != 18 {
		t.Fatalf("button FontSizeBody = %v, want 18", btn.st.FontSize)
	}
	if r := tt.FindKey("btnRad").st.Radius; r != 11 {
		t.Fatalf("explicit .Radius(11) overwritten by SetTheme: %v", r)
	}

	// Checkbox label X uses SpaceSM gap and box radius uses RadiusSmall.
	scene := tt.Scene()
	boxX, foundBox := 0.0, false
	labelX := 0.0
	for _, op := range scene.Ops {
		if op.Kind == OpRect && op.Rect.W == 18 && op.Rect.H == 18 {
			foundBox = true
			boxX = op.Rect.X
			assertNear(t, "checkbox box RadiusSmall", op.Radius, 2)
		}
		if foundBox && op.Kind == OpText && op.Text == "check" {
			labelX = op.X
			break
		}
	}
	if !foundBox || labelX == 0 {
		t.Fatalf("checkbox box or label op not found (foundBox=%v labelX=%v)", foundBox, labelX)
	}
	assertNear(t, "checkbox label gap uses SpaceSM=12", labelX, boxX+18+12)

	assertNear(t, "Tabs natural H uses RowHeight=36", tt.FindKey("tabs").Bounds().H, 36)

	// Wrap has 2 explicit lines with minimum LineHeight 24 (FontSize 18 auto lineH = 18 < 24).
	wrapB := tt.FindKey("wrap").Bounds()
	assertNear(t, "Wrap height uses min LineHeight 24 per line", wrapB.H, 48)
	var wrapBaselines []float64
	for _, op := range scene.Ops {
		if op.Kind == OpText && (op.Text == "a" || op.Text == "b") && op.Y >= wrapB.Y && op.Y < wrapB.Y+wrapB.H {
			wrapBaselines = append(wrapBaselines, op.Y)
		}
	}
	if len(wrapBaselines) != 2 {
		t.Fatalf("expected exactly 2 painted wrap baselines inside wrap box, got %v (box=%+v)", wrapBaselines, wrapB)
	}
	assertNear(t, "Wrap painted baseline step uses LineHeight 24", wrapBaselines[1]-wrapBaselines[0], 24)
	if infos := tt.Engine().staticLineInfos(tt.FindKey("wrap")); len(infos) == 2 {
		assertNear(t, "Wrap static selection line baseline step matches paint", infos[1].baseline-infos[0].baseline, 24)
	} else {
		t.Fatal("expected 2 static line infos for Wrap")
	}

	// TextArea 3 lines with LineHeight 24 -> content max(60, 3*24) = 72 plus vertical padding 14 = 86.
	taB := tt.FindKey("ta").Bounds()
	assertNear(t, "TextArea natural height uses LineHeight plus padding", taB.H, 72+14)
	var taBaselines []float64
	for _, op := range scene.Ops {
		if op.Kind == OpText && (op.Text == "a" || op.Text == "b" || op.Text == "c") && op.Y >= taB.Y && op.Y < taB.Y+taB.H {
			taBaselines = append(taBaselines, op.Y)
		}
	}
	if len(taBaselines) == 3 {
		assertNear(t, "TextArea painted baseline step uses LineHeight 24", taBaselines[1]-taBaselines[0], 24)
	}
}

func TestThemeMetricsLineHeightHitTestingAndScrollSync(t *testing.T) {
	eng := NewEngine(func() {
		TextArea(NewSignal("a\nb\nc")).Key("ta").Height(50)
	}, 300, 200)
	defer eng.Close()
	th := DefaultTheme
	th.Metrics.LineHeight = 24
	eng.SetTheme(th)
	eng.Scene(300, 200, 1)
	ta := eng.root.children[0]
	cr := ta.contentRect()
	// Click vertically inside line 1 (second line at 24..48pt within content): index of 'b' is 2 in "a\nb\nc".
	gotIdx := eng.textIndexAtPoint(ta, cr.X+1, cr.Y+24+6)
	if gotIdx != 2 {
		t.Fatalf("textIndexAtPoint with LineHeight=24 returned rune index %d, want 2 (start of line 2)", gotIdx)
	}
	// Fixed height 50 -> content height 36; 3 lines * 24 = 72 -> max scroll = 36 (font auto lineH 14 would give only 6).
	ta.ScrollTo(999)
	eng.Scene(300, 200, 1)
	assertNear(t, "TextArea scrollMax uses multiLineHeight content height", ta.ScrollOffset(), 72-cr.H)
}

func TestThemeMetricsColorOnlyPaintOnlyAndPin(t *testing.T) {
	orig := DefaultTheme
	defer SetTheme(orig)

	tt := NewTester(func() {
		Column().Children(func() {
			Text("hello").Key("txt")
		})
	}, 300, 100)
	eng := tt.Engine()
	eng.layout()
	genBefore := eng.layoutGen

	// Global SetTheme with only colors changed on un-pinned engine stays paint-only.
	colorOnly := DefaultTheme
	colorOnly.Accent = Hex("#ff0000")
	SetTheme(colorOnly)
	tt.Scene()
	if eng.layoutGen != genBefore || eng.layoutDirty {
		t.Fatalf("color-only global SetTheme triggered layout: gen %d -> %d dirty=%v", genBefore, eng.layoutGen, eng.layoutDirty)
	}

	// Explicit DarkTheme pin is not overridden by global SetTheme with different Metrics or colors.
	pinned := NewTester(func() { Text("pin").Key("p") }, 200, 80)
	pinned.Engine().SetTheme(DarkTheme)
	beforeH := pinned.FindKey("p").Bounds().H
	beforeBg := pinned.Engine().root.st.Background

	globalCustom := DefaultTheme
	globalCustom.Metrics.FontSizeBody = 26
	globalCustom.Background = Hex("#00ff00")
	SetTheme(globalCustom)
	tt.Scene()

	if pinned.FindKey("p").Bounds().H != beforeH || pinned.Engine().root.st.Background != beforeBg {
		t.Fatalf("pinned DarkTheme engine changed after global SetTheme: H %v -> %v bg %+v -> %+v", beforeH, pinned.FindKey("p").Bounds().H, beforeBg, pinned.Engine().root.st.Background)
	}
	if tt.FindKey("txt").Bounds().H != 26 {
		t.Fatalf("un-pinned engine did not follow global SetTheme metrics: H=%v want 26", tt.FindKey("txt").Bounds().H)
	}
}

func TestThemeMetricsZeroValuesFallBackForEssentialMetrics(t *testing.T) {
	eng := NewEngine(func() {
		Button("go").Key("b")
	}, 200, 100)
	defer eng.Close()
	// Construct a color-only Theme literal with zero Metrics: essential positive metrics must not become 0.
	eng.SetTheme(Theme{Background: Hex("#112233")})
	eng.Scene(200, 100, 1)
	b := eng.root.children[0]
	if b.st.FontSize != 14 || b.Bounds().H < 28 {
		t.Fatalf("zero Metrics essential fallback broken: FontSize=%v H=%v, want 14 and >=28", b.st.FontSize, b.Bounds().H)
	}
}
