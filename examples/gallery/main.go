// Command gallery showcases Kite's typed components and native desktop
// integrations in one pure-Go application.
package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/amuluze/kite/app"
	"github.com/amuluze/kite/ui"
)

type galleryState struct {
	tab           *ui.Signal[string]
	flavor        *ui.Signal[string]
	volume        *ui.Signal[float64]
	accentDark    *ui.Signal[bool]
	notifications *ui.Signal[bool]
	c1, c2, c3    *ui.Signal[bool]
	parentCheck   *ui.Signal[bool]
	partial       *ui.Memo[bool]
	note          *ui.Signal[string]
	linkClicks    *ui.Signal[int]
	innerTab      *ui.Signal[string]
	dropped       *ui.Signal[string]
	accent        *ui.Signal[ui.Color]
	size          *ui.Signal[string]
	city          *ui.Signal[string]
	splitRatio    *ui.Signal[float64]
	pkgSel        *ui.Signal[string]
	nodeSel       *ui.Signal[string]
}

func newGalleryState() *galleryState {
	s := &galleryState{
		tab:           ui.NewSignal("controls"),
		flavor:        ui.NewSignal("vanilla"),
		volume:        ui.NewSignal(40.0),
		accentDark:    ui.NewSignal(false),
		notifications: ui.NewSignal(true),
		c1:            ui.NewSignal(true),
		c2:            ui.NewSignal(false),
		c3:            ui.NewSignal(false),
		parentCheck:   ui.NewSignal(false),
		note:          ui.NewSignal(""),
		linkClicks:    ui.NewSignal(0),
		innerTab:      ui.NewSignal("General"),
		dropped:       ui.NewSignal("尚未拖入文件"),
		accent:        ui.NewSignal(ui.Hex("#007AFF")),
		size:          ui.NewSignal("Medium"),
		city:          ui.NewSignal("Shanghai"),
		splitRatio:    ui.NewSignal(0.45),
		pkgSel:        ui.NewSignal("ui"),
		nodeSel:       ui.NewSignal(""),
	}
	s.partial = ui.NewMemo(func() bool {
		n := 0
		if s.c1.Get() {
			n++
		}
		if s.c2.Get() {
			n++
		}
		if s.c3.Get() {
			n++
		}
		return n > 0 && n < 3
	})
	return s
}

