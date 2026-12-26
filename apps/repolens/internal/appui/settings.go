package appui

import (
	"context"
	"fmt"
	"strings"

	"github.com/amuluze/kite/apps/repolens/internal/updsvc"
	"github.com/amuluze/kite/ui"
)

// Updater bindings below are pure reactive read closures (never writing mirror
// signals inside Effects), so they produce zero OwnedWrites diagnostics.

func (m *Model) updStatusText() string {
	m.serviceGenSig.Get()
	s := m.UpdaterService()
	if !s.Available() {
		return s.UnavailableReason()
	}
	ms := s.Model()
	if ms == nil {
		return s.UnavailableReason()
	}
	st := updsvc.StatusText(ms.State.Get(), ms.Version.Get())
	if ver := strings.TrimSpace(ms.Version.Get()); ver != "" {
		return st + " · 版本 " + ver
	}
	return st
}

func (m *Model) updProgress() float64 {
	m.serviceGenSig.Get()
	s := m.UpdaterService()
	if !s.Available() || s.Model() == nil {
		return 0
	}
	return s.Model().Progress.Get()
}

func (m *Model) updErrorText() string {
	m.serviceGenSig.Get()
	s := m.UpdaterService()
	if s.Model() == nil {
		return ""
	}
	return s.Model().ErrorMessage.Get()
}

func (m *Model) updUnavailableText() string {
	m.serviceGenSig.Get()
	s := m.UpdaterService()
	if s.Available() {
		return ""
	}
	return s.UnavailableReason() + "（请在设置窗口配置 Appcast URL 与公钥）"
}

func (m *Model) canCheckUpdate() bool {
	m.serviceGenSig.Get()
	s := m.UpdaterService()
	if !s.Available() || s.Model() == nil {
		return false
	}
	return updsvc.CanCheck(s.Model().State.Get())
}

func (m *Model) canDownloadUpdate() bool {
	m.serviceGenSig.Get()
	s := m.UpdaterService()
	if !s.Available() || s.Model() == nil {
		return false
	}
	return updsvc.CanDownload(s.Model().State.Get())
}

func (m *Model) canInstallUpdate() bool {
	m.serviceGenSig.Get()
	s := m.UpdaterService()
	if !s.Available() || s.Model() == nil {
		return false
	}
	return updsvc.CanInstall(s.Model().State.Get())
}

func (m *Model) startDownloadUpdate() {
	m.UpdaterService().StartDownload(context.Background())
}

func (m *Model) installUpdate() {
	if err := m.UpdaterService().InstallAndRelaunch(); err != nil {
		m.Notify("安装更新失败: "+err.Error(), ui.ToastError)
	}
}

// buildUpdaterButtons renders check/download/install/cancel controls with keys
// prefixed by keyPrefix (e.g. "rl-update" or "rl-set-update"). Show branches
// switch static enabled/disabled buttons without Effect signal writes.
func (m *Model) buildUpdaterButtons(keyPrefix string) *ui.Node {
	row := ui.Row().FillWidth().Gap(8).Align(ui.AlignCenter)
	row.Children(func() {
		ui.Show(m.canCheckUpdate, func() {
			ui.Button("检查更新").Key(keyPrefix + "-check").OnClick(m.StartUpdateCheck)
		}, func() {
			ui.Button("检查更新").Key(keyPrefix + "-check").Disabled(true)
		})
		ui.Show(m.canDownloadUpdate, func() {
			ui.Button("下载更新").Key(keyPrefix + "-download").OnClick(m.startDownloadUpdate)
		}, func() {
			ui.Button("下载更新").Key(keyPrefix + "-download").Disabled(true)
		})
		ui.Show(m.canInstallUpdate, func() {
			ui.Button("重启并安装").Key(keyPrefix + "-install").OnClick(m.installUpdate)
		}, func() {
			ui.Button("重启并安装").Key(keyPrefix + "-install").Disabled(true)
		})
		ui.Button("取消").Key(keyPrefix + "-cancel").OnClick(func() {
			m.UpdaterService().Cancel()
		})
	})
	return row
}

func settingsCard(title string, body func()) *ui.Node {
	card := ui.Column().FillWidth().Gap(8).Pad(14).Radius(8).Border(1, ui.ThemeBorder).Background(ui.ThemeSurface)
	card.Children(func() {
		ui.Text(title).Bold()
		body()
	})
	return card
}

