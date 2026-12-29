package main

import (
	"strings"
	"testing"
	"time"

	"github.com/amuluze/kite/ui"
)

func hasOpText(t *testing.T, ops []ui.Op, want string) bool {
	t.Helper()
	for _, op := range ops {
		if op.Kind == ui.OpText && op.Text == want {
			return true
		}
	}
	return false
}

func TestGalleryViewRunsOnceAcrossTabAndWidgetChanges(t *testing.T) {
	s := newGalleryState()
	builds := 0
	tt := ui.NewTester(galleryView(s, &builds), 900, 700)

	if builds != 1 {
		t.Fatalf("initial view build count = %d, want 1", builds)
	}
	if !hasOpText(t, tt.Scene().Ops, "表单与状态控件") {
		t.Fatal("controls panel should be visible initially")
	}

	// Focus Tabs via keyboard (Tab), then Home -> controls, Right -> text, Right -> layout.
	tt.Press("Tab")
	if tt.FocusedKey() != "tabs" {
		t.Fatalf("first Tab should focus Tabs, got %q", tt.FocusedKey())
	}
	tt.Press("Home")
	if s.tab.Peek() != "controls" {
		t.Fatalf("Home on Tabs = %q, want controls", s.tab.Peek())
	}
	tt.Press("Right")
	if s.tab.Peek() != "text" || !hasOpText(t, tt.Scene().Ops, "粗体强调") {
		t.Fatalf("Right should show text panel with RichText spans, tab=%q", s.tab.Peek())
	}
	// Placeholder visible for empty note TextArea.
	foundPlaceholder := hasOpText(t, tt.Scene().Ops, "在此输入多行备注… 支持横向与纵向滚动")
	if !foundPlaceholder {
		t.Fatal("TextArea placeholder should render in text panel")
	}
	// Click RichText link -> increments link counter without rebuilding view.
	for _, op := range tt.Scene().Ops {
		if op.Kind == ui.OpText && op.Text == "打开文档" {
			tt.Click(op.X+8, op.Y-4)
			break
		}
	}
	if s.linkClicks.Peek() != 1 {
		t.Fatalf("RichText link click count = %d, want 1", s.linkClicks.Peek())
	}

	tt.Press("Right")
	if s.tab.Peek() != "layout" || !hasOpText(t, tt.Scene().Ops, "卡片 #1") {
		t.Fatalf("second Right should show layout cards, tab=%q", s.tab.Peek())
	}
	if builds != 1 {
		t.Fatalf("view function re-ran across tab switches: builds = %d, want 1", builds)
	}
}

func TestGalleryAllTabsHaveCleanTesterDiagnostics(t *testing.T) {
	for _, tab := range []string{"controls", "text", "layout", "tools", "optional"} {
		t.Run(tab, func(t *testing.T) {
			s := newGalleryState()
			tt := ui.NewTester(galleryView(s, nil), 960, 700)
			defer tt.Engine().Close()
			s.tab.Set(tab)
			tt.Scene()
			if u := tt.Untracked(); len(u) != 0 {
				t.Fatalf("tab %s untracked diagnostics: %v", tab, u)
			}
			if w := tt.OwnedWrites(); len(w) != 0 {
				t.Fatalf("tab %s owned writes diagnostics: %v", tab, w)
			}
			if se := tt.StaticEffects(); len(se) != 0 {
				t.Fatalf("tab %s static effects diagnostics: %v", tab, se)
			}
			if got := tt.ViewRuns(); got != 1 {
				t.Fatalf("tab %s view runs = %d, want 1", tab, got)
			}
		})
	}
}

func TestGalleryToolsTabComponentsAndOneTimeView(t *testing.T) {
	s := newGalleryState()
	builds := 0
	tt := ui.NewTester(galleryView(s, &builds), 960, 680)
	tt.Scene()

	s.tab.Set("tools")
	tt.Scene()
	if builds != 1 {
		t.Fatalf("view must build once, got %d", builds)
	}

	// RadioGroup via label click updates size.
	if !tt.ClickText("Large") || s.size.Peek() != "Large" {
		t.Fatalf("click Large radio -> size=%q (click ok expected), want Large", s.size.Peek())
	}

	// Combobox keyboard filter + commit.
	cb := tt.FindKey("city-combo")
	cb.Focus()
	tt.Press("Down")
	tt.Press("Down") // highlight next option (Shenzhen)
	tt.Press("Enter")
	if s.city.Peek() != "Shenzhen" {
		t.Fatalf("combobox Down+Down+Enter committed %q, want Shenzhen", s.city.Peek())
	}
	if builds != 1 {
		t.Fatalf("combobox interactions rebuilt view: builds=%d", builds)
	}

	// Drag splitter divider changes ratio within MinPane bounds.
	sp := tt.FindKey("tools-split")
	spB := sp.Bounds()
	ratioBefore := s.splitRatio.Peek()
	divX := spB.X + spB.W*ratioBefore
	tt.Drag(divX, spB.Y+40, divX-50, spB.Y+40)
	if s.splitRatio.Peek() == ratioBefore {
		t.Fatalf("splitter drag did not change ratio (stayed %.3f)", ratioBefore)
	}
	if builds != 1 {
		t.Fatalf("splitter drag rebuilt view: builds=%d", builds)
	}
}

