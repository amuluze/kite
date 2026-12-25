package gitsvc

import (
	"context"
	"strings"
	"testing"
)

func TestMergeCommitDetailAndDiffUseFirstParent(t *testing.T) {
	dir := initTestRepo(t)
	writeTestFile(t, dir, "base.txt", []byte("base\n"))
	runGitTest(t, dir, "add", "base.txt")
	runGitTest(t, dir, "commit", "-m", "base commit")

	runGitTest(t, dir, "checkout", "-b", "feature/merge-test")
	writeTestFile(t, dir, "feature.txt", []byte("feature line 1\nfeature line 2\n"))
	runGitTest(t, dir, "add", "feature.txt")
	runGitTest(t, dir, "commit", "-m", "add feature file")

	runGitTest(t, dir, "checkout", "main")
	runGitTest(t, dir, "merge", "--no-ff", "feature/merge-test", "-m", "merge feature/merge-test")
	mergeHash := strings.TrimSpace(runGitTest(t, dir, "rev-parse", "HEAD"))

	r := NewRunner()
	rp, err := r.Open(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	detail, err := rp.CommitDetail(context.Background(), mergeHash)
	if err != nil {
		t.Fatalf("CommitDetail on merge commit: %v", err)
	}
	if len(detail.Commit.Parents) != 2 {
		t.Fatalf("expected 2 parents on merge commit, got %v", detail.Commit.Parents)
	}
	foundFeature := false
	for _, f := range detail.Files {
		if f.Path == "feature.txt" && f.Added == 2 {
			foundFeature = true
		}
	}
	if !foundFeature || len(detail.Files) == 0 {
		t.Fatalf("merge commit detail must report files merged from first parent, got %+v", detail.Files)
	}
	diff, err := rp.CommitDiff(context.Background(), mergeHash, "", 3)
	if err != nil {
		t.Fatalf("CommitDiff on merge commit: %v", err)
	}
	if !strings.Contains(diff, "+feature line 1") {
		t.Fatalf("merge commit diff must contain merged lines, got:\n%s", diff)
	}
}
