// Command counter is Kite's reference app: one-time view, signals, bound
// properties, pointer and keyboard input, and reactive Show.
package main

import (
	"log"

	"github.com/amuluze/kite"
	"github.com/amuluze/kite/ui"
)

func main() {
	count := ui.NewSignal(0)
	name := ui.NewSignal("Kite")
	checked := ui.NewSignal(false)
	volume := ui.NewSignal(40.0)

	view := func() {
		ui.Column().Fill().Pad(24).Gap(14).Children(func() {
			ui.Text("Kite Counter").FontSize(26).Bold()
			ui.Text("Pure Go · no cgo · native macOS UI").FontSize(12).Foreground(ui.DefaultTheme.Muted)

			ui.Row().FillWidth().Align(ui.AlignCenter).Gap(10).Children(func() {
				ui.Textf("%d", count).Key("count").FontSize(44).Bold().Width(80).TextAlign(ui.TextCenter)
				ui.PrimaryButton("Increment").Key("increment").OnClick(func() {
					count.Update(func(v int) int { return v + 1 })
				})
				ui.Button("Reset").Key("reset").OnClick(func() {
					count.Set(0)
				})
			})

			ui.Divider()

			ui.Text("Name").FontSize(12).Foreground(ui.DefaultTheme.Muted)
			ui.TextInput(name).Key("name").FillWidth().OnSubmit(func() {
				count.Update(func(v int) int { return v + 1 })
			})
			ui.Textf("Hello, %s!", name).Foreground(ui.DefaultTheme.Text)

			ui.Checkbox(checked, "Enable extra option").Key("option")
			ui.Show(checked, func() {
				ui.Text("Extra option is enabled.").Foreground(ui.DefaultTheme.Accent)
			}, func() {
				ui.Text("Extra option is disabled.").Foreground(ui.DefaultTheme.Muted)
			})

			ui.Text("Volume").FontSize(12).Foreground(ui.DefaultTheme.Muted)
			ui.Slider(volume, 0, 100).Key("volume").Width(260)
			ui.Textf("Volume: %.0f", volume).FontSize(12).Foreground(ui.DefaultTheme.Muted)

			ui.Spacer()
			ui.Text("Kite v0.1.0 · view runs once · bindings update in place").FontSize(11).Foreground(ui.DefaultTheme.Muted)
		})
	}

	if err := kite.Run(kite.Config{
		Title:     "Kite Counter",
		Width:     480,
		Height:    520,
		Resizable: true,
	}, view); err != nil {
		log.Fatal(err)
	}
}
