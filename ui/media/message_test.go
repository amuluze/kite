package media

import (
	"strings"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestMessageCompositionActionsAndAX(t *testing.T) {
	clicks := 0
	disabledClicks := 0
	tt := ui.NewTester(func() {
		ui.Column().Width(500).Children(func() {
			Message(MessageOptions{
				Avatar: func() *ui.Node {
					return Avatar(AvatarOptions{Name: "Ada Lovelace", Size: 32})
				},
				Author: "Ada Lovelace",
				Time:   "09:41",
				Body:   "Hello\nfrom Ada",
				Actions: []MessageAction{
					{Label: "Reply", Key: "msg-reply", OnClick: func() { clicks++ }},
					{Label: "Blocked", Key: "msg-blocked", Disabled: true, OnClick: func() { disabledClicks++ }},
				},
				Key: "msg",
			})
		})
	}, 600, 400)
	defer tt.Engine().Close()
	tt.Scene()

	for _, want := range []string{"Ada Lovelace", "09:41", "Hello", "from Ada", "Reply", "Blocked", "AL"} {
		if !tt.HasText(want) {
			t.Fatalf("missing message text %q; texts=%v", want, tt.Texts())
		}
	}
	scene := tt.Scene()
	author := findTextOp(t, scene, "Ada Lovelace")
	timeOp := findTextOp(t, scene, "09:41")
	if timeOp.X <= author.X {
		t.Fatalf("time should follow author: author.X=%v time.X=%v", author.X, timeOp.X)
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Ada Lovelace: Hello\nfrom Ada")
	if len(ax) != 1 || !ax[0].Enabled {
		t.Fatalf("message AX = %+v", ax)
	}

	// Click and keyboard and AX activation.
	if !tt.ClickKey("msg-reply") || clicks != 1 {
		t.Fatalf("reply click failed: clicks=%d", clicks)
	}
	tt.ClickKey("msg-blocked")
	if disabledClicks != 0 {
		t.Fatalf("disabled action clicked: %d", disabledClicks)
	}
	if !tt.PressAX(ui.AXRoleButton, "Reply") || clicks != 2 {
		t.Fatalf("AX press on message action failed: clicks=%d", clicks)
	}

	// Long body wraps inside the content column.
	longTT := ui.NewTester(func() {
		ui.Column().Width(400).Children(func() {
			Message(MessageOptions{
				Author: "Long",
				Body:   strings.Repeat("wrapping body text ", 12),
				Key:    "long",
			})
		})
	}, 500, 500)
	defer longTT.Engine().Close()
	sceneLong := longTT.Scene()
	if countTextOps(sceneLong, "wrapping") < 2 {
		t.Fatalf("long message body did not wrap: %v", longTT.Texts())
	}
}

func TestMessageDisabled(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		ui.Column().Width(400).Children(func() {
			Message(MessageOptions{
				Author: "Off",
				Time:   "10:00",
				Body:   "Disabled body",
				Actions: []MessageAction{
					{Label: "Act", Key: "off-act", OnClick: func() { clicks++ }},
				},
				Disabled: true,
				Key:      "msg-off",
			})
		})
	}, 500, 300)
	defer tt.Engine().Close()
	tt.Scene()
	tt.ClickKey("off-act")
	tt.PressAX(ui.AXRoleButton, "Act")
	if clicks != 0 {
		t.Fatalf("disabled message action activated: %d", clicks)
	}
	ax := tt.FindAX(ui.AXRoleButton, "Act")
	if len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled action AX = %+v", ax)
	}
	group := tt.FindAX(ui.AXRoleGroup, "Off: Disabled body")
	if len(group) != 1 || group[0].Enabled {
		t.Fatalf("disabled message AX = %+v", group)
	}
}
