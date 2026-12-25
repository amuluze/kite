package appicons_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/amuluze/kite/apps/repolens/internal/appicons"
	"github.com/amuluze/kite/ui"
)

func TestIconsRenderOpPathInTester(t *testing.T) {
	cases := []struct {
		name string
		fn   func() ui.Path
	}{
		{"IconBranch", appicons.IconBranch},
		{"IconCommit", appicons.IconCommit},
		{"IconFolderOpen", appicons.IconFolderOpen},
		{"IconGear", appicons.IconGear},
		{"IconRefresh", appicons.IconRefresh},
		{"IconSearch", appicons.IconSearch},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := tc.fn()
			if p.Empty() || len(p.Commands()) == 0 {
				t.Fatalf("%s returned empty ui.Path", tc.name)
			}
			tester := ui.NewTester(func() {
				ui.Icon(p, 24)
			}, 64, 64)
			scene := tester.Scene()
			found := false
			for _, op := range scene.Ops {
				if op.Kind == ui.OpPath {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("%s rendered no ui.OpPath in scene (%d ops)", tc.name, len(scene.Ops))
			}
		})
	}
}

func TestIconGeometrySolidAndHoles(t *testing.T) {
	if p := appicons.IconCommit(); !p.Contains(12, 12) || p.Contains(12, 8.2) || !p.Contains(12, 5.5) {
		t.Fatalf("commit ring/dot geometry unexpected: center=%v hole=%v ring=%v",
			p.Contains(12, 12), p.Contains(12, 8.2), p.Contains(12, 5.5))
	}
	if p := appicons.IconGear(); p.Contains(12, 12) || !p.Contains(12, 6) {
		t.Fatalf("gear center hole/body unexpected: center=%v body=%v", p.Contains(12, 12), p.Contains(12, 6))
	}
	if p := appicons.IconSearch(); p.Contains(10, 10) || !p.Contains(10, 4) || !p.Contains(18, 19) {
		t.Fatalf("search ring/hole/handle unexpected: hole=%v ring=%v handle=%v",
			p.Contains(10, 10), p.Contains(10, 4), p.Contains(18, 19))
	}
	if p := appicons.IconBranch(); !p.Contains(6.5, 5) || !p.Contains(6.5, 19) || !p.Contains(17.5, 5) || !p.Contains(8, 12.5) {
		t.Fatal("branch nodes or connector not solidly filled")
	}
}

func TestGeneratedIconsMatchSVGSources(t *testing.T) {
	root := findRepoRoot(t)
	cmd := exec.Command("go", "run", "./cmd/kite", "icon",
		"-dir", "apps/repolens/assets/icons",
		"-o", "apps/repolens/internal/appicons/icons_gen.go",
		"-pkg", "appicons",
		"-prefix", "Icon",
		"-check",
	)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("kite icon -check failed (icons_gen.go out of date): %v\n%s", err, out)
	}
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := cwd
	for {
		if st, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil && !st.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("could not find go.mod walking up from %s", cwd)
		}
		dir = parent
	}
}
