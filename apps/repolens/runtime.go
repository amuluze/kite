package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/amuluze/kite"
	"github.com/amuluze/kite/apps/repolens/internal/appui"
	"github.com/amuluze/kite/apps/repolens/internal/prefs"
)

type runtimeOptions struct {
	ConfigDir        string
	Version          string
	AppcastURL       string
	PublicKeyHex     string
	InitialRepo      string
	EnableStatusItem bool
}

// appRuntime owns the native shell around appui.Model: main/settings windows,
// menu bar, optional status item and persisted window frame. All methods that
// touch kite windows or menus must run on the main thread.
type appRuntime struct {
	a     *kite.App
	model *appui.Model
	opts  runtimeOptions

	mainWin     *kite.Window
	settingsWin *kite.Window
	statusItem  *kite.StatusItem
	framePath   string

	recentSig       string
	menuInstalled   bool
	lastStatusTitle string
	closeOnce       sync.Once
	closed          bool
}

func themeModeFromString(mode string) kite.ThemeMode {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "light":
		return kite.ThemeLight
	case "dark":
		return kite.ThemeDark
	default:
		return kite.ThemeSystem
	}
}

func themeModeString(mode kite.ThemeMode) string {
	switch mode {
	case kite.ThemeLight:
		return "light"
	case kite.ThemeDark:
		return "dark"
	default:
		return "system"
	}
}

func newAppRuntime(a *kite.App, opts runtimeOptions) (*appRuntime, error) {
	if a == nil {
		return nil, fmt.Errorf("repolens: nil kite app")
	}
	cfgDir := opts.ConfigDir
	if cfgDir == "" {
		dir, err := prefs.ConfigDir(appui.AppName)
		if err != nil {
			return nil, fmt.Errorf("repolens: resolve config dir: %w", err)
		}
		cfgDir = dir
	} else if err := os.MkdirAll(cfgDir, 0o700); err != nil {
		return nil, fmt.Errorf("repolens: create config dir: %w", err)
	}
	if opts.Version == "" {
		opts.Version = buildVersion
	}
	opts.ConfigDir = cfgDir

	r := &appRuntime{
		a:         a,
		opts:      opts,
		framePath: filepath.Join(cfgDir, "window-frame.json"),
	}

	m, err := appui.NewModel(appui.Config{
		ConfigDir:    cfgDir,
		Version:      opts.Version,
		AppcastURL:   opts.AppcastURL,
		PublicKeyHex: opts.PublicKeyHex,
		Hooks: appui.Hooks{
			OpenDirectoryDialog: r.openDirectoryDialog,
			OpenExternalURL:     openExternalURL,
			ApplyThemeMode:      r.applyThemeMode,
			OpenSettingsWindow:  r.openSettingsWindow,
			OnStateChanged:      r.onStateChanged,
		},
	})
	if err != nil {
		return nil, err
	}
	r.model = m

	// Replace Kite's default menu bar with RepoLens's own menu bar.
	if err := a.SetDefaultMenu(false); err != nil {
		m.Close()
		return nil, fmt.Errorf("repolens: disable default menu: %w", err)
	}
	if err := r.installMenus(); err != nil {
		m.Close()
		return nil, err
	}

	if _, err := r.createMainWindow(); err != nil {
		m.Close()
		return nil, err
	}

	if opts.EnableStatusItem {
		si, err := a.NewStatusItem(kite.StatusItemOptions{
			Title:   appui.AppName,
			Tooltip: "RepoLens 仓库工作台",
			Menus:   r.buildStatusMenus(),
		})
		if err != nil {
			log.Printf("repolens: create status item: %v", err)
		} else {
			r.statusItem = si
		}
	}

	r.syncState()
	return r, nil
}

// newMainWindowConfig builds kite.Config for the primary RepoLens window.
func (r *appRuntime) newMainWindowConfig() kite.Config {
	keepAlive := false
	return kite.Config{
		Title:                          r.currentWindowTitle(),
		Width:                          appui.DefaultWindowWidth,
		Height:                         appui.DefaultWindowHeight,
		MinWidth:                       appui.DefaultMinWidth,
		MinHeight:                      appui.DefaultMinHeight,
		Resizable:                      true,
		ThemeMode:                      themeModeFromString(r.model.ThemeModeSig.Peek()),
		TerminateAfterLastWindowClosed: &keepAlive,
		OnReopen: func() {
			if r.closed {
				return
			}
			if r.mainWin != nil {
				r.mainWin.Show()
				r.mainWin.Focus()
				return
			}
			if _, err := r.createMainWindow(); err != nil {
				log.Printf("repolens: recreate main window: %v", err)
			}
		},
	}
}

