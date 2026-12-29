package navigation

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestBreadcrumbDefaultLastCurrentClickDisabledAndAX(t *testing.T) {
	var clicks []string
	var selected []int
	disabledClicks := 0
	tt := ui.NewTester(func() {
		Breadcrumb(BreadcrumbOptions{
			Key: "crumb",
			OnSelect: func(index int, item BreadcrumbItem) {
				selected = append(selected, index)
			},
			Items: []BreadcrumbItem{
				{Label: "Home", OnClick: func() { clicks = append(clicks, "home") }},
				{Label: "Library", OnClick: func() { clicks = append(clicks, "library") }},
				{Label: "Locked", Disabled: true, OnClick: func() { disabledClicks++ }},
				{Label: "Guide"},
			},
		})
	}, 420, 240)
	defer tt.Engine().Close()

	for _, want := range []string{"Home", "Library", "Locked", "Guide", "/"} {
		if !tt.HasText(want) {
			t.Fatalf("breadcrumb text %q missing: %v", want, tt.Texts())
		}
	}
	current := tt.FindKey("crumb-item-3")
	if ax := axByTarget(t, tt, current); ax.Value != "current" || ax.Role != ui.AXRoleStaticText || !ax.Enabled {
		t.Fatalf("default last item AX = %+v, want current static text", ax)
	}
	// Current item is static text; clicking must not trigger OnSelect.
	tt.ClickKey("crumb-item-3")
	if len(selected) != 0 || len(clicks) != 0 {
		t.Fatalf("current item must not be interactive: selected=%v clicks=%v", selected, clicks)
	}

	link := tt.FindKey("crumb-item-1")
	linkAX := axByTarget(t, tt, link)
	if linkAX.Role != ui.AXRoleLink || linkAX.Label != "Library" || !linkAX.Enabled || linkAX.Value != "" {
		t.Fatalf("breadcrumb link AX = %+v", linkAX)
	}
	tt.ClickKey("crumb-item-1")
	if len(clicks) != 1 || clicks[0] != "library" || len(selected) != 1 || selected[0] != 1 {
		t.Fatalf("click item1: clicks=%v selected=%v", clicks, selected)
	}

	locked := tt.FindKey("crumb-item-2")
	if ax := axByTarget(t, tt, locked); ax.Enabled || ax.Role != ui.AXRoleLink {
		t.Fatalf("disabled breadcrumb AX = %+v", ax)
	}
	tt.ClickKey("crumb-item-2")
	tt.Engine().AccessibilityNodeAction(locked, "press")
	if disabledClicks != 0 || len(selected) != 1 {
		t.Fatalf("disabled segment reacted: clicks=%d selected=%v", disabledClicks, selected)
	}

	// Focus sequence skips disabled item 2 and stops before static current item.
	tt.FindKey("crumb-item-0").RequestFocus()
	tt.Press("Tab")
	if tt.FocusedKey() != "crumb-item-1" {
		t.Fatalf("Tab from Home = %q, want Library", tt.FocusedKey())
	}
	tt.Press("Tab")
	if tt.FocusedKey() == "crumb-item-2" || tt.FocusedKey() == "crumb-item-3" {
		t.Fatalf("Tab reached disabled/current segment: %q", tt.FocusedKey())
	}
	tt.FindKey("crumb-item-1").RequestFocus()
	tt.Press("Enter")
	if len(clicks) != 2 || clicks[1] != "library" {
		t.Fatalf("Enter activation failed: clicks=%v", clicks)
	}
	tt.Press(" ")
	if len(clicks) != 3 || clicks[2] != "library" {
		t.Fatalf("Space activation failed: clicks=%v", clicks)
	}
}

func TestBreadcrumbExplicitCurrentAndCustomSeparator(t *testing.T) {
	var selected []int
	tt := ui.NewTester(func() {
		ui.Column().Gap(8).Children(func() {
			Breadcrumb(BreadcrumbOptions{
				Key:       "explicit",
				Separator: "›",
				OnSelect:  func(index int, _ BreadcrumbItem) { selected = append(selected, index) },
				Items: []BreadcrumbItem{
					{Label: "Root"},
					{Label: "Current", Current: true},
					{Label: "Leaf"},
				},
			})
			Breadcrumb(BreadcrumbOptions{
				Key:      "off",
				Disabled: true,
				Items:    []BreadcrumbItem{{Label: "A"}, {Label: "B"}},
			})
		})
	}, 420, 240)
	defer tt.Engine().Close()

	if !tt.HasText("›") {
		t.Fatalf("custom separator missing: %v", tt.Texts())
	}
	cur := axByTarget(t, tt, tt.FindKey("explicit-item-1"))
	if cur.Value != "current" {
		t.Fatalf("explicit current AX = %+v", cur)
	}
	leaf := tt.FindKey("explicit-item-2")
	if ax := axByTarget(t, tt, leaf); ax.Role != ui.AXRoleLink || ax.Value != "" {
		t.Fatalf("leaf after explicit current should be link: %+v", ax)
	}
	tt.ClickKey("explicit-item-2")
	if len(selected) != 1 || selected[0] != 2 {
		t.Fatalf("leaf click onSelect = %v, want [2]", selected)
	}
	// Disabled root disables clickable A; B is static current.
	a := tt.FindKey("off-item-0")
	if ax := axByTarget(t, tt, a); ax.Enabled {
		t.Fatalf("globally disabled breadcrumb link must be disabled: %+v", ax)
	}
	tt.ClickKey("off-item-0")
	if len(selected) != 1 {
		t.Fatalf("disabled breadcrumb fired selection: %v", selected)
	}
}
