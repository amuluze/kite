package update

import (
	"errors"
	"fmt"
	"testing"

	"github.com/amuluze/kite/ui"
)

func newPromptTestModel(t *testing.T) *UpdaterModel {
	t.Helper()
	u, err := New(Config{
		PublicKey:      make([]byte, 32),
		AppcastURL:     "https://example.com/appcast.json",
		CurrentVersion: "1.0.0",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	m, err := NewUpdaterModel(u)
	if err != nil {
		t.Fatalf("NewUpdaterModel: %v", err)
	}
	return m
}

func promptAXEnabled(tt *ui.Tester, label string) (enabled, found bool) {
	nodes := tt.FindAX(ui.AXRoleButton, label)
	if len(nodes) == 0 {
		return false, false
	}
	return nodes[0].Enabled, true
}

func promptAssertCleanDiagnostics(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u, w, s := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(); len(u) != 0 || len(w) != 0 || len(s) != 0 {
		t.Fatalf("tester diagnostics non-empty: Untracked=%v OwnedWrites=%v StaticEffects=%v", u, w, s)
	}
	if runs := tt.ViewRuns(); runs != 1 {
		t.Fatalf("ViewRuns() = %d, want 1", runs)
	}
}

func TestUpdatePromptStatusesVersionProgressAndButtons(t *testing.T) {
	m := newPromptTestModel(t)
	opts := UpdatePromptOptions{
		CurrentVersion: func() string { return "1.0.0" },
		OnInstall:      func() error { return nil },
		OnOpenSettings: func() {},
	}
	tt := ui.NewTester(func() { UpdatePromptView(m, opts) }, 640, 480)
	defer tt.Engine().Close()

	cases := []struct {
		name        string
		state       State
		version     string
		progress    float64
		errMsg      string
		wantStatus  string
		wantVersion string
		wantPct     string
		wantError   string
		check       bool
		download    bool
		install     bool
	}{
		{
			name: "idle", state: StateIdle,
			wantStatus: "Not checked yet", wantVersion: "Current version 1.0.0", wantPct: "0%",
			check: true,
		},
		{
			name: "checking", state: StateChecking,
			wantStatus: "Checking for updates…", wantVersion: "Current version 1.0.0", wantPct: "0%",
		},
		{
			name: "available", state: StateAvailable, version: "1.1.0",
			wantStatus: "Update available · 1.1.0", wantVersion: "Current version 1.0.0 · Target version 1.1.0", wantPct: "0%",
			check: true, download: true,
		},
		{
			name: "downloading", state: StateDownloading, version: "1.1.0", progress: 0.42,
			wantStatus: "Downloading update…", wantVersion: "Current version 1.0.0 · Target version 1.1.0", wantPct: "42%",
		},
		{
			name: "verifying", state: StateVerifying, version: "1.1.0", progress: 0.9,
			wantStatus: "Verifying update…", wantVersion: "Current version 1.0.0 · Target version 1.1.0", wantPct: "90%",
		},
		{
			name: "ready", state: StateReady, version: "1.1.0", progress: 1,
			wantStatus: "Update ready to install", wantVersion: "Current version 1.0.0 · Target version 1.1.0", wantPct: "100%",
			install: true,
		},
		{
			name: "error", state: StateError, version: "1.1.0", errMsg: "boom",
			wantStatus: "Update failed", wantVersion: "Current version 1.0.0 · Target version 1.1.0", wantPct: "0%",
			wantError: "boom", check: true,
		},
	}

	for _, tc := range cases {
		m.State.Set(tc.state)
		m.Version.Set(tc.version)
		m.Progress.Set(tc.progress)
		m.ErrorMessage.Set(tc.errMsg)
		tt.Pump()

		if !tt.HasText(tc.wantStatus) {
			t.Errorf("%s: missing status %q; texts=%v", tc.name, tc.wantStatus, tt.Texts())
		}
		if tc.wantVersion != "" && !tt.HasText(tc.wantVersion) {
			t.Errorf("%s: missing version line %q; texts=%v", tc.name, tc.wantVersion, tt.Texts())
		}
		if !tt.HasText(tc.wantPct) {
			t.Errorf("%s: missing percent %q; texts=%v", tc.name, tc.wantPct, tt.Texts())
		}
		if tc.wantError != "" {
			if !tt.HasText(tc.wantError) {
				t.Errorf("%s: missing error %q; texts=%v", tc.name, tc.wantError, tt.Texts())
			}
			if tt.FindKey("update-prompt-error") == nil {
				t.Errorf("%s: missing update-prompt-error node", tc.name)
			}
		} else if tt.FindKey("update-prompt-error") != nil {
			t.Errorf("%s: error node should be hidden", tc.name)
		}

		checks := []struct {
			label string
			want  bool
		}{
			{"Check for Updates", tc.check},
			{"Download Update", tc.download},
			{"Install and Restart", tc.install},
			{"Cancel", true},
			{"Open Settings", true},
		}
		for _, c := range checks {
			enabled, found := promptAXEnabled(tt, c.label)
			if !found {
				t.Errorf("%s: button %q not found", tc.name, c.label)
				continue
			}
			if enabled != c.want {
				t.Errorf("%s: button %q enabled=%v, want %v", tc.name, c.label, enabled, c.want)
			}
		}
	}
	promptAssertCleanDiagnostics(t, tt)
}

func TestUpdatePromptVersionLineVariants(t *testing.T) {
	m := newPromptTestModel(t)
	t.Run("target only when CurrentVersion is nil", func(t *testing.T) {
		m.Version.Set("1.1.0")
		tt := ui.NewTester(func() {
			UpdatePromptView(m, UpdatePromptOptions{})
		}, 640, 480)
		defer tt.Engine().Close()
		if !tt.HasText("Target version 1.1.0") {
			t.Fatalf("texts=%v", tt.Texts())
		}
		if tt.HasTextContaining("Current version") {
			t.Fatalf("unexpected current version text: %v", tt.Texts())
		}
	})
	t.Run("hidden when both versions empty", func(t *testing.T) {
		m.Version.Set("")
		tt := ui.NewTester(func() {
			UpdatePromptView(m, UpdatePromptOptions{})
		}, 640, 480)
		defer tt.Engine().Close()
		if tt.FindKey("update-prompt-version") != nil {
			t.Fatalf("version line should be hidden when empty")
		}
	})
}

func TestUpdatePromptInstallCallbackAndErrorDisplay(t *testing.T) {
	m := newPromptTestModel(t)
	installCalls := 0
	installErr := errors.New("install failed")
	opts := UpdatePromptOptions{
		OnInstall: func() error {
			installCalls++
			return installErr
		},
	}

	tt := ui.NewTester(func() { UpdatePromptView(m, opts) }, 640, 480)
	defer tt.Engine().Close()

	m.State.Set(StateReady)
	m.Version.Set("1.1.0")
	tt.Pump()
	if !tt.ClickKey("update-prompt-install") {
		t.Fatalf("install click not handled")
	}
	tt.Pump()
	if installCalls != 1 {
		t.Fatalf("OnInstall calls = %d, want 1", installCalls)
	}
	if !tt.HasText("install failed") {
		t.Fatalf("install error not shown; texts=%v", tt.Texts())
	}
	if tt.FindKey("update-prompt-error") == nil {
		t.Fatal("missing update-prompt-error node after failed install")
	}

	// Switching to a non-error state keeps showing the install error until cleared.
	m.State.Set(StateAvailable)
	tt.Pump()
	if !tt.HasText("install failed") {
		t.Fatalf("install error should remain visible; texts=%v", tt.Texts())
	}

	// A successful install clears the pending error.
	m.State.Set(StateReady)
	tt2 := ui.NewTester(func() {
		UpdatePromptView(m, UpdatePromptOptions{OnInstall: func() error { return nil }})
	}, 640, 480)
	defer tt2.Engine().Close()
	tt2.Pump()
	if !tt2.ClickKey("update-prompt-install") {
		t.Fatal("install click not handled in second view")
	}
	tt2.Pump()
	if tt2.FindKey("update-prompt-error") != nil {
		t.Fatalf("error node should be hidden; texts=%v", tt2.Texts())
	}
	promptAssertCleanDiagnostics(t, tt)
	promptAssertCleanDiagnostics(t, tt2)
}

func TestUpdatePromptOpenSettingsAndCancel(t *testing.T) {
	m := newPromptTestModel(t)
	settingsCalls := 0
	opts := UpdatePromptOptions{
		OnOpenSettings: func() { settingsCalls++ },
	}
	tt := ui.NewTester(func() { UpdatePromptView(m, opts) }, 640, 480)
	defer tt.Engine().Close()

	if !tt.ClickKey("update-prompt-settings") {
		t.Fatal("settings click not handled")
	}
	tt.Pump()
	if settingsCalls != 1 {
		t.Fatalf("OnOpenSettings calls = %d, want 1", settingsCalls)
	}

	m.State.Set(StateDownloading)
	m.Progress.Set(0.5)
	tt.Pump()
	if !tt.HasText("50%") {
		t.Fatalf("texts=%v", tt.Texts())
	}
	if !tt.ClickKey("update-prompt-cancel") {
		t.Fatal("cancel click not handled")
	}
	tt.Pump()
	if m.State.Peek() != StateIdle || m.Progress.Peek() != 0 {
		t.Fatalf("after cancel: state=%s progress=%v", m.State.Peek(), m.Progress.Peek())
	}
	if !tt.HasText("Not checked yet") {
		t.Fatalf("texts=%v", tt.Texts())
	}
	promptAssertCleanDiagnostics(t, tt)

	// Download without an available release fails locally without touching the network.
	m.State.Set(StateAvailable)
	tt.Pump()
	if !tt.ClickKey("update-prompt-download") {
		t.Fatal("download click not handled")
	}
	tt.Pump()
	if m.State.Peek() != StateError || m.ErrorMessage.Peek() == "" {
		t.Fatalf("download without release: state=%s err=%q", m.State.Peek(), m.ErrorMessage.Peek())
	}
	if !tt.HasText("Update failed") {
		t.Fatalf("texts=%v", tt.Texts())
	}
	promptAssertCleanDiagnostics(t, tt)
}

func TestUpdatePromptUnavailableAndNilModel(t *testing.T) {
	settingsCalls := 0
	tt := ui.NewTester(func() {
		UpdatePromptView(nil, UpdatePromptOptions{OnOpenSettings: func() { settingsCalls++ }})
	}, 640, 480)
	defer tt.Engine().Close()

	if !tt.HasText("Updates are not configured.") {
		t.Fatalf("texts=%v", tt.Texts())
	}
	if tt.FindKey("update-prompt-status") == nil {
		t.Fatal("missing unavailable status node")
	}
	for _, key := range []string{"update-prompt-check", "update-prompt-download", "update-prompt-install", "update-prompt-cancel"} {
		if tt.FindKey(key) != nil {
			t.Fatalf("key %q should not exist for nil model", key)
		}
	}
	if tt.FindKey("update-prompt-settings") == nil {
		t.Fatal("missing settings button when OnOpenSettings provided")
	}
	if !tt.ClickKey("update-prompt-settings") {
		t.Fatal("settings click not handled")
	}
	tt.Pump()
	if settingsCalls != 1 {
		t.Fatalf("OnOpenSettings calls = %d, want 1", settingsCalls)
	}
	promptAssertCleanDiagnostics(t, tt)

	tt2 := ui.NewTester(func() {
		UpdatePromptView(nil, UpdatePromptOptions{UnavailableText: "Configure updater first"})
	}, 640, 480)
	defer tt2.Engine().Close()
	if !tt2.HasText("Configure updater first") {
		t.Fatalf("texts=%v", tt2.Texts())
	}
	if tt2.FindKey("update-prompt-settings") != nil {
		t.Fatal("settings button should be hidden without OnOpenSettings")
	}
}

func TestUpdatePromptVersionTextOverride(t *testing.T) {
	m := newPromptTestModel(t)
	m.State.Set(StateAvailable)
	m.Version.Set("1.2.0")
	tt := ui.NewTester(func() {
		UpdatePromptView(m, UpdatePromptOptions{
			CurrentVersion: func() string { return "1.0.0" },
			VersionText: func(cur, target string) string {
				return fmt.Sprintf("当前版本 %s · 目标版本 %s", cur, target)
			},
		})
	}, 640, 480)
	defer tt.Engine().Close()
	if !tt.HasText("当前版本 1.0.0 · 目标版本 1.2.0") {
		t.Fatalf("VersionText override missing; texts=%v", tt.Texts())
	}
	promptAssertCleanDiagnostics(t, tt)

	tt2 := ui.NewTester(func() {
		UpdatePromptView(m, UpdatePromptOptions{
			CurrentVersion: func() string { return "1.0.0" },
			VersionText:    func(cur, target string) string { return "" },
		})
	}, 640, 480)
	defer tt2.Engine().Close()
	if tt2.FindKey("update-prompt-version") != nil {
		t.Fatal("empty VersionText should hide the version line")
	}
}

func TestUpdatePromptCustomLabelsStatusAndPrefix(t *testing.T) {
	m := newPromptTestModel(t)
	m.State.Set(StateAvailable)
	m.Version.Set("2.1.0")

	labels := UpdatePromptLabels{
		Check: "检查", Download: "下载", Install: "安装", Cancel: "取消", OpenSettings: "设置",
		Idle: "空闲", Checking: "检查中", Available: "有新版本",
		Downloading: "下载中", Verifying: "校验中", Ready: "就绪", Error: "失败",
	}
	tt := ui.NewTester(func() {
		UpdatePromptView(m, UpdatePromptOptions{
			CurrentVersion: func() string { return "2.0.0" },
			Labels:         labels,
			KeyPrefix:      "rl-update",
			OnInstall:      func() error { return nil },
			OnOpenSettings: func() {},
		})
	}, 640, 480)
	defer tt.Engine().Close()

	if !tt.HasText("有新版本 · 2.1.0") {
		t.Fatalf("custom status missing; texts=%v", tt.Texts())
	}
	if !tt.HasText("Current version 2.0.0 · Target version 2.1.0") {
		t.Fatalf("version line missing; texts=%v", tt.Texts())
	}
	for _, key := range []string{"rl-update-status", "rl-update-version", "rl-update-progress", "rl-update-check", "rl-update-download", "rl-update-install", "rl-update-cancel", "rl-update-settings"} {
		if tt.FindKey(key) == nil {
			t.Errorf("missing custom key %q", key)
		}
	}
	for _, label := range []string{"检查", "下载", "安装", "取消", "设置"} {
		if _, found := promptAXEnabled(tt, label); !found {
			t.Errorf("custom button label %q not found", label)
		}
	}
	promptAssertCleanDiagnostics(t, tt)

	// StatusText override takes precedence over labels and defaults.
	tt2 := ui.NewTester(func() {
		UpdatePromptView(m, UpdatePromptOptions{
			Labels: labels,
			StatusText: func(st State, version string) string {
				return fmt.Sprintf("status=%s version=%s", st, version)
			},
		})
	}, 640, 480)
	defer tt2.Engine().Close()
	if !tt2.HasText("status=Available version=2.1.0") {
		t.Fatalf("StatusText override missing; texts=%v", tt2.Texts())
	}

	// The install button and settings button are omitted when callbacks are nil.
	tt3 := ui.NewTester(func() { UpdatePromptView(m, UpdatePromptOptions{}) }, 640, 480)
	defer tt3.Engine().Close()
	if tt3.FindKey("update-prompt-install") != nil {
		t.Fatal("install button should be hidden when OnInstall nil")
	}
	if tt3.FindKey("update-prompt-settings") != nil {
		t.Fatal("settings button should be hidden when OnOpenSettings nil")
	}
}

func TestUpdatePromptDialogOpenClose(t *testing.T) {
	m := newPromptTestModel(t)
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		host := ui.Column().Fill()
		UpdatePrompt(host, open, m, UpdatePromptOptions{})
	}, 700, 500)
	defer tt.Engine().Close()

	if tt.FindKey("ui-dialog-card") != nil || tt.FindKey("update-prompt-check") != nil {
		t.Fatal("dialog unexpectedly mounted while closed")
	}
	open.Set(true)
	tt.Pump()
	if !tt.HasText("Software Update") {
		t.Fatalf("default dialog title missing; texts=%v", tt.Texts())
	}
	if tt.FindKey("update-prompt-check") == nil || tt.FindKey("update-prompt-cancel") == nil {
		t.Fatal("prompt controls not found inside dialog")
	}
	card := tt.FindKey("ui-dialog-card")
	if card == nil || card.Bounds().W != 500 {
		t.Fatalf("default dialog width = %v, want 500", card.Bounds().W)
	}
	tt.Press("Escape")
	tt.Pump()
	if open.Peek() || tt.FindKey("ui-dialog-card") != nil || tt.FindKey("update-prompt-check") != nil {
		t.Fatalf("Escape did not close dialog: open=%v", open.Peek())
	}
	promptAssertCleanDiagnostics(t, tt)

	open2 := ui.NewSignal(false)
	tt2 := ui.NewTester(func() {
		host := ui.Column().Fill()
		UpdatePrompt(host, open2, m, UpdatePromptOptions{Title: "Custom Update", Width: 420})
	}, 700, 500)
	defer tt2.Engine().Close()
	open2.Set(true)
	tt2.Pump()
	if !tt2.HasText("Custom Update") {
		t.Fatalf("custom title missing; texts=%v", tt2.Texts())
	}
	card2 := tt2.FindKey("ui-dialog-card")
	if card2 == nil || card2.Bounds().W != 420 {
		t.Fatalf("custom dialog width = %v, want 420", card2.Bounds().W)
	}

	host := ui.Column()
	if got := UpdatePrompt(nil, open, m, UpdatePromptOptions{}); got != nil {
		t.Fatal("nil host should return nil")
	}
	if got := UpdatePrompt(host, nil, m, UpdatePromptOptions{}); got != host {
		t.Fatal("nil open signal should return host unchanged")
	}
}
