package media

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestAttachmentContentStatusAndClick(t *testing.T) {
	img := makeTestImage(t, 4, 4)
	clicks := 0
	tt := ui.NewTester(func() {
		ui.Column().Width(400).Gap(8).Children(func() {
			Attachment(AttachmentOptions{Name: "report.pdf", Size: 1536, Status: AttachmentSuccess, Image: img, OnClick: func() { clicks++ }, Key: "att"})
			Attachment(AttachmentOptions{Name: "sync.bin", Size: 12, Status: AttachmentUploading, Key: "att-pending"})
			Attachment(AttachmentOptions{Name: "slow.zip", Size: 2048, Status: AttachmentWarning, Key: "att-warn"})
			Attachment(AttachmentOptions{Name: "bad.png", Size: 1024 * 1024, Status: AttachmentError, Key: "att-err"})
			Attachment(AttachmentOptions{Name: "off.txt", Size: 2000, Status: AttachmentSuccess, OnClick: func() { clicks += 100 }, Disabled: true, Key: "att-off"})
		})
	}, 500, 400)
	defer tt.Engine().Close()
	tt.Scene()

	for _, want := range []string{"report.pdf", "1.5 KB", "Uploaded", "sync.bin", "12 B", "Uploading", "slow.zip", "2.0 KB", "Warning", "bad.png", "1.0 MB", "Failed"} {
		if !tt.HasText(want) {
			t.Fatalf("missing attachment text %q; texts=%v", want, tt.Texts())
		}
	}

	scene := tt.Scene()
	if len(scene.Images) == 0 {
		t.Fatal("expected thumbnail image op")
	}
	// Status colors map to distinct semantic tokens.
	colors := map[string]ui.Color{}
	for _, label := range []string{"Uploaded", "Uploading", "Warning", "Failed"} {
		op := findTextOp(t, scene, label)
		colors[label] = op.Color
		if op.Color == (ui.Color{}) {
			t.Fatalf("status %q has zero color", label)
		}
	}
	if colors["Uploaded"] == colors["Warning"] || colors["Uploaded"] == colors["Failed"] || colors["Warning"] == colors["Failed"] {
		t.Fatalf("success/warning/error colors not distinct: %+v", colors)
	}
	if colors["Uploading"] == colors["Failed"] {
		t.Fatal("uploading accent color must differ from error color")
	}

	// Click activates the card.
	tt.ClickKey("att")
	if clicks != 1 {
		t.Fatalf("click count = %d, want 1", clicks)
	}
	// Keyboard Enter on focused card activates too.
	att := tt.FindKey("att")
	att.RequestFocus()
	if tt.FocusedKey() != "att" {
		t.Fatalf("attachment not focusable: %q", tt.FocusedKey())
	}
	tt.Press("Enter")
	if clicks != 2 {
		t.Fatalf("enter activation clicks = %d, want 2", clicks)
	}
	// AX press via ACTION activates.
	if !tt.PressAX(ui.AXRoleButton, "report.pdf, 1.5 KB, Uploaded") {
		t.Fatal("AX press failed on attachment")
	}
	if clicks != 3 {
		t.Fatalf("AX press clicks = %d, want 3", clicks)
	}

	// Disabled attachment ignores click, keyboard and AX.
	tt.ClickKey("att-off")
	if clicks != 3 {
		t.Fatalf("disabled attachment clicked: %d", clicks)
	}
	offAX := tt.FindAX(ui.AXRoleButton, "off.txt, 2.0 KB, Uploaded")
	if len(offAX) != 1 || offAX[0].Enabled {
		t.Fatalf("disabled attachment AX = %+v", offAX)
	}
}

func TestAttachmentWithoutClickIsReadOnlyGroup(t *testing.T) {
	tt := ui.NewTester(func() {
		Attachment(AttachmentOptions{Name: "notes.txt", Size: 100, Status: AttachmentPending, Key: "ro"})
	}, 400, 200)
	defer tt.Engine().Close()
	tt.Scene()
	ax := tt.FindAX(ui.AXRoleGroup, "notes.txt, 100 B, Pending")
	if len(ax) != 1 || !ax[0].Enabled {
		t.Fatalf("read-only attachment AX = %+v", ax)
	}
}
