// Package gitsvc provides a pure-Go (standard library only) wrapper around the
// git CLI for RepoLens. All commands run non-interactively with option-injection
// guards and bounded output buffers.
package gitsvc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	defaultMaxOutputBytes int64 = 32 << 20
	maxStderrBytes        int64 = 64 << 10
	defaultTimeout              = 30 * time.Second

	branchFormat = "%(refname)%00%(refname:short)%00%(objectname)%00%(upstream:short)%00%(subject)%00%(symref)%1e"
	logFormat    = "%H%x00%h%x00%P%x00%an%x00%ae%x00%aI%x00%s%x00%d%x00%b%x1e"
)

// Commit describes a single git commit.
type Commit struct {
	Hash, ShortHash string
	Parents         []string
	Author, Email   string
	Date            time.Time
	Subject, Refs   string
}

// Branch describes a local branch, remote-tracking branch, or tag.
type Branch struct {
	Name, FullRef, Kind, Target, Upstream, Subject string // Kind: "local" | "remote" | "tag"
}

// CommitFile describes a changed file in a commit. Binary files have Added == -1
// and Deleted == -1.
type CommitFile struct {
	Path, OldPath, Status string // Status: "A","M","D","R","T" (single letter)
	Added, Deleted        int
}

// CommitDetail is a commit plus its raw message body (excluding subject) and files.
type CommitDetail struct {
	Commit Commit
	Body   string
	Files  []CommitFile
}

// StatusEntry describes a porcelain status entry. Code is the two-character XY code.
type StatusEntry struct {
	Path, OrigPath, Code string
}

// WorktreeStatus summarizes the working tree status.
type WorktreeStatus struct {
	Branch           string
	Staged, Unstaged []StatusEntry
	Untracked        []string
	Clean            bool
}

// TreeEntry is a single direct entry from git ls-tree. Tree entries have Size == -1.
type TreeEntry struct {
	Mode, Type, Name, Path, Hash string // Type: "blob" | "tree"
	Size                         int64
}

// DiffLine is a classified line of a unified diff.
//
// Line-number semantics:
//   - Kind ' ': OldLine = old cursor, NewLine = new cursor; both advance by 1.
//   - Kind '+': OldLine = 0, NewLine = new cursor; new cursor advances by 1.
//   - Kind '-': OldLine = old cursor, NewLine = 0; old cursor advances by 1.
//   - Kind '@': OldLine/NewLine = hunk start lines; Text keeps the full "@@ ..." line.
//   - Kind 'H': file metadata or "\ No newline at end of file"; cursors do not move.
//
// For ' ', '+' and '-' lines Text holds the line content without the leading marker
// byte; for '@' and 'H' Text holds the original line verbatim.
type DiffLine struct {
	Kind             byte // ' ', '+', '-', '@', 'H'
	Text             string
	OldLine, NewLine int
}

// DiffFile is the diff of one file. Text metadata lines are preserved as 'H'.
type DiffFile struct {
	OldPath, NewPath string
	Lines            []DiffLine
}

// Runner executes git commands with bounded output and non-interactive env.
// The zero value is usable: zero or negative fields fall back to defaults.
type Runner struct {
	GitPath        string
	MaxOutputBytes int64
	Timeout        time.Duration
}

// NewRunner returns a Runner configured with git from PATH, a 32 MiB stdout cap
// and a 30 second command timeout.
func NewRunner() *Runner {
	gitPath, err := exec.LookPath("git")
	if err != nil || gitPath == "" {
		gitPath = "git"
	}
	return &Runner{
		GitPath:        gitPath,
		MaxOutputBytes: defaultMaxOutputBytes,
		Timeout:        defaultTimeout,
	}
}

func (r *Runner) gitPath() string {
	if r != nil && r.GitPath != "" {
		return r.GitPath
	}
	gitPath, err := exec.LookPath("git")
	if err != nil || gitPath == "" {
		return "git"
	}
	return gitPath
}

func (r *Runner) maxBytes() int64 {
	if r != nil && r.MaxOutputBytes > 0 {
		return r.MaxOutputBytes
	}
	return defaultMaxOutputBytes
}

func (r *Runner) timeout() time.Duration {
	if r != nil && r.Timeout > 0 {
		return r.Timeout
	}
	return defaultTimeout
}

