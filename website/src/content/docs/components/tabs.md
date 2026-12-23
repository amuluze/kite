---
title: "Tabs 标签页切换"
description: "绑定字符串信号的横向标签选择器，支持点击、方向键/Home/End 切换、焦点环与裁剪。"
---

`Tabs(options, selected)` 返回单选标签条。`options` 是字符串切片，复制后作为标签文字与选择键；`selected` 为 `*Signal[string]`，持有当前选中项的字符串。选中变化只更新信号与标签外观，不会重建视图或自动切换页面内容；要按选中标签显示不同面板，请在视图外层使用 `ui.Show` 判断 `selected` 的值。

[页面 API 源码（ui/tabs.go）](https://github.com/amuluze/kite/blob/main/ui/tabs.go)

## 示例

```go
tab := ui.NewSignal("general")

ui.Column().Fill().Pad(16).Gap(12).Children(func() {
	ui.Tabs([]string{"general", "advanced"}, tab).Key("tabs")

	ui.Show(func() bool { return tab.Get() == "general" }, func() {
		ui.Text("General settings")
	})
	ui.Show(func() bool { return tab.Get() == "advanced" }, func() {
		ui.Text("Advanced settings")
	})
})
```

## 选择、键盘与焦点

| 操作 / 状态 | 行为 |
| --- | --- |
| 点击标签 | 在鼠标按下时选中对应标签并写入 `selected`；同时聚焦整个标签条。 |
| `Left` / `Right` | 选中上一个 / 下一个标签（到首尾时停在边界，不循环），并把选中标签滚动到视口内。 |
| 横向滚轮 / `ScrollToX` | 横向溢出时平移标签条横向偏移（不改变选中项），到边界向外冒泡；`ScrollToX`/`ScrollXOffset` 读写横向偏移。 |
| `Home` / `End` | 选中第一个 / 最后一个标签。 |
| `Tab` / `Shift+Tab` | 标签条作为一个整体参与焦点链：Tab 离开到下一个可聚焦控件，Shift+Tab 移入；不逐标签循环 Tab。 |
| 外部 `selected.Set(...)` | 更新选中下标并重绘；若字符串不在 `options` 中，显示回退到第一个标签但**不改写**外部信号，直到下一次用户选择。 |
| `.Disabled()` / `Disabled(sig)` | 跳过 Tab 焦点并忽略鼠标与键盘；选中下划线使用 `Track` 令牌，文字使用 `Muted`。 |

## 布局、绘制与边界

- 单项宽度为 `max(64, 标签文字宽度 + 24)`，自然条高 30 pt；可用 `.Width(...)` / `.Height(...)` 覆盖外框尺寸。
- 当前选中标签绘制 `SurfaceAlt` 浅底、2 pt `Accent` 下划线与 `Text`（或显式 `Foreground`）文字色；未选中标签用 `Muted` 文字。聚焦时在选中标签外绘制 `Focus` 焦点环，底部贯穿 `Border` 分隔线。
- 标签绘制受内容区 `OpClip` 裁剪，命中测试同样忽略裁剪在视口外的标签。**横向溢出时标签条支持横向滚动**：横向滚轮/触控板手势按 `scrollX` 平移标签（到左右边界后把剩余横向增量冒泡给外层横向 Scroll），支持 `.ScrollToX(offset)` / `.ScrollXOffset()` 程序化设置与读取偏移（只改偏移不改选中项），方向键 `Left`/`Right`/`Home`/`End` 或外部 `selected.Set` 改变选中标签时会把选中标签自动滚入可见视口。标签条自身不绘制可见滚动条（外层 `HorizontalScroll` 的滚动条与内层标签滚动相互独立）；仍**不支持关闭按钮或图标标签**。
- 传入的 `options` 切片会被拷贝，构造后修改原切片不会影响标签条；标签列表本身是静态配置。`options` 为空时标签条不可聚焦、点击不会聚焦，仅绘制底部基线。
- 颜色来自当前 `Theme` 的 `Text`、`Muted`、`Accent`、`SurfaceAlt`、`Track`、`Border`、`Focus` 令牌，主题切换自动重绘。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Tabs | `func Tabs(options []string, selected *Signal[string]) *Node` | 创建横向单选标签条；`options` 被拷贝，`selected` 为选中标签的字符串信号。 |
| ScrollToX / ScrollXOffset | `func (n *Node) ScrollToX(offset float64) *Node · ScrollXOffset() float64` | 设置/读取横向标签偏移（布局时夹取到 `[0, 总标签宽-视口宽]`，不修改选中项）。 |

## 相关组件

- [Show 条件渲染](/components/show/)
- [Button 按钮](/components/button/)
- [Scroll 滚动容器](/components/scroll/)
