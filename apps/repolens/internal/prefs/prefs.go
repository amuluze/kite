// Package prefs persists RepoLens user preferences atomically using only the
// Go standard library.
package prefs

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Prefs holds user preferences with JSON persistence tags.
type Prefs struct {
	ThemeMode           string   `json:"theme_mode"`           // "system" | "light" | "dark"
	ShowRemoteBranches  bool     `json:"show_remote_branches"` // default true
	AutoFetchOnOpen     bool     `json:"auto_fetch_on_open"`   // default false
	AutoCheckUpdates    bool     `json:"auto_check_updates"`   // default false
	MaxCommits          int      `json:"max_commits"`          // 50..5000, default 500
	DiffContextLines    int      `json:"diff_context_lines"`   // 0..50, default 3
	DiffFontSize        float64  `json:"diff_font_size"`       // 10..20, default 12
	SidebarRatio        float64  `json:"sidebar_ratio"`        // 0.05..0.9, default 0.24
	ListRatio           float64  `json:"list_ratio"`           // 0.05..0.9, default 0.42
	AuthorFilter        string   `json:"author_filter"`
	SinceDate           string   `json:"since_date"` // "" or strict YYYY-MM-DD
	LastRepoPath        string   `json:"last_repo_path"`
	RecentRepos         []string `json:"recent_repos"`
	AppcastURL          string   `json:"appcast_url"`
	UpdaterPublicKeyHex string   `json:"updater_public_key_hex"`
}

var saveMu sync.Mutex

// Default returns the built-in defaults with a non-nil empty RecentRepos slice.
func Default() Prefs {
	return Prefs{
		ThemeMode:          "system",
		ShowRemoteBranches: true,
		AutoFetchOnOpen:    false,
		AutoCheckUpdates:   false,
		MaxCommits:         500,
		DiffContextLines:   3,
		DiffFontSize:       12,
		SidebarRatio:       0.24,
		ListRatio:          0.42,
		RecentRepos:        []string{},
	}
}

// normalizeSinceDate keeps a strict zero-padded YYYY-MM-DD calendar date and
// clears malformed or non-canonical values, so older prefs files without the
// field load as an empty filter.
func normalizeSinceDate(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil || t.Format("2006-01-02") != s {
		return ""
	}
	return s
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampFloat(v, lo, hi, def float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return def
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func cleanRecent(list []string, max int) []string {
	if max <= 0 {
		max = 10
	}
	out := make([]string, 0, len(list))
	seen := make(map[string]struct{}, len(list))
	for _, item := range list {
		item = filepath.FromSlash(item)
		item = filepath.Clean(item)
		if item == "" || item == "." || !filepath.IsAbs(item) {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
		if len(out) >= max {
			break
		}
	}
	return out
}

// Normalized returns a copy with numeric fields clamped to their documented
// ranges, a valid ThemeMode ("system" fallback), and RecentRepos cleaned to
// unique absolute paths capped at 10 (non-nil slice).
func (p Prefs) Normalized() Prefs {
	switch p.ThemeMode {
	case "system", "light", "dark":
	default:
		p.ThemeMode = "system"
	}
	p.SinceDate = normalizeSinceDate(p.SinceDate)
	p.MaxCommits = clampInt(p.MaxCommits, 50, 5000)
	p.DiffContextLines = clampInt(p.DiffContextLines, 0, 50)
	p.DiffFontSize = clampFloat(p.DiffFontSize, 10, 20, 12)
	p.SidebarRatio = clampFloat(p.SidebarRatio, 0.05, 0.9, 0.24)
	p.ListRatio = clampFloat(p.ListRatio, 0.05, 0.9, 0.42)
	p.RecentRepos = cleanRecent(p.RecentRepos, 10)
	return p
}

// Load reads path. A missing file returns Default(), nil. Read or JSON decode
// errors return Default() (safe to use) and a non-nil error for toast display.
// Successful loads return p.Normalized() with unknown JSON fields ignored.
func Load(path string) (Prefs, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Default(), err
	}
	p := Default()
	if err := json.Unmarshal(data, &p); err != nil {
		return Default(), err
	}
	return p.Normalized(), nil
}

// Save atomically writes p.Normalized() as indented JSON (trailing newline) to
// path. Writes are serialized by a process-wide mutex; directory permissions
// are 0700 and file permissions 0600. On any failure temporary files are removed
// and the previous target file is left untouched.
func Save(path string, p Prefs) error {
	saveMu.Lock()
	defer saveMu.Unlock()

	if path == "" {
		return errors.New("prefs: empty save path")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p.Normalized(), "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".prefs-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	renamed := false
	defer func() {
		if !renamed {
			_ = os.Remove(tmpName)
		}
	}()

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	renamed = true
	return nil
}

// AddRecent prepends repoPath (made absolute and cleaned) to list, removing
// duplicates. Empty repoPath returns the cleaned original list. max <= 0 defaults
// to 10, and the result is always truncated to at most max entries.
func AddRecent(list []string, repoPath string, max int) []string {
	if max <= 0 {
		max = 10
	}
	cleaned := cleanRecent(list, len(list)+1)
	if repoPath == "" {
		if len(cleaned) > max {
			cleaned = cleaned[:max]
		}
		return cleaned
	}
	abs, err := filepath.Abs(repoPath)
	if err != nil {
		abs = filepath.Clean(repoPath)
	}
	abs = filepath.Clean(abs)
	out := make([]string, 0, len(cleaned)+1)
	out = append(out, abs)
	for _, item := range cleaned {
		if item != abs && len(out) < max {
			out = append(out, item)
		}
	}
	return out
}

// ConfigDir returns the absolute per-user configuration directory for appName
// (default "RepoLens"), creating it with permissions 0700 if it does not exist.
func ConfigDir(appName string) (string, error) {
	if appName == "" {
		appName = "RepoLens"
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir, err := filepath.Abs(filepath.Join(base, appName))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}