// Repo is an opened git working tree. Runner may be nil (defaults are used).
type Repo struct {
	Root, Name string
	Runner     *Runner
}

func (rp *Repo) runner() *Runner {
	if rp.Runner != nil {
		return rp.Runner
	}
	return &Runner{}
}

func (rp *Repo) git(ctx context.Context, args ...string) (string, string, error) {
	return rp.runner().run(ctx, rp.Root, args...)
}

type cappedBuffer struct {
	buf      bytes.Buffer
	max      int64
	exceeded bool
}

func (w *cappedBuffer) Write(p []byte) (int, error) {
	n := len(p)
	rem := w.max - int64(w.buf.Len())
	if rem <= 0 {
		w.exceeded = true
		return n, nil
	}
	if int64(len(p)) > rem {
		w.buf.Write(p[:rem])
		w.exceeded = true
		return n, nil
	}
	w.buf.Write(p)
	return n, nil
}

func gitEnv() []string {
	keys := []string{"GIT_TERMINAL_PROMPT=", "GIT_ASKPASS=", "LC_ALL=", "GIT_PAGER=", "GIT_EDITOR="}
	src := os.Environ()
	env := make([]string, 0, len(src)+len(keys))
	for _, kv := range src {
		skip := false
		for _, k := range keys {
			if strings.HasPrefix(kv, k) {
				skip = true
				break
			}
		}
		if !skip {
			env = append(env, kv)
		}
	}
	return append(env,
		"GIT_TERMINAL_PROMPT=0",
		"GIT_ASKPASS=",
		"LC_ALL=C",
		"GIT_PAGER=cat",
		"GIT_EDITOR=true",
	)
}

// run executes git with optional working directory (-C dir). It returns stdout
// and stderr strings (bounded to r.MaxOutputBytes and 64 KiB respectively).
func (r *Runner) run(ctx context.Context, dir string, args ...string) (string, string, error) {
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	fullArgs := make([]string, 0, len(args)+2)
	if dir != "" {
		fullArgs = append(fullArgs, "-C", dir)
	}
	fullArgs = append(fullArgs, args...)

	cctx, cancel := context.WithTimeout(ctx, r.timeout())
	defer cancel()

	gitBin := r.gitPath()
	cmd := exec.CommandContext(cctx, gitBin, fullArgs...)
	cmd.Env = gitEnv()
	stdout := &cappedBuffer{max: r.maxBytes()}
	stderr := &cappedBuffer{max: maxStderrBytes}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Stdin = nil
	// Bound pipe-drain waiting after the process exits or is killed so orphaned
	// grandchildren (e.g. ssh/askpass helpers) cannot hold pipes open indefinitely.
	cmd.WaitDelay = 2 * time.Second

	err := cmd.Run()
	if stdout.exceeded {
		return "", stderr.buf.String(), &outputLimitError{limit: r.maxBytes(), cmd: commandLabel(args)}
	}
	if err != nil {
		if cctx.Err() != nil && ctx.Err() == nil {
			return stdout.buf.String(), stderr.buf.String(), fmt.Errorf("git %s timed out after %s: %w", commandLabel(args), r.timeout(), err)
		}
		msg := strings.TrimSpace(stderr.buf.String())
		if stderr.exceeded {
			msg += "... [stderr truncated]"
		}
		if len(msg) > 4096 {
			msg = msg[:4096] + "..."
		}
		if msg != "" {
			return stdout.buf.String(), stderr.buf.String(), fmt.Errorf("git %s failed: %w: %s", commandLabel(args), err, msg)
		}
		return stdout.buf.String(), stderr.buf.String(), fmt.Errorf("git %s failed: %w", commandLabel(args), err)
	}
	return stdout.buf.String(), stderr.buf.String(), nil
}

func commandLabel(args []string) string {
	s := strings.Join(args, " ")
	if len(s) > 120 {
		return s[:120] + "..."
	}
	return s
}

// checkArg rejects empty (when allowEmpty is false), NUL-containing, and
// dash-prefixed values so user input cannot become git command-line options.
func checkArg(val string, allowEmpty bool) error {
	if !allowEmpty && val == "" {
		return errors.New("git argument must not be empty")
	}
	if strings.ContainsRune(val, 0) {
		return errors.New("git argument must not contain NUL")
	}
	if strings.HasPrefix(val, "-") {
		return fmt.Errorf("git argument must not start with '-': %q", val)
	}
	return nil
}

