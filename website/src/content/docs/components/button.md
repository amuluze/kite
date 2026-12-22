---
title: "Button 按钮"
description: "可点击的原生按钮，区分普通与强调两种外观。"
---

Button 与 PrimaryButton 创建可点击按钮。标签可以是字符串、信号、memo 或函数；OnClick 在按下与释放都位于按钮内时触发。按钮使用默认内边距 14×7 pt、7 pt 圆角与系统字体，悬停与按下状态由引擎自动绘制。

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
- 悬停、按下颜色由主题 token 自动切换：Primary 使用 AccentHover / AccentPressed，普通按钮使用 Hover / Pressed。
- 当前 Tab 焦点链只包含文本输入框；按钮通过指针点击触发，暂无 Disabled、Loading 或图标 API（当前边界）。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Button | `func Button[V StringValue](label V) *Node` | 创建普通按钮（中性表面色）。 |
| PrimaryButton | `func PrimaryButton[V StringValue](label V) *Node` | 创建强调按钮（Accent 表面色）。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| OnClick | `func (n *Node) OnClick(fn func()) *Node` | 设置点击回调；按下与释放在按钮区域内时调用一次。 |
| Key | `func (n *Node) Key(k string) *Node` | 为控件设置稳定查找键，测试与自动化可用 Tester.FindKey / ClickKey 定位。 |
| Style / Fill / Width / Height | `func (n *Node) Style(attrs ...Attr) *Node · Fill() *Node · Width(v any) *Node · Height(v any) *Node` | 覆盖按钮样式，例如 .Background(...)、.Foreground(...)、.Radius(...)、.Pad(...)。 |

## 相关组件

- [Text 文本](/components/text/)
- [Checkbox 复选框](/components/checkbox/)
- [Slider 滑块](/components/slider/)
