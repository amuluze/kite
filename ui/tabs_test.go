package ui

import "testing"

func TestTabsClickKeyboardSignalAndFocus(t *testing.T) {
	labels := []string{"One", "Two", "Three"}
	sel := NewSignal("Two")
	tt := NewTester(func() {
		Column().Fill().Pad(10).Gap(10).Children(func() {
			Tabs(labels, sel).Key("tabs")
			Button("After").Key("btn")
		})
	}, 420, 140)
	labels[0] = "MutatedOutside" // constructor must copy options slice

	tabs := tt.FindKey("tabs")
	if tabs.options[0] != "One" || tabs.selectedIndex != 1 {
		t.Fatalf("initial options/index = %v/%d, want options[0]=One index=1", tabs.options, tabs.selectedIndex)
	}
	rects := tt.e.tabItemRects(tabs)
	// Selected underline is on item index 1 (Two) using Accent.
	underlineOnTwo := false
	for _, op := range tt.Scene().Ops {
		if op.Kind == OpRect && op.Rect.H == 2 && op.Color == DefaultTheme.Accent &&
			op.Rect.X >= rects[1].X && op.Rect.X < rects[1].X+rects[1].W {
			underlineOnTwo = true
		}
	}
	if !underlineOnTwo {
		t.Fatal("initial selected underline not drawn under tab Two")
	}

	// Click first tab selects on press and focuses Tabs.
	tt.Click(rects[0].X+rects[0].W/2, rects[0].Y+rects[0].H/2)
	if sel.Peek() != "One" || tabs.selectedIndex != 0 || tt.FocusedKey() != "tabs" {
		t.Fatalf("click tab 0: sel=%q idx=%d focus=%q", sel.Peek(), tabs.selectedIndex, tt.FocusedKey())
	}
	tt.Press("Left") // clamp at start
	if sel.Peek() != "One" {
		t.Fatalf("Left past first tab changed selection: %q", sel.Peek())
	}
	tt.Press("Right")
	if sel.Peek() != "Two" {
		t.Fatalf("Right moved to %q, want Two", sel.Peek())
	}
	tt.Press("End")
	if sel.Peek() != "Three" || tabs.selectedIndex != 2 {
		t.Fatalf("End selection = %q idx %d, want Three/2", sel.Peek(), tabs.selectedIndex)
	}
	tt.Press("Right") // clamp at end
	if sel.Peek() != "Three" {
		t.Fatalf("Right past last tab changed selection: %q", sel.Peek())
	}
	tt.Press("Home")
	if sel.Peek() != "One" {
		t.Fatalf("Home selection = %q, want One", sel.Peek())
	}

	// Tab leaves the strip; Shift+Tab returns to it.
	tt.Press("Tab")
	if tt.FocusedKey() != "btn" {
		t.Fatalf("Tab from Tabs focused %q, want btn", tt.FocusedKey())
	}
	tt.PressWithMods("Tab", ModShift)
	if tt.FocusedKey() != "tabs" {
		t.Fatalf("Shift+Tab returned to %q, want tabs", tt.FocusedKey())
	}
	// Focus ring follows the focused Tabs widget.
	if !sceneHasKindColor(tt.Scene(), OpStrokeRect, DefaultTheme.Focus) {
		t.Fatal("focused Tabs has no focus ring")
	}

	// External signal writes update selection; unmatched labels fall back to
	// displaying the first tab without overwriting the external signal.
	sel.Set("Two")
	if tabs.selectedIndex != 1 {
		t.Fatalf("external Two selectedIndex = %d, want 1", tabs.selectedIndex)
	}
	sel.Set("Missing")
	if tabs.selectedIndex != 0 || sel.Peek() != "Missing" {
		t.Fatalf("unmatched external label: idx=%d signal=%q, want fallback idx=0 and signal preserved", tabs.selectedIndex, sel.Peek())
	}
	tt.Press("End")
	if sel.Peek() != "Three" {
		t.Fatalf("keyboard selection after fallback = %q, want Three", sel.Peek())
	}
}

func TestTabsNarrowClipAndClippedHitTesting(t *testing.T) {
	sel := NewSignal("First")
	tt := NewTester(func() {
		Column().Fill().Pad(10).Children(func() {
			Tabs([]string{"First", "SecondVeryLong", "ThirdLong"}, sel).Key("tabs").Width(72).Height(40)
		})
	}, 300, 100)
	tabs := tt.FindKey("tabs")
	cr := tabs.contentRect()
	rects := tt.e.tabItemRects(tabs)
	if len(rects) != 3 || rects[2].X < cr.X+cr.W {
		t.Fatalf("test setup expected third tab clipped beyond viewport: %+v cr=%+v", rects, cr)
	}
	clips, unclips := 0, 0
	for _, op := range tt.Scene().Ops {
		if op.Kind == OpClip {
			clips++
			if op.Rect != cr {
				t.Fatalf("Tabs clip = %+v, want %+v", op.Rect, cr)
			}
		} else if op.Kind == OpUnclip {
			unclips++
		}
	}
	if clips != 1 || unclips != 1 {
		t.Fatalf("Tabs clips/unclips = %d/%d", clips, unclips)
	}
	// Clicking where the third tab would be outside the 72 pt frame must not select it.
	tt.Click(rects[2].X+rects[2].W/2, cr.Y+10)
	if sel.Peek() != "First" {
		t.Fatalf("click outside narrow Tabs frame changed selection to %q", sel.Peek())
	}
	// Clicking visible first tab still works.
	tt.Click(cr.X+10, cr.Y+10)
	if sel.Peek() != "First" {
		t.Fatalf("first tab click failed: %q", sel.Peek())
	}
}

func TestTabsDisabledAndEmptyOptionsSkippedByFocus(t *testing.T) {
	sel := NewSignal("Two")
	tt := NewTester(func() {
		Column().Fill().Pad(10).Gap(10).Children(func() {
			Tabs([]string{"One", "Two", "Three"}, sel).Key("disabled").Width(180).Disabled(true)
			Tabs(nil, NewSignal("")).Key("empty").Width(50).Height(30)
			Button("Next").Key("btn")
		})
	}, 320, 150)
	tt.Press("Tab")
	if tt.FocusedKey() != "btn" {
		t.Fatalf("Tab focused %q, want btn (disabled and empty Tabs skipped)", tt.FocusedKey())
	}

	dis := tt.FindKey("disabled")
	rects := tt.e.tabItemRects(dis)
	tt.Click(rects[2].X+5, rects[2].Y+5)
	if sel.Peek() != "Two" {
		t.Fatalf("disabled Tabs changed selection to %q", sel.Peek())
	}
	// Disabled selected underline uses Track rather than Accent.
	hasTrackUnderline := false
	for _, op := range tt.Scene().Ops {
		if op.Kind == OpRect && op.Rect.H == 2 && op.Color == DefaultTheme.Track {
			hasTrackUnderline = true
		}
	}
	if !hasTrackUnderline {
		t.Fatal("disabled Tabs selected underline should use Track token")
	}

	empty := tt.FindKey("empty")
	ecr := empty.contentRect()
	tt.Click(ecr.X+5, ecr.Y+5)
	if tt.FocusedKey() == "empty" {
		t.Fatal("empty Tabs should not retain keyboard focus on click")
	}
}
