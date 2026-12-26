package update

import (
	"context"
	"fmt"
	"math"

	"github.com/amuluze/kite/ui"
)

// Experimental: not covered by the 1.0 frozen API contract.
//
// UpdatePromptLabels overrides built-in English button and status copy; empty
// fields use defaults.
type UpdatePromptLabels struct {
	Check, Download, Install, Cancel, OpenSettings                  string
	Idle, Checking, Available, Downloading, Verifying, Ready, Error string
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// UpdatePromptOptions configures UpdatePromptView and UpdatePrompt.
type UpdatePromptOptions struct {
	// Title is the dialog title; default "Software Update".
	Title string
	// Width is the dialog width in points; default 500.
	Width float64
	// CurrentVersion optionally provides the running version for the version line.
	CurrentVersion func() string
	// VersionText optionally overrides the version line copy; current and
	// target may be empty. Returning "" hides the version line.
	VersionText func(current, target string) string
	// StatusText optionally overrides the built-in status copy for a state and version.
	StatusText func(st State, version string) string
	// UnavailableText is shown when model is nil; default "Updates are not configured.".
	UnavailableText string
	// OnInstall is called by the install button; nil hides the install button.
	OnInstall func() error
	// OnOpenSettings is called by the open-settings button; nil hides the button.
	OnOpenSettings func()
	// Labels overrides built-in button and status copy.
	Labels UpdatePromptLabels
	// KeyPrefix prefixes every control key; default "update-prompt".
	KeyPrefix string
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// UpdatePromptView builds the dialog content bound to model: status line,
// optional version line, progress bar + percent, error wrap for StateError /
// ErrorMessage or OnInstall error, and action row Check / Download / Install
// (only if OnInstall != nil) / Cancel / Open Settings (only if OnOpenSettings
// != nil). Buttons use reactive Show branches: Check enabled for StateIdle /
// StateAvailable / StateError, Download for StateAvailable, Install for
// StateReady, Cancel always. model == nil renders the unavailable notice and no
// action buttons except Open Settings when provided.
func UpdatePromptView(model *UpdaterModel, opts UpdatePromptOptions) *ui.Node {
	prefix := opts.KeyPrefix
	if prefix == "" {
		prefix = "update-prompt"
	}
	col := ui.Column().FillWidth().Gap(10)

	if model == nil {
		unavailable := opts.UnavailableText
		if unavailable == "" {
			unavailable = "Updates are not configured."
		}
		col.Children(func() {
			ui.Wrap(unavailable).Foreground(ui.ThemeMuted).Key(prefix + "-status")
			if opts.OnOpenSettings != nil {
				promptSettingsButton(opts).Key(prefix + "-settings")
			}
		})
		return col
	}

	installErr := ui.NewSignal("")
	statusText := func() string {
		st := model.State.Get()
		version := model.Version.Get()
		if opts.StatusText != nil {
			return opts.StatusText(st, version)
		}
		text := promptStateLabel(st, opts.Labels)
		if st == StateAvailable && version != "" {
			text += " · " + version
		}
		return text
	}
	versionText := func() string {
		var cur, target string
		if opts.CurrentVersion != nil {
			cur = opts.CurrentVersion()
		}
		target = model.Version.Get()
		if opts.VersionText != nil {
			return opts.VersionText(cur, target)
		}
		switch {
		case cur != "" && target != "":
			return "Current version " + cur + " · Target version " + target
		case cur != "":
			return "Current version " + cur
		case target != "":
			return "Target version " + target
		default:
			return ""
		}
	}
	errorText := func() string {
		if model.State.Get() == StateError {
			if msg := model.ErrorMessage.Get(); msg != "" {
				return msg
			}
		}
		return installErr.Get()
	}
	percentText := func() string {
		return fmt.Sprintf("%d%%", promptProgressPercent(model.Progress.Get()))
	}
	canCheck := func() bool {
		switch model.State.Get() {
		case StateIdle, StateAvailable, StateError:
			return true
		default:
			return false
		}
	}
	canDownload := func() bool { return model.State.Get() == StateAvailable }
	canInstall := func() bool { return model.State.Get() == StateReady }

	col.Children(func() {
		ui.Text(statusText).Key(prefix + "-status")
		ui.Show(func() bool { return versionText() != "" }, func() {
			ui.Text(versionText).Foreground(ui.ThemeMuted).Key(prefix + "-version")
		})
		ui.Row().Gap(8).Align(ui.AlignCenter).FillWidth().Children(func() {
			ui.Progress(model.Progress.Get, 0, 1).Grow(1).Height(8).Key(prefix + "-progress")
			ui.Text(percentText).Width(44)
		})
		ui.Show(func() bool { return errorText() != "" }, func() {
			ui.Wrap(errorText).Foreground(ui.ThemeError).Key(prefix + "-error")
		})
		ui.Row().Gap(8).Align(ui.AlignCenter).FillWidth().Children(func() {
			checkLabel := promptLabel(opts.Labels.Check, "Check for Updates")
			ui.Show(canCheck, func() {
				ui.Button(checkLabel).Key(prefix + "-check").OnClick(func() {
					installErr.Set("")
					model.StartCheck(context.Background())
				})
			}, func() {
				ui.Button(checkLabel).Key(prefix + "-check").Disabled(true)
			})

			downloadLabel := promptLabel(opts.Labels.Download, "Download Update")
			ui.Show(canDownload, func() {
				ui.Button(downloadLabel).Key(prefix + "-download").OnClick(func() {
					installErr.Set("")
					model.StartDownload(context.Background())
				})
			}, func() {
				ui.Button(downloadLabel).Key(prefix + "-download").Disabled(true)
			})

			if opts.OnInstall != nil {
				installLabel := promptLabel(opts.Labels.Install, "Install and Restart")
				onInstall := opts.OnInstall
				ui.Show(canInstall, func() {
					ui.Button(installLabel).Key(prefix + "-install").OnClick(func() {
						if err := onInstall(); err != nil {
							installErr.Set(err.Error())
						} else {
							installErr.Set("")
						}
					})
				}, func() {
					ui.Button(installLabel).Key(prefix + "-install").Disabled(true)
				})
			}

			ui.Button(promptLabel(opts.Labels.Cancel, "Cancel")).Key(prefix + "-cancel").OnClick(func() {
				installErr.Set("")
				model.Cancel()
			})

			if opts.OnOpenSettings != nil {
				promptSettingsButton(opts).Key(prefix + "-settings")
			}
		})
	})
	return col
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// UpdatePrompt attaches host.Dialog(open, ui.DialogOptions{Title, Width},
// content) whose content is UpdatePromptView(model, opts) and returns the
// dialog node. A nil host or open returns host unchanged.
func UpdatePrompt(host *ui.Node, open *ui.Signal[bool], model *UpdaterModel, opts UpdatePromptOptions) *ui.Node {
	if host == nil || open == nil {
		return host
	}
	title := opts.Title
	if title == "" {
		title = "Software Update"
	}
	width := opts.Width
	if width <= 0 {
		width = 500
	}
	return host.Dialog(open, ui.DialogOptions{Title: title, Width: width}, func() {
		UpdatePromptView(model, opts)
	})
}

func promptSettingsButton(opts UpdatePromptOptions) *ui.Node {
	btn := ui.Button(promptLabel(opts.Labels.OpenSettings, "Open Settings"))
	if opts.OnOpenSettings != nil {
		btn.OnClick(opts.OnOpenSettings)
	}
	return btn
}

func promptLabel(override, fallback string) string {
	if override != "" {
		return override
	}
	return fallback
}

func promptStateLabel(st State, labels UpdatePromptLabels) string {
	switch st {
	case StateIdle:
		return promptLabel(labels.Idle, "Not checked yet")
	case StateChecking:
		return promptLabel(labels.Checking, "Checking for updates…")
	case StateAvailable:
		return promptLabel(labels.Available, "Update available")
	case StateDownloading:
		return promptLabel(labels.Downloading, "Downloading update…")
	case StateVerifying:
		return promptLabel(labels.Verifying, "Verifying update…")
	case StateReady:
		return promptLabel(labels.Ready, "Update ready to install")
	case StateError:
		return promptLabel(labels.Error, "Update failed")
	default:
		return string(st)
	}
}

func promptProgressPercent(p float64) int {
	if math.IsNaN(p) || p <= 0 {
		return 0
	}
	if p >= 1 {
		return 100
	}
	return int(math.Round(p * 100))
}
