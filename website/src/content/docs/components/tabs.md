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
| 点击 `×` / `Backspace`、`Delete`（需开启 `Closable`） | 调用 `onClose(label, index)`（不修改选中项与 `options`）；按住重复按键不重复触发，按下移出关闭区域释放不触发。 |
| 横向滚轮 / `ScrollToX` | 横向溢出时平移标签条横向偏移（不改变选中项），到边界向外冒泡；`ScrollToX`/`ScrollXOffset` 读写横向偏移。 |
| `Home` / `End` | 选中第一个 / 最后一个标签。 |
| `Tab` / `Shift+Tab` | 标签条作为一个整体参与焦点链：Tab 离开到下一个可聚焦控件，Shift+Tab 移入；不逐标签循环 Tab。 |
| 外部 `selected.Set(...)` | 更新选中下标并重绘；若字符串不在 `options` 中，显示回退到第一个标签但**不改写**外部信号，直到下一次用户选择。 |
| `.Disabled()` / `Disabled(sig)` | 跳过 Tab 焦点并忽略鼠标与键盘；选中下划线使用 `Track` 令牌，文字使用 `Muted`。 |

## 布局、绘制与边界

- 单项宽度为 `max(64, 标签文字宽度 + 24)`，默认自然条高取 `Theme.Metrics.RowHeight`（默认 30 pt），默认字号取 `FontSizeBody`（14 pt）；可用 `.Width(...)` / `.Height(...)` 覆盖外框尺寸。
- 当前选中标签绘制 `SurfaceAlt` 浅底、2 pt `Accent` 下划线与 `Text`（或显式 `Foreground`）文字色；未选中标签用 `Muted` 文字。聚焦时在选中标签外绘制 `Focus` 焦点环，底部贯穿 `Border` 分隔线。
- 标签绘制受内容区 `OpClip` 裁剪，命中测试同样忽略裁剪在视口外的标签。**横向溢出时标签条支持横向滚动**：横向滚轮/触控板手势按 `scrollX` 平移标签（到左右边界后把剩余横向增量冒泡给外层横向 Scroll），支持 `.ScrollToX(offset)` / `.ScrollXOffset()` 程序化设置与读取偏移（只改偏移不改选中项），方向键 `Left`/`Right`/`Home`/`End` 或外部 `selected.Set` 改变选中标签时会把选中标签自动滚入可见视口。标签条自身不绘制可见滚动条（外层 `HorizontalScroll` 的滚动条与内层标签滚动相互独立）；暂不支持**图标标签**（支持动态 `SetOptions` 与 `.Closable` 关闭按钮）。
- 传入的 `options` 切片会被拷贝，修改原切片不会影响标签条；`options` 也可以是响应式源（`*Signal[[]string]`、`*Memo[[]string]` 或 `func() []string`，标签条自动随源更新），或随时调用 `SetOptions(newOptions)`（内部拷贝，重算自然宽度、横向滚动范围与选中下标；当前 `selected` 信号不在新列表中时回退显示第 0 项但不改写信号）。`options` 为空时标签条不可聚焦、点击不会聚焦，仅绘制底部基线。
- **关闭按钮（`.Closable(fn)`）**：传入非 nil 回调 `func(label string, index int)` 后每个标签右侧多出 22 pt 预留空间并绘制 `×`（主题 `Muted` 或选中时 `Text` 色），文字排布在剩余标签宽度内；传 `nil` 关闭并移除关闭按钮。点击 `×` 必须在**同一个关闭按钮矩形内按下并释放**才调用回调，点击关闭按钮不会选中该标签、不改变 `selected` 信号、不冒泡给外层 `OnClick`；焦点仍在标签条上时按 `Backspace` 或 `Delete` 也会对当前选中标签调用回调（按住产生的重复按键不触发）。回调内不会自动删改节点的 `options`，由调用方更新自己的列表并调用 `SetOptions`；禁用或空列表时不触发。
- 颜色来自当前 `Theme` 的 `Text`、`Muted`、`Accent`、`SurfaceAlt`、`Track`、`Border`、`Focus` 令牌，主题切换自动重绘。

## 无障碍

- `Tabs` 作为一个 `AXTabGroup` 焦点组参与 Tab 链（`Left`/`Right`/`Home`/`End` 切换标签并滚动露出）。在 `main` 起，无障碍快照在组项之后为每个横向可视区内的标签提供 `AXTab` 子项（带 `Label`、`Selected`、`PosInSet`/`SetSize` 与裁剪后的标签矩形）；原生 AppKit 桥把 `AXTab` 嵌套在 `AXTabGroup.accessibilityChildren` 下，`accessibilityPerformPress` 经快照索引切换到该具体标签（`AccessibilityAction(index, "press")` 同理可用）。真人开启 VoiceOver 的实机听读仍为 `未执行`。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Tabs | `func Tabs(options any, selected *Signal[string]) *Node` | 创建横向单选标签条；`options` 为 `[]string`、响应式 `*Signal[[]string]`/`*Memo[[]string]`/`func() []string` 或 nil（其它类型声明时 panic），切片被拷贝，`selected` 为选中标签的字符串信号。 |
| SetOptions | `func (n *Node) SetOptions(options []string) *Node` | 动态替换标签列表（拷贝入参；Select 亦通用），同步选中下标、自然宽度与横向滚动范围。 |
| Closable | `func (n *Node) Closable(onClose func(label string, index int)) *Node` | 显示/隐藏标签关闭按钮（传非 nil 开启，传 nil 关闭并清除回调）；仅对 Tabs 生效。 |
| ScrollToX / ScrollXOffset | `func (n *Node) ScrollToX(offset float64) *Node · ScrollXOffset() float64` | 设置/读取横向标签偏移（布局时夹取到 `[0, 总标签宽-视口宽]`，不修改选中项）。 |
| ScrollToXSmooth | `func (n *Node) ScrollToXSmooth(offset float64) *Node` | 平滑动画设置横向标签偏移（220ms easeOutCubic、Reduce Motion 立即到位；在 `v1.4.0` 之后的 `main` 已纳入 G8 稳定基线）。 |

## 相关组件

- [Show 条件渲染](/components/show/)
- [Button 按钮](/components/button/)
- [Scroll 滚动容器](/components/scroll/)
