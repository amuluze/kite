package media

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestCommentRecursiveRepliesActionsAndAX(t *testing.T) {
	likes := 0
	deepReplies := 0
	tt := ui.NewTester(func() {
		ui.Column().Width(500).Children(func() {
			Comment(CommentOptions{
				Avatar: func() *ui.Node {
					return Avatar(AvatarOptions{Name: "Ada", Size: 32})
				},
				Author: "Ada",
				Time:   "10:00",
				Body:   "Root comment",
				Actions: []CommentAction{
					{Label: "Like", Key: "c0-like", OnClick: func() { likes++ }},
				},
				Replies: []CommentOptions{
					{
						Author: "Bob",
						Time:   "10:05",
						Body:   "First reply",
						Key:    "c1",
						Replies: []CommentOptions{
							{
								Author: "Cid",
								Time:   "10:10",
								Body:   "Deep reply",
								Key:    "c2",
								Actions: []CommentAction{
									{Label: "Answer", Key: "c2-answer", OnClick: func() { deepReplies++ }},
								},
							},
						},
					},
				},
				Key: "c0",
			})
		})
	}, 600, 500)
	defer tt.Engine().Close()
	tt.Scene()

	for _, want := range []string{"Ada", "10:00", "Root comment", "Like", "Bob", "First reply", "Cid", "10:10", "Deep reply", "Answer", "A"} {
		if !tt.HasText(want) {
			t.Fatalf("missing comment text %q; texts=%v", want, tt.Texts())
		}
	}
	// Recursion indents replies deeper at each level.
	c0 := tt.FindKey("c0")
	c1 := tt.FindKey("c1")
	c2 := tt.FindKey("c2")
	if c0 == nil || c1 == nil || c2 == nil {
		t.Fatalf("missing comment keys: c0=%v c1=%v c2=%v", c0 != nil, c1 != nil, c2 != nil)
	}
	if !(c0.Bounds().X < c1.Bounds().X && c1.Bounds().X < c2.Bounds().X) {
		t.Fatalf("reply depth not indented: x0=%v x1=%v x2=%v", c0.Bounds().X, c1.Bounds().X, c2.Bounds().X)
	}

	if !tt.ClickKey("c0-like") || likes != 1 {
		t.Fatalf("root action failed: %d", likes)
	}
	if !tt.ClickKey("c2-answer") || deepReplies != 1 {
		t.Fatalf("deep reply action failed: %d", deepReplies)
	}
	group := tt.FindAX(ui.AXRoleGroup, "Ada: Root comment")
	if len(group) != 1 || !group[0].Enabled {
		t.Fatalf("root comment AX = %+v", group)
	}
	if replyAX := tt.FindAX(ui.AXRoleGroup, "Cid: Deep reply"); len(replyAX) != 1 {
		t.Fatalf("deep reply AX = %+v", replyAX)
	}
}

func TestCommentDisabled(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		ui.Column().Width(400).Children(func() {
			Comment(CommentOptions{
				Author: "Off",
				Body:   "Disabled comment",
				Actions: []CommentAction{
					{Label: "Act", Key: "c-off-act", OnClick: func() { clicks++ }},
				},
				Replies: []CommentOptions{
					{
						Author: "Kid",
						Body:   "Nested disabled",
						Key:    "c-off-kid",
						Actions: []CommentAction{
							{Label: "Nested act", Key: "c-off-nested", OnClick: func() { clicks++ }},
						},
					},
				},
				Disabled: true,
				Key:      "c-off",
			})
		})
	}, 500, 400)
	defer tt.Engine().Close()
	tt.Scene()
	tt.ClickKey("c-off-act")
	tt.ClickKey("c-off-nested")
	if clicks != 0 {
		t.Fatalf("disabled comment action activated: %d", clicks)
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Off: Disabled comment")
	if len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled comment AX = %+v", ax)
	}
	btnAX := tt.FindAX(ui.AXRoleButton, "Act")
	if len(btnAX) != 1 || btnAX[0].Enabled {
		t.Fatalf("disabled comment action AX = %+v", btnAX)
	}
}
