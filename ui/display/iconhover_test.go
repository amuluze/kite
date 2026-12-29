package display

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestIconHover(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Pad(80).Children(func() {
			IconHover("i", func() {
				ui.Text("Hidden details")
			}, IconHoverOptions{Key: "info", Label: "Info"})
		})
	}, 320, 260)

	if tt.HasText("Hidden details") {
		t.Fatalf("IconHover content visible before hover")
	}
	trigger := tt.FindKey("info")
	if trigger == nil || trigger.Bounds().W <= 0 || trigger.Bounds().H <= 0 {
		t.Fatalf("IconHover trigger not laid out")
	}
	if len(tt.FindAX(ui.AXRoleButton, "Info")) != 1 {
		t.Fatalf("IconHover trigger AX missing")
	}
	b := trigger.Bounds()
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	if !tt.HasText("Hidden details") {
		t.Fatalf("IconHover did not reveal on hover: %v", tt.Texts())
	}
	tt.Move(5, 5)
	if tt.HasText("Hidden details") {
		t.Fatalf("IconHover did not hide after hover leave: %v", tt.Texts())
	}

	// Keyboard focus reveals content; Escape hides it.
	tt.Press("Tab")
	if tt.FocusedKey() != "info" {
		t.Fatalf("Tab focus = %q, want info", tt.FocusedKey())
	}
	if !tt.HasText("Hidden details") {
		t.Fatalf("IconHover did not reveal on focus: %v", tt.Texts())
	}
	tt.Press("Escape")
	if tt.HasText("Hidden details") {
		t.Fatalf("IconHover stayed visible after focus cleared: %v", tt.Texts())
	}

	// Click pins content open; clearing focus and moving the pointer away keeps it open; AX press unpins it.
	if !tt.ClickKey("info") {
		t.Fatalf("click trigger failed")
	}
	if !tt.HasText("Hidden details") {
		t.Fatalf("click did not reveal content")
	}
	tt.Move(5, 5)
	tt.Press("Escape")
	if !tt.HasText("Hidden details") {
		t.Fatalf("pinned IconHover hid on blur: %v", tt.Texts())
	}
	if !tt.PressAX(ui.AXRoleButton, "Info") {
		t.Fatalf("AX press on IconHover trigger failed")
	}
	if tt.HasText("Hidden details") {
		t.Fatalf("AX press did not unpin IconHover: %v", tt.Texts())
	}

	// Missing content callback is tolerated.
	empty := ui.NewTester(func() {
		IconHover("i", nil, IconHoverOptions{Key: "empty", Label: "Empty"})
	}, 200, 120)
	if n := empty.FindKey("empty"); n == nil {
		t.Fatalf("empty IconHover missing")
	}
	empty.Press("Tab")
	if empty.HasText("") {
		t.Fatalf("empty IconHover rendered text")
	}
}

func TestIconHoverDisabled(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Pad(60).Children(func() {
			IconHover("i", func() {
				ui.Text("Secret details")
			}, IconHoverOptions{Key: "info", Label: "Info", Disabled: true})
		})
	}, 280, 220)
	trigger := tt.FindKey("info")
	if trigger == nil {
		t.Fatalf("disabled trigger missing")
	}
	b := trigger.Bounds()
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	if tt.HasText("Secret details") {
		t.Fatalf("disabled IconHover revealed on hover")
	}
	tt.Press("Tab")
	if tt.FocusedKey() != "" {
		t.Fatalf("disabled IconHover entered focus chain: %q", tt.FocusedKey())
	}
	tt.ClickKey("info")
	if tt.HasText("Secret details") {
		t.Fatalf("disabled IconHover revealed on click")
	}
	ax := tt.FindAX(ui.AXRoleButton, "Info")
	if len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled IconHover AX = %+v", ax)
	}
	if tt.PressAX(ui.AXRoleButton, "Info") || tt.HasText("Secret details") {
		t.Fatalf("disabled IconHover activated via AX")
	}
}
