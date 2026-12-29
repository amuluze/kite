package media

import (
	"fmt"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestMessageScrollerOffsetJumpAndClicks(t *testing.T) {
	offset := ui.NewSignal(0.0)
	clicks := make([]int, 8)
	items := make([]func() *ui.Node, 8)
	for i := range 8 {
		idx := i
		items[i] = func() *ui.Node {
			return ui.Column().Height(60).Children(func() {
				ui.Button(fmt.Sprintf("Msg %d", idx)).
					Key(fmt.Sprintf("msg-%d", idx)).
					OnClick(func() { clicks[idx]++ })
			})
		}
	}
	tt := ui.NewTester(func() {
		MessageScroller(MessageScrollerOptions{
			Items:  items,
			Height: 150,
			Offset: offset,
			Key:    "ms",
		})
	}, 500, 400)
	defer tt.Engine().Close()
	tt.Scene()

	scroll := tt.FindKey("ms-viewport")
	if scroll == nil {
		t.Fatal("missing message scroller viewport key")
	}
	if scroll.ScrollOffset() != 0 {
		t.Fatalf("initial offset = %v, want 0", scroll.ScrollOffset())
	}
	// Items receive clicks through the scroll container.
	if !tt.ClickKey("msg-0") || clicks[0] != 1 {
		t.Fatalf("first item click swallowed: %d", clicks[0])
	}

	// External offset drives the scroll position.
	offset.Set(120)
	tt.Pump()
	if !approxEq(scroll.ScrollOffset(), 120, 0.01) {
		t.Fatalf("external offset = %v, want 120", scroll.ScrollOffset())
	}
	offset.Set(9999)
	tt.Pump()
	clamped := scroll.ScrollOffset()
	if clamped <= 120 || clamped >= 9999 {
		t.Fatalf("offset not clamped: %v", clamped)
	}
	offset.Set(0)
	tt.Pump()
	if !approxEq(scroll.ScrollOffset(), 0, 0.01) {
		t.Fatalf("offset reset failed: %v", scroll.ScrollOffset())
	}

	// Jump buttons scroll to bottom and top; top also resets the offset signal.
	tt.ClickKey("ms-bottom")
	if scroll.ScrollOffset() <= 0 {
		t.Fatalf("bottom jump did not scroll: %v", scroll.ScrollOffset())
	}
	offset.Set(60)
	tt.Pump()
	tt.ClickKey("ms-top")
	if scroll.ScrollOffset() != 0 || offset.Peek() != 0 {
		t.Fatalf("top jump: scroll=%v offset=%v", scroll.ScrollOffset(), offset.Peek())
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Messages")
	if len(ax) != 1 || !ax[0].Enabled {
		t.Fatalf("message scroller AX = %+v", ax)
	}
}

func TestMessageScrollerDisabled(t *testing.T) {
	clicks := 0
	offset := ui.NewSignal(0.0)
	tt := ui.NewTester(func() {
		MessageScroller(MessageScrollerOptions{
			Items: []func() *ui.Node{
				func() *ui.Node {
					return ui.Column().Height(60).Children(func() {
						ui.Button("Msg").Key("dis-msg").OnClick(func() { clicks++ })
					})
				},
				func() *ui.Node { return ui.Column().Height(200) },
				func() *ui.Node { return ui.Column().Height(200) },
			},
			Height:   120,
			Offset:   offset,
			Disabled: true,
			Key:      "ms-off",
		})
	}, 400, 300)
	defer tt.Engine().Close()
	tt.Scene()
	tt.ClickKey("dis-msg")
	tt.ClickKey("ms-off-bottom")
	if clicks != 0 {
		t.Fatalf("disabled item clicked: %d", clicks)
	}
	scroll := tt.FindKey("ms-off-viewport")
	if scroll.ScrollOffset() != 0 {
		t.Fatalf("disabled jump scrolled: %v", scroll.ScrollOffset())
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Messages")
	if len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled scroller AX = %+v", ax)
	}
}