// createMainWindow creates a new main window bound to the existing model. It
// must only be called when r.mainWin is nil (or being replaced after close).
func (r *appRuntime) createMainWindow() (*kite.Window, error) {
	if r.mainWin != nil {
		return r.mainWin, nil
	}
	cfg := r.newMainWindowConfig()

	var win *kite.Window
	cfg.OnShouldClose = func() bool {
		if win != nil {
			if err := win.SaveWindowFrame(r.framePath); err != nil {
				log.Printf("repolens: save window frame: %v", err)
			}
		}
		if err := r.model.SaveSettings(); err != nil {
			log.Printf("repolens: save settings on close: %v", err)
		}
		return true
	}
	cfg.OnClosed = func() {
		if r.mainWin == win {
			r.mainWin = nil
		}
		if !r.closed {
			_ = r.model.SaveSettings()
		}
	}

	w, err := r.a.NewWindow(cfg, r.model.MainView())
	if err != nil {
		return nil, err
	}
	win = w
	r.mainWin = w

	if err := w.RestoreWindowFrame(r.framePath); err != nil && !os.IsNotExist(err) {
		log.Printf("repolens: restore window frame: %v", err)
	}
	if r.opts.InitialRepo != "" {
		repoPath := r.opts.InitialRepo
		r.opts.InitialRepo = ""
		if eng := w.Engine(); eng != nil {
			eng.Post(func() { r.model.OpenRepoAsync(repoPath) })
		}
	}
	return w, nil
}

// ensureMainWindow returns a visible, focused main window, creating one if the
// user closed the previous window while RepoLens stayed alive in the menu bar.
func (r *appRuntime) ensureMainWindow() *kite.Window {
	if r.closed {
		return nil
	}
	if r.mainWin == nil {
		w, err := r.createMainWindow()
		if err != nil {
			log.Printf("repolens: create main window: %v", err)
			return nil
		}
		r.applyThemeMode(r.model.ThemeModeSig.Peek())
		r.syncState()
		return w
	}
	r.mainWin.Show()
	r.mainWin.Focus()
	return r.mainWin
}

func (r *appRuntime) focusMain() {
	if w := r.ensureMainWindow(); w != nil {
		w.Show()
		w.Focus()
	}
}

func (r *appRuntime) currentWindowTitle() string {
	title := r.model.RepoTitleSig.Peek()
	if strings.TrimSpace(title) == "" {
		return appui.AppName
	}
	return title
}

func (r *appRuntime) openDirectoryDialog() (string, bool) {
	w := r.ensureMainWindow()
	if w == nil {
		return "", false
	}
	paths, err := w.OpenFile(kite.FileDialogOptions{
		Title:            "打开 Git 仓库",
		Message:          "选择本地 Git 仓库目录",
		Prompt:           "打开",
		AllowDirectories: true,
		AllowMultiple:    false,
	})
	if err != nil {
		log.Printf("repolens: open directory dialog: %v", err)
		return "", false
	}
	if len(paths) == 0 {
		return "", false
	}
	return paths[0], true
}

func (r *appRuntime) applyThemeMode(mode string) {
	tm := themeModeFromString(mode)
	if r.mainWin != nil {
		r.mainWin.SetThemeMode(tm)
	}
	if r.settingsWin != nil {
		r.settingsWin.SetThemeMode(tm)
	}
	r.syncState()
}

func (r *appRuntime) openSettingsWindow() {
	if r.closed {
		return
	}
	if r.settingsWin != nil {
		r.settingsWin.Show()
		r.settingsWin.Focus()
		return
	}
	keepAlive := false
	var sw *kite.Window
	cfg := kite.Config{
		Title:                          "设置 — RepoLens",
		Width:                          620,
		Height:                         680,
		MinWidth:                       520,
		MinHeight:                      520,
		Resizable:                      true,
		ThemeMode:                      themeModeFromString(r.model.ThemeModeSig.Peek()),
		TerminateAfterLastWindowClosed: &keepAlive,
		OnClosed: func() {
			if r.settingsWin == sw {
				r.settingsWin = nil
			}
			if !r.closed {
				_ = r.model.SaveSettings()
			}
		},
	}
	w, err := r.a.NewWindow(cfg, r.model.SettingsView())
	if err != nil {
		log.Printf("repolens: create settings window: %v", err)
		return
	}
	sw = w
	r.settingsWin = sw
	sw.Show()
	sw.Focus()
}

func (r *appRuntime) onStateChanged() {
	if r.closed {
		return
	}
	r.syncState()
}

func (r *appRuntime) statusShortTitle() string {
	repo := r.model.RepoPathSig.Peek()
	if repo == "" {
		return appui.AppName
	}
	base := filepath.Base(filepath.Clean(repo))
	if utf8.RuneCountInString(base) > 24 {
		runes := []rune(base)
		base = string(runes[:23]) + "…"
	}
	return base
}

// closeAll persists state and releases background tasks and native status item.
// It is idempotent and safe to call after a.Run() returns or before a.Quit().
func (r *appRuntime) closeAll() {
	r.closeOnce.Do(func() {
		r.closed = true
		if r.mainWin != nil {
			_ = r.mainWin.SaveWindowFrame(r.framePath)
		}
		if r.model != nil {
			_ = r.model.SaveSettings()
			r.model.Close()
		}
		if r.statusItem != nil {
			r.statusItem.Close()
			r.statusItem = nil
		}
	})
}

// openExternalURL opens http(s) URLs in the user's default browser on macOS
// using direct argv execution (never a shell). Background Wait reaps the child.
func openExternalURL(rawURL string) {
	if runtime.GOOS != "darwin" {
		return
	}
	if !strings.HasPrefix(rawURL, "https://") && !strings.HasPrefix(rawURL, "http://") {
		return
	}
	cmd := exec.Command("/usr/bin/open", rawURL)
	if err := cmd.Start(); err != nil {
		log.Printf("repolens: open external URL: %v", err)
		return
	}
	go func() { _ = cmd.Wait() }()
}