// Open validates dir and resolves the real git top-level working tree.
func (r *Runner) Open(ctx context.Context, dir string) (*Repo, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("open repo: directory path is empty")
	}
	if strings.ContainsRune(dir, 0) {
		return nil, errors.New("open repo: directory path contains NUL")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("open repo: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("open repo: %q is not a directory", dir)
	}
	if r == nil {
		r = &Runner{}
	}
	out, _, err := r.run(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("open repo %q: %w", dir, err)
	}
	root := strings.TrimSpace(out)
	if root == "" {
		return nil, fmt.Errorf("open repo %q: empty toplevel output", dir)
	}
	root = filepath.Clean(filepath.FromSlash(root))
	if !filepath.IsAbs(root) {
		abs, err := filepath.Abs(root)
		if err != nil {
			return nil, err
		}
		root = abs
	}
	return &Repo{Root: root, Name: filepath.Base(root), Runner: r}, nil
}

// HeadBranch returns the current branch short name, "HEAD" when detached, or
// the unborn branch name (e.g. "main") on a repository with no commits yet.
func (rp *Repo) HeadBranch(ctx context.Context) (string, error) {
	out, _, err := rp.git(ctx, "symbolic-ref", "--short", "-q", "HEAD")
	if err == nil {
		return strings.TrimSpace(out), nil
	}
	if _, _, err := rp.git(ctx, "rev-parse", "--verify", "HEAD"); err == nil {
		return "HEAD", nil
	}
	return "", nil
}

// Branches returns local branches, tags, and (when includeRemote) non-symref
// remote-tracking branches, sorted lexicographically by Name.
func (rp *Repo) Branches(ctx context.Context, includeRemote bool) ([]Branch, error) {
	patterns := []string{"refs/heads", "refs/tags"}
	if includeRemote {
		patterns = append(patterns, "refs/remotes")
	}
	args := append([]string{"for-each-ref", "--format=" + branchFormat}, patterns...)
	out, _, err := rp.git(ctx, args...)
	if err != nil {
		return nil, err
	}
	branches := make([]Branch, 0)
	for _, rec := range strings.Split(out, "\x1e") {
		rec = strings.Trim(rec, "\n")
		if strings.TrimSpace(rec) == "" {
			continue
		}
		fields := strings.Split(rec, "\x00")
		if len(fields) < 6 {
			continue
		}
		fullRef, name, target, upstream, subject, symref := fields[0], fields[1], fields[2], fields[3], fields[4], fields[5]
		var kind string
		switch {
		case strings.HasPrefix(fullRef, "refs/heads/"):
			kind = "local"
			name = strings.TrimPrefix(fullRef, "refs/heads/")
		case strings.HasPrefix(fullRef, "refs/remotes/"):
			if symref != "" {
				continue
			}
			kind = "remote"
			name = strings.TrimPrefix(fullRef, "refs/remotes/")
		case strings.HasPrefix(fullRef, "refs/tags/"):
			kind = "tag"
			name = strings.TrimPrefix(fullRef, "refs/tags/")
		default:
			continue
		}
		branches = append(branches, Branch{
			Name: name, FullRef: fullRef, Kind: kind, Target: target,
			Upstream: upstream, Subject: subject,
		})
	}
	sort.SliceStable(branches, func(i, j int) bool {
		if branches[i].Name != branches[j].Name {
			return branches[i].Name < branches[j].Name
		}
		return branches[i].FullRef < branches[j].FullRef
	})
	return branches, nil
}

type outputLimitError struct {
	limit int64
	cmd   string
}

func (e *outputLimitError) Error() string {
	return fmt.Sprintf("git %s: stdout exceeded %d byte limit", e.cmd, e.limit)
}

func hasHeadCommit(ctx context.Context, rp *Repo) (bool, error) {
	_, _, err := rp.git(ctx, "rev-parse", "--verify", "HEAD")
	if err == nil {
		return true, nil
	}
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	var limErr *outputLimitError
	if errors.As(err, &limErr) {
		return false, err
	}
	return false, nil
}

