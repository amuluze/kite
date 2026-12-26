// Package appui implements RepoLens's application model and Kite views.
//
// Threading model: all exported Signal fields are written on the UI/main thread
// (inside View build, event handlers, or callbacks posted via postUI). Background
// goroutines only run git/network IO through gitsvc and post their results back.
package appui

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/amuluze/kite/apps/repolens/internal/gitsvc"
	"github.com/amuluze/kite/apps/repolens/internal/prefs"
	"github.com/amuluze/kite/apps/repolens/internal/updsvc"
	"github.com/amuluze/kite/ui"
)

const (
	AppName             = "RepoLens"
	DefaultBundleID     = "com.kite.repolens"
	DefaultWindowWidth  = 1280
	DefaultWindowHeight = 800
	DefaultMinWidth     = 960
	DefaultMinHeight    = 600
)

const defaultPrefsFileName = "prefs.json"

// Hooks injects native/host actions from main.go so appui stays pure ui logic
// and cross-platform without cgo or process spawning outside gitsvc.
type Hooks struct {
	OpenDirectoryDialog func() (path string, ok bool)
	OpenExternalURL     func(raw string)
	ApplyThemeMode      func(mode string)
	OpenSettingsWindow  func()
	OnStateChanged      func()
}

// Config configures NewModel. ConfigDir must point at a test temp dir in tests.
type Config struct {
	ConfigDir    string
	Version      string
	AppcastURL   string
	PublicKeyHex string
	Hooks        Hooks
}

type diffMode int

const (
	diffModeCommit diffMode = iota
	diffModeCommitFile
	diffModeWorktree
)

// diffSpec identifies what the Diff panel shows. It is comparable so it can be
// embedded directly in an Async source key.
type diffSpec struct {
	Mode   diffMode
	Path   string
	Staged bool
}

type diffRow struct {
	Key  string
	Num  string
	Text string
	Kind byte
}

type diffPayload struct {
	Label string
	Rows  []diffRow
}

type detailKey struct {
	RepoRoot string
	Hash     string
}

type diffKey struct {
	RepoRoot string
	Hash     string
	Spec     diffSpec
	Ctx      int
	Reload   int
}

type ghKey struct {
	Owner   string
	Repo    string
	Enabled bool
}

// Model owns RepoLens state and all exported reactive signals. Only signals are
// exported so main.go and tests bind without touching internal synchronization.
type Model struct {
	ThemeModeSig          *ui.Signal[string]
	ShowRemoteBranchesSig *ui.Signal[bool]
	AutoCheckUpdatesSig   *ui.Signal[bool]
	AutoFetchOnOpenSig    *ui.Signal[bool]
	DiffContextSig        *ui.Signal[float64]
	DiffFontSizeSig       *ui.Signal[float64]
	MaxCommitsChoiceSig   *ui.Signal[string]
	AppcastURLSig         *ui.Signal[string]
	PublicKeyHexSig       *ui.Signal[string]
	SidebarRatioSig       *ui.Signal[float64]
	DetailRatioSig        *ui.Signal[float64]

	RepoPathSig       *ui.Signal[string]
	RepoTitleSig      *ui.Signal[string]
	RepoErrorSig      *ui.Signal[string]
	BranchOptionsSig  *ui.Signal[[]string]
	SelectedBranchSig *ui.Signal[string]
	SinceDateSig      *ui.Signal[string]
	CommitsSig        *ui.Signal[[]gitsvc.Commit]
	SelectedHashSig   *ui.Signal[string]
	SelectedHashesSig *ui.Signal[[]string]
	WorktreeStatusSig *ui.Signal[gitsvc.WorktreeStatus]
	StatusTextSig     *ui.Signal[string]
	InFlightSig       *ui.Signal[int]

	NewBranchOpenSig       *ui.Signal[bool]
	NewBranchNameSig       *ui.Signal[string]
	NewBranchStartSig      *ui.Signal[string]
	NewBranchErrorSig      *ui.Signal[string]
	CheckoutConfirmOpenSig *ui.Signal[bool]
	CheckoutTargetSig      *ui.Signal[string]
	AboutOpenSig           *ui.Signal[bool]
	ShortcutsOpenSig       *ui.Signal[bool]
	UpdateDialogOpenSig    *ui.Signal[bool]
	RepoInfoOpenSig        *ui.Signal[bool]
	CleanupOpenSig         *ui.Signal[bool]
	CleanupSelectedSig     *ui.Signal[[]string]
	CleanupConfirmOpenSig  *ui.Signal[bool]

	cfg       Config
	configDir string
	prefsPath string
	version   string
	runner    *gitsvc.Runner

	mu         sync.Mutex
	repo       *gitsvc.Repo
	repoGen    uint64
	taskCtx    context.Context
	taskCancel context.CancelFunc
	closed     bool
	inFlight   int
	querySeq   uint64
	eng        *ui.Engine
	toaster    *ui.Toaster
	closeOnce  sync.Once
	startupMsg []string

	// Main-thread reactive signals for view bindings.
	branchesSig            *ui.Signal[[]gitsvc.Branch]
	recentReposSig         *ui.Signal[[]string]
	activeRefSig           *ui.Signal[string]
	authorInputSig         *ui.Signal[string]
	authorFilterAppliedSig *ui.Signal[string]
	sinceFilterAppliedSig  *ui.Signal[string]
	cleanupBusySig         *ui.Signal[bool]
	detailTabSig           *ui.Signal[string]
	diffSpecSig            *ui.Signal[diffSpec]
	diffReloadSig          *ui.Signal[int]
	hasMoreSig             *ui.Signal[bool]
	loadingMore            bool
	treeSelectedSig        *ui.Signal[string]
	remoteURLSig           *ui.Signal[string]
	settingsErrSig         *ui.Signal[string]
	settingsMsgSig         *ui.Signal[string]

	updMu         sync.Mutex
	upd           *updsvc.Service
	serviceGenSig *ui.Signal[int]
}

