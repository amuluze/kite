---
title: "Button 按钮"
description: "可点击的原生按钮，区分普通与强调两种外观。"
---

Button 与 PrimaryButton 创建可点击按钮。标签可以是字符串、信号、memo 或函数；OnClick 在按下与释放都位于按钮内时触发。按钮默认水平内边距取 `Theme.Metrics.SpaceMD`（14 pt）、垂直内边距 7 pt，默认圆角取 `RadiusControl`（6 pt）、字号取 `FontSizeBody`（14 pt）、自然最小外高取 `max(ControlHeight, 行高+14)`（默认 ControlHeight=28 pt）；显式 `.Pad`、`.Radius`、`.FontSize` 覆盖后 `SetTheme` 不覆盖这些显式项。按钮使用系统字体，悬停与按下状态由引擎自动绘制。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### 点击计数

主按钮强调主要动作，普通按钮用于次要或重置操作。

```go
count := ui.NewSignal(0)

ui.Column().Gap(12).Children(func() {
	ui.Textf("Count: %d", count).FontSize(26).Bold()
	ui.Row().Gap(10).Children(func() {
		ui.PrimaryButton("Increment").OnClick(func() {
			count.Update(func(v int) int { return v + 1 })
		})
		ui.Button("Reset").OnClick(func() {
			count.Set(0)
		})
	})
})
```

### 两种外观

PrimaryButton 使用 Accent 背景与 OnAccent 文字；Button 使用 SurfaceAlt 与正文色。

```go
ui.Row().Gap(10).Align(ui.AlignCenter).Children(func() {
	ui.PrimaryButton("Save changes").OnClick(func() {
		// 保存
	})
	ui.Button("Cancel").OnClick(func() {
		// 取消
	})
})
```

### 动态标签

标签可以是函数，读取信号后自动更新，同时保持按钮宽度重新布局。

```go
busy := ui.NewSignal(false)

ui.PrimaryButton(func() string {
	if busy.Get() {
		return "Saving…"
	}
	return "Save"
}).OnClick(func() {
	busy.Set(true)
})
```

## 键盘与状态

- 指针在按钮内按下并释放才触发 OnClick；按下后把指针移出按钮再释放不会触发。
- 悬停、按下颜色由主题 token 自动切换（未显式设置 `Background` 时）：Primary 使用 AccentHover / AccentPressed，普通按钮使用 Hover / Pressed；显式 `.Background(...)` 不被通用 hover 色覆盖，自定义状态配色可用 `ui.StyleWhen(ui.Hovered(), ...)`。
- 按钮支持 `.Children(...)` 自定义子内容（子节点在按钮内容区内按布局容器测量与放置，仍保留标准按钮 `ControlHeight` 自然高下限）。若要完全自定义按钮外观，使用 [自定义组件指南](/docs/custom-components/) 中的 `ButtonBase()`。
- 按钮参与 Tab / Shift+Tab 焦点遍历；聚焦后按 Enter 或空格触发 OnClick；普通按钮绘制 `Focus` 焦点环，主按钮为在 Accent 背景上可见的 `OnAccent` 焦点环。
- `.Disabled()` 静态禁用，或 `.Style(ui.Disabled(sig))` 响应式禁用；禁用时忽略指针与键盘输入、不参与焦点链，普通与主按钮均以 SurfaceAlt 背景与 Muted 文字绘制，并级联到后代。
- 暂无 Loading 或图标 API（当前边界）。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Button | `func Button[V StringValue](label V) *Node` | 创建普通按钮（中性表面色）。 |
| PrimaryButton | `func PrimaryButton[V StringValue](label V) *Node` | 创建强调按钮（Accent 表面色）。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| OnClick | `func (n *Node) OnClick(fn func()) *Node` | 设置点击回调；按下与释放在按钮区域内，或聚焦时按 Enter / 空格触发。 |
| Disabled | `func (n *Node) Disabled(disabled ...bool) *Node` | 标记按钮及其后代禁用或恢复可用；也可用响应式 `ui.Disabled(v)` 属性。 |
| Key | `func (n *Node) Key(k string) *Node` | 为控件设置稳定查找键，测试与自动化可用 Tester.FindKey / ClickKey 定位。 |
| Style / Fill / Width / Height | `func (n *Node) Style(attrs ...Attr) *Node · Fill() *Node · Width(v any) *Node · Height(v any) *Node` | 覆盖按钮样式，例如 .Background(...)、.Foreground(...)、.Radius(...)、.Pad(...)。 |
| Min/Max、Margin 与 Flex | `func (n *Node) MinWidth(v any) *Node · MaxWidth(v any) *Node · Margin(v float64) *Node · Grow(weight ...float64) *Node` | 在 `Row`/`Column`/`Flow` 中约束按钮外框尺寸、设置外边距与伸缩权重；横向收缩的默认 `min-width:auto` 下限为按钮文字宽加水平内边距（可用显式 `MinWidth` 覆盖）。 |

## 相关组件

- [Text 文本](/components/text/)
- [Checkbox 复选框](/components/checkbox/)
- [Slider 滑块](/components/slider/)
