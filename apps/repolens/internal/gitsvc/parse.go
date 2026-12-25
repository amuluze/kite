package gitsvc

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// ParseUnifiedDiff parses standard unified diff text into per-file entries.
//
// Supports "diff --git" sections as well as bare "--- "/"+++ " patches. Hunk
// headers (Kind '@') keep their original text in Text and reset the old/new line
// cursors. Context (' ') lines carry both OldLine and NewLine; '+' lines carry
// only NewLine (OldLine = 0); '-' lines carry only OldLine (NewLine = 0). File
// header metadata and "\ No newline at end of file" markers become Kind 'H' and
// never advance the line cursors.
func ParseUnifiedDiff(raw string) []DiffFile {
	files := make([]DiffFile, 0)
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	lines := strings.Split(raw, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	var cur *DiffFile
	inHunk := false
	oldLine, newLine := 0, 0

	flush := func() {
		if cur != nil {
			files = append(files, *cur)
			cur = nil
		}
	}

	for _, line := range lines {
		if strings.HasPrefix(line, "diff --git ") {
			flush()
			oldP, newP := parseDiffGitPaths(line)
			cur = &DiffFile{OldPath: oldP, NewPath: newP, Lines: make([]DiffLine, 0)}
			cur.Lines = append(cur.Lines, DiffLine{Kind: 'H', Text: line})
			inHunk = false
			continue
		}
		if strings.HasPrefix(line, "--- ") {
			// A new "--- " starts a new bare file patch, or is the header inside a
			// "diff --git" section before the first hunk.
			if cur == nil || inHunk {
				flush()
				cur = &DiffFile{Lines: make([]DiffLine, 0)}
			}
			oldP := cleanPatchPath(strings.TrimPrefix(line, "--- "))
			cur.OldPath = oldP
			cur.Lines = append(cur.Lines, DiffLine{Kind: 'H', Text: line})
			inHunk = false
			continue
		}
		if strings.HasPrefix(line, "+++ ") && cur != nil {
			newP := cleanPatchPath(strings.TrimPrefix(line, "+++ "))
			cur.NewPath = newP
			cur.Lines = append(cur.Lines, DiffLine{Kind: 'H', Text: line})
			continue
		}
		if cur == nil {
			// Ignore non-diff preamble noise before the first file header.
			continue
		}
		if strings.HasPrefix(line, "@@ ") {
			oldStart, newStart := parseHunkStarts(line)
			oldLine, newLine = oldStart, newStart
			inHunk = true
			cur.Lines = append(cur.Lines, DiffLine{
				Kind: '@', Text: line, OldLine: oldStart, NewLine: newStart,
			})
			continue
		}
		if !inHunk {
			// File header metadata: new/deleted file mode, index, rename from/to, etc.
			switch {
			case strings.HasPrefix(line, "rename from "):
				cur.OldPath = strings.TrimPrefix(line, "rename from ")
			case strings.HasPrefix(line, "rename to "):
				cur.NewPath = strings.TrimPrefix(line, "rename to ")
			}
			cur.Lines = append(cur.Lines, DiffLine{Kind: 'H', Text: line})
			continue
		}
		if line == "" {
			// Blank separator between hunks/files (or trailing newline artifact).
			continue
		}
		switch line[0] {
		case ' ':
			cur.Lines = append(cur.Lines, DiffLine{Kind: ' ', Text: line[1:], OldLine: oldLine, NewLine: newLine})
			oldLine++
			newLine++
		case '+':
			cur.Lines = append(cur.Lines, DiffLine{Kind: '+', Text: line[1:], OldLine: 0, NewLine: newLine})
			newLine++
		case '-':
			cur.Lines = append(cur.Lines, DiffLine{Kind: '-', Text: line[1:], OldLine: oldLine, NewLine: 0})
			oldLine++
		case '\\':
			cur.Lines = append(cur.Lines, DiffLine{Kind: 'H', Text: line})
		default:
			// Non-diff line after hunks (e.g. email signature or garbage): keep as header info.
			inHunk = false
			cur.Lines = append(cur.Lines, DiffLine{Kind: 'H', Text: line})
		}
	}
	flush()
	return files
}

func parseDiffGitPaths(line string) (string, string) {
	rest := strings.TrimPrefix(line, "diff --git ")
	fields := strings.Fields(rest)
	if len(fields) >= 2 {
		return cleanPatchPath(fields[0]), cleanPatchPath(fields[1])
	}
	return rest, rest
}

func cleanPatchPath(p string) string {
	if idx := strings.IndexByte(p, '\t'); idx >= 0 {
		p = p[:idx]
	}
	p = strings.TrimSpace(p)
	if strings.HasPrefix(p, "a/") || strings.HasPrefix(p, "b/") {
		return p[2:]
	}
	return p
}

func parseHunkStarts(line string) (int, int) {
	// Format: "@@ -oldStart[,oldLen] +newStart[,newLen] @@..."
	end := strings.Index(line, " @@")
	spec := line[2:]
	if end >= 3 {
		spec = line[3:end]
	}
	parts := strings.Fields(spec)
	oldStart, newStart := 1, 1
	if len(parts) >= 2 {
		oldStart = atoiPrefix(parts[0], 1)
		newStart = atoiPrefix(parts[1], 1)
	}
	return oldStart, newStart
}

func atoiPrefix(s string, def int) int {
	s = strings.TrimLeft(s, "+-")
	s = strings.SplitN(s, ",", 2)[0]
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return def
	}
	return n
}

var githubComponentRE = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func validGitHubComponent(s string) bool {
	if s == "" || s == "." || s == ".." || strings.HasPrefix(s, ".") {
		return false
	}
	return githubComponentRE.MatchString(s)
}

// ParseGitHubOwnerRepo extracts (owner, repo, true) from github.com remotes in
// SSH scp-style, ssh://, and https:// forms. Host comparison is case-insensitive
// and must be exactly github.com; non-GitHub hosts return ok == false.
func ParseGitHubOwnerRepo(remoteURL string) (owner, repo string, ok bool) {
	s := strings.TrimSpace(remoteURL)
	if s == "" {
		return "", "", false
	}
	var host, p string
	switch {
	case strings.Contains(s, "://"):
		u, err := url.Parse(s)
		if err != nil || u.Hostname() == "" {
			return "", "", false
		}
		host = strings.ToLower(u.Hostname())
		p = u.Path
	default:
		left, right, hasColon := strings.Cut(s, ":")
		if hasColon && !strings.Contains(left, "/") {
			// scp-like syntax: git@github.com:owner/repo.git or github.com:owner/repo
			if at := strings.LastIndexByte(left, '@'); at >= 0 {
				host = left[at+1:]
			} else {
				host = left
			}
			p = right
		} else {
			lower := strings.ToLower(s)
			if strings.HasPrefix(lower, "github.com/") {
				host = "github.com"
				p = s[len("github.com/"):]
			} else {
				return "", "", false
			}
		}
	}
	if strings.ToLower(host) != "github.com" {
		return "", "", false
	}
	parts := strings.Split(strings.Trim(p, "/"), "/")
	if len(parts) != 2 {
		return "", "", false
	}
	owner = parts[0]
	repo = parts[1]
	if len(repo) >= 4 && strings.EqualFold(repo[len(repo)-4:], ".git") {
		repo = repo[:len(repo)-4]
	}
	if !validGitHubComponent(owner) || !validGitHubComponent(repo) {
		return "", "", false
	}
	return owner, repo, true
}