func parseCommitRecord(rec string) (Commit, string, error) {
	fields := strings.Split(rec, "\x00")
	if len(fields) < 8 {
		return Commit{}, "", fmt.Errorf("unexpected git log record with %d fields", len(fields))
	}
	var parents []string
	if p := strings.TrimSpace(fields[2]); p != "" {
		parents = strings.Fields(p)
	} else {
		parents = []string{}
	}
	date, err := time.Parse(time.RFC3339, strings.TrimSpace(fields[5]))
	if err != nil {
		return Commit{}, "", fmt.Errorf("parse commit date %q: %w", fields[5], err)
	}
	refs := strings.TrimSpace(fields[7])
	if strings.HasPrefix(refs, "(") && strings.HasSuffix(refs, ")") {
		refs = strings.TrimSuffix(strings.TrimPrefix(refs, "("), ")")
	}
	c := Commit{
		Hash:      fields[0],
		ShortHash: fields[1],
		Parents:   parents,
		Author:    fields[3],
		Email:     fields[4],
		Date:      date,
		Subject:   fields[6],
		Refs:      refs,
	}
	body := ""
	if len(fields) >= 9 {
		body = strings.TrimSpace(fields[8])
	}
	return c, body, nil
}

func parseCommitRecords(out string) ([]Commit, error) {
	commits := make([]Commit, 0)
	for _, rec := range strings.Split(out, "\x1e") {
		rec = strings.Trim(rec, "\n")
		if strings.TrimSpace(rec) == "" {
			continue
		}
		c, _, err := parseCommitRecord(rec)
		if err != nil {
			return nil, err
		}
		commits = append(commits, c)
	}
	return commits, nil
}

// isStrictSinceDate reports whether s is a zero-padded, real YYYY-MM-DD date.
func isStrictSinceDate(s string) bool {
	if s == "" {
		return false
	}
	t, err := time.Parse("2006-01-02", s)
	return err == nil && t.Format("2006-01-02") == s
}

// Commits lists commits reachable from ref (default "HEAD"). limit <= 0 defaults
// to 500 and is capped at 10000; skip < 0 becomes 0. The first optional since
// value, when a strict YYYY-MM-DD date, adds --since=<date>; empty or malformed
// since values are ignored. On a repository with an unborn HEAD (no commits yet)
// it returns an empty non-nil slice and nil error.
func (rp *Repo) Commits(ctx context.Context, ref string, limit, skip int, authorFilter string, since ...string) ([]Commit, error) {
	if err := checkArg(ref, true); err != nil {
		return nil, fmt.Errorf("commits ref: %w", err)
	}
	if strings.ContainsRune(authorFilter, 0) {
		return nil, errors.New("author filter must not contain NUL")
	}
	if ref == "" {
		ref = "HEAD"
	}
	if limit <= 0 {
		limit = 500
	}
	if limit > 10000 {
		limit = 10000
	}
	if skip < 0 {
		skip = 0
	}
	if ref == "HEAD" {
		ok, err := hasHeadCommit(ctx, rp)
		if err != nil {
			return nil, err
		}
		if !ok {
			return []Commit{}, nil
		}
	}
	args := []string{
		"log", "--no-color", "--date=iso-strict", "--format=" + logFormat,
		"-n", strconv.Itoa(limit), "--skip", strconv.Itoa(skip),
	}
	if authorFilter != "" {
		args = append(args, "--author="+authorFilter)
	}
	if len(since) > 0 {
		if d := strings.TrimSpace(since[0]); isStrictSinceDate(d) {
			args = append(args, "--since="+d)
		}
	}
	args = append(args, ref, "--")
	out, _, err := rp.git(ctx, args...)
	if err != nil {
		return nil, err
	}
	return parseCommitRecords(out)
}

type numstatEntry struct {
	added, deleted int
}