func galleryView(s *galleryState, builds *int) func() {
	return func() {
		if builds != nil {
			*builds++
		}
		ui.Column().Fill().Pad(20).Gap(14).Children(func() {
			ui.Row().FillWidth().Align(ui.AlignCenter).Gap(12).Children(func() {
				ui.Title("Kite Gallery")
				ui.Spacer()
				ui.Textf("链接点击: %d", s.linkClicks).Key("link-count").FontSize(13).Foreground(ui.ThemeMuted)
			})

			ui.Tabs([]string{"controls", "text", "layout", "tools", "optional"}, s.tab).Key("tabs").FillWidth()

			ui.Show(func() bool { return s.tab.Get() == "controls" }, func() {
				ui.Column().FillWidth().Gap(14).Children(func() {
					ui.Text("表单与状态控件").FontSize(16).Bold()
					ui.Row().FillWidth().Align(ui.AlignCenter).Gap(12).Children(func() {
						ui.Text("口味:").Width(64)
						ui.Select([]string{"vanilla", "chocolate", "matcha"}, s.flavor).Key("flavor").Width(180)
						ui.Textf("当前选择: %s", s.flavor).FontSize(13).Foreground(ui.ThemeMuted)
					})
					ui.Row().FillWidth().Align(ui.AlignCenter).Gap(12).Children(func() {
						ui.Text("步进音量:").Width(64)
						ui.Slider(s.volume, 0, 100).Step(5).Key("volume").Width(240)
						ui.Progress(s.volume, 0, 100).Key("progress").Width(160)
						ui.Textf("%.0f", s.volume).Key("volume-label").Width(40).FontSize(12)
					})
					ui.Row().Gap(20).Children(func() {
						ui.Switch(s.notifications, "启用通知").Key("notifications")
						ui.Switch(s.accentDark, "暗色强调").Key("accent-dark")
					})
					ui.Divider()
					ui.Row().Align(ui.AlignCenter).Gap(18).Children(func() {
						ui.ColorPicker(s.accent).Key("accent-picker").Swatches(
							ui.Hex("#007AFF"), ui.Hex("#34C759"), ui.Hex("#FF9500"), ui.Hex("#FF3B30"), ui.Hex("#AF52DE"), ui.Hex("#5AC8FA"), ui.Hex("#FFFFFF"), ui.Hex("#1D1D1F"),
						)
						ui.Column().Gap(8).Children(func() {
							ui.Text("强调色选择（拖拽色板/色相条、键盘或预设色板）").FontSize(13).Foreground(ui.ThemeMuted)
							ui.Column().Width(40).Height(24).Radius(6).Background(s.accent).Key("accent-preview")
						})
					})
					ui.Divider()
					ui.Text("混合态复选框（任意 1–2 项勾选时父项显示短横线）").FontSize(12).Foreground(ui.ThemeMuted)
					ui.Checkbox(s.parentCheck, "全部子项").Key("parent-check").Style(ui.Indeterminate(s.partial))
					ui.Row().Gap(20).Children(func() {
						ui.Checkbox(s.c1, "子项 A").Key("c1")
						ui.Checkbox(s.c2, "子项 B").Key("c2")
						ui.Checkbox(s.c3, "子项 C").Key("c3")
					})
					ui.Button("模拟外部进度变化").Key("bump").OnClick(func() {
						s.volume.Update(func(v float64) float64 {
							v += 5
							if v > 100 {
								return 0
							}
							return v
						})
					})
				})
			})

			ui.Show(func() bool { return s.tab.Get() == "text" }, func() {
				ui.Column().FillWidth().Gap(12).Children(func() {
					ui.RichText(
						ui.Span{Text: "富文本混排："},
						ui.Span{Text: "粗体强调", FontWeight: ui.WeightBold, Color: ui.ThemeAccent},
						ui.Span{Text: " · 中文与 English 混排 · "},
						ui.LinkSpan("打开文档", func() {
							s.linkClicks.Update(func(v int) int { return v + 1 })
						}),
						ui.Span{Text: "（点击链接查看计数）"},
					).Key("rich").FillWidth().Pad(4)

					ui.Text("可选中静态文本（拖选 / 双击词 / Cmd+C 复制）").FontSize(12).Foreground(ui.ThemeMuted)
					ui.Text("Drag-select this static label to copy a phrase.").Key("selectable").Selectable().FillWidth().FontSize(14)

					ui.TextArea(s.note).Key("note").FillWidth().Height(110).Placeholder("在此输入多行备注… 支持横向与纵向滚动")
					ui.Column().Key("dropzone").Width(360).Height(76).Pad(10).Radius(8).Border(1, ui.ThemeBorder).
						OnDropFiles(func(paths []string) { s.dropped.Set(strings.Join(paths, ", ")) }).Children(func() {
						ui.Text("把文件拖到这里（原生 NSDraggingDestination）").FontSize(12).Bold()
						ui.Textf("路径: %s", s.dropped).Key("drop-label").FontSize(11).Foreground(ui.ThemeMuted)
					})
				})
			})

			ui.Show(func() bool { return s.tab.Get() == "tools" }, func() {
				galleryToolsShowcase(s)
			})

			ui.Show(func() bool { return s.tab.Get() == "optional" }, func() {
				galleryOptionalShowcase()
			})

			ui.Show(func() bool { return s.tab.Get() == "layout" }, func() {
				ui.Column().FillWidth().Gap(12).Children(func() {
					ui.Text("横向滚动与上下文菜单（在卡片上右键）").FontSize(13).Foreground(ui.ThemeMuted)
					hc := ui.HorizontalScroll().Key("hcards").Width(680).Height(130).FillWidth().Children(func() {
						ui.Row().Gap(12).Children(func() {
							for i := 0; i < 6; i++ {
								idx := i
								card := ui.Column().Key("card").Width(150).Height(100).Pad(12).Radius(8).Background(ui.ThemeSurfaceAlt).Children(func() {
									ui.Textf("卡片 #%d", idx+1).FontSize(16).Bold()
									ui.Text("向右滚动查看更多").FontSize(11).Foreground(ui.ThemeMuted)
								})
								card.ContextMenu(
									ui.MenuItem{Title: "复制卡片编号", Action: ui.MenuActionCopy},
									ui.MenuItem{Title: "重置音量", OnClick: func() { s.volume.Set(20) }},
								)
							}
						})
					})
					ui.Row().Gap(8).Children(func() {
						ui.Button("平滑右移 80pt").Key("hcards-smooth-right").OnClick(func() { hc.ScrollToXSmooth(80) })
						ui.Button("平滑回到左端").Key("hcards-smooth-left").OnClick(func() { hc.ScrollToXSmooth(0) })
						ui.Text("使用 ScrollToXSmooth 平滑过渡").FontSize(12).Foreground(ui.ThemeMuted)
					})
					ui.Text("纵向 Scroll 平滑滚动演示（固定小视口溢出）：").FontSize(12).Foreground(ui.ThemeMuted)
					vs := ui.Scroll().Key("vs-smooth-demo").Width(320).Height(90).Children(func() {
						ui.Column().Gap(4).Children(func() {
							for r := 1; r <= 18; r++ {
								ui.Text(fmt.Sprintf("平滑滚动演示行 %d", r)).Height(28).FontSize(12)
							}
						})
					})
					ui.Row().Gap(8).Children(func() {
						ui.Button("平滑到底部").Key("vscroll-smooth-bottom").OnClick(func() { vs.ScrollToSmooth(10000) })
						ui.Button("平滑回顶部").Key("vscroll-smooth-top").OnClick(func() { vs.ScrollToSmooth(0) })
					})
					ui.Text("窄标签条横向溢出时可横向滚轮滚动：").FontSize(12).Foreground(ui.ThemeMuted)
					ui.Tabs([]string{"General", "Appearance", "Shortcuts", "Notifications", "Privacy", "Advanced"}, s.innerTab).
						Width(300)
					v06DrawShowcase(s)
				})
			})
		})
	}
}

