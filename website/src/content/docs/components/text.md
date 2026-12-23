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
	ui.Text("Pure Go · no cgo · native macOS UI").FontSize(12).Foreground(ui.ThemeMuted)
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
	ui.Textf("Upper: %s", upper).Foreground(ui.ThemeMuted)
})
```

### 对齐与换行外的排版

Text 本身不自动换行；FillWidth() 后可用 TextAlign 控制行内对齐。

```go
ui.Column().Width(240).Gap(6).Children(func() {
	ui.Text("Centered").TextAlign(ui.TextCenter).FillWidth().Bold()
	ui.Text("End aligned").TextAlign(ui.TextEnd).FillWidth().Foreground(ui.ThemeMuted)
})
```

## 布局与规则

- Text 是单行文本，不会自动换行；需要多行时请使用 `Wrap` 或拆成多个 Text（当前边界）。
- 需要单行省略号时使用 `.MaxLines(1)`（对 Text 传任意大于 0 的数值都按 1 行处理），并用 `Width` 或 `FillWidth` 限定宽度：超宽文本以 `…` 结尾并在内容区内 `OpClip` 裁剪，节点高度保持一行，底层文本本身不改写。传 `.MaxLines(1, false)` 只硬裁剪不加省略号，`.MaxLines(0)` 清除限制。内容宽度足够时不添加省略号；省略号是静态配置，需改行数或开关时重新调用该方法。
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
| MaxLines | `func (n *Node) MaxLines(lines int, ellipsis ...bool) *Node` | 限制行数并在省略号模式下超宽加 `…`；Text 仅支持 1 行。`lines <= 0` 清除限制，第二个参数传 false 改为无省略号硬裁剪。 |

`Wrap` 用于需要按宽度自动换行的段落文本，见 [Wrap 自动换行文本](/components/wrap/)。

## 相关组件

- [Button 按钮](/components/button/)
- [TextInput 输入框](/components/text-input/)
