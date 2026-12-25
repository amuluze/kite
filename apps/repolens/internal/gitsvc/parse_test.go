package gitsvc

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseUnifiedDiffMultiFileHunksNoNewline(t *testing.T) {
	raw := "commit 0123456789abcdef\nAuthor: Someone <a@b.c>\n\n" +
		"diff --git a/foo.txt b/foo.txt\n" +
		"index 1111111..2222222 100644\n" +
		"--- a/foo.txt\n" +
		"+++ b/foo.txt\n" +
		"@@ -1,4 +1,5 @@\n" +
		" line1\n" +
		"-old2\n" +
		"+new2\n" +
		"+inserted\n" +
		" line4\n" +
		"@@ -10,2 +11,3 @@ tail\n" +
		" ctx10\n" +
		"-old11\n" +
		"+new11\n" +
		"+new12\n" +
		"diff --git a/renamed-old.txt b/renamed-new.txt\n" +
		"similarity index 90%\n" +
		"rename from renamed-old.txt\n" +
		"rename to renamed-new.txt\n" +
		"diff --git a/fresh.txt b/fresh.txt\n" +
		"new file mode 100644\n" +
		"index 0000000..3b18e51\n" +
		"--- /dev/null\n" +
		"+++ b/fresh.txt\n" +
		"@@ -0,0 +1,1 @@\n" +
		"+hello\n" +
		"\\ No newline at end of file\n"

	files := ParseUnifiedDiff(raw)
	if len(files) != 3 {
		t.Fatalf("expected 3 files, got %d: %+v", len(files), files)
	}

	f0 := files[0]
	if f0.OldPath != "foo.txt" || f0.NewPath != "foo.txt" {
		t.Fatalf("foo paths wrong: %+v", f0)
	}
	var kinds []byte
	for _, l := range f0.Lines {
		kinds = append(kinds, l.Kind)
	}
	// Expected sequence: H(diff), H(index), H(---), H(+++), @(h1), ' ', '-', '+', '+', ' ', @(h2), ' ', '-', '+', '+'
	want := []byte{'H', 'H', 'H', 'H', '@', ' ', '-', '+', '+', ' ', '@', ' ', '-', '+', '+'}
	if string(kinds) != string(want) {
		t.Fatalf("kinds = %q, want %q", string(kinds), string(want))
	}
	// Verify line numbers in first hunk: starts at old=1 new=1.
	if f0.Lines[4].Kind != '@' || f0.Lines[4].OldLine != 1 || f0.Lines[4].NewLine != 1 || f0.Lines[4].Text != "@@ -1,4 +1,5 @@" {
		t.Fatalf("hunk1 header wrong: %+v", f0.Lines[4])
	}
	if l := f0.Lines[5]; l.OldLine != 1 || l.NewLine != 1 || l.Text != "line1" {
		t.Fatalf("context line 1 wrong: %+v", l)
	}
	if l := f0.Lines[6]; l.Kind != '-' || l.OldLine != 2 || l.NewLine != 0 {
		t.Fatalf("delete line wrong: %+v", l)
	}
	if l := f0.Lines[7]; l.Kind != '+' || l.OldLine != 0 || l.NewLine != 2 {
		t.Fatalf("add line 1 wrong: %+v", l)
	}
	if l := f0.Lines[8]; l.Kind != '+' || l.NewLine != 3 {
		t.Fatalf("add line 2 wrong: %+v", l)
	}
	if l := f0.Lines[9]; l.Kind != ' ' || l.OldLine != 3 || l.NewLine != 4 {
		t.Fatalf("context line after edits wrong: %+v", l)
	}
	// Second hunk header resets cursors to old=10, new=11; lines layout:
	// idx10 '@', idx11 ' '(10,11), idx12 '-'(11,0), idx13 '+'(0,12), idx14 '+'(0,13).
	h2 := f0.Lines[10]
	if h2.Kind != '@' || h2.OldLine != 10 || h2.NewLine != 11 {
		t.Fatalf("hunk2 header cursors wrong: %+v", h2)
	}
	if l := f0.Lines[11]; l.OldLine != 10 || l.NewLine != 11 {
		t.Fatalf("hunk2 ctx wrong: %+v", l)
	}
	if l := f0.Lines[13]; l.Kind != '+' || l.NewLine != 12 {
		t.Fatalf("hunk2 add wrong: %+v", l)
	}
	if l := f0.Lines[14]; l.Kind != '+' || l.NewLine != 13 {
		t.Fatalf("hunk2 second add wrong: %+v", l)
	}

	if f1 := files[1]; f1.OldPath != "renamed-old.txt" || f1.NewPath != "renamed-new.txt" {
		t.Fatalf("rename from/to paths not extracted: %+v", f1)
	}
	f2 := files[2]
	if f2.OldPath != "/dev/null" || f2.NewPath != "fresh.txt" {
		t.Fatalf("fresh file paths wrong: %+v", f2)
	}
	last := f2.Lines[len(f2.Lines)-1]
	if last.Kind != 'H' || !strings.Contains(last.Text, "No newline") {
		t.Fatalf("expected no-newline marker as H line, got %+v", last)
	}

	// Bare ---/+++ patch without diff --git header, plus empty input.
	bare := "--- a/bare.go\n+++ b/bare.go\n@@ -2,1 +2,2 @@\n ctx\n+added\n"
	bf := ParseUnifiedDiff(bare)
	if len(bf) != 1 || bf[0].OldPath != "bare.go" || bf[0].NewPath != "bare.go" {
		t.Fatalf("bare diff parse failed: %+v", bf)
	}
	if l := bf[0].Lines[3]; l.OldLine != 2 || l.NewLine != 2 {
		t.Fatalf("bare hunk cursor wrong: %+v", l)
	}
	if l := bf[0].Lines[4]; l.NewLine != 3 {
		t.Fatalf("bare added line number wrong: %+v", l)
	}
	if ParseUnifiedDiff("") == nil {
		t.Fatal("expected non-nil slice for empty input")
	}
}