type galleryPkgRow struct {
	Name string
	Rows int
	Info string
}

type galleryTreeNode struct {
	id    string
	label string
	kids  []galleryTreeNode
}

// galleryToolsShowcase demonstrates the priority-1 components: Splitter, Table,
// Tree, RadioGroup, Combobox, FormField validation/help and Tooltip.
func galleryToolsShowcase(s *galleryState) *ui.Node {
	rows := []galleryPkgRow{
		{Name: "ui", Rows: 21009, Info: "signals + layout"},
		{Name: "bundle", Rows: 3400, Info: "app / dmg packaging"},
		{Name: "update", Rows: 2900, Info: "ed25519 updater"},
		{Name: "macos", Rows: 5200, Info: "purego bridge"},
	}
	columns := []ui.TableColumn[galleryPkgRow]{
		{Title: "包", Weight: 2, Sortable: true, Value: func(r galleryPkgRow) string { return r.Name }},
		{Title: "行数", Weight: 1, Sortable: true, Value: func(r galleryPkgRow) string { return strconv.Itoa(r.Rows) }, Less: func(a, b galleryPkgRow) bool { return a.Rows < b.Rows }},
		{Title: "职责", Weight: 2, Value: func(r galleryPkgRow) string { return r.Info }},
	}
	return ui.Column().FillWidth().Gap(12).Children(func() {
		ui.Text("分栏 · 表格 · 树 · 表单与浮层（Table/Tree 支持 Typeahead 前缀跳转）").FontSize(13).Bold()
		left := ui.Table(columns, rows, func(r galleryPkgRow) string { return r.Name }, s.pkgSel).Key("tools-pkg-table").Typeahead(true).Height(220).FillWidth()
		right := ui.Tree([]galleryTreeNode{
			{id: "ui", label: "ui", kids: []galleryTreeNode{
				{id: "ui/core", label: "engine.go"},
				{id: "ui/list", label: "list.go"},
			}},
			{id: "docs", label: "website", kids: []galleryTreeNode{
				{id: "docs/guide", label: "components.md"},
			}},
		}, func(n galleryTreeNode) []galleryTreeNode { return n.kids }, func(n galleryTreeNode) string { return n.id }, func(n galleryTreeNode) string { return n.label }, s.nodeSel).
			Key("tools-ref-tree").Typeahead(true).Height(220).FillWidth()
		ui.Splitter(ui.Horizontal, left, right, s.splitRatio).Key("tools-split").Width(780).Height(220).MinPane(160, 160)
		ui.Row().FillWidth().Gap(28).Children(func() {
			ui.FormField("尺寸档位", ui.RadioGroup([]string{"Small", "Medium", "Large"}, s.size).Key("size-radio")).
				FieldHelp("方向键循环切换，Tab 离开整组")
			ui.Column().Width(290).Gap(4).Children(func() {
				ui.FormField("城市（输入过滤）", ui.Combobox([]string{"Shanghai", "Shenzhen", "Suzhou", "Hangzhou", "Beijing", "Chengdu"}, s.city).Key("city-combo").Width(260)).
					FieldHelp("点箭头或输入文字过滤，Enter 提交").
					FieldError(func() string {
						if len([]rune(strings.TrimSpace(s.city.Get()))) < 2 {
							return "城市名称至少 2 个字符。"
						}
						return ""
					})
				ui.Row().Align(ui.AlignCenter).Gap(12).Children(func() {
					ui.Button("悬停查看提示").Key("tip-btn").Tooltip("组合组件也会复用同一套主题 token 与弹层。")
					ui.Textf("split=%.2f", s.splitRatio).FontSize(12).Foreground(ui.ThemeMuted)
				})
			})
		})
		ui.Textf("表选中: %s · 树选中: %s · 档位: %s", s.pkgSel, s.nodeSel, s.size).FontSize(12).Foreground(ui.ThemeMuted)
	})
}