func parseNumstatZ(out string) ([]string, []numstatEntry, error) {
	tokens := strings.Split(out, "\x00")
	paths := make([]string, 0)
	stats := make([]numstatEntry, 0)
	for i := 0; i < len(tokens); {
		tok := tokens[i]
		if tok == "" {
			i++
			continue
		}
		parts := strings.SplitN(tok, "\t", 3)
		if len(parts) != 3 {
			return nil, nil, fmt.Errorf("malformed numstat token %q", tok)
		}
		entry := numstatEntry{added: -1, deleted: -1}
		var err error
		if parts[0] != "-" {
			if entry.added, err = strconv.Atoi(parts[0]); err != nil {
				return nil, nil, fmt.Errorf("parse numstat added %q: %w", parts[0], err)
			}
		}
		if parts[1] != "-" {
			if entry.deleted, err = strconv.Atoi(parts[1]); err != nil {
				return nil, nil, fmt.Errorf("parse numstat deleted %q: %w", parts[1], err)
			}
		}
		if parts[2] != "" {
			// Normal file: "add\tdel\tpath" in one NUL-terminated token.
			paths = append(paths, parts[2])
			stats = append(stats, entry)
			i++
			continue
		}
		// Rename/copy: "add\tdel\t\0old\0new\0".
		if i+2 >= len(tokens) {
			return nil, nil, errors.New("truncated numstat rename record")
		}
		newPath := tokens[i+2]
		paths = append(paths, newPath)
		stats = append(stats, entry)
		i += 3
	}
	return paths, stats, nil
}

// CommitDetail returns commit metadata, message body (excluding subject), and
// changed files (with rename detection and root-commit support). Binary files
// have Added == -1 and Deleted == -1; Status is the single-letter code ("R" for
// renames, with Path set to the new path and OldPath to the source path).
func (rp *Repo) CommitDetail(ctx context.Context, hash string) (CommitDetail, error) {
	if err := checkArg(hash, false); err != nil {
		return CommitDetail{}, fmt.Errorf("commit hash: %w", err)
	}
	out, _, err := rp.git(ctx, "show", "-s", "--no-color", "--date=iso-strict", "--format="+logFormat, hash, "--")
	if err != nil {
		return CommitDetail{}, err
	}
	var detail CommitDetail
	found := false
	for _, rec := range strings.Split(out, "\x1e") {
		rec = strings.Trim(rec, "\n")
		if strings.TrimSpace(rec) == "" {
			continue
		}
		c, body, err := parseCommitRecord(rec)
		if err != nil {
			return CommitDetail{}, err
		}
		detail.Commit, detail.Body, found = c, body, true
		break
	}
	if !found {
		return CommitDetail{}, fmt.Errorf("commit %q not found", hash)
	}

	// Merge commits diff against their first parent so non-conflicting merges
	// still report the files and stats they brought in; root commits use
	// diff-tree --root to include all initial files.
	var numOut, nameOut string
	if len(detail.Commit.Parents) > 0 {
		base := detail.Commit.Parents[0]
		numOut, _, err = rp.git(ctx, "diff", "-M", "--numstat", "-z", base, hash, "--")
	} else {
		numOut, _, err = rp.git(ctx, "diff-tree", "--root", "-r", "-M", "--numstat", "-z", "--format=", hash, "--")
	}
	if err != nil {
		return CommitDetail{}, err
	}
	paths, stats, err := parseNumstatZ(numOut)
	if err != nil {
		return CommitDetail{}, err
	}
	numByPath := make(map[string]numstatEntry, len(paths))
	for i, p := range paths {
		numByPath[p] = stats[i]
	}

	if len(detail.Commit.Parents) > 0 {
		base := detail.Commit.Parents[0]
		nameOut, _, err = rp.git(ctx, "diff", "-M", "--name-status", "-z", base, hash, "--")
	} else {
		nameOut, _, err = rp.git(ctx, "diff-tree", "--root", "-r", "-M", "--name-status", "-z", "--format=", hash, "--")
	}
	if err != nil {
		return CommitDetail{}, err
	}
	detail.Files = make([]CommitFile, 0)
	tokens := strings.Split(nameOut, "\x00")
	for i := 0; i < len(tokens); {
		code := tokens[i]
		if code == "" {
			i++
			continue
		}
		if i+1 >= len(tokens) {
			return CommitDetail{}, errors.New("truncated name-status record")
		}
		cf := CommitFile{Status: code[:1]}
		var filePath string
		if cf.Status == "R" || cf.Status == "C" {
			if i+2 >= len(tokens) {
				return CommitDetail{}, errors.New("truncated rename name-status record")
			}
			cf.OldPath = tokens[i+1]
			filePath = tokens[i+2]
			i += 3
		} else {
			filePath = tokens[i+1]
			i += 2
		}
		cf.Path = filePath
		st, ok := numByPath[filePath]
		if !ok {
			return CommitDetail{}, fmt.Errorf("missing numstat entry for %q", filePath)
		}
		cf.Added, cf.Deleted = st.added, st.deleted
		detail.Files = append(detail.Files, cf)
	}
	return detail, nil
}

