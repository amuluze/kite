package vetcheck

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCheckFindsAllKiteVetViolationsAndPassesCleanCode(t *testing.T) {
	kiteRoot, err := filepath.Abs(filepath.Clean(filepath.Join("..", "..")))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(kiteRoot, "go.mod")); err != nil {
		t.Fatalf("locate kite repo root: %v", err)
	}
	tmp := t.TempDir()
	gomod := "module example.com/vetfixture\n\ngo 1.25.0\n\nrequire github.com/amuluze/kite v1.5.2\n\nreplace github.com/amuluze/kite => " + kiteRoot + "\n"
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := `package fixture

import (
	"time"
	"github.com/amuluze/kite/ui"
)

func bad(eng *ui.Engine, n *ui.Node, s *ui.Signal[int]) {
	ui.Post(func() {})
	eng.Post(func() {})
	_ = eng.Post(func() {})
	go func() {
		s.Set(1)
		_ = n.Key("x")
	}( )
	go func(nd *ui.Node) {}(n)
	time.AfterFunc(time.Millisecond, func() { s.Update(func(v int) int { return v + 1 }) })
	ui.Column().Draw(func(c *ui.Canvas, r ui.Rect) {
		_ = s.Peek()
		s.Set(2)
	})
}
`
	clean := `package fixture

import "github.com/amuluze/kite/ui"

func clean(eng *ui.Engine, s *ui.Signal[int]) {
	if !eng.Post(func() { s.Set(1) }) {
		return
	}
	ui.Column().Draw(func(c *ui.Canvas, r ui.Rect) {
		_ = s.Peek()
	})
}
`
	// Copy purego sum so offline module resolution succeeds when go.sum is needed.
	sums, _ := os.ReadFile(filepath.Join(kiteRoot, "go.sum"))
	_ = os.WriteFile(filepath.Join(tmp, "go.sum"), sums, 0o644)
	os.MkdirAll(filepath.Join(tmp, "bad"), 0o755)
	os.MkdirAll(filepath.Join(tmp, "clean"), 0o755)
	os.WriteFile(filepath.Join(tmp, "bad", "bad.go"), []byte(bad), 0o644)
	os.WriteFile(filepath.Join(tmp, "clean", "clean.go"), []byte(clean), 0o644)

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	diags, err := Check(ctx, tmp, []string{"./bad"})
	if err != nil {
		t.Fatalf("Check bad: %v", err)
	}
	codes := map[string]int{}
	for _, d := range diags {
		codes[d.Code]++
		t.Log(d.String())
	}
	for _, want := range []string{"KV101", "KV102", "KV103", "KV104", "KV105"} {
		if codes[want] == 0 {
			t.Fatalf("expected %s finding, got codes %v (all=%v)", want, codes, diags)
		}
	}
	cleanDiags, err := Check(ctx, tmp, []string{"./clean"})
	if err != nil {
		t.Fatalf("Check clean: %v", err)
	}
	if len(cleanDiags) != 0 {
		t.Fatalf("unexpected findings in clean package: %v", cleanDiags)
	}
}
