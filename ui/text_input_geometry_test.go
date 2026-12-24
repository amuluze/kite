package ui

import (
	"math"
	"strings"
	"testing"
)

func TestTextInputNaturalGeometryStableAndTypingSkipsRemeasure(t *testing.T) {
	a := NewSignal("short")
	areaVal := NewSignal("one line")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Row().Gap(10).Children(func() {
				TextInput(a).Key("inA")
				TextInput(NewSignal("")).Key("siblingB").Width(90)
			})
			Row().Gap(8).Children(func() {
				TextArea(areaVal).Key("areaA").NoWrap() // NoWrap pins explicit-newline natural height semantics
				TextInput(NewSignal("")).Key("siblingC").Width(80)
			})
		})
	}, 600, 200)

	inA := tt.FindKey("inA")
	sibB := tt.FindKey("siblingB")
	area := tt.FindKey("areaA")
	sibC := tt.FindKey("siblingC")
	if math.Abs(inA.Bounds().W-200) > 1e-6 || math.Abs(area.Bounds().W-220) > 1e-6 {
		t.Fatalf("initial natural widths = %v / %v, want 200 / 220", inA.Bounds().W, area.Bounds().W)
	}
	bX := sibB.Bounds().X
	cX := sibC.Bounds().X
	hA := inA.Bounds().H

	// Long unwrapped values must not resize fields or push sibling controls.
	a.Set(strings.Repeat("0123456789abcdef", 30))
	areaVal.Set(strings.Repeat("界", 200))
	tt.Scene()
	if inA.Bounds().W != 200 || sibB.Bounds().X != bX || inA.Bounds().H != hA {
		t.Fatalf("TextInput geometry moved with text: W=%v H=%v siblingX=%v (want 200/%v/%v)", inA.Bounds().W, inA.Bounds().H, sibB.Bounds().X, hA, bX)
	}
	if area.Bounds().W != 220 || sibC.Bounds().X != cX {
		t.Fatalf("TextArea long line changed width or pushed sibling: W=%v siblingX=%v", area.Bounds().W, sibC.Bounds().X)
	}

	// Typing in TextInput marks placement dirty without invalidating its
	// natural-size measurement cache.
	tt.ClickKey("inA")
	tt.Scene()
	tt.Engine().HandleText("typed")
	if !inA.layoutDirty || inA.measureDirty {
		t.Fatalf("TextInput typing dirty flags = layout:%v measure:%v, want layout only", inA.layoutDirty, inA.measureDirty)
	}
	tt.Scene()
	if sibB.Bounds().X != bX || inA.Bounds().W != 200 {
		t.Fatalf("typing shifted sibling geometry: B.X=%v A.W=%v", sibB.Bounds().X, inA.Bounds().W)
	}

	// Explicit newlines still increase auto-height while width stays stable.
	areaH := area.Bounds().H
	areaVal.Set(strings.Repeat("line\n", 6) + "end")
	tt.Scene()
	if area.Bounds().H <= areaH || area.Bounds().W != 220 {
		t.Fatalf("Enter should grow natural height, not width: H=%v->%v W=%v", areaH, area.Bounds().H, area.Bounds().W)
	}

	// Font size changes are genuine natural-height changes and still remeasure.
	tt.FindKey("inA").FontSize(20)
	tt.Scene()
	if inA.Bounds().H == hA {
		t.Fatalf("FontSize change did not update TextInput natural height: still %v", inA.Bounds().H)
	}
}