// CommitDiff returns the patch for a non-merge commit (or root commit) produced by
// `git show`. contextLines < 0 defaults to 3, contextLines == 0 is honored, and
// values > 50 are clamped to 50. When path is non-empty the patch is restricted
// to that path after "--".
func (rp *Repo) CommitDiff(ctx context.Context, hash, filePath string, contextLines int) (string, error) {
	if err := checkArg(hash, false); err != nil {
		return "", fmt.Errorf("commit hash: %w", err)
	}
	if err := checkArg(filePath, true); err != nil {
		return "", fmt.Errorf("commit diff path: %w", err)
	}
	if contextLines < 0 {
		contextLines = 3
	}
	if contextLines > 50 {
		contextLines = 50
	}
	// Detect merge commits (parents listed after the commit hash itself) and diff
	// them against their first parent; plain `git show` produces an empty
	// combined patch for merges that had no conflict resolution.
	parentsOut, _, perr := rp.git(ctx, "rev-list", "--parents", "-n", "1", hash)
	if perr != nil {
		return "", perr
	}
	fields := strings.Fields(strings.TrimSpace(parentsOut))
	var args []string
	if len(fields) >= 3 {
		args = []string{
			"diff", "--no-color", "--no-ext-diff", "-M",
			fmt.Sprintf("--unified=%d", contextLines), fields[1], hash, "--",
		}
	} else {
		args = []string{
			"show", "--format=", "--patch", "--no-color", "--no-ext-diff",
			fmt.Sprintf("--unified=%d", contextLines), hash, "--",
		}
	}
	if filePath != "" {
		args = append(args, filePath)
	}
	out, _, err := rp.git(ctx, args...)
	return out, err
}

// Status runs porcelain v1 -z status with branch header and untracked files.
// Staged contains entries with a non-space, non-'?' X status; Unstaged entries
// with non-space, non-'?' Y status; Untracked holds "??" paths. Clean is true iff
// all three are empty. Rename entries set Path to the destination and OrigPath
// to the source path.
func (rp *Repo) Status(ctx context.Context) (WorktreeStatus, error) {
	out, _, err := rp.git(ctx, "status", "--porcelain=v1", "-z", "--branch", "--untracked-files=all", "--ignore-submodules=dirty")
	if err != nil {
		return WorktreeStatus{}, err
	}
	st := WorktreeStatus{
		Staged:    make([]StatusEntry, 0),
		Unstaged:  make([]StatusEntry, 0),
		Untracked: make([]string, 0),
	}
	tokens := strings.Split(out, "\x00")
	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		if tok == "" {
			continue
		}
		if strings.HasPrefix(tok, "## ") {
			st.Branch = parseBranchHeader(strings.TrimPrefix(tok, "## "))
			continue
		}
		if len(tok) < 3 {
			continue
		}
		code := tok[:2]
		p := tok[3:]
		if code == "??" {
			st.Untracked = append(st.Untracked, p)
			continue
		}
		orig := ""
		if code[0] == 'R' || code[0] == 'C' || code[1] == 'R' || code[1] == 'C' {
			if i+1 < len(tokens) {
				i++
				orig = tokens[i]
			}
		}
		if code[0] != ' ' && code[0] != '?' {
			st.Staged = append(st.Staged, StatusEntry{Path: p, OrigPath: orig, Code: code})
		}
		if code[1] != ' ' && code[1] != '?' {
			st.Unstaged = append(st.Unstaged, StatusEntry{Path: p, OrigPath: orig, Code: code})
		}
	}
	st.Clean = len(st.Staged) == 0 && len(st.Unstaged) == 0 && len(st.Untracked) == 0
	return st, nil
}

