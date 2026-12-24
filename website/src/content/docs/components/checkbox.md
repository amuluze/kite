---
title: "Checkbox 复选框"
description: "绑定布尔信号的复选框，点击方框或标签切换。"
---

Checkbox(value, label) 绑定到 *Signal[bool] 并显示 18×18 pt 方框与标签。点击整行任意位置都会切换信号；选中时方框使用 Accent 背景与 CheckMark 勾线，未选中时使用 Field 与 Border，不确定态（mixed）时方框绘制 Accent 填充与居中短横线。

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

### 不确定态（父项半选）

用 `.Indeterminate()`（静态）或 `.Style(ui.Indeterminate(sig))`（响应式）表示部分子项已选。子项选中数变化时由绑定重算不确定态：

```go
allChecked := ui.NewSignal(false)
partial := ui.NewSignal(true)

ui.Column().Gap(8).Children(func() {
	ui.Checkbox(allChecked, "全部选择").Style(ui.Indeterminate(partial))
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
- 标签支持 StringValue（字符串、信号、memo 或函数），标签文本变化时布局会重新测量。需要完全自绘复选框指示内容时可用 `CheckboxBase(value)` 配合 `.Children(...)`（无子节点时画最小 18 pt 指示框，见 [自定义组件](/docs/custom-components/)）。方框默认圆角取 `Theme.Metrics.RadiusSmall`（4 pt），方框与标签间距取 `SpaceSM`（8 pt，绘制与宽度测量一致），默认字号取 `FontSizeBody`（14 pt）；显式 `.Radius` 覆盖方框圆角且不被 `SetTheme` 改写。
- 若传入的信号为 nil，控件仍会在内部切换显示状态，但不会驱动外部逻辑；建议始终传入信号。
- 可通过 `.Disabled()` 或 `.Style(ui.Disabled(sig))` 禁用；禁用时点击不切换，方框与标签绘制为 Muted/Track 灰化样式，并级联到后代。
- 不确定态通过 `.Indeterminate()`（静态）或 `.Style(ui.Indeterminate(bool / *Signal[bool] / *Memo[bool] / func() bool))`（响应式）设置，仅对 Checkbox 生效（Switch 忽略）。不确定态优先于勾选勾线绘制短横线，**不改变绑定的 checked 信号**；用户点击或按空格会先退出不确定态并把值置为 `true`（与 macOS 混合态复选框一致）。外部绑定再次写入 `Indeterminate` 会恢复对应状态。
- 暂无自定义方框颜色 API，颜色固定来自主题 token（当前边界）。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Checkbox | `func Checkbox[V StringValue](value *Signal[bool], label V) *Node` | 创建绑定布尔信号与标签的复选框。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Indeterminate | `func (n *Node) Indeterminate(v ...bool) *Node` | 静态设置/清除复选框不确定态（默认 true）；非 Checkbox 忽略。 |
| Indeterminate（Attr） | `func Indeterminate[V BoolValue](v V) Attr` | 以 `.Style(ui.Indeterminate(sig))` 方式响应式绑定不确定态；仅更新视觉与内部标志，不改写 checked 信号。 |
| Key | `func (n *Node) Key(k string) *Node` | 设置查找键；Tester.ClickKey / ClickText 可点击切换。 |
| Style / Foreground / FontSize | `func (n *Node) Style(attrs ...Attr) *Node · Foreground(v any) *Node · FontSize(v any) *Node` | 覆盖标签前景色、字号等样式；方框与选中色由主题 token 控制。 |

## 相关组件

- [Show 条件渲染](/components/show/)
- [Slider 滑块](/components/slider/)
- [TextInput 输入框](/components/text-input/)