// SettingsView returns the standalone settings window view function.
func (m *Model) SettingsView() func() {
	return func() {
		scroll := ui.Scroll().Fill().Key("rl-settings-scroll")
		scroll.Children(func() {
			root := ui.Column().FillWidth().Pad(20).Gap(12).Key("rl-settings-view")
			root.Children(func() {
				ui.Title("RepoLens 设置")
				ui.Text("外观与仓库行为在保存后应用到主窗口；更新配置保存时会校验并重建更新服务。").Foreground(ui.ThemeMuted)

				settingsCard("外观", func() {
					ui.FormField("主题模式",
						ui.RadioGroup([]string{"system", "light", "dark"}, m.ThemeModeSig).RadioDirection(ui.Horizontal).Key("rl-set-theme"),
					).FieldHelp("system 跟随系统 / light 浅色 / dark 深色")

					ui.FormField("Diff 字号",
						ui.Row().Gap(12).Align(ui.AlignCenter).Children(func() {
							ui.Slider(m.DiffFontSizeSig, 10, 20).Step(1).Width(220)
							ui.Text(func() string { return fmt.Sprintf("%.0f pt", m.DiffFontSizeSig.Get()) })
						}),
					)
				})

				settingsCard("分支、提交与 Diff", func() {
					ui.Switch(m.ShowRemoteBranchesSig, "显示远程分支")
					ui.Switch(m.AutoFetchOnOpenSig, "打开仓库时自动 Fetch（联网）")
					ui.Switch(m.AutoCheckUpdatesSig, "启动应用时检查更新")
					ui.FormField("单次加载提交数上限",
						ui.Select([]string{"200", "500", "1000", "2000"}, m.MaxCommitsChoiceSig).Width(160).Key("rl-set-max-commits"),
					)
					ui.FormField("Diff 上下文行数",
						ui.Row().Gap(12).Align(ui.AlignCenter).Children(func() {
							ui.Slider(m.DiffContextSig, 0, 20).Step(1).Width(220)
							ui.Text(func() string { return fmt.Sprintf("%d 行", int(m.DiffContextSig.Get()+0.5)) })
						}),
					)
				})

				settingsCard("自动更新配置", func() {
					ui.FormField("Appcast URL (HTTPS)",
						ui.TextInput(m.AppcastURLSig).Key("rl-set-appcast-url").Placeholder("https://example.com/appcast.xml"),
					)
					ui.FormField("Ed25519 公钥 (hex, 64 字符)",
						ui.TextInput(m.PublicKeyHexSig).Key("rl-set-pubkey").Placeholder("64 位十六进制 Ed25519 公钥"),
					)
					ui.Text(m.updStatusText).Key("rl-set-update-status")
					ui.Row().Gap(8).Align(ui.AlignCenter).FillWidth().Children(func() {
						ui.Progress(m.updProgress, 0, 1).FillWidth().Height(8)
						ui.Text(func() string { return fmt.Sprintf("%d%%", updsvc.ProgressPercent(m.updProgress())) }).Width(44)
					})
					ui.Show(func() bool { return m.updErrorText() != "" }, func() {
						ui.Text(m.updErrorText).Foreground(ui.ThemeError)
					})
					m.buildUpdaterButtons("rl-set-update")
				})

				ui.Row().Gap(12).Align(ui.AlignCenter).FillWidth().Children(func() {
					ui.PrimaryButton("保存设置").Key("rl-set-save").OnClick(func() {
						m.saveSettingsFromUI()
					})
					ui.Text("保存并应用主题与更新配置").Foreground(ui.ThemeMuted)
				})
				ui.Show(func() bool { return m.settingsErrSig.Get() != "" }, func() {
					ui.Text(m.settingsErrSig.Get()).Foreground(ui.ThemeError).Key("rl-set-error")
				})
				ui.Show(func() bool { return m.settingsMsgSig.Get() != "" }, func() {
					ui.Text(m.settingsMsgSig.Get()).Foreground(ui.ThemeAccent)
				})
			})
		})
	}
}

func (m *Model) saveSettingsFromUI() {
	// Validate and rebuild the update service first so invalid updater config
	// never overwrites previously valid persisted preferences.
	if err := m.ApplyUpdaterSettings(); err != nil {
		m.settingsErrSig.Set(err.Error())
		m.settingsMsgSig.Set("")
		m.Notify("更新配置无效: "+err.Error(), ui.ToastError)
		return
	}
	m.settingsErrSig.Set("")
	m.SetThemeMode(m.ThemeModeSig.Peek())
	if err := m.SaveSettings(); err != nil {
		m.settingsMsgSig.Set("")
		m.settingsErrSig.Set(err.Error())
		m.Notify("保存设置失败: "+err.Error(), ui.ToastError)
		return
	}
	m.settingsMsgSig.Set("设置已保存")
	m.Notify("设置已保存", ui.ToastSuccess)
}
