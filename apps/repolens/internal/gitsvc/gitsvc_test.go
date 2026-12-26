package gitsvc

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func requireGit(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not available")
	}
	return p
}

func runGitTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	return runGitTestEnv(t, dir, nil, args...)
}

func runGitTestEnv(t *testing.T, dir string, extraEnv []string, args ...string) string {
	t.Helper()
	gitBin := requireGit(t)
	full := append([]string{"-C", dir}, args...)
	cmd := exec.CommandContext(context.Background(), gitBin, full...)
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"LC_ALL=C",
		"GIT_PAGER=cat",
		"GIT_EDITOR=true",
	)
	cmd.Env = append(cmd.Env, extraEnv...)
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		t.Fatalf("git %v failed: %v\nstderr: %s", args, err, errBuf.String())
	}
	return out.String()
}

func runGitTestAt(t *testing.T, dir, date string, args ...string) string {
	t.Helper()
	return runGitTestEnv(t, dir, []string{"GIT_AUTHOR_DATE=" + date, "GIT_COMMITTER_DATE=" + date}, args...)
}

func initTestRepo(t *testing.T) string {
	t.Helper()
	requireGit(t)
	dir := t.TempDir()
	gitBin := requireGit(t)
	cmd := exec.CommandContext(context.Background(), gitBin, "-C", dir, "init", "-b", "main")
	if err := cmd.Run(); err != nil {
		runGitTest(t, dir, "init")
		runGitTest(t, dir, "checkout", "-b", "main")
	}
	runGitTest(t, dir, "config", "user.name", "Test Author")
	runGitTest(t, dir, "config", "user.email", "test@example.com")
	runGitTest(t, dir, "config", "commit.gpgsign", "false")
	runGitTest(t, dir, "config", "core.autocrlf", "false")
	return dir
}

func writeTestFile(t *testing.T, root, rel string, data []byte) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func openTestRepo(t *testing.T, dir string) *Repo {
	t.Helper()
	rp, err := NewRunner().Open(context.Background(), dir)
	if err != nil {
		t.Fatalf("Open(%q) failed: %v", dir, err)
	}
	return rp
}

func TestRunnerDefaultsAndZeroValue(t *testing.T) {
	r := NewRunner()
	if r.GitPath == "" {
		t.Fatal("expected non-empty GitPath")
	}
	if r.MaxOutputBytes != 32<<20 {
		t.Fatalf("MaxOutputBytes = %d, want 32 MiB", r.MaxOutputBytes)
	}
	if r.Timeout != 30*time.Second {
		t.Fatalf("Timeout = %s, want 30s", r.Timeout)
	}
	// Zero value Runner must work via internal fallbacks.
	var zr Runner
	dir := initTestRepo(t)
	rp, err := zr.Open(context.Background(), dir)
	if err != nil {
		t.Fatalf("zero Runner Open failed: %v", err)
	}
	if rp.Runner != &zr {
		t.Fatal("expected repo to retain supplied runner")
	}
	if rp.Name != filepath.Base(rp.Root) {
		t.Fatalf("Name = %q, Root base = %q", rp.Name, filepath.Base(rp.Root))
	}
}

