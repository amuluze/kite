package navigation

import (
	"reflect"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestAccordionSingleOpenDisabledAndCleanup(t *testing.T) {
	var changes [][]string
	cleanups := map[string]int{}
	tt := ui.NewTester(func() {
		Accordion(AccordionOptions{
			Key:         "acc",
			DefaultOpen: []string{"a", "c"},
			OnChange:    func(open []string) { changes = append(changes, append([]string(nil), open...)) },
			Items: []AccordionItem{
				{ID: "a", Title: "Alpha", Content: func() {
					ui.OnCleanup(func() { cleanups["a"]++ })
					ui.Text("Alpha body")
				}},
				{ID: "b", Title: "Beta", DefaultOpen: true, Content: func() {
					ui.OnCleanup(func() { cleanups["b"]++ })
					ui.Text("Beta body")
				}},
				{ID: "c", Title: "Gamma", Disabled: true, Content: func() { ui.Text("Gamma body") }},
			},
		})
	}, 360, 320)
	defer tt.Engine().Close()

	// Single-open keeps only the first enabled DefaultOpen id; disabled c is ignored.
	if !tt.HasText("Alpha body") || tt.HasText("Gamma body") || tt.HasText("Beta body") {
		t.Fatalf("initial sections mismatch: %v", tt.Texts())
	}
	if tt.FindKey("acc-a-content") == nil || tt.FindKey("acc-c-content") != nil {
		t.Fatal("default open content keys mismatch")
	}
	if axByTarget(t, tt, tt.FindKey("acc-a-header")).Value != "expanded" {
		t.Fatal("alpha header should be expanded")
	}
	if axByTarget(t, tt, tt.FindKey("acc-b-header")).Value != "collapsed" {
		t.Fatal("beta header should be collapsed")
	}

	tt.ClickKey("acc-b-header")
	if len(changes) != 1 || !reflect.DeepEqual(changes[0], []string{"b"}) {
		t.Fatalf("single-open change = %v, want [b]", changes)
	}
	if !tt.HasText("Beta body") || tt.HasText("Alpha body") {
		t.Fatalf("single-open content mismatch: %v", tt.Texts())
	}
	if cleanups["a"] != 1 || cleanups["b"] != 0 {
		t.Fatalf("closing alpha should dispose alpha content: %v", cleanups)
	}
	if tt.FindKey("acc-a-content") != nil || tt.FindKey("acc-b-content") == nil {
		t.Fatal("detached alpha content key must disappear while beta remains")
	}

	// Toggling the open section closes it (zero open allowed).
	tt.ClickKey("acc-b-header")
	if len(changes) != 2 || len(changes[1]) != 0 {
		t.Fatalf("closing beta change = %v, want empty", changes)
	}
	if tt.HasText("Beta body") {
		t.Fatal("toggling beta should hide its content")
	}
	if cleanups["b"] != 1 {
		t.Fatalf("beta cleanup = %d, want 1", cleanups["b"])
	}

	// Disabled section ignores click and AX press, and reports Enabled=false.
	gammaHeader := tt.FindKey("acc-c-header")
	gammaAX := axByTarget(t, tt, gammaHeader)
	if gammaAX.Enabled || gammaAX.Label != "Gamma" || gammaAX.Value != "collapsed" {
		t.Fatalf("disabled header AX = %+v", gammaAX)
	}
	tt.ClickKey("acc-c-header")
	tt.Engine().AccessibilityNodeAction(gammaHeader, "press")
	if len(changes) != 2 || tt.HasText("Gamma body") {
		t.Fatalf("disabled section reacted: changes=%v texts=%v", changes, tt.Texts())
	}
}

func TestAccordionMultipleKeyboardAndFocus(t *testing.T) {
	tt := ui.NewTester(func() {
		Accordion(AccordionOptions{
			Key:      "multi",
			Multiple: true,
			Label:    "Sections",
			Items: []AccordionItem{
				{ID: "one", Title: "One", Content: func() { ui.Text("One body") }},
				{ID: "off", Title: "Off", Disabled: true, Content: func() { ui.Text("Off body") }},
				{ID: "two", Title: "Two", Content: func() { ui.Text("Two body") }},
			},
		})
	}, 360, 320)
	defer tt.Engine().Close()

	tt.Press("Tab")
	if tt.FocusedKey() != "multi-one-header" {
		t.Fatalf("first Tab focus = %q, want multi-one-header", tt.FocusedKey())
	}
	tt.Press("Enter")
	if !tt.HasText("One body") {
		t.Fatal("Enter should expand One")
	}
	// Down skips the disabled header and moves focus to Two.
	tt.Press("Down")
	if tt.FocusedKey() != "multi-two-header" {
		t.Fatalf("Down focus = %q, want multi-two-header", tt.FocusedKey())
	}
	tt.Press(" ")
	if !tt.HasText("Two body") || !tt.HasText("One body") {
		t.Fatalf("multiple mode should keep both open: %v", tt.Texts())
	}
	if axByTarget(t, tt, tt.FindKey("multi-two-header")).Value != "expanded" {
		t.Fatal("Two should report expanded via Space")
	}
	tt.Press("Home")
	if tt.FocusedKey() != "multi-one-header" {
		t.Fatalf("Home focus = %q, want multi-one-header", tt.FocusedKey())
	}
	tt.Press("End")
	if tt.FocusedKey() != "multi-two-header" {
		t.Fatalf("End focus = %q, want multi-two-header (disabled skipped)", tt.FocusedKey())
	}
	tt.Press("Up")
	if tt.FocusedKey() != "multi-one-header" {
		t.Fatalf("Up focus = %q, want multi-one-header", tt.FocusedKey())
	}
	tt.Press("Enter")
	if tt.HasText("One body") || !tt.HasText("Two body") {
		t.Fatalf("single toggle should close only One: %v", tt.Texts())
	}

	root := tt.FindKey("multi")
	rootAX := axByTarget(t, tt, root)
	if rootAX.Role != ui.AXRoleGroup || rootAX.Label != "Sections" {
		t.Fatalf("accordion root AX = %+v", rootAX)
	}
	// Disabled header must not be reachable via Tab from One.
	tt.FindKey("multi-one-header").RequestFocus()
	tt.Press("Tab")
	if tt.FocusedKey() == "multi-off-header" {
		t.Fatal("Tab must skip disabled accordion header")
	}
}

func TestAccordionItemDefaultOpen(t *testing.T) {
	tt := ui.NewTester(func() {
		Accordion(AccordionOptions{
			Key: "item-open",
			Items: []AccordionItem{
				{ID: "first", Title: "First", DefaultOpen: true, Content: func() { ui.Text("First body") }},
				{ID: "second", Title: "Second", Content: func() { ui.Text("Second body") }},
			},
		})
	}, 320, 240)
	defer tt.Engine().Close()

	if !tt.HasText("First body") || tt.HasText("Second body") {
		t.Fatalf("item-level DefaultOpen mismatch: %v", tt.Texts())
	}
	if ax := axByTarget(t, tt, tt.FindKey("item-open-first-header")); ax.Value != "expanded" {
		t.Fatalf("first header AX = %+v", ax)
	}
	tt.ClickKey("item-open-second-header")
	if tt.HasText("First body") || !tt.HasText("Second body") {
		t.Fatalf("single-open switch mismatch: %v", tt.Texts())
	}
}
