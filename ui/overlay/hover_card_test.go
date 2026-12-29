package overlay

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestHoverCardOpensOnHoverStaysOverCardAndClosesOnLeave(t *testing.T) {
	var closes []ui.PopoverCloseReason
	tt := ui.NewTester(func() {
		trigger := ui.Button("Hover target").Key("hover-trigger")
		HoverCard(trigger, nil, HoverCardOptions{
			Content: func() {
				ui.Text("Hover card content").Key("hover-body")
			},
			OnClose: func(r ui.PopoverCloseReason) { closes = append(closes, r) },
		})
	}, 600, 400)
	defer tt.Engine().Close()

	trigger := tt.FindKey("hover-trigger")
	tb := trigger.Bounds()
	tt.Move(tb.X+tb.W/2, tb.Y+tb.H/2)
	tt.Pump()
	if tt.FindKey("ui-hover-card") == nil || !tt.HasText("Hover card content") {
		t.Fatalf("hover card did not open on hover: %v", tt.Texts())
	}

	body := tt.FindKey("hover-body")
	if body == nil {
		t.Fatal("missing hover card content key")
	}
	bb := body.Bounds()
	tt.Move(bb.X+bb.W/2, bb.Y+bb.H/2)
	tt.Pump()
	if tt.FindKey("ui-hover-card") == nil || !tt.HasText("Hover card content") {
		t.Fatal("hover card closed while pointer was over the card")
	}

	tt.Move(580, 380)
	tt.Pump()
	if tt.FindKey("ui-hover-card") != nil || tt.HasText("Hover card content") {
		t.Fatal("hover card leaked after pointer left trigger and card")
	}
	if len(closes) != 1 || closes[0] != ui.PopoverClosedProgrammatic {
		t.Fatalf("leave close reason = %v", closes)
	}
}

func TestHoverCardEscapeOutsideSignalAndDisabled(t *testing.T) {
	t.Run("escape and outside close", func(t *testing.T) {
		open := ui.NewSignal(false)
		var reasons []ui.PopoverCloseReason
		tt := ui.NewTester(func() {
			ui.Column().Children(func() {
				trigger := ui.Button("Hover target").Key("hover-trigger")
				HoverCard(trigger, open, HoverCardOptions{
					Content: func() { ui.Text("Card body") },
					OnClose: func(r ui.PopoverCloseReason) { reasons = append(reasons, r) },
				})
			})
		}, 600, 400)
		defer tt.Engine().Close()

		open.Set(true)
		tt.Pump()
		if tt.FindKey("ui-hover-card") == nil {
			t.Fatal("signal open did not show hover card")
		}
		tt.Press("Escape")
		tt.Pump()
		if open.Peek() || tt.FindKey("ui-hover-card") != nil || len(reasons) != 1 || reasons[0] != ui.PopoverClosedEscape {
			t.Fatalf("escape: open=%v reasons=%v", open.Peek(), reasons)
		}
		if tt.HasText("Card body") {
			t.Fatal("hover card content leaked after Escape")
		}

		open.Set(true)
		tt.Pump()
		tt.Click(580, 380)
		tt.Pump()
		if open.Peek() || tt.FindKey("ui-hover-card") != nil {
			t.Fatal("outside press did not close hover card")
		}
	})

	t.Run("disabled trigger never opens", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			trigger := ui.Button("Hover target").Key("hover-trigger")
			HoverCard(trigger, open, HoverCardOptions{
				Disabled: true,
				Content:  func() { ui.Text("Card body") },
			})
		}, 600, 400)
		defer tt.Engine().Close()

		trigger := tt.FindKey("hover-trigger")
		tb := trigger.Bounds()
		tt.Move(tb.X+tb.W/2, tb.Y+tb.H/2)
		tt.Pump()
		open.Set(true)
		tt.Pump()
		if tt.FindKey("ui-hover-card") != nil {
			t.Fatal("disabled hover card opened")
		}
	})

	t.Run("nil trigger returns nil", func(t *testing.T) {
		if got := HoverCard(nil, nil, HoverCardOptions{Content: func() {}}); got != nil {
			t.Fatalf("HoverCard(nil trigger) = %v, want nil", got)
		}
	})
}