func TestParseGitHubOwnerRepoForms(t *testing.T) {
	cases := []struct {
		in          string
		owner, repo string
		ok          bool
	}{
		{"git@github.com:owner/repo.git", "owner", "repo", true},
		{"git@github.com:owner/repo", "owner", "repo", true},
		{"ssh://git@github.com/owner/repo.git", "owner", "repo", true},
		{"https://github.com/owner/repo", "owner", "repo", true},
		{"https://github.com/owner/repo.git", "owner", "repo", true},
		{"https://github.com/owner/repo/", "owner", "repo", true},
		{"https://github.com/owner/repo.git/", "owner", "repo", true},
		{"https://user:pass@github.com/owner/repo.git", "owner", "repo", true},
		{"https://GitHub.COM/Owner/Repo.GIT", "Owner", "Repo", true},
		{"github.com:owner/repo.git", "owner", "repo", true},
		{"github.com/owner/repo", "owner", "repo", true},
		{"git@gitlab.com:owner/repo.git", "", "", false},
		{"https://gitlab.com/owner/repo.git", "", "", false},
		{"https://github.com/owner", "", "", false},
		{"https://github.com/owner/repo/tree/main", "", "", false},
		{"git@github.com:owner/.git", "", "", false},
		{"", "", "", false},
		{"not a url", "", "", false},
	}
	for _, tc := range cases {
		o, r, ok := ParseGitHubOwnerRepo(tc.in)
		if ok != tc.ok || o != tc.owner || r != tc.repo {
			t.Errorf("ParseGitHubOwnerRepo(%q) = (%q, %q, %v), want (%q, %q, %v)", tc.in, o, r, ok, tc.owner, tc.repo, tc.ok)
		}
	}
}

func TestFetchGitHubRepoInfoHTTPSuccessAndErrors(t *testing.T) {
	updated := time.Date(2026, 12, 20, 10, 30, 0, 0, time.UTC)
	var gotUA, gotAccept, gotPath, gotMethod string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		gotAccept = r.Header.Get("Accept")
		gotPath = r.URL.Path
		gotMethod = r.Method
		switch r.URL.Path {
		case "/repos/owner/repo":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"full_name":         "owner/repo",
				"description":       "A cool repo",
				"default_branch":    "main",
				"html_url":          "https://github.com/owner/repo",
				"stargazers_count":  1234,
				"open_issues_count": 42,
				"updated_at":        updated.Format(time.RFC3339),
			})
		case "/repos/owner/missing":
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
		default:
			http.Error(w, "boom internal", http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	ctx := context.Background()
	info, err := FetchGitHubRepoInfo(ctx, srv.URL+"/", "owner", "repo", nil)
	if err != nil {
		t.Fatalf("FetchGitHubRepoInfo success failed: %v", err)
	}
	if info.FullName != "owner/repo" || info.Description != "A cool repo" || info.DefaultBranch != "main" ||
		info.HTMLURL != "https://github.com/owner/repo" || info.Stars != 1234 || info.OpenIssues != 42 || !info.UpdatedAt.Equal(updated) {
		t.Fatalf("unexpected GitHubRepoInfo: %+v", info)
	}
	if gotUA != "RepoLens-Kite" || gotAccept != "application/vnd.github+json" || gotMethod != http.MethodGet || gotPath != "/repos/owner/repo" {
		t.Fatalf("unexpected request headers/path: ua=%q accept=%q method=%q path=%q", gotUA, gotAccept, gotMethod, gotPath)
	}

	_, err = FetchGitHubRepoInfo(ctx, srv.URL, "owner", "missing", srv.Client())
	if err == nil || !strings.Contains(err.Error(), "404") || !strings.Contains(strings.ToLower(err.Error()), "not found") {
		t.Fatalf("expected friendly 404 error, got: %v", err)
	}

	_, err = FetchGitHubRepoInfo(ctx, srv.URL, "owner", "broken", nil)
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("expected 500 status error, got: %v", err)
	}

	cctx, cancel := context.WithCancel(ctx)
	cancel()
	_, err = FetchGitHubRepoInfo(cctx, srv.URL, "owner", "repo", nil)
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context canceled error, got: %v", err)
	}
}
