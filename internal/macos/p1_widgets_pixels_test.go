//go:build darwin && !ios

package macos

import (
	"testing"
	"time"

	"github.com/amuluze/kite/ui"
)

func colorClose(c ui.Color, r, g, b int, tol float64) bool {
	return rgbaDist([4]uint8{uint8(r), uint8(g), uint8(b), 255}, c) < tol
}

func TestP1RadioPixelsCheckedVsUnchecked(t *testing.T) {
	EnsureLoaded()
	sel := ui.NewSignal("on")
	eng := ui.NewEngine(func() {
		ui.Column().Fill().Pad(20).Gap(10).Children(func() {
			ui.RadioGroup([]string{"on", "off"}, sel).Key("rg")
		})
	}, 240, 120)
	defer eng.Close()
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	b := newNativeBitmap(t, 240, 120)
	defer b.release()

	b.paint(eng.Scene(240, 120, 1))
	var radios []ui.AXNode
	for _, ax := range eng.AccessibilitySnapshot() {
		if ax.Role == ui.AXRoleRadioButton {
			radios = append(radios, ax)
		}
	}
	if len(radios) != 2 {
		t.Fatalf("expected 2 radio AX nodes, got %d", len(radios))
	}
	th := ui.DefaultTheme
	cx := radios[0].Bounds.X + 9
	cy := radios[0].Bounds.Y + radios[0].Bounds.H/2
	r, g, bl, _ := b.sample(cx+6, cy)
	if !colorClose(th.Accent, r, g, bl, 30) {
		t.Fatalf("checked radio accent ring pixel = (%d,%d,%d), want near Accent", r, g, bl)
	}
	r, g, bl, _ = b.sample(cx, cy)
	if !colorClose(th.OnAccent, r, g, bl, 25) {
		t.Fatalf("checked radio inner dot pixel = (%d,%d,%d), want OnAccent white", r, g, bl)
	}
	cx2 := radios[1].Bounds.X + 9
	r, g, bl, _ = b.sample(cx2, cy)
	if colorClose(th.Accent, r, g, bl, 30) {
		t.Fatalf("unchecked radio center unexpectedly accent-colored: (%d,%d,%d)", r, g, bl)
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func TestP1TableAndSplitterPixels(t *testing.T) {
	EnsureLoaded()
	type row struct {
		id string
		v  string
	}
	selected := ui.NewSignal("b")
	rows := []row{{"a", "Alpha"}, {"b", "Beta"}}
	eng := ui.NewEngine(func() {
		ui.Column().Fill().Pad(12).Children(func() {
			left := ui.Table([]ui.TableColumn[row]{
				{Title: "Name", Weight: 1, Sortable: true, Value: func(r row) string { return r.v }},
			}, rows, func(r row) string { return r.id }, selected).Height(120).FillWidth().Key("tbl")
			right := ui.Column().Width(80).FillHeight().Background(ui.ThemeAccent)
			ui.Splitter(ui.Horizontal, left, right, ui.NewSignal(0.5)).Key("split").Width(380).Height(120).MinPane(40, 40)
		})
	}, 420, 180)
	defer eng.Close()
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	b := newNativeBitmap(t, 420, 180)
	defer b.release()
	scene := eng.Scene(420, 180, 1)
	b.paint(scene)

	foundSplit := false
	for _, ax := range eng.AccessibilitySnapshot() {
		if ax.Role == ui.AXRoleSplitter {
			foundSplit = true
			th := ui.DefaultTheme
			// Divider 1pt line on fractional layout straddles two pixel columns
			// (50% coverage -> ~232 over white); scan integer columns for gray line coverage.
			lineFound := false
			for x := int(ax.Bounds.X) - 1; x <= int(ax.Bounds.X)+12; x++ {
				r, g, bl, _ := b.sample(float64(x), ax.Bounds.Y+40)
				dr := r - bl
				if dr < 0 {
					dr = -dr
				}
				if colorClose(th.Border, r, g, bl, 25) || colorClose(th.Focus, r, g, bl, 35) || (r < 245 && g < 245 && bl > 195 && dr < 15) {
					lineFound = true
					break
				}
			}
			if !lineFound {
				t.Fatalf("no divider line coverage pixel found within 9pt divider strip at y=%v", ax.Bounds.Y+40)
			}
			// Right pane is Accent-filled; pixel just left of divider is not Accent.
			r2, g2, b2, _ := b.sample(ax.Bounds.X-20, ax.Bounds.Y+60)
			if colorClose(th.Accent, r2, g2, b2, 15) {
				t.Fatalf("left pane pixel unexpectedly matches right Accent pane: (%d,%d,%d)", r2, g2, b2)
			}
			// Right of divider strip + 20 inside right pane should be Accent.
			r3, g3, b3, _ := b.sample(ax.Bounds.X+ax.Bounds.W+20, ax.Bounds.Y+60)
			if !colorClose(th.Accent, r3, g3, b3, 25) {
				t.Fatalf("right pane accent background not painted where expected: (%d,%d,%d)", r3, g3, b3)
			}
		}
	}
	if !foundSplit {
		t.Fatal("missing AXSplitter in native pixel test")
	}
}

func TestP1ComboboxAndTooltipOverlayPixelsAbovePage(t *testing.T) {
	EnsureLoaded()
	city := ui.NewSignal("Apple")
	eng := ui.NewEngine(func() {
		ui.Column().Fill().Pad(16).Gap(20).Children(func() {
			ui.Combobox([]string{"Apple", "Apricot", "Banana"}, city).Key("cb").Width(200)
			ui.Column().Key("redblock").Width(220).Height(160).Background(ui.RGB(220, 30, 30))
		})
	}, 320, 260)
	defer eng.Close()
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	b := newNativeBitmap(t, 320, 260)
	defer b.release()

	b.paint(eng.Scene(320, 260, 1))
	redOpY, redOpX := 0.0, 0.0
	for _, op := range eng.Scene(320, 260, 1).Ops {
		if op.Kind == ui.OpRect && colorClose(op.Color, 220, 30, 30, 1) {
			redOpX, redOpY = op.Rect.X, op.Rect.Y
		}
	}
	r0, g0, _, _ := b.sample(redOpX+40, redOpY+10)
	if r0 < 180 || g0 > 80 {
		t.Fatalf("red block pre-check failed: (%d,%d)", r0, g0)
	}

	var cbAX *ui.AXNode
	for _, ax := range eng.AccessibilitySnapshot() {
		if ax.Role == ui.AXRoleTextField {
			a := ax
			cbAX = &a
		}
	}
	if cbAX == nil {
		t.Fatal("no TextField AX node for Combobox")
	}
	eng.HandleMouseDown(cbAX.Bounds.X+20, cbAX.Bounds.Y+cbAX.Bounds.H/2, 0)
	eng.HandleMouseUp(cbAX.Bounds.X+20, cbAX.Bounds.Y+cbAX.Bounds.H/2, 0)
	eng.HandleKey(ui.KeyEvent{Key: "Down"})
	b.paint(eng.Scene(320, 260, 1))
	th := ui.DefaultTheme
	r1, g1, b1, _ := b.sample(redOpX+40, redOpY+10)
	// Either Surface panel background or the light Accent selection tint (G,B high),
	// never the red block (G~30, B~30) underneath.
	if g1 < 170 || b1 < 180 {
		t.Fatalf("dropdown overlay did not paint over underlying red block: got (%d,%d,%d)", r1, g1, b1)
	}
	eng.HandleKey(ui.KeyEvent{Key: "Escape"})

	// Tooltip bubble: anchor at very top so bubble flips below onto red block.
	tt := ui.NewTester(func() {
		ui.Column().Fill().Pad(2).Gap(10).Children(func() {
			ui.Button("HoverTip").Key("tip2").Width(120).Height(26).MarginLTRB(0, 2, 0, 0).Tooltip("Hover bubble text")
			ui.Column().Key("redblock2").Width(260).Height(120).Background(ui.RGB(220, 30, 30))
		})
	}, 320, 200)
	defer tt.Engine().Close()
	tt.Engine().SetTextMeasurer(TextMeasurer{})
	tt.Engine().SetTheme(ui.DefaultTheme)
	tt.SetClock(time.Unix(2000, 0))
	tb := tt.FindKey("tip2").Bounds()
	tt.Move(tb.X+20, tb.Y+tb.H/2)
	tt.Advance(500 * time.Millisecond)
	tt.Scene()
	tb2 := tt.FindKey("tip2").Bounds()
	b2 := newNativeBitmap(t, 320, 200)
	defer b2.release()
	b2.paint(tt.Engine().Scene(320, 200, 1))
	// Tooltip bubble rect in Scene is a Surface-colored rounded rect below anchor.
	var tipPanelRect ui.Rect
	for _, op := range tt.Engine().Scene(320, 200, 1).Ops {
		if op.Kind == ui.OpRect && op.Radius > 0 && op.Rect.Y >= tb2.Y+tb2.H+2 && op.Color == th.Surface {
			tipPanelRect = op.Rect
		}
	}
	if tipPanelRect.W <= 0 {
		t.Fatal("tooltip bubble Surface panel rect not found in scene below anchor")
	}
	r2, g2, b2v, _ := b2.sample(tipPanelRect.X+3, tipPanelRect.Y+tipPanelRect.H/2)
	if !colorClose(th.Surface, r2, g2, b2v, 35) {
		t.Fatalf("tooltip bubble did not paint Surface pixel over content below: (%d,%d,%d)", r2, g2, b2v)
	}
}