func parseBranchHeader(rest string) string {
	if s, ok := strings.CutPrefix(rest, "No commits yet on "); ok {
		return s
	}
	if s, ok := strings.CutPrefix(rest, "No commits yet on"); ok {
		return strings.TrimSpace(s)
	}
	if rest == "HEAD (no branch)" {
		return "HEAD"
	}
	if idx := strings.Index(rest, "..."); idx >= 0 {
		return rest[:idx]
	}
	return rest
}

// FileDiff returns the unstaged (or staged when staged is true) unified diff of path.
func (rp *Repo) FileDiff(ctx context.Context, filePath string, staged bool) (string, error) {
	if err := checkArg(filePath, false); err != nil {
		return "", fmt.Errorf("file diff path: %w", err)
	}
	args := []string{"diff", "--no-color", "--no-ext-diff"}
	if staged {
		args = append(args, "--cached")
	}
	args = append(args, "--unified=3", "--", filePath)
	out, _, err := rp.git(ctx, args...)
	return out, err
}

// Tree lists direct children of dir at ref (default "HEAD"). Subdirectory trees
// are returned with Size == -1; blobs carry their byte size. Directories sort
// before files, then by Name.
func (rp *Repo) Tree(ctx context.Context, ref, dir string) ([]TreeEntry, error) {
	if err := checkArg(ref, true); err != nil {
		return nil, fmt.Errorf("tree ref: %w", err)
	}
	if err := checkArg(dir, true); err != nil {
		return nil, fmt.Errorf("tree dir: %w", err)
	}
	if ref == "" {
		ref = "HEAD"
	}
	cleanDir := strings.TrimSuffix(filepath.ToSlash(filepath.Clean(dir)), "/")
	if cleanDir == "." || cleanDir == "" {
		cleanDir = ""
	}
	args := []string{"ls-tree", "-z", "-l", ref, "--"}
	if cleanDir != "" {
		args = append(args, cleanDir+"/")
	}
	out, _, err := rp.git(ctx, args...)
	if err != nil {
		return nil, err
	}
	entries := make([]TreeEntry, 0)
	for _, rec := range strings.Split(out, "\x00") {
		if rec == "" {
			continue
		}
		meta, entryPath, ok := strings.Cut(rec, "\t")
		if !ok {
			return nil, fmt.Errorf("malformed ls-tree record %q", rec)
		}
		fields := strings.Fields(meta)
		if len(fields) < 4 {
			return nil, fmt.Errorf("malformed ls-tree meta %q", meta)
		}
		size, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil {
			if fields[3] == "-" {
				size = -1
			} else {
				return nil, fmt.Errorf("parse tree size %q: %w", fields[3], err)
			}
		}
		entries = append(entries, TreeEntry{
			Mode: fields[0], Type: fields[1], Hash: fields[2], Size: size,
			Name: path.Base(entryPath), Path: entryPath,
		})
	}
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Type != entries[j].Type {
			return entries[i].Type == "tree"
		}
		return entries[i].Name < entries[j].Name
	})
	return entries, nil
}

// Checkout switches to branch. A dirty working tree conflict is returned as the
// git error (including stderr) for display in a toast.
func (rp *Repo) Checkout(ctx context.Context, branch string) error {
	if err := checkArg(branch, false); err != nil {
		return fmt.Errorf("checkout branch: %w", err)
	}
	_, _, err := rp.git(ctx, "checkout", branch, "--")
	return err
}

// CreateBranch validates name via git check-ref-format, creates it from
// startPoint (default "HEAD") without overwriting an existing branch, and
// optionally checks it out.
func (rp *Repo) CreateBranch(ctx context.Context, name, startPoint string, checkout bool) error {
	if err := checkArg(name, false); err != nil {
		return fmt.Errorf("branch name: %w", err)
	}
	if err := checkArg(startPoint, true); err != nil {
		return fmt.Errorf("start point: %w", err)
	}
	if startPoint == "" {
		startPoint = "HEAD"
	}
	if _, _, err := rp.git(ctx, "check-ref-format", "--branch", name); err != nil {
		return fmt.Errorf("invalid branch name %q: %w", name, err)
	}
	if _, _, err := rp.git(ctx, "branch", name, startPoint); err != nil {
		return err
	}
	if checkout {
		return rp.Checkout(ctx, name)
	}
	return nil
}