// NewModel loads preferences, constructs a non-nil update service (falling back
// to the unconfigured state on invalid stored updater settings), and initializes
// all exported signals. It does not push Toasts directly; MainView emits startup
// warnings once its Toaster is mounted.
func NewModel(cfg Config) (*Model, error) {
	cfgDir := cfg.ConfigDir
	if strings.TrimSpace(cfgDir) == "" {
		dir, err := prefs.ConfigDir(AppName)
		if err != nil {
			return nil, err
		}
		cfgDir = dir
	}
	if err := os.MkdirAll(cfgDir, 0o700); err != nil {
		return nil, err
	}
	prefsPath := filepath.Join(cfgDir, defaultPrefsFileName)
	p, loadErr := prefs.Load(prefsPath)

	version := cfg.Version
	if version == "" {
		version = "0.1.0-dev"
	}
	appcast := p.AppcastURL
	if cfg.AppcastURL != "" {
		appcast = cfg.AppcastURL
	}
	pubKey := p.UpdaterPublicKeyHex
	if cfg.PublicKeyHex != "" {
		pubKey = cfg.PublicKeyHex
	}

	ctx, cancel := context.WithCancel(context.Background())
	m := &Model{
		cfg:       cfg,
		configDir: cfgDir,
		prefsPath: prefsPath,
		version:   version,
		runner:    gitsvc.NewRunner(),

		ThemeModeSig:          ui.NewSignal(normalizeThemeMode(p.ThemeMode)),
		ShowRemoteBranchesSig: ui.NewSignal(p.ShowRemoteBranches),
		AutoCheckUpdatesSig:   ui.NewSignal(p.AutoCheckUpdates),
		AutoFetchOnOpenSig:    ui.NewSignal(p.AutoFetchOnOpen),
		DiffContextSig:        ui.NewSignal(float64(p.DiffContextLines)),
		DiffFontSizeSig:       ui.NewSignal(p.DiffFontSize),
		MaxCommitsChoiceSig:   ui.NewSignal(maxCommitsChoice(p.MaxCommits)),
		AppcastURLSig:         ui.NewSignal(appcast),
		PublicKeyHexSig:       ui.NewSignal(pubKey),
		SidebarRatioSig:       ui.NewSignal(p.SidebarRatio),
		DetailRatioSig:        ui.NewSignal(p.ListRatio),

		RepoPathSig:       ui.NewSignal(""),
		RepoTitleSig:      ui.NewSignal(AppName),
		RepoErrorSig:      ui.NewSignal(""),
		BranchOptionsSig:  ui.NewSignalFunc([]string{}, nil),
		SelectedBranchSig: ui.NewSignal(""),
		SinceDateSig:      ui.NewSignal(p.SinceDate),
		CommitsSig:        ui.NewSignalFunc([]gitsvc.Commit{}, nil),
		SelectedHashSig:   ui.NewSignal(""),
		SelectedHashesSig: ui.NewSignalFunc([]string(nil), slices.Equal),
		WorktreeStatusSig: ui.NewSignalFunc(gitsvc.WorktreeStatus{Clean: true}, nil),
		StatusTextSig:     ui.NewSignal("未打开仓库"),
		InFlightSig:       ui.NewSignal(0),

		NewBranchOpenSig:       ui.NewSignal(false),
		NewBranchNameSig:       ui.NewSignal(""),
		NewBranchStartSig:      ui.NewSignal("HEAD"),
		NewBranchErrorSig:      ui.NewSignal(""),
		CheckoutConfirmOpenSig: ui.NewSignal(false),
		CheckoutTargetSig:      ui.NewSignal(""),
		AboutOpenSig:           ui.NewSignal(false),
		ShortcutsOpenSig:       ui.NewSignal(false),
		UpdateDialogOpenSig:    ui.NewSignal(false),
		RepoInfoOpenSig:        ui.NewSignal(false),
		CleanupOpenSig:         ui.NewSignal(false),
		CleanupSelectedSig:     ui.NewSignalFunc([]string{}, slices.Equal),
		CleanupConfirmOpenSig:  ui.NewSignal(false),

		taskCtx:                ctx,
		taskCancel:             cancel,
		branchesSig:            ui.NewSignalFunc([]gitsvc.Branch{}, nil),
		recentReposSig:         ui.NewSignalFunc(append([]string(nil), p.RecentRepos...), nil),
		activeRefSig:           ui.NewSignal(""),
		authorInputSig:         ui.NewSignal(p.AuthorFilter),
		authorFilterAppliedSig: ui.NewSignal(p.AuthorFilter),
		sinceFilterAppliedSig:  ui.NewSignal(p.SinceDate),
		cleanupBusySig:         ui.NewSignal(false),
		detailTabSig:           ui.NewSignal("概览"),
		diffSpecSig:            ui.NewSignal(diffSpec{Mode: diffModeCommit}),
		diffReloadSig:          ui.NewSignal(0),
		hasMoreSig:             ui.NewSignal(true),
		treeSelectedSig:        ui.NewSignal(""),
		remoteURLSig:           ui.NewSignal(""),
		settingsErrSig:         ui.NewSignal(""),
		settingsMsgSig:         ui.NewSignal(""),
		serviceGenSig:          ui.NewSignal(0),
	}

	if loadErr != nil {
		m.startupMsg = append(m.startupMsg, "偏好文件损坏已重置默认："+loadErr.Error())
	}
	svc, err := m.buildUpdater(appcast, pubKey)
	if err != nil {
		m.startupMsg = append(m.startupMsg, "更新源配置无效，已暂用未配置状态："+err.Error())
		svc, _ = m.buildUpdater("", "")
	}
	m.upd = svc
	return m, nil
}

