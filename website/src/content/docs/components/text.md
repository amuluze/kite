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
- 链式调用 `.Selectable()`（或 `.Selectable(true)`）开启**只读选择**：鼠标单击定位锚点、按住拖动选区、双击选词、三击全选该 Text，支持 Shift+点击从锚点扩展；选中后文本片段获得键盘焦点，按 `Cmd/Ctrl+A` 全选、`Cmd/Ctrl+C` 复制到剪贴板，`Left`/`Right`/`Home`/`End`（配合 Shift）调整选区，`Escape` 清除选区并失焦。高亮绘制为主题 `Accent` 25% 透明色且位于文字下方；只改选区不改写文本或触发信号，Cut/普通键入忽略。
- 可选中 Text **不加入 Tab 焦点链**（与 macOS 只读标签一致，仍可用鼠标点击聚焦后进行键盘复制）；`Selectable(false)` 清除选区、释放焦点并恢复普通点击穿透（例如外层卡片带 `OnClick` 时，未开启 Selectable 的 Text 点击仍会触发父容器回调）。开启 Selectable 的 Text 悬停时光标为 I 型。
- 需要单行省略号时使用 `.MaxLines(1)`（对 Text 传任意大于 0 的数值都按 1 行处理），并用 `Width` 或 `FillWidth` 限定宽度：超宽文本以 `…` 结尾并在内容区内 `OpClip` 裁剪，节点高度保持一行，底层文本本身不改写。传 `.MaxLines(1, false)` 只硬裁剪不加省略号，`.MaxLines(0)` 清除限制。内容宽度足够时不添加省略号；默认省略号为 `…`，可用 `.Ellipsis(symbol)` 自定义（例如 `.Ellipsis("...")`，传空字符串恢复 `…`）。需要改行数、开关或省略符时重新调用对应链式方法。
- 默认字号 14 pt、字重 Regular、颜色取主题 Text token；字号与颜色变化会触发重新布局与绘制。
- `.Monospace()`（或 `.Monospace(true)`）使该节点文本按系统等宽字体度量与绘制（CoreText `monospacedSystemFontOfSize:weight:`，场景发射 `OpTextMono`）；ASCII 字符等宽、布局与绘制同源，覆盖 Text/Wrap/RichText/TextInput/TextArea/Select/Tabs 等节点文本；与 `FontSize`/`Bold` 一样不向下继承，`.Monospace(false)` 恢复比例字体；Tester 使用确定性等宽启发式（ASCII 每字 `0.6×字号`，东亚宽字符 `1×字号`）。`.Monospace()` 与可选度量扩展接口 `MonospaceMeasurer`（不要求修改既有 `TextMeasurer` 实现）均已纳入 G8 稳定 API 基线（随 `v1.4.0` 正式生效）。
- Textf 的插值遵循 fmt 规则：%d、%s、%.0f、%v 都可用；信号与 memo 通过 Format 方法被读取并自动订阅。若所有参数都不实现 `fmt.Formatter`（纯常量/普通值），`Textf` 直接格式化一次并写入文本，不创建静态 Effect（省掉永不重跑的计算与订阅开销，Tester 的 `StaticEffects()` 也不会报它）。
- 若需要复杂字符串拼接，可传入函数：ui.Text(func() string { return ... })，函数内读取的信号会被追踪。

## 页面标题 Title

`Title(v)` 是语义化的页面标题 `Text`：默认字号取 `Metrics.FontSizeTitle`（26 pt）、字重 `WeightBold`、颜色随主题 `Text`，输入接受与 `Text` 相同的 `StringValue`（字符串、函数、Signal 或 Memo）。未显式调用 `.FontSize` 时，`SetTheme` 修改 `Metrics.FontSizeTitle` 会同步更新标题字号；显式 `.FontSize(...)` 覆盖优先。`Title` 已从实验区转正纳入稳定 API（随 `v1.2.0` 正式生效，见[稳定性承诺与迁移](/docs/stability/)）。

```go
title := ui.NewSignal("Workspace settings")
ui.Column().Gap(12).Children(func() {
	ui.Title(title)
})
```

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Text | `func Text[V StringValue](v V) *Node` | 创建单行文本；接受 string、func() string、*Signal[string] 或 *Memo[string]。 |
| Textf | `func Textf(format string, args ...any) *Node` | 使用 fmt.Sprintf 格式化文本，参数中的信号/memo 会被追踪。 |
| Title | `func Title[V StringValue](v V) *Node` | 创建页面标题文本（默认 FontSizeTitle 26 pt、Bold）。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Ellipsis | `func (n *Node) Ellipsis(symbol string) *Node` | 自定义 `MaxLines` 截断省略符（默认 `…`，传 `""` 恢复默认），Text、Wrap、RichText 通用。 |
| Selectable | `func (n *Node) Selectable(on ...bool) *Node` | 开启/关闭只读鼠标选择与 Cmd/Ctrl+C 复制（默认开启，传 false 关闭并清除选区）；作用于 Text、Wrap 与 RichText（RichText 规则见组件页）。 |
| FontSize | `func (n *Node) FontSize(v any) *Node` | 设置字号（pt）；接受 float64、int、func() float64、*Signal[float64] 或 *Memo[float64]。 |
| Bold | `func (n *Node) Bold() *Node` | 将字重设置为 WeightBold。 |
| Monospace | `func (n *Node) Monospace(on ...bool) *Node` | 开关系统等宽字体（默认开启，传 false 恢复比例字体）；仅作用于该节点自身文本（已纳入 G8 稳定基线）。 |
| Foreground | `func (n *Node) Foreground(v any) *Node` | 设置文字颜色；接受 Color、func() Color、*Signal[Color] 或 *Memo[Color]。 |
| TextAlign | `func (n *Node) TextAlign(a TextAlign) *Node` | 设置文本在节点宽度内的水平对齐：TextStart、TextCenter、TextEnd。 |
| LetterSpacing | `func (n *Node) LetterSpacing(pt float64) *Node` | 设置字符间距（pt，0 恢复默认；绘制时设置字距且计入对齐测宽，不增加 `CTLine` 缓存条目）。 |
| MaxLines | `func (n *Node) MaxLines(lines int, ellipsis ...bool) *Node` | 限制行数并在省略号模式下超宽加 `…`；Text 仅支持 1 行。`lines <= 0` 清除限制，第二个参数传 false 改为无省略号硬裁剪。 |

`Wrap` 用于需要按宽度自动换行的段落文本，见 [Wrap 自动换行文本](/components/wrap/)。

## 相关组件

- [Button 按钮](/components/button/)
- [TextInput 输入框](/components/text-input/)