// DeleteBranch deletes a local branch with `git branch -d`, which refuses
// unmerged branches and the currently checked-out branch. The git stderr
// summary is wrapped with the branch name so callers can surface a clear error.
func (rp *Repo) DeleteBranch(ctx context.Context, name string) error {
	if err := checkArg(name, false); err != nil {
		return fmt.Errorf("delete branch: %w", err)
	}
	if _, _, err := rp.git(ctx, "branch", "-d", "--", name); err != nil {
		return fmt.Errorf("delete branch %q: %w", name, err)
	}
	return nil
}

// Fetch runs `git fetch --no-tags <remote>` (default "origin") non-interactively
// with runner timeout. Remote or network failures are returned as errors.
func (rp *Repo) Fetch(ctx context.Context, remote string) error {
	if err := checkArg(remote, true); err != nil {
		return fmt.Errorf("fetch remote: %w", err)
	}
	if remote == "" {
		remote = "origin"
	}
	_, _, err := rp.git(ctx, "fetch", "--no-tags", remote)
	return err
}

// Remotes returns fetch URLs keyed by remote name (first fetch URL per remote).
func (rp *Repo) Remotes(ctx context.Context) (map[string]string, error) {
	out, _, err := rp.git(ctx, "remote", "-v")
	if err != nil {
		return nil, err
	}
	remotes := make(map[string]string)
	for _, line := range strings.Split(out, "\n") {
		name, rest, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) < 2 || fields[1] != "(fetch)" {
			continue
		}
		if _, exists := remotes[name]; !exists {
			remotes[name] = fields[0]
		}
	}
	return remotes, nil
}

// GitHubRepoInfo holds public repository metadata from the GitHub REST API.
type GitHubRepoInfo struct {
	FullName, Description, DefaultBranch, HTMLURL string
	Stars, OpenIssues                             int
	UpdatedAt                                     time.Time
}

// FetchGitHubRepoInfo GETs <baseURL>/repos/<owner>/<repo>. When baseURL is empty
// "https://api.github.com" is used; when client is nil a 10s timeout client is used.
// Response bodies are read up to 4 MiB. Non-2xx statuses return descriptive errors.
func FetchGitHubRepoInfo(ctx context.Context, baseURL, owner, repo string, client *http.Client) (GitHubRepoInfo, error) {
	if err := checkArg(owner, false); err != nil {
		return GitHubRepoInfo{}, fmt.Errorf("github owner: %w", err)
	}
	if err := checkArg(repo, false); err != nil {
		return GitHubRepoInfo{}, fmt.Errorf("github repo: %w", err)
	}
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = "https://api.github.com"
	}
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	endpoint := baseURL + "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return GitHubRepoInfo{}, err
	}
	req.Header.Set("User-Agent", "RepoLens-Kite")
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := client.Do(req)
	if err != nil {
		return GitHubRepoInfo{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		msg := strings.TrimSpace(string(snippet))
		if len(msg) > 256 {
			msg = msg[:256] + "..."
		}
		if resp.StatusCode == http.StatusNotFound {
			return GitHubRepoInfo{}, fmt.Errorf("github repository %s/%s not found or private (status %s)", owner, repo, resp.Status)
		}
		if msg != "" {
			return GitHubRepoInfo{}, fmt.Errorf("github API error for %s/%s: status %s: %s", owner, repo, resp.Status, msg)
		}
		return GitHubRepoInfo{}, fmt.Errorf("github API error for %s/%s: status %s", owner, repo, resp.Status)
	}

	var raw struct {
		FullName      string    `json:"full_name"`
		Description   string    `json:"description"`
		DefaultBranch string    `json:"default_branch"`
		HTMLURL       string    `json:"html_url"`
		Stars         int       `json:"stargazers_count"`
		OpenIssues    int       `json:"open_issues_count"`
		UpdatedAt     time.Time `json:"updated_at"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&raw); err != nil {
		return GitHubRepoInfo{}, fmt.Errorf("decode github repo response: %w", err)
	}
	return GitHubRepoInfo{
		FullName:      raw.FullName,
		Description:   raw.Description,
		DefaultBranch: raw.DefaultBranch,
		HTMLURL:       raw.HTMLURL,
		Stars:         raw.Stars,
		OpenIssues:    raw.OpenIssues,
		UpdatedAt:     raw.UpdatedAt,
	}, nil
}