func normalizeSinceDate(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil || t.Format("2006-01-02") != raw {
		return ""
	}
	return raw
}

// parseSinceFilter returns the canonical date when raw is empty (valid, no
// filter) or a strict YYYY-MM-DD date; valid is false for malformed input.
func parseSinceFilter(raw string) (date string, valid bool) {
	if strings.TrimSpace(raw) == "" {
		return "", true
	}
	if d := normalizeSinceDate(raw); d != "" {
		return d, true
	}
	return "", false
}

func normalizeThemeMode(mode string) string {
	switch strings.TrimSpace(mode) {
	case "light":
		return "light"
	case "dark":
		return "dark"
	default:
		return "system"
	}
}

func maxCommitsChoice(n int) string {
	switch {
	case n < 350:
		return "200"
	case n < 750:
		return "500"
	case n < 1500:
		return "1000"
	default:
		return "2000"
	}
}

func (m *Model) maxCommitsLimit() int {
	n, err := strconv.Atoi(m.MaxCommitsChoiceSig.Peek())
	if err != nil || n <= 0 {
		return 500
	}
	return n
}

func shortHash7(h string) string {
	if len(h) > 7 {
		return h[:7]
	}
	return h
}

// PrefsPath returns the full path of prefs.json.
func (m *Model) PrefsPath() string { return m.prefsPath }

