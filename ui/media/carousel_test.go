package media

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestCarouselNavigationClampAndCallbacks(t *testing.T) {
	idx := ui.NewSignal(0)
	var changes []int
	tt := ui.NewTester(func() {
		Carousel(CarouselOptions{
			Items: []CarouselItem{
				{Label: "Page one", Content: func() *ui.Node { return ui.Text("Page one") }},
				{Label: "Page two", Content: func() *ui.Node { return ui.Text("Page two") }},
				{Label: "Page three", Content: func() *ui.Node { return ui.Text("Page three") }},
			},
			Index:    idx,
			OnChange: func(i int) { changes = append(changes, i) },
			Key:      "car",
			Width:    360,
		})
	}, 500, 400)
	defer tt.Engine().Close()
	tt.Scene()

	if !tt.HasText("Page one") || tt.HasText("Page two") || tt.HasText("Page three") {
		t.Fatalf("initial pages wrong: %v", tt.Texts())
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Carousel")
	if len(ax) != 1 || ax[0].Value != "1 of 3" {
		t.Fatalf("carousel AX = %+v", ax)
	}

	// Keyboard navigation on focused root.
	root := tt.FindKey("car")
	root.RequestFocus()
	if tt.FocusedKey() != "car" {
		t.Fatalf("carousel not focused: %q", tt.FocusedKey())
	}
	tt.Press("Right")
	if idx.Peek() != 1 || len(changes) != 1 || changes[0] != 1 || !tt.HasText("Page two") {
		t.Fatalf("Right key: idx=%d changes=%v texts=%v", idx.Peek(), changes, tt.Texts())
	}
	tt.Press("End")
	if idx.Peek() != 2 || len(changes) != 2 || changes[1] != 2 || !tt.HasText("Page three") {
		t.Fatalf("End key: idx=%d changes=%v", idx.Peek(), changes)
	}
	// Clamped at the end: no change, no callback.
	tt.Press("Right")
	if idx.Peek() != 2 || len(changes) != 2 {
		t.Fatalf("Right at end should clamp: idx=%d changes=%v", idx.Peek(), changes)
	}
	tt.Press("Left")
	if idx.Peek() != 1 || len(changes) != 3 || changes[2] != 1 {
		t.Fatalf("Left key: idx=%d changes=%v", idx.Peek(), changes)
	}
	tt.Press("Home")
	if idx.Peek() != 0 || len(changes) != 4 || changes[3] != 0 {
		t.Fatalf("Home key: idx=%d changes=%v", idx.Peek(), changes)
	}

	// Prev button disabled at first page does nothing; Next advances.
	tt.ClickKey("car-prev")
	if idx.Peek() != 0 || len(changes) != 4 {
		t.Fatalf("disabled prev changed index: idx=%d changes=%v", idx.Peek(), changes)
	}
	tt.ClickKey("car-next")
	if idx.Peek() != 1 || len(changes) != 5 || changes[4] != 1 {
		t.Fatalf("next button: idx=%d changes=%v", idx.Peek(), changes)
	}
	tt.ClickKey("car-prev")
	if idx.Peek() != 0 || len(changes) != 6 || changes[5] != 0 {
		t.Fatalf("prev button: idx=%d changes=%v", idx.Peek(), changes)
	}
	// Numbered index buttons select directly.
	tt.ClickKey("car-page-2")
	if idx.Peek() != 2 || len(changes) != 7 || changes[6] != 2 || !tt.HasText("Page three") {
		t.Fatalf("page-2 button: idx=%d changes=%v", idx.Peek(), changes)
	}
	tt.ClickKey("car-next")
	if idx.Peek() != 2 || len(changes) != 7 {
		t.Fatalf("next at end changed: idx=%d changes=%v", idx.Peek(), changes)
	}

	// Out-of-range external index clamps display and navigation.
	idx.Set(99)
	tt.Pump()
	if !tt.HasText("Page three") || len(changes) != 7 {
		t.Fatalf("external out-of-range display: texts=%v changes=%v", tt.Texts(), changes)
	}
	ax = tt.FindAX(ui.AXRoleGroup, "Carousel")
	if len(ax) != 1 || ax[0].Value != "3 of 3" {
		t.Fatalf("clamped AX value = %+v", ax)
	}
	tt.ClickKey("car-prev")
	if idx.Peek() != 1 || len(changes) != 8 || changes[7] != 1 {
		t.Fatalf("prev from clamped external: idx=%d changes=%v", idx.Peek(), changes)
	}
	idx.Set(-7)
	tt.Pump()
	if !tt.HasText("Page one") {
		t.Fatalf("negative index display: %v", tt.Texts())
	}
	tt.ClickKey("car-next")
	if idx.Peek() != 1 || len(changes) != 9 || changes[8] != 1 {
		t.Fatalf("next from negative clamped: idx=%d changes=%v", idx.Peek(), changes)
	}
}

func TestCarouselDisabledAndEmpty(t *testing.T) {
	idx := ui.NewSignal(0)
	changes := 0
	tt := ui.NewTester(func() {
		Carousel(CarouselOptions{
			Items: []CarouselItem{
				{Label: "One", Content: func() *ui.Node { return ui.Text("One") }},
				{Label: "Two", Content: func() *ui.Node { return ui.Text("Two") }},
			},
			Index:    idx,
			Disabled: true,
			OnChange: func(int) { changes++ },
			Key:      "car-off",
		})
	}, 400, 300)
	defer tt.Engine().Close()
	tt.Scene()
	tt.ClickKey("car-off-next")
	if idx.Peek() != 0 || changes != 0 {
		t.Fatalf("disabled carousel navigated: idx=%d changes=%d", idx.Peek(), changes)
	}
	root := tt.FindKey("car-off")
	root.RequestFocus()
	if tt.FocusedKey() != "" {
		t.Fatalf("disabled carousel focused: %q", tt.FocusedKey())
	}
	tt.Press("Right")
	if idx.Peek() != 0 {
		t.Fatalf("disabled carousel key changed index: %d", idx.Peek())
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Carousel")
	if len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled carousel AX = %+v", ax)
	}

	ttEmpty := ui.NewTester(func() {
		Carousel(CarouselOptions{Key: "empty"})
	}, 300, 200)
	defer ttEmpty.Engine().Close()
	ttEmpty.Scene()
	if len(ttEmpty.FindAX(ui.AXRoleGroup, "Carousel")) != 1 {
		t.Fatal("empty carousel missing AX group")
	}
}
