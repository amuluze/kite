---
title: "Text 文本"
description: "单行文本与格式化文本；自动绑定信号、memo 或函数。"
---

Text 渲染单行文本，宽度与高度由系统文本度量决定（CoreText）。传入字符串、*Signal[string]、*Memo[string] 或 func() string 时会自动建立绑定。Textf 接受 fmt.Sprintf 风格的格式串，参数里的信号与 memo 会被追踪。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### 字号与层级

标题用 26 pt Bold，副标题用 12 pt 弱化色，正文使用默认 14 pt。

```go
ui.Column().Gap(8).Children(func() {
	ui.Text("Kite").FontSize(26).Bold()
	ui.Text("Pure Go · no cgo · native macOS UI").FontSize(12).Foreground(ui.DefaultTheme.Muted)
	ui.Text("Default body text uses 14 pt system font.")
})
```

### 跟随信号与派生值

Textf 读取参数中的信号；Memo 只在依赖变化时重新计算。

```go
name := ui.NewSignal("Kite")
upper := ui.NewMemo(func() string {
	return strings.ToUpper(name.Get())
})

ui.Column().Gap(10).Children(func() {
	ui.TextInput(name).FillWidth()
	ui.Textf("Hello, %s!", name)
	ui.Textf("Upper: %s", upper).Foreground(ui.DefaultTheme.Muted)
})
```

### 对齐与换行外的排版

Text 本身不自动换行；FillWidth() 后可用 TextAlign 控制行内对齐。

```go
ui.Column().Width(240).Gap(6).Children(func() {
	ui.Text("Centered").TextAlign(ui.TextCenter).FillWidth().Bold()
	ui.Text("End aligned").TextAlign(ui.TextEnd).FillWidth().Foreground(ui.DefaultTheme.Muted)
})
```

## 布局与规则

- Text 是单行文本，不会自动换行；需要多行时请拆成多个 Text（当前边界）。
- 默认字号 14 pt、字重 Regular、颜色取主题 Text token；字号与颜色变化会触发重新布局与绘制。
- Textf 的插值遵循 fmt 规则：%d、%s、%.0f、%v 都可用；信号与 memo 通过 Format 方法被读取并自动订阅。
- 若需要复杂字符串拼接，可传入函数：ui.Text(func() string { return ... })，函数内读取的信号会被追踪。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Text | `func Text[V StringValue](v V) *Node` | 创建单行文本；接受 string、func() string、*Signal[string] 或 *Memo[string]。 |
| Textf | `func Textf(format string, args ...any) *Node` | 使用 fmt.Sprintf 格式化文本，参数中的信号/memo 会被追踪。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| FontSize | `func (n *Node) FontSize(v any) *Node` | 设置字号（pt）；接受 float64、int、func() float64、*Signal[float64] 或 *Memo[float64]。 |
| Bold | `func (n *Node) Bold() *Node` | 将字重设置为 WeightBold。 |
| Foreground | `func (n *Node) Foreground(v any) *Node` | 设置文字颜色；接受 Color、func() Color、*Signal[Color] 或 *Memo[Color]。 |
| TextAlign | `func (n *Node) TextAlign(a TextAlign) *Node` | 设置文本在节点宽度内的水平对齐：TextStart、TextCenter、TextEnd。 |

`Wrap` 用于需要按宽度自动换行的段落文本，见 [Wrap 自动换行文本](/components/wrap/)。

## 相关组件

- [Button 按钮](/components/button/)
- [TextInput 输入框](/components/text-input/)