func TestGalleryControlsSelectStepSliderAndProgress(t *testing.T) {
	s := newGalleryState()
	tt := ui.NewTester(galleryView(s, nil), 900, 700)
	tt.Scene()

	// Slider is click-to-focus (center sets value to 50), then Step(5) arrow -> 55 and Progress syncs.
	tt.ClickKey("volume")
	tt.Press("Right")
	if got := s.volume.Peek(); got != 55 {
		t.Fatalf("Slider Step(5) from 50 after Right = %v, want 55", got)
	}
	if !tt.HasText("55") {
		t.Fatalf("volume label Textf should display 55, scene texts: %v", tt.Texts())
	}
	tt.ClickKey("bump")
	if s.volume.Peek() != 60 {
		t.Fatalf("bump button OnClick should advance volume to 60, got %v", s.volume.Peek())
	}

	// Select keyboard navigation updates flavor without opening menu.
	tt.ClickKey("flavor")
	tt.Press("Down")
	if s.flavor.Peek() != "chocolate" {
		t.Fatalf("Select Down = %q, want chocolate", s.flavor.Peek())
	}
	if !tt.HasText("当前选择: chocolate") {
		t.Fatalf("flavor summary text not updated: %v", tt.Texts())
	}

	// ColorPicker preset swatch click updates the bound accent signal without rebuilding view.
	accentBefore := s.accent.Peek()
	cpKey := tt.FindKey("accent-picker")
	if cpKey == nil || cpKey.Bounds().W <= 0 {
		t.Fatal("gallery accent ColorPicker not laid out")
	}
	// Click far right of hue strip area or use keyboard: click center of picker then Home sets S=0,V=1 (white).
	tt.ClickKey("accent-picker")
	tt.Press("Home")
	if s.accent.Peek() == accentBefore {
		t.Fatalf("ColorPicker Home key did not update accent color (still %+v)", s.accent.Peek())
	}

	// Checkbox partial state memo transitions with child toggles.
	if s.partial.Peek() != true { // initial c1=true only -> partial true
		t.Fatal("initial partial memo should be true (1 of 3)")
	}
	// Clear all three children via clicks and verify partial state transitions.
	if s.c1.Peek() {
		tt.ClickKey("c1")
	}
	if s.c2.Peek() {
		tt.ClickKey("c2")
	}
	if s.c3.Peek() {
		tt.ClickKey("c3")
	}
	if s.partial.Peek() != false {
		t.Fatal("0 of 3 selected should not be partial")
	}
	tt.ClickKey("c1")
	if s.partial.Peek() != true {
		t.Fatal("1 of 3 selected should be partial")
	}
}

func TestGalleryMenusBuiltInAndCustomStructure(t *testing.T) {
	s := newGalleryState()
	menus := galleryMenus(s, nil)
	if len(menus) != 3 {
		t.Fatalf("expected 3 top menus, got %d", len(menus))
	}
	var titles []string
	for _, it := range menus[1].Items {
		if it.Title != "" {
			titles = append(titles, it.Title)
		}
	}
	joined := strings.Join(titles, ",")
	for _, want := range []string{"Undo", "Redo", "Copy", "Paste"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("Edit menu missing %q: %v", want, titles)
		}
	}
	// View menu OnClick switches tabs.
	menus[2].Items[2].OnClick()
	if s.tab.Peek() != "layout" {
		t.Fatalf("View->Layout menu callback = %q, want layout", s.tab.Peek())
	}
}