// v06DrawShowcase renders the v0.6 primitives: precompiled Path icons, Canvas
// gradient/shadow/ring path/bitmap custom drawing, and a node Transform.
func v06DrawShowcase(s *galleryState) *ui.Node {
	pix := make([]byte, 16*16*4)
	for i := 0; i < len(pix); i += 4 {
		pix[i], pix[i+1], pix[i+2], pix[i+3] = 56, 189, 248, 255
	}
	im, _ := ui.NewImage(16, 16, pix)
	diamond := ui.Path{}.MoveTo(10, 0).LineTo(20, 10).LineTo(10, 20).LineTo(0, 10).Close()
	ring := ui.Path{}.Circle(0, 0, 18).Circle(0, 0, 11)
	return ui.Column().Gap(8).Children(func() {
		ui.Text("v0.6 绘制原语与自定义外观").FontSize(13).Bold()
		var drawCard *ui.Node
		drawCard = ui.Column().Key("v06-draw-card").Width(620).Height(108).Pad(10).
			Draw(func(c *ui.Canvas, r ui.Rect) {
				frac := s.volume.Peek() / 100
				barW := 120.0 * frac
				if barW < 4 {
					barW = 4
				}
				c.DrawShadow(ui.Rect{X: r.X + 6, Y: r.Y + 34, W: barW, H: 50}, ui.Shadow{Color: ui.RGBA(0, 0, 0, 70), Blur: 10, OffsetX: 0, OffsetY: 4}, 10)
				c.FillGradient(ui.Rect{X: r.X + 6, Y: r.Y + 34, W: barW, H: 50}, ui.LinearGradient{
					StartX: 0, EndX: 1,
					Stops: []ui.GradientStop{{Color: ui.RGB(37, 99, 235), Position: 0}, {Color: ui.RGB(147, 51, 234), Position: 1}},
				}, 10)
				c.PushTransform(ui.Translate(r.X+72, r.Y+59))
				c.FillPath(ring, ui.ColorWhite, ui.FillEvenOdd)
				c.PopTransform()
				c.DrawImage(im, ui.Rect{X: r.X + 150, Y: r.Y + 38, W: 40, H: 40}, ui.FitContain, 8)
			}).Children(func() {
			ui.Row().Gap(16).Children(func() {
				ui.Icon(diamond, 20).Foreground(s.accent)
				ui.Icon(diamond, 20).Foreground(ui.Hex("#34C759")).Transform(ui.RotateAround(0.35, 10, 10))
				ui.ImageView(im).Width(24).Height(24).Radius(5)
				ui.Text("Draw 自定义绘制：阴影 · 渐变 · Path 圆环 · 位图 · Transform（切换 controls 改音量再回来）").FontSize(12).Foreground(ui.ThemeMuted)
			})
		})
		ui.NewEffect(func() {
			s.volume.Get()
			drawCard.Repaint()
		})
	})
}

func galleryMenus(s *galleryState, win *app.Window) []app.Menu {
	return []app.Menu{
		{Title: "Gallery", Items: []ui.MenuItem{
			{Title: "Reset State", OnClick: func() {
				s.tab.Set("controls")
				s.flavor.Set("vanilla")
				s.volume.Set(40)
			}},
			{Separator: true},
			{Title: "Close Window", Shortcut: "w", OnClick: func() {
				if win != nil {
					win.Close()
				}
			}},
		}},
		{Title: "Edit", Items: []ui.MenuItem{
			{Title: "Undo", Shortcut: "z", Action: ui.MenuActionUndo},
			{Title: "Redo", Shortcut: "Z", Modifiers: ui.ModCmd | ui.ModShift, Action: ui.MenuActionRedo},
			{Separator: true},
			{Title: "Cut", Shortcut: "x", Action: ui.MenuActionCut},
			{Title: "Copy", Shortcut: "c", Action: ui.MenuActionCopy},
			{Title: "Paste", Shortcut: "v", Action: ui.MenuActionPaste},
			{Title: "Select All", Shortcut: "a", Action: ui.MenuActionSelectAll},
		}},
		{Title: "View", Items: []ui.MenuItem{
			{Title: "Controls", Shortcut: "1", OnClick: func() { s.tab.Set("controls") }},
			{Title: "Text", Shortcut: "2", OnClick: func() { s.tab.Set("text") }},
			{Title: "Layout", Shortcut: "3", OnClick: func() { s.tab.Set("layout") }},
		}},
	}
}

func main() {
	s := newGalleryState()
	application := app.NewApp()
	win, err := application.NewWindow(app.Config{
		Title:     "Kite Gallery",
		Width:     820,
		Height:    620,
		MinWidth:  640,
		MinHeight: 480,
		Resizable: true,
	}, galleryView(s, nil))
	if err != nil {
		log.Fatal(err)
	}
	if err := application.SetMenu(galleryMenus(s, win)...); err != nil {
		log.Fatal(err)
	}
	if err := application.Run(); err != nil {
		log.Fatal(err)
	}
}
