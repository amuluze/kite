package main

import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/calendar"
	"github.com/amuluze/kite/ui/chart"
	"github.com/amuluze/kite/ui/code"
	"github.com/amuluze/kite/ui/command"
	"github.com/amuluze/kite/ui/data"
	"github.com/amuluze/kite/ui/display"
	"github.com/amuluze/kite/ui/feedback"
	"github.com/amuluze/kite/ui/inputs"
	"github.com/amuluze/kite/ui/markdown"
	"github.com/amuluze/kite/ui/media"
	"github.com/amuluze/kite/ui/navigation"
	"github.com/amuluze/kite/ui/overlay"
	"github.com/amuluze/kite/ui/terminal"
)

func galleryOptionalShowcase() *ui.Node {
	alertOpen := ui.NewSignal(false)
	commandOpen := ui.NewSignal(false)
	sheetOpen := ui.NewSignal(false)
	drawerOpen := ui.NewSignal(false)
	quantity := ui.NewSignal(2.0)
	date := ui.NewSignal("2026-01-15")
	lastRun := ui.NewSignal("尚未运行")

	ui.Scroll().
		Key("optional-scroll").
		FillWidth().
		Height(500).
		Children(func() {
			ui.Column().Gap(14).Pad(4).Children(func() {
				ui.Text("可选组件包（ui/<domain>）演示").FontSize(16).Bold()
				ui.Text("以下示例按域引入可选包，均基于公开 ui 契约与主题 token。").FontSize(12).Foreground(ui.ThemeMuted)

				ui.Text("display").FontSize(13).Bold()
				ui.Row().Align(ui.AlignCenter).Gap(8).Children(func() {
					display.Badge("Experimental")
					display.Tag("opt-in")
					display.Kbd("⌘", "K")
					display.LabeledDivider("display package")
				})

				ui.Text("feedback").FontSize(13).Bold()
				feedback.Alert(feedback.AlertOptions{
					Title:       "Feedback",
					Description: "Alert/Empty/Result/Skeleton/Spinner/ProgressRing/Indicator 可按需引入。",
				})

				ui.Text("core sheet / drawer").FontSize(13).Bold()
				ui.Row().Align(ui.AlignCenter).Gap(8).Children(func() {
					ui.Button("打开 Sheet").Key("opt-open-sheet").OnClick(func() { sheetOpen.Set(true) })
					ui.Column().Sheet(sheetOpen, ui.SheetOptions{
						Title: "可选 Sheet", Width: 320, CloseOnScrim: true,
					}, func() {
						ui.Text("Sheet 内容")
					})
					ui.Button("打开 Drawer").Key("opt-open-drawer").OnClick(func() { drawerOpen.Set(true) })
					ui.Column().Drawer(drawerOpen, ui.SheetOptions{
						Title: "可选 Drawer", Height: 220, CloseOnScrim: true,
					}, func() {
						ui.Text("Drawer 内容")
					})
				})

				ui.Text("overlay").FontSize(13).Bold()
				ui.Row().Align(ui.AlignCenter).Gap(8).Children(func() {
					ui.Button("打开 AlertDialog").Key("opt-open-alert").OnClick(func() { alertOpen.Set(true) })
					overlay.AlertDialog(alertOpen, overlay.AlertDialogOptions{
						Title:        "确认操作",
						Description:  "可选 overlay 包复用核心 Dialog 的焦点与 Escape 契约。",
						ConfirmLabel: "确认",
					})
				})

				ui.Text("inputs").FontSize(13).Bold()
				ui.Row().Align(ui.AlignCenter).Gap(8).Children(func() {
					inputs.InputNumber(quantity, inputs.InputNumberOptions{
						Min: 0, Max: 10, Step: 1, Label: "数量", Placeholder: "0-10",
					}).Key("opt-quantity")
					ui.Textf("数量: %.0f", quantity).FontSize(12).Foreground(ui.ThemeMuted)
				})

				ui.Text("navigation").FontSize(13).Bold()
				navigation.Collapsible(navigation.CollapsibleOptions{
					Title: "可选折叠区", DefaultOpen: true, Key: "opt-collapsible",
				}, func() {
					ui.Text("Collapsible 内容由 ui.Show 挂载并在关闭时释放。").FontSize(12)
				})

				ui.Text("media").FontSize(13).Bold()
				ui.Row().Align(ui.AlignCenter).Gap(12).Children(func() {
					media.Avatar(media.AvatarOptions{Name: "Kite User", Size: 36})
					media.Bubble(media.BubbleOptions{Text: "可选媒体组件示例", Variant: media.BubbleAccent})
				})

				ui.Text("data").FontSize(13).Bold()
				data.ReorderList([]data.ReorderItem{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Beta"},
					{ID: "c", Label: "Gamma"},
				}, nil, data.ReorderListOptions{Label: "Reorder example"})

				ui.Text("calendar").FontSize(13).Bold()
				calendar.CalendarString(date, calendar.CalendarOptions{
					InitialMonth: "2026-01", KeyPrefix: "opt-calendar", Label: "Calendar example",
				})
				ui.Textf("日期: %s", date).FontSize(12).Foreground(ui.ThemeMuted)

				ui.Text("chart").FontSize(13).Bold()
				chart.ChartArea(chart.ChartData{
					Labels: []string{"Mon", "Tue", "Wed"},
					Series: []chart.Series{{Name: "Load", Values: []float64{2, 5, 3}}},
				}, chart.ChartOptions{Title: "ChartArea", Width: 360, Height: 180})

				ui.Text("command").FontSize(13).Bold()
				ui.Row().Align(ui.AlignCenter).Gap(8).Children(func() {
					ui.Button("打开命令面板").Key("opt-open-command").OnClick(func() { commandOpen.Set(true) })
					command.Command(commandOpen, []command.Item{
						{Label: "打开 Gallery", OnRun: func() { lastRun.Set("打开 Gallery") }},
						{Label: "刷新示例", OnRun: func() { lastRun.Set("刷新示例") }},
					}, command.Options{Title: "可选组件命令"})
					ui.Textf("命令: %s", lastRun).FontSize(12).Foreground(ui.ThemeMuted)
				})

				ui.Text("markdown").FontSize(13).Bold()
				markdown.Markdown("## Markdown\n\n可选 **markdown** 组件支持标题、列表与 `code`。")

				ui.Text("code").FontSize(13).Bold()
				code.CodeDiff("alpha\nbeta", "alpha\ngamma", code.DiffOptions{Height: 120})

				ui.Text("terminal").FontSize(13).Bold()
				display.Badge("Experimental")
				ui.Text("只读字符网格：宿主实现 Screen，视图负责绘制、IME 与按键路由。").FontSize(11).Foreground(ui.ThemeMuted)
				terminal.New(terminal.Options{Screen: demoScreen{}}).Node().Height(132).Background(ui.ThemeBackground)
			})
		})
	return nil
}