func TestGallerySmoothScrollShowcaseButtons(t *testing.T) {
	s := newGalleryState()
	s.tab.Set("layout")
	tt := ui.NewTester(galleryView(s, nil), 900, 700)
	defer tt.Engine().Close()
	tt.SetClock(time.Unix(6000, 0))
	tt.Scene()

	hc := tt.FindKey("hcards")
	if hc == nil {
		t.Fatal("hcards node not found")
	}
	if !tt.ClickKey("hcards-smooth-right") {
		t.Fatal("hcards-smooth-right button missing or not clickable")
	}
	if hc.ScrollXOffset() != 0 {
		t.Fatalf("ScrollToXSmooth jumped immediately to %v", hc.ScrollXOffset())
	}
	tt.Advance(60 * time.Millisecond)
	mid := hc.ScrollXOffset()
	if mid <= 0 || mid >= 80 {
		t.Fatalf("ScrollToXSmooth mid offset = %v, want in (0, 80)", mid)
	}
	tt.Advance(500 * time.Millisecond)
	if hc.ScrollXOffset() != 80 {
		t.Fatalf("ScrollToXSmooth target offset = %v, want 80", hc.ScrollXOffset())
	}
	if !tt.ClickKey("hcards-smooth-left") {
		t.Fatal("hcards-smooth-left button missing")
	}
	tt.Advance(500 * time.Millisecond)
	if hc.ScrollXOffset() != 0 {
		t.Fatalf("ScrollToXSmooth back to 0 got %v", hc.ScrollXOffset())
	}

	vs := tt.FindKey("vs-smooth-demo")
	if vs == nil {
		t.Fatal("vs-smooth-demo Scroll node not found")
	}
	if !tt.ClickKey("vscroll-smooth-bottom") {
		t.Fatal("vscroll-smooth-bottom button missing")
	}
	if vs.ScrollOffset() != 0 {
		t.Fatal("vertical ScrollToSmooth jumped immediately")
	}
	tt.Advance(time.Second)
	bot := vs.ScrollOffset()
	if bot <= 100 {
		t.Fatalf("expected vertical demo to reach substantial bottom offset (>100), got %v", bot)
	}
	if !tt.ClickKey("vscroll-smooth-top") {
		t.Fatal("vscroll-smooth-top button missing")
	}
	tt.Advance(time.Second)
	if vs.ScrollOffset() != 0 {
		t.Fatalf("vertical smooth top offset = %v, want 0", vs.ScrollOffset())
	}

	// Reduce Motion makes both immediate.
	tt.Engine().SetReduceMotion(true)
	tt.ClickKey("hcards-smooth-right")
	if hc.ScrollXOffset() != 80 {
		t.Fatalf("ReduceMotion horizontal smooth offset = %v, want immediate 80", hc.ScrollXOffset())
	}
	tt.ClickKey("vscroll-smooth-bottom")
	if vs.ScrollOffset() != bot {
		t.Fatalf("ReduceMotion vertical smooth offset = %v, want immediate %v", vs.ScrollOffset(), bot)
	}
}

func TestGalleryToolsTypeaheadDogfooding(t *testing.T) {
	s := newGalleryState()
	builds := 0
	tt := ui.NewTester(galleryView(s, &builds), 960, 680)
	tt.Scene()

	s.tab.Set("tools")
	tt.Scene()

	clickRowText := func(label string) bool {
		for _, op := range tt.Scene().Ops {
			if op.Kind == ui.OpText && op.Text == label {
				tt.Click(op.X+4, op.Y-6)
				return true
			}
		}
		return false
	}

	// Focus table via clicking row "ui".
	if !clickRowText("ui") {
		t.Fatal("tools table row 'ui' text not found")
	}
	tt.Pump()
	tt.SetClock(time.Unix(31000, 0))
	tt.PressWithMods("m", 0)
	tt.Advance(50 * time.Millisecond)
	tt.PressWithMods("a", 0)
	if s.pkgSel.Peek() != "macos" {
		t.Fatalf("gallery tools Table typeahead 'ma' pkgSel = %q, want macos", s.pkgSel.Peek())
	}
	tt.Advance(700 * time.Millisecond)
	tt.PressWithMods("b", 0)
	if s.pkgSel.Peek() != "bundle" {
		t.Fatalf("gallery tools Table typeahead 'b' after timeout pkgSel = %q, want bundle", s.pkgSel.Peek())
	}

	// Tree typeahead on visible root labels ("ui", "website").
	if !clickRowText("website") {
		t.Fatal("tools tree row 'website' text not found")
	}
	tt.Pump()
	if s.nodeSel.Peek() != "docs" {
		t.Fatalf("clicking tree 'website' nodeSel = %q, want docs", s.nodeSel.Peek())
	}
	tt.SetClock(time.Unix(32000, 0))
	tt.PressWithMods("u", 0)
	if s.nodeSel.Peek() != "ui" {
		t.Fatalf("gallery tools Tree typeahead 'u' nodeSel = %q, want ui", s.nodeSel.Peek())
	}
	if builds != 1 {
		t.Fatalf("typeahead interactions rebuilt gallery view: builds=%d, want 1", builds)
	}
}