func TestOpenValidationAndSubdir(t *testing.T) {
	r := NewRunner()
	ctx := context.Background()
	if _, err := r.Open(ctx, ""); err == nil {
		t.Fatal("expected error for empty dir")
	}
	if _, err := r.Open(ctx, filepath.Join(t.TempDir(), "does-not-exist")); err == nil {
		t.Fatal("expected error for missing dir")
	}
	filePath := filepath.Join(t.TempDir(), "plain.txt")
	if err := os.WriteFile(filePath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Open(ctx, filePath); err == nil {
		t.Fatal("expected error for file path")
	}
	nonGit := t.TempDir()
	_, err := r.Open(ctx, nonGit)
	if err == nil {
		t.Fatal("expected error for non-git dir")
	}
	if !strings.Contains(err.Error(), "not a git repository") {
		t.Fatalf("expected stderr summary in non-git error, got: %v", err)
	}

	root := initTestRepo(t)
	sub := filepath.Join(root, "sub", "deep")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	rp, err := r.Open(ctx, sub)
	if err != nil {
		t.Fatal(err)
	}
	wantRoot, _ := filepath.EvalSymlinks(root)
	gotRoot, _ := filepath.EvalSymlinks(rp.Root)
	if gotRoot != wantRoot {
		t.Fatalf("resolved Root = %q, want %q", gotRoot, wantRoot)
	}
}

func TestHeadBranchDetachedAndUnborn(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	rp := openTestRepo(t, dir)

	// Unborn HEAD returns branch name (main) and Commits returns empty slice.
	hb, err := rp.HeadBranch(ctx)
	if err != nil || hb != "main" {
		t.Fatalf("unborn HeadBranch = %q, %v; want main", hb, err)
	}
	cs, err := rp.Commits(ctx, "", 0, 0, "")
	if err != nil || cs == nil || len(cs) != 0 {
		t.Fatalf("unborn Commits = %#v, %v; want empty non-nil slice", cs, err)
	}

	writeTestFile(t, dir, "a.txt", []byte("hello\n"))
	runGitTest(t, dir, "add", "a.txt")
	runGitTest(t, dir, "commit", "-m", "first")
	hb, err = rp.HeadBranch(ctx)
	if err != nil || hb != "main" {
		t.Fatalf("HeadBranch = %q, %v; want main", hb, err)
	}
	hash := strings.TrimSpace(runGitTest(t, dir, "rev-parse", "HEAD"))
	runGitTest(t, dir, "checkout", "--detach", hash)
	hb, err = rp.HeadBranch(ctx)
	if err != nil || hb != "HEAD" {
		t.Fatalf("detached HeadBranch = %q, %v; want HEAD", hb, err)
	}
}

func TestBranchesLocalRemoteTag(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	rp := openTestRepo(t, dir)
	writeTestFile(t, dir, "a.txt", []byte("v1\n"))
	runGitTest(t, dir, "add", "a.txt")
	runGitTest(t, dir, "commit", "-m", "subject with\nno break")
	runGitTest(t, dir, "tag", "v1.0.0")
	runGitTest(t, dir, "branch", "feature-x")

	bare := filepath.Join(t.TempDir(), "bare.git")
	runGitTest(t, dir, "init", "--bare", "-b", "main", bare)
	runGitTest(t, dir, "remote", "add", "origin", bare)
	runGitTest(t, dir, "push", "-u", "origin", "main")
	runGitTest(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")

	localOnly, err := rp.Branches(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if !sortIsOrderedByName(localOnly) {
		t.Fatalf("branches not sorted by Name: %+v", localOnly)
	}
	kinds := map[string]int{}
	byName := map[string]Branch{}
	for _, b := range localOnly {
		kinds[b.Kind]++
		byName[b.Kind+":"+b.Name] = b
	}
	if kinds["local"] < 2 || kinds["tag"] != 1 {
		t.Fatalf("unexpected local/tag counts: %+v", localOnly)
	}
	if _, ok := byName["local:main"]; !ok {
		t.Fatalf("missing local main branch: %+v", localOnly)
	}
	tag := byName["tag:v1.0.0"]
	if tag.FullRef != "refs/tags/v1.0.0" || tag.Subject != "subject with no break" || tag.Target == "" {
		t.Fatalf("unexpected tag branch struct: %+v", tag)
	}
	mainBr := byName["local:main"]
	if mainBr.Upstream != "origin/main" {
		t.Fatalf("local main Upstream = %q, want origin/main", mainBr.Upstream)
	}

	withRemote, err := rp.Branches(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	foundRemote := false
	for _, b := range withRemote {
		if b.Kind == "remote" {
			if b.Name == "origin/HEAD" {
				t.Fatalf("symref origin/HEAD should be skipped: %+v", b)
			}
			if b.Name == "origin/main" {
				foundRemote = true
			}
		}
	}
	if !foundRemote {
		t.Fatalf("expected remote origin/main in %+v", withRemote)
	}
}

func sortIsOrderedByName(bs []Branch) bool {
	for i := 1; i < len(bs); i++ {
		if bs[i].Name < bs[i-1].Name {
			return false
		}
	}
	return true
}

func TestCommitsPaginationAuthorFilterAndRefs(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	rp := openTestRepo(t, dir)
	for i, msg := range []string{"提交一 utf8", "second", "third"} {
		writeTestFile(t, dir, "f.txt", []byte(strings.Repeat("line\n", i+1)))
		runGitTest(t, dir, "add", "f.txt")
		runGitTest(t, dir, "commit", "-m", msg+"\n\nbody paragraph")
	}
	runGitTest(t, dir, "tag", "v-tag")

	all, err := rp.Commits(ctx, "", 0, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("got %d commits, want 3", len(all))
	}
	if all[0].Subject != "third" {
		t.Fatalf("first commit subject = %q", all[0].Subject)
	}
	last := all[2]
	if last.Subject != "提交一 utf8" {
		t.Fatalf("UTF-8 subject mangled: %q", last.Subject)
	}
	if len(last.Parents) != 0 || last.Parents == nil {
		t.Fatalf("root commit Parents should be non-nil empty slice, got %#v", last.Parents)
	}
	if all[0].Parents[0] != all[1].Hash {
		t.Fatal("parent hash mismatch")
	}
	if last.Author != "Test Author" || last.Email != "test@example.com" || last.Date.IsZero() {
		t.Fatalf("unexpected commit metadata: %+v", last)
	}
	if strings.Contains(all[0].Refs, "(") || !strings.Contains(all[0].Refs, "v-tag") || !strings.Contains(all[0].Refs, "HEAD -> main") {
		t.Fatalf("Refs should be unparenthesized tag/branch refs, got %q", all[0].Refs)
	}

	paged, err := rp.Commits(ctx, "HEAD", 1, 1, "")
	if err != nil || len(paged) != 1 || paged[0].Subject != "second" {
		t.Fatalf("paged commits = %+v, err=%v", paged, err)
	}
	byAuthor, err := rp.Commits(ctx, "", 10, 0, "Test Author")
	if err != nil || len(byAuthor) != 3 {
		t.Fatalf("author filter match failed: len=%d err=%v", len(byAuthor), err)
	}
	noAuthor, err := rp.Commits(ctx, "", 10, 0, "No Such Person")
	if err != nil || len(noAuthor) != 0 {
		t.Fatalf("non-matching author filter expected 0 commits, got %d (%v)", len(noAuthor), err)
	}

	for _, badRef := range []string{"-n5", "--all", "bad\x00ref"} {
		if _, err := rp.Commits(ctx, badRef, 5, 0, ""); err == nil {
			t.Fatalf("expected rejection for ref %q", badRef)
		}
	}
	if _, err := rp.Commits(ctx, "HEAD", 5, 0, "bad\x00author"); err == nil {
		t.Fatal("expected rejection for NUL author filter")
	}
}

func TestCommitDetailRootModifyDeleteRenameBinary(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	rp := openTestRepo(t, dir)

	// Root commit with normal + binary files.
	writeTestFile(t, dir, "hello.txt", []byte("one\ntwo\n"))
	binContent := []byte{0x00, 0x01, 0x02, 0xff, 0x00, 0x7f}
	writeTestFile(t, dir, "assets/blob.bin", binContent)
	runGitTest(t, dir, "add", ".")
	runGitTest(t, dir, "commit", "-m", "root commit\n\nwith details")
	rootHash := strings.TrimSpace(runGitTest(t, dir, "rev-parse", "HEAD"))

	detail, err := rp.CommitDetail(ctx, rootHash)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Commit.Hash != rootHash || detail.Body != "with details" {
		t.Fatalf("unexpected detail commit/body: %+v body=%q", detail.Commit, detail.Body)
	}
	if len(detail.Files) != 2 {
		t.Fatalf("expected 2 root files, got %+v", detail.Files)
	}
	for _, f := range detail.Files {
		if f.Status != "A" {
			t.Fatalf("root file status = %q, want A", f.Status)
		}
		switch f.Path {
		case "hello.txt":
			if f.Added != 2 || f.Deleted != 0 {
				t.Fatalf("hello.txt numstat = +%d -%d", f.Added, f.Deleted)
			}
		case "assets/blob.bin":
			if f.Added != -1 || f.Deleted != -1 {
				t.Fatalf("binary file numstat = +%d -%d, want -1 -1", f.Added, f.Deleted)
			}
		default:
			t.Fatalf("unexpected file %q", f.Path)
		}
	}

	// Second commit: modify hello.txt, delete gone.txt, rename move-src.txt -> move-dst.txt.
	writeTestFile(t, dir, "gone.txt", []byte("bye\n"))
	writeTestFile(t, dir, "move-src.txt", []byte("alpha\nbeta\ngamma\n"))
	runGitTest(t, dir, "add", ".")
	runGitTest(t, dir, "commit", "-m", "setup files")
	writeTestFile(t, dir, "hello.txt", []byte("one\nchanged\nthree\n"))
	runGitTest(t, dir, "add", "hello.txt")
	runGitTest(t, dir, "rm", "-q", "gone.txt")
	runGitTest(t, dir, "mv", "move-src.txt", "move-dst.txt")
	runGitTest(t, dir, "commit", "-m", "modify delete rename")
	c2 := strings.TrimSpace(runGitTest(t, dir, "rev-parse", "HEAD"))

	d2, err := rp.CommitDetail(ctx, c2)
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string]CommitFile{}
	for _, f := range d2.Files {
		byPath[f.Path] = f
	}
	if m := byPath["hello.txt"]; m.Status != "M" || m.Added != 2 || m.Deleted != 1 {
		t.Fatalf("unexpected modify entry: %+v", m)
	}
	if d := byPath["gone.txt"]; d.Status != "D" || d.Added != 0 || d.Deleted != 1 {
		t.Fatalf("unexpected delete entry: %+v", d)
	}
	foundRename := false
	for _, f := range d2.Files {
		if f.Status == "R" {
			foundRename = true
			if f.Path != "move-dst.txt" || f.OldPath != "move-src.txt" {
				t.Fatalf("rename paths wrong: %+v", f)
			}
		}
	}
	if !foundRename {
		t.Fatalf("expected rename R entry with -M detection, got %+v", d2.Files)
	}

	for _, bad := range []string{"", "-1", "bad\x00hash", "--all"} {
		if _, err := rp.CommitDetail(ctx, bad); err == nil {
			t.Fatalf("expected error for hash %q", bad)
		}
	}
}

func TestCommitDiffAndFileDiffAndContextClamps(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	rp := openTestRepo(t, dir)
	content1 := strings.TrimSpace(strings.Repeat("abc\n", 20)) + "\n"
	content2 := strings.Replace(content1, "abc\nabc\nabc\n", "xyz\nabc\nabc\n", 1)
	writeTestFile(t, dir, "big.txt", []byte(content1))
	writeTestFile(t, dir, "other.txt", []byte("other\n"))
	runGitTest(t, dir, "add", ".")
	runGitTest(t, dir, "commit", "-m", "root")
	rootHash := strings.TrimSpace(runGitTest(t, dir, "rev-parse", "HEAD"))

	pRoot, err := rp.CommitDiff(ctx, rootHash, "", 3)
	if err != nil || !strings.Contains(pRoot, "diff --git a/big.txt b/big.txt") {
		t.Fatalf("root patch missing: %v\n%s", err, pRoot)
	}
	pOther, err := rp.CommitDiff(ctx, rootHash, "other.txt", 3)
	if err != nil || strings.Contains(pOther, "big.txt") || !strings.Contains(pOther, "other.txt") {
		t.Fatalf("path-filtered patch wrong: %v\n%s", err, pOther)
	}
	p0, err := rp.CommitDiff(ctx, rootHash, "big.txt", 0)
	if err != nil || !strings.Contains(p0, "@@ -0,0 +1,20 @@") {
		t.Fatalf("contextLines=0 expected single 20-line hunk: %v\n%s", err, p0)
	}
	pNeg, errNeg := rp.CommitDiff(ctx, rootHash, "big.txt", -5)
	pDef, errDef := rp.CommitDiff(ctx, rootHash, "big.txt", 3)
	if errNeg != nil || errDef != nil || pNeg != pDef {
		t.Fatalf("negative contextLines should normalize to 3: errNeg=%v errDef=%v", errNeg, errDef)
	}
	pBig, errBig := rp.CommitDiff(ctx, rootHash, "big.txt", 500)
	p50, err50 := rp.CommitDiff(ctx, rootHash, "big.txt", 50)
	if errBig != nil || err50 != nil || pBig != p50 {
		t.Fatalf("contextLines > 50 should clamp to 50: errBig=%v err50=%v", errBig, err50)
	}
	if _, err := rp.Commits(ctx, "HEAD", 20000, -3, ""); err != nil {
		t.Fatalf("limit>10000 clamp and skip<0 normalization failed: %v", err)
	}

	writeTestFile(t, dir, "big.txt", []byte(content2))
	unstaged, err := rp.FileDiff(ctx, "big.txt", false)
	if err != nil || !strings.Contains(unstaged, "+xyz") {
		t.Fatalf("unstaged FileDiff missing +xyz: %v\n%s", err, unstaged)
	}
	staged, err := rp.FileDiff(ctx, "big.txt", true)
	if err != nil || staged != "" {
		t.Fatalf("expected empty staged diff before add: %q %v", staged, err)
	}
	runGitTest(t, dir, "add", "big.txt")
	staged, err = rp.FileDiff(ctx, "big.txt", true)
	if err != nil || !strings.Contains(staged, "+xyz") {
		t.Fatalf("staged FileDiff missing +xyz: %v\n%s", err, staged)
	}
	writeTestFile(t, dir, "staged-again.txt", []byte("s\n"))
	runGitTest(t, dir, "add", "staged-again.txt")

	for _, bad := range []string{"-uall", "x\x00y"} {
		if _, err := rp.FileDiff(ctx, bad, false); err == nil {
			t.Fatalf("expected FileDiff rejection for %q", bad)
		}
		if _, err := rp.CommitDiff(ctx, rootHash, bad, 3); err == nil {
			t.Fatalf("expected CommitDiff path rejection for %q", bad)
		}
	}
}

func TestStatusCodesRenameAndClean(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	rp := openTestRepo(t, dir)
	writeTestFile(t, dir, "tracked.txt", []byte("v1\n"))
	writeTestFile(t, dir, "rename-me.txt", []byte("r1\n"))
	runGitTest(t, dir, "add", ".")
	runGitTest(t, dir, "commit", "-m", "init")

	st, err := rp.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Clean || st.Branch != "main" {
		t.Fatalf("expected clean main, got %+v", st)
	}

	writeTestFile(t, dir, "untracked/sub/nested.txt", []byte("u\n"))
	writeTestFile(t, dir, "tracked.txt", []byte("v2 unstaged\n"))
	runGitTest(t, dir, "mv", "rename-me.txt", "renamed-dst.txt")
	writeTestFile(t, dir, "staged-new.txt", []byte("sn\n"))
	runGitTest(t, dir, "add", "staged-new.txt")

	st, err = rp.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.Clean {
		t.Fatal("expected dirty status")
	}
	var foundStagedRename, foundStagedNew, foundUnstagedMod bool
	for _, e := range st.Staged {
		if e.Path == "renamed-dst.txt" {
			foundStagedRename = true
			if e.OrigPath != "rename-me.txt" || e.Code != "R " {
				t.Fatalf("staged rename wrong: %+v", e)
			}
		}
		if e.Path == "staged-new.txt" && e.Code == "A " {
			foundStagedNew = true
		}
	}
	for _, e := range st.Unstaged {
		if e.Path == "tracked.txt" && e.Code == " M" {
			foundUnstagedMod = true
		}
	}
	if !foundStagedRename || !foundStagedNew || !foundUnstagedMod {
		t.Fatalf("status entries missing expected states: %+v", st)
	}
	foundUntracked := false
	for _, u := range st.Untracked {
		if u == "untracked/sub/nested.txt" {
			foundUntracked = true
		}
	}
	if !foundUntracked {
		t.Fatalf("expected untracked file in list, got %v", st.Untracked)
	}

	// Unborn branch header parsing.
	emptyDir := initTestRepo(t)
	rpEmpty := openTestRepo(t, emptyDir)
	stE, err := rpEmpty.Status(ctx)
	if err != nil || stE.Branch != "main" || !stE.Clean {
		t.Fatalf("unborn status = %+v, %v", stE, err)
	}
}

func TestTreeEntriesSubdirAndSortOrder(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	rp := openTestRepo(t, dir)
	writeTestFile(t, dir, "zz-top.txt", []byte("12345"))
	writeTestFile(t, dir, "sub/b.txt", []byte("bb"))
	writeTestFile(t, dir, "sub/a.txt", []byte("aaa"))
	writeTestFile(t, dir, "sub/deep/c.txt", []byte("deep"))
	runGitTest(t, dir, "add", ".")
	runGitTest(t, dir, "commit", "-m", "tree")

	entries, err := rp.Tree(ctx, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Type != "tree" || entries[0].Name != "sub" || entries[0].Path != "sub" || entries[0].Size != -1 {
		t.Fatalf("unexpected root tree entries: %+v", entries)
	}
	if entries[1].Name != "zz-top.txt" || entries[1].Size != 5 || entries[1].Type != "blob" {
		t.Fatalf("blob entry wrong: %+v", entries[1])
	}

	sub, err := rp.Tree(ctx, "HEAD", "sub")
	if err != nil || len(sub) != 3 {
		t.Fatalf("sub tree = %+v, err=%v", sub, err)
	}
	if sub[0].Name != "deep" || sub[0].Path != "sub/deep" || sub[0].Type != "tree" {
		t.Fatalf("subdir tree entry wrong: %+v", sub[0])
	}
	if sub[1].Name != "a.txt" || sub[1].Path != "sub/a.txt" || sub[1].Size != 3 {
		t.Fatalf("subdir blob entry wrong: %+v", sub[1])
	}
	if _, err := rp.Tree(ctx, "-bad", ""); err == nil {
		t.Fatal("expected tree ref injection rejection")
	}
	if _, err := rp.Tree(ctx, "HEAD", "--all"); err == nil {
		t.Fatal("expected tree dir injection rejection")
	}
	if _, err := rp.Tree(ctx, "nonexistent-ref-xyz", ""); err == nil {
		t.Fatal("expected error for nonexistent tree ref")
	}
}

func TestCheckoutCreateBranchAndValidation(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	rp := openTestRepo(t, dir)
	writeTestFile(t, dir, "f.txt", []byte("base\n"))
	runGitTest(t, dir, "add", "f.txt")
	runGitTest(t, dir, "commit", "-m", "base")

	if err := rp.CreateBranch(ctx, "feature-x", "", true); err != nil {
		t.Fatalf("CreateBranch checkout failed: %v", err)
	}
	if hb, _ := rp.HeadBranch(ctx); hb != "feature-x" {
		t.Fatalf("expected HEAD on feature-x, got %q", hb)
	}
	if err := rp.Checkout(ctx, "main"); err != nil {
		t.Fatal(err)
	}
	if hb, _ := rp.HeadBranch(ctx); hb != "main" {
		t.Fatalf("expected HEAD on main, got %q", hb)
	}
	// Duplicate branch must fail and not overwrite.
	if err := rp.CreateBranch(ctx, "feature-x", "main", false); err == nil {
		t.Fatal("expected duplicate branch creation to fail")
	}
	// Invalid branch names.
	for _, bad := range []string{"bad..name", "with space", "-bad", "", "a\x00b"} {
		if err := rp.CreateBranch(ctx, bad, "HEAD", false); err == nil {
			t.Fatalf("expected invalid branch name %q to fail", bad)
		}
	}
	if err := rp.CreateBranch(ctx, "ok-name", "-bad-start", false); err == nil {
		t.Fatal("expected dash-prefixed startPoint to fail")
	}
	for _, bad := range []string{"-b", "", "x\x00y"} {
		if err := rp.Checkout(ctx, bad); err == nil {
			t.Fatalf("expected Checkout(%q) to fail validation", bad)
		}
	}

	// Dirty conflict: local modification to f.txt colliding with checkout target.
	runGitTest(t, dir, "branch", "other-branch", "main")
	runGitTest(t, dir, "checkout", "other-branch", "--")
	writeTestFile(t, dir, "f.txt", []byte("branch version\n"))
	runGitTest(t, dir, "add", "f.txt")
	runGitTest(t, dir, "commit", "-m", "branch f.txt")
	runGitTest(t, dir, "checkout", "main", "--")
	writeTestFile(t, dir, "f.txt", []byte("local dirty edit\n"))
	err := rp.Checkout(ctx, "other-branch")
	if err == nil {
		t.Fatal("expected dirty conflict checkout error")
	}
	if !strings.Contains(err.Error(), "local changes") && !strings.Contains(err.Error(), "overwritten") {
		t.Fatalf("expected git stderr summary in checkout conflict error, got: %v", err)
	}
}

func TestRemotesAndFetch(t *testing.T) {
	ctx := context.Background()
	src := initTestRepo(t)
	writeTestFile(t, src, "a.txt", []byte("v1\n"))
	runGitTest(t, src, "add", "a.txt")
	runGitTest(t, src, "commit", "-m", "v1")

	bare := filepath.Join(t.TempDir(), "origin.git")
	runGitTest(t, src, "init", "--bare", "-b", "main", bare)
	runGitTest(t, src, "remote", "add", "origin", bare)
	runGitTest(t, src, "push", "-u", "origin", "main")

	clonedir := filepath.Join(t.TempDir(), "clone")
	runGitTest(t, filepath.Dir(clonedir), "clone", "-b", "main", bare, clonedir)
	runGitTest(t, clonedir, "config", "user.name", "Test Author")
	runGitTest(t, clonedir, "config", "user.email", "test@example.com")
	runGitTest(t, clonedir, "config", "commit.gpgsign", "false")
	runGitTest(t, clonedir, "config", "core.autocrlf", "false")

	rp := openTestRepo(t, clonedir)
	remotes, err := rp.Remotes(ctx)
	if err != nil || remotes["origin"] != bare {
		t.Fatalf("Remotes = %v, err=%v, want origin=%s", remotes, err, bare)
	}

	// Push a new commit from src and Fetch it in clonedir.
	writeTestFile(t, src, "b.txt", []byte("v2\n"))
	runGitTest(t, src, "add", "b.txt")
	runGitTest(t, src, "commit", "-m", "v2")
	runGitTest(t, src, "push", "origin", "main")
	newSHA := strings.TrimSpace(runGitTest(t, src, "rev-parse", "HEAD"))

	if err := rp.Fetch(ctx, ""); err != nil {
		t.Fatalf("Fetch default origin failed: %v", err)
	}
	fetched := strings.TrimSpace(runGitTest(t, clonedir, "rev-parse", "refs/remotes/origin/main"))
	if fetched != newSHA {
		t.Fatalf("fetched origin/main = %s, want %s", fetched, newSHA)
	}

	if err := rp.Fetch(ctx, "nonexistent-remote"); err == nil {
		t.Fatal("expected Fetch nonexistent remote error")
	}
	if err := rp.Fetch(ctx, "-v"); err == nil {
		t.Fatal("expected Fetch dash-prefixed remote rejection")
	}

	// Non-interactive unreachable https remote must fail fast without prompting.
	runGitTest(t, clonedir, "remote", "add", "deadhttps", "https://127.0.0.1:1/nonexistent/repo.git")
	start := time.Now()
	err = rp.Fetch(ctx, "deadhttps")
	if err == nil {
		t.Fatal("expected unreachable https fetch to fail")
	}
	if elapsed := time.Since(start); elapsed > 15*time.Second {
		t.Fatalf("non-interactive fetch took too long (%s), possible credential prompt hang", elapsed)
	}
}

func TestContextCancelTimeoutAndOutputLimits(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	writeTestFile(t, dir, "a.txt", []byte("hello\n"))
	runGitTest(t, dir, "add", "a.txt")
	runGitTest(t, dir, "commit", "-m", "init")

	// Output cap on real git output.
	small := &Runner{GitPath: requireGit(t), MaxOutputBytes: 32 << 20, Timeout: 5 * time.Second}
	rpSmall, err := small.Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	// Open itself calls rev-parse which fits or exceeds; force small limit after open.
	small.MaxOutputBytes = 10
	_, err = rpSmall.Commits(ctx, "", 500, 0, "")
	if err == nil || !strings.Contains(err.Error(), "exceeded") {
		t.Fatalf("expected MaxOutputBytes exceeded error, got: %v", err)
	}

	// Pre-cancelled context aborts git calls promptly.
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	rp := openTestRepo(t, dir)
	start := time.Now()
	_, err = rp.Status(cctx)
	if err == nil {
		t.Fatal("expected cancelled context error from Status")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("cancelled Status took too long")
	}

	// Timeout enforced via fake git binary that sleeps.
	if runtime.GOOS != "windows" {
		fakeDir := t.TempDir()
		fakeGit := filepath.Join(fakeDir, "fakegit")
		if err := os.WriteFile(fakeGit, []byte("#!/bin/sh\nsleep 5\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		rFast := &Runner{GitPath: fakeGit, Timeout: 80 * time.Millisecond}
		start = time.Now()
		_, _, err = rFast.run(ctx, "", "log")
		if err == nil {
			t.Fatal("expected timeout error from sleeping fake git")
		}
		if time.Since(start) > 3*time.Second {
			t.Fatalf("timeout did not abort child process promptly: %s", time.Since(start))
		}
	}
}

func TestParallelReposIsolation(t *testing.T) {
	// Concurrent reads on the same repo must not race.
	ctx := context.Background()
	dir := initTestRepo(t)
	rp := openTestRepo(t, dir)
	writeTestFile(t, dir, "a.txt", []byte("hello\n"))
	runGitTest(t, dir, "add", "a.txt")
	runGitTest(t, dir, "commit", "-m", "init")

	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for range 20 {
		wg.Go(func() {
			if _, err := rp.Status(ctx); err != nil {
				errs <- err
			}
			if _, err := rp.Commits(ctx, "", 10, 0, ""); err != nil {
				errs <- err
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	}
}

func TestCommitsSinceDateFilter(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	rp := openTestRepo(t, dir)
	dates := []string{
		"2025-01-10T12:00:00+00:00",
		"2025-02-10T12:00:00+00:00",
		"2025-03-10T12:00:00+00:00",
	}
	subjects := []string{"january", "february", "march"}
	for i, date := range dates {
		writeTestFile(t, dir, "f.txt", []byte(strings.Repeat("line\n", i+1)))
		runGitTest(t, dir, "add", "f.txt")
		runGitTestAt(t, dir, date, "commit", "-m", subjects[i])
	}

	subjectsOf := func(cs []Commit) []string {
		out := make([]string, len(cs))
		for i, c := range cs {
			out[i] = c.Subject
		}
		return out
	}
	equalSubjects := func(got []Commit, want ...string) bool {
		s := subjectsOf(got)
		if len(s) != len(want) {
			return false
		}
		for i := range want {
			if s[i] != want[i] {
				return false
			}
		}
		return true
	}

	all, err := rp.Commits(ctx, "HEAD", 10, 0, "")
	if err != nil || !equalSubjects(all, "march", "february", "january") {
		t.Fatalf("all commits = %v, err=%v", subjectsOf(all), err)
	}
	feb, err := rp.Commits(ctx, "HEAD", 10, 0, "", "2025-02-15")
	if err != nil || !equalSubjects(feb, "march") {
		t.Fatalf("since 2025-02-15 = %v, err=%v, want [march]", subjectsOf(feb), err)
	}
	emptySince, err := rp.Commits(ctx, "HEAD", 10, 0, "", "")
	if err != nil || !equalSubjects(emptySince, "march", "february", "january") {
		t.Fatalf("empty since = %v, err=%v", subjectsOf(emptySince), err)
	}
	// Malformed or non-canonical since values are ignored instead of reaching git.
	for _, bad := range []string{"2025-2-15", "2025-02-30", "not-a-date", "-n1"} {
		got, err := rp.Commits(ctx, "HEAD", 10, 0, "", bad)
		if err != nil || !equalSubjects(got, "march", "february", "january") {
			t.Fatalf("invalid since %q = %v, err=%v", bad, subjectsOf(got), err)
		}
	}
	// Author and since filters combine.
	byAuthorAndSince, err := rp.Commits(ctx, "HEAD", 10, 0, "Test Author", "2025-03-01")
	if err != nil || !equalSubjects(byAuthorAndSince, "march") {
		t.Fatalf("author+since = %v, err=%v", subjectsOf(byAuthorAndSince), err)
	}
}

func TestDeleteBranchMergedUnmergedAndValidation(t *testing.T) {
	ctx := context.Background()
	dir := initTestRepo(t)
	rp := openTestRepo(t, dir)
	writeTestFile(t, dir, "base.txt", []byte("base\n"))
	runGitTest(t, dir, "add", "base.txt")
	runGitTest(t, dir, "commit", "-m", "base")

	if err := rp.CreateBranch(ctx, "merged-branch", "HEAD", false); err != nil {
		t.Fatal(err)
	}
	if err := rp.CreateBranch(ctx, "unmerged-branch", "HEAD", false); err != nil {
		t.Fatal(err)
	}
	if err := rp.Checkout(ctx, "unmerged-branch"); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, dir, "extra.txt", []byte("extra\n"))
	runGitTest(t, dir, "add", "extra.txt")
	runGitTest(t, dir, "commit", "-m", "unmerged work")
	if err := rp.Checkout(ctx, "main"); err != nil {
		t.Fatal(err)
	}

	if err := rp.DeleteBranch(ctx, "merged-branch"); err != nil {
		t.Fatalf("DeleteBranch merged-branch failed: %v", err)
	}
	branches, err := rp.Branches(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	hasBranch := func(name string) bool {
		for _, b := range branches {
			if b.Kind == "local" && b.Name == name {
				return true
			}
		}
		return false
	}
	if hasBranch("merged-branch") {
		t.Fatalf("merged-branch still present after DeleteBranch: %+v", branches)
	}
	if !hasBranch("unmerged-branch") || !hasBranch("main") {
		t.Fatalf("unexpected branches after delete: %+v", branches)
	}

	err = rp.DeleteBranch(ctx, "unmerged-branch")
	if err == nil {
		t.Fatal("DeleteBranch must refuse unmerged branch")
	}
	if !strings.Contains(err.Error(), "not fully merged") || !strings.Contains(err.Error(), "unmerged-branch") {
		t.Fatalf("unmerged error should name branch and reason: %v", err)
	}
	if branches, _ := rp.Branches(ctx, false); !func() bool {
		for _, b := range branches {
			if b.Kind == "local" && b.Name == "unmerged-branch" {
				return true
			}
		}
		return false
	}() {
		t.Fatalf("unmerged-branch removed despite refusal: %+v", branches)
	}
	if err := rp.DeleteBranch(ctx, "main"); err == nil {
		t.Fatal("DeleteBranch must refuse the currently checked-out branch")
	}
	if err := rp.DeleteBranch(ctx, "missing-branch"); err == nil {
		t.Fatal("DeleteBranch must fail for a missing branch")
	}
	for _, bad := range []string{"", "-D", "bad\x00branch", "bad..name"} {
		if err := rp.DeleteBranch(ctx, bad); err == nil {
			t.Fatalf("DeleteBranch(%q) should fail validation", bad)
		}
	}
}
