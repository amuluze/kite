---
title: "Checkbox 复选框"
description: "绑定布尔信号的复选框，点击方框或标签切换。"
---

Checkbox(value, label) 绑定到 *Signal[bool] 并显示 18×18 pt 方框与标签。点击整行任意位置都会切换信号；选中时方框使用 Accent 背景与 CheckMark 勾线，未选中时使用 Field 与 Border。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### 绑定布尔信号

点击切换 checked 信号，Textf 立即显示最新状态。

```go
enabled := ui.NewSignal(false)

ui.Column().Gap(8).Children(func() {
	ui.Checkbox(enabled, "Enable extra option")
	ui.Textf("Checked: %v", enabled).FontSize(12).Foreground(ui.ThemeMuted)
})
```

### 与 Show 联动

勾选状态控制下方显示哪一条说明。

```go
advanced := ui.NewSignal(false)

ui.Column().Gap(10).Children(func() {
	ui.Checkbox(advanced, "Advanced settings")
	ui.Show(advanced, func() {
		ui.Text("Advanced settings are visible.").Foreground(ui.ThemeAccent)
	}, func() {
		ui.Text("Enable the option to reveal more settings.").Foreground(ui.ThemeMuted)
	})
})
```

## 键盘与状态

- 点击方框或标签区域都会切换并获得焦点；切换结果写回绑定的信号，并触发读取该信号的所有绑定。
- 复选框参与 `Tab` / `Shift+Tab` 焦点遍历；聚焦时在方框外绘制 2 pt `Focus` 焦点环，按空格切换（重复按键不重复触发）。
- 标签支持 StringValue（字符串、信号、memo 或函数），标签文本变化时布局会重新测量。
- 若传入的信号为 nil，控件仍会在内部切换显示状态，但不会驱动外部逻辑；建议始终传入信号。
- 可通过 `.Disabled()` 或 `.Style(ui.Disabled(sig))` 禁用；禁用时点击不切换，方框与标签绘制为 Muted/Track 灰化样式，并级联到后代。
- 暂无不确定态或自定义颜色 API（当前边界）。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Checkbox | `func Checkbox[V StringValue](value *Signal[bool], label V) *Node` | 创建绑定布尔信号与标签的复选框。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Key | `func (n *Node) Key(k string) *Node` | 设置查找键；Tester.ClickKey / ClickText 可点击切换。 |
| Style / Foreground / FontSize | `func (n *Node) Style(attrs ...Attr) *Node · Foreground(v any) *Node · FontSize(v any) *Node` | 覆盖标签前景色、字号等样式；方框与选中色由主题 token 控制。 |

## 相关组件

- [Show 条件渲染](/components/show/)
- [Slider 滑块](/components/slider/)
- [TextInput 输入框](/components/text-input/)