func (m *Model) currentPrefs() prefs.Prefs {
	maxN, err := strconv.Atoi(m.MaxCommitsChoiceSig.Peek())
	if err != nil || maxN <= 0 {
		maxN = 500
	}
	recents := append([]string{}, m.recentReposSig.Peek()...)
	return prefs.Prefs{
		ThemeMode:           normalizeThemeMode(m.ThemeModeSig.Peek()),
		ShowRemoteBranches:  m.ShowRemoteBranchesSig.Peek(),
		AutoFetchOnOpen:     m.AutoFetchOnOpenSig.Peek(),
		AutoCheckUpdates:    m.AutoCheckUpdatesSig.Peek(),
		MaxCommits:          maxN,
		DiffContextLines:    int(math.Round(m.DiffContextSig.Peek())),
		DiffFontSize:        m.DiffFontSizeSig.Peek(),
		SidebarRatio:        m.SidebarRatioSig.Peek(),
		ListRatio:           m.DetailRatioSig.Peek(),
		AuthorFilter:        m.authorFilterAppliedSig.Peek(),
		SinceDate:           m.sinceFilterAppliedSig.Peek(),
		LastRepoPath:        m.RepoPathSig.Peek(),
		RecentRepos:         recents,
		AppcastURL:          strings.TrimSpace(m.AppcastURLSig.Peek()),
		UpdaterPublicKeyHex: strings.TrimSpace(m.PublicKeyHexSig.Peek()),
	}.Normalized()
}

// SnapshotPrefs returns a snapshot of current settings values without writing disk.
func (m *Model) SnapshotPrefs() prefs.Prefs { return m.currentPrefs() }

// SaveSettings persists the current settings signals to prefs.json atomically.
func (m *Model) SaveSettings() error {
	return prefs.Save(m.prefsPath, m.currentPrefs())
}

// SetThemeMode normalizes mode ("system"|"light"|"dark"), updates ThemeModeSig,
// invokes Hooks.ApplyThemeMode, and saves preferences (Toasting on save failure).
func (m *Model) SetThemeMode(mode string) {
	mode = normalizeThemeMode(mode)
	m.ThemeModeSig.Set(mode)
	if fn := m.cfg.Hooks.ApplyThemeMode; fn != nil {
		fn(mode)
	}
	if err := m.SaveSettings(); err != nil {
		m.Notify("保存偏好失败: "+err.Error(), ui.ToastWarning)
	}
	m.notifyStateChanged()
}

func (m *Model) buildUpdater(appcast, pubKey string) (*updsvc.Service, error) {
	return updsvc.New(updsvc.Config{
		AppcastURL:     appcast,
		PublicKeyHex:   pubKey,
		CurrentVersion: m.version,
		BundleID:       DefaultBundleID,
		CacheDir:       filepath.Join(m.configDir, "updates"),
	})
}

// UpdaterService always returns a non-nil *updsvc.Service.
func (m *Model) UpdaterService() *updsvc.Service {
	m.updMu.Lock()
	defer m.updMu.Unlock()
	if m.upd == nil {
		svc, _ := m.buildUpdater("", "")
		m.upd = svc
	}
	return m.upd
}

// ApplyUpdaterSettings rebuilds the update service from AppcastURLSig and
// PublicKeyHexSig. Invalid settings return an error without disturbing the
// existing service or overwriting persisted preferences.
func (m *Model) ApplyUpdaterSettings() error {
	appcast := strings.TrimSpace(m.AppcastURLSig.Peek())
	pub := strings.TrimSpace(m.PublicKeyHexSig.Peek())
	svc, err := m.buildUpdater(appcast, pub)
	if err != nil {
		return err
	}
	m.updMu.Lock()
	old := m.upd
	m.upd = svc
	m.updMu.Unlock()
	if old != nil {
		old.Cancel()
	}
	m.serviceGenSig.Update(func(v int) int { return v + 1 })
	if err := m.SaveSettings(); err != nil {
		m.Notify("保存偏好失败: "+err.Error(), ui.ToastWarning)
		return err
	}
	m.notifyStateChanged()
	return nil
}

// StartUpdateCheck checks for updates, or opens the Update dialog with a Toast
// explaining the unconfigured state when updates are not available.
func (m *Model) StartUpdateCheck() {
	s := m.UpdaterService()
	if !s.Available() {
		m.Notify("未配置更新源，请在设置中配置 Appcast URL 与公钥", ui.ToastWarning)
		m.UpdateDialogOpenSig.Set(true)
		return
	}
	s.StartCheck(context.Background())
}

