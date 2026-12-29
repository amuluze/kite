package media

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestAvatarInitialsColorAndAX(t *testing.T) {
	img := makeTestImage(t, 4, 4)
	tt := ui.NewTester(func() {
		ui.Column().Gap(8).Children(func() {
			Avatar(AvatarOptions{Name: "Ada Lovelace", Size: 48, Key: "av"})
			Avatar(AvatarOptions{Name: "Grace Hopper", Initials: "GH", Size: 40, Radius: 6, Color: ui.ThemeSurfaceAlt, Foreground: ui.ThemeText, Key: "av2"})
			Avatar(AvatarOptions{Name: "Picture", Image: img, Size: 32, Radius: 8, Label: "Profile photo", Key: "av3"})
			Avatar(AvatarOptions{Name: "Off", Disabled: true, Key: "av4"})
		})
	}, 400, 300)
	defer tt.Engine().Close()

	tt.Scene()
	if !tt.HasText("AL") {
		t.Fatalf("expected derived initials AL, texts=%v", tt.Texts())
	}
	if !tt.HasText("GH") {
		t.Fatalf("expected explicit initials GH, texts=%v", tt.Texts())
	}

	av := tt.FindKey("av")
	b := av.Bounds()
	if b.W != 48 || b.H != 48 {
		t.Fatalf("avatar size = %v x %v, want 48x48", b.W, b.H)
	}
	scene := tt.Scene()
	foundRect := false
	for _, op := range scene.Ops {
		if op.Kind == ui.OpRect && op.Radius == 24 && op.Color == ui.DefaultTheme.Accent {
			foundRect = true
		}
	}
	if !foundRect {
		t.Fatal("expected circular accent background rect")
	}

	// Image avatar draws an image with the configured radius.
	av3 := tt.FindKey("av3")
	if av3.Bounds().W != 32 || av3.Bounds().H != 32 {
		t.Fatalf("image avatar size = %+v", av3.Bounds())
	}
	scene = tt.Scene()
	imgOpFound := false
	radiusOK := false
	for _, op := range scene.Ops {
		if op.Kind == ui.OpImage && op.Radius == 8 {
			radiusOK = true
		}
	}
	for _, im := range scene.Images {
		if im.Img == img {
			imgOpFound = true
		}
	}
	if !imgOpFound || !radiusOK {
		t.Fatalf("expected image avatar draw with radius 8 (img=%v radius=%v)", imgOpFound, radiusOK)
	}

	// Disabled avatar reflects enabled=false in accessibility and muted colors.
	disabledAX := tt.FindAX(ui.AXRoleStaticText, "Off")
	if len(disabledAX) != 1 || disabledAX[0].Enabled {
		t.Fatalf("disabled avatar AX = %+v", disabledAX)
	}
	enabledAX := tt.FindAX(ui.AXRoleStaticText, "Ada Lovelace")
	if len(enabledAX) != 1 || !enabledAX[0].Enabled {
		t.Fatalf("enabled avatar AX = %+v", enabledAX)
	}
	photoAX := tt.FindAX(ui.AXRoleStaticText, "Profile photo")
	if len(photoAX) != 1 {
		t.Fatalf("image avatar label AX = %+v", photoAX)
	}

	// Empty name falls back to ? and generic label.
	ttEmpty := ui.NewTester(func() {
		Avatar(AvatarOptions{Key: "empty"})
	}, 200, 200)
	defer ttEmpty.Engine().Close()
	if !ttEmpty.HasText("?") {
		t.Fatalf("empty avatar fallback text missing: %v", ttEmpty.Texts())
	}
	if ax := ttEmpty.FindAX(ui.AXRoleStaticText, "Avatar"); len(ax) != 1 {
		t.Fatalf("empty avatar AX = %+v", ax)
	}
}
