package media

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

func approxEq(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func findTextOp(t *testing.T, s ui.Scene, text string) ui.Op {
	t.Helper()
	for _, op := range s.Ops {
		if op.Kind == ui.OpText && op.Text == text {
			return op
		}
	}
	t.Fatalf("text op %q not found in scene", text)
	return ui.Op{}
}

func countTextOps(s ui.Scene, substr string) int {
	n := 0
	for _, op := range s.Ops {
		if op.Kind == ui.OpText && op.Text != "" && contains(op.Text, substr) {
			n++
		}
	}
	return n
}

func contains(s, sub string) bool {
	if sub == "" {
		return true
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func makeTestImage(t *testing.T, w, h int) *ui.Image {
	t.Helper()
	rgba := make([]byte, w*h*4)
	for i := 0; i < w*h; i++ {
		rgba[i*4] = 200
		rgba[i*4+1] = 100
		rgba[i*4+2] = 50
		rgba[i*4+3] = 255
	}
	img, err := ui.NewImage(w, h, rgba)
	if err != nil {
		t.Fatalf("NewImage: %v", err)
	}
	return img
}