// OpenUpdateDialog opens the Update dialog and starts a check when appropriate.
func (m *Model) OpenUpdateDialog() {
	m.UpdateDialogOpenSig.Set(true)
	s := m.UpdaterService()
	if s.Available() && s.Model() != nil && updsvc.CanCheck(s.Model().State.Peek()) {
		m.StartUpdateCheck()
	}
}

// Close idempotently cancels all background tasks, cancels the updater, and
// closes the toaster. It never removes files on disk.
func (m *Model) Close() {
	m.closeOnce.Do(func() {
		m.mu.Lock()
		m.closed = true
		cancel := m.taskCancel
		m.taskCancel = nil
		m.mu.Unlock()
		if cancel != nil {
			cancel()
		}
		m.UpdaterService().Cancel()
		if t := m.Toaster(); t != nil {
			t.Close()
		}
	})
}

// InFlight returns the current number of unfinished background tasks.
func (m *Model) InFlight() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.inFlight
}

// Toaster returns the mounted Toaster, or nil before MainView has mounted.
func (m *Model) Toaster() *ui.Toaster {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.toaster
}

// Notify pushes a Toast when a Toaster is mounted; otherwise it is a safe no-op.
func (m *Model) Notify(message string, kind ui.ToastKind) {
	if t := m.Toaster(); t != nil {
		t.Push(message, ui.ToastOptions{Kind: kind})
	}
}

// KeyboardShortcuts returns key-combination and description pairs.
func KeyboardShortcuts() [][2]string {
	return [][2]string{
		{"⌘O", "打开仓库目录…"},
		{"⌘R", "刷新分支、提交与工作区状态"},
		{"⌘⇧F", "Fetch 远程 origin"},
		{"⌘B", "从当前位置新建分支"},
		{"⌘⇧W", "关闭当前仓库回到欢迎页"},
		{"⌘,", "打开设置窗口"},
		{"⌘?", "显示键盘快捷键一览"},
	}
}

// taskStart increments inFlight on the caller (UI) thread and returns the
// current background context and repo generation.
func (m *Model) taskStart() (ctx context.Context, gen uint64, ok bool) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, 0, false
	}
	if m.taskCtx == nil || m.taskCtx.Err() != nil {
		m.taskCtx, m.taskCancel = context.WithCancel(context.Background())
	}
	m.inFlight++
	cur := m.inFlight
	ctx, gen = m.taskCtx, m.repoGen
	m.mu.Unlock()
	m.InFlightSig.Set(cur)
	return ctx, gen, true
}

// taskStartFreshRepo cancels prior tasks, bumps repoGen (invalidating late results
// from previous repos/opens) and registers a new in-flight task.
func (m *Model) taskStartFreshRepo() (ctx context.Context, gen uint64, ok bool) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, 0, false
	}
	if m.taskCancel != nil {
		m.taskCancel()
	}
	m.taskCtx, m.taskCancel = context.WithCancel(context.Background())
	m.repoGen++
	m.inFlight++
	cur := m.inFlight
	ctx, gen = m.taskCtx, m.repoGen
	m.mu.Unlock()
	m.InFlightSig.Set(cur)
	return ctx, gen, true
}

// postUI delivers fn to the main/UI queue of the mounted MainView engine, or to
// the process-level ui.Post queue when MainView is not mounted (or engine closed).
func (m *Model) postUI(fn func()) {
	m.mu.Lock()
	eng := m.eng
	m.mu.Unlock()
	if eng != nil && eng.Post(fn) {
		return
	}
	ui.Post(fn)
}

// finishTask runs on the main thread: always decrements inFlight (even for stale
// generations or closed models so InFlight converges to 0), and only applies
// business results when the generation is still current and model is open.
func (m *Model) finishTask(gen uint64, apply func()) {
	m.mu.Lock()
	if m.inFlight > 0 {
		m.inFlight--
	}
	cur := m.inFlight
	valid := !m.closed && gen == m.repoGen
	m.mu.Unlock()
	m.InFlightSig.Set(cur)
	if valid && apply != nil {
		apply()
		m.notifyStateChanged()
	}
}

func (m *Model) notifyStateChanged() {
	if fn := m.cfg.Hooks.OnStateChanged; fn != nil {
		fn()
	}
}

func (m *Model) currentRepo() *gitsvc.Repo {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.repo
}

func updateRepoTitle(repoName, head string) string {
	if head == "" {
		head = "HEAD"
	}
	return fmt.Sprintf("%s — %s (%s)", AppName, repoName, head)
}
