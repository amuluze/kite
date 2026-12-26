---
title: "Wrap 自动换行文本"
description: "按节点内容宽度自动换行，保留显式换行；英文优先空格断行，中文按字符断行。"
---

`Wrap(v)` 显示会按内容宽度自动换行的文本。`v` 可为字符串、信号、Memo 或 `func() string`；文本随信号变化时自动重新换行与布局。英文等拉丁文本优先在空格处断行，CJK 文本与超长单词按 rune 断行；显式 `\n` 始终保留。默认字号取 `Theme.Metrics.FontSizeBody`（14 pt，显式 `.FontSize` 覆盖）；行高为 `max(ceil(ascent+descent), Theme.Metrics.LineHeight)`（`LineHeight` 默认 0 即完全按当前字号与字重的共享文本度量 `TextMeasurer` 计算），自然高度、绘制与选择命中使用同一行高。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go) · [换行实现（ui/text.go）](https://github.com/amuluze/kite/blob/main/ui/text.go)

## 示例

```go
msg := ui.NewSignal("这是一段会随窗口宽度自动换行的说明文字。\n第二段。")

ui.Column().Width(320).Gap(8).Children(func() {
	ui.Wrap(msg).Key("note")
})
```

在固定宽度或受限的父容器（例如 `Column().Width(320)`、滚动容器或 `FillWidth` 的子节点）里，`Wrap` 会按可用宽度换行；在宽度不受限的父容器中它展开为自然宽度。需要居中或右对齐每行时使用 `.TextAlign(ui.TextCenter)` / `.TextAlign(ui.TextEnd)`，`TextAlignment` 同样生效。

限制行数与省略号示例（卡片摘要最多两行）：

```go
summary := "可自动换行并限制最多显示两行的较长摘要文本"
ui.Wrap(summary).FillWidth().MaxLines(2)
```

`.MaxLines(n)` 在折行结果超过 `n` 行时只保留前 `n` 行，把最后一行裁剪成能在内容宽度内放下并追加 `…`（通过 rune 前缀二分查找测量）；自然高度也同步限制为 `n` 行，绘制内容受 `OpClip` 裁剪。实际折行不超过 `n` 行时不加省略号。传 `.MaxLines(n, false)` 表示省略多余行但不加 `…`；`.MaxLines(n <= 0)` 取消限制。

## 行为与边界

- 每次布局/绘制按字号与字重独立计算换行；未做缓存，避免跨字号/宽度误用结果。
- 只按 rune 与空格断行：暂不支持连字符、UAX #14 复杂断行或字距调整跨行。行数限制与省略符通过 `.MaxLines` 与 `.Ellipsis(symbol)` 链式配置（默认省略符 `…`，传空字符串恢复默认；自定义省略符同样经二分测宽保证最后一行不超出内容宽度，开启 `.Selectable()` 的 Wrap 仍映射并复制原始源文本）。
- 链式调用 `.Selectable()`（默认 true，可传 false）开启只读拖选：支持跨换行拖选、双击选词、三击选全文、Shift+点击/方向键扩展选区，以及聚焦后的 `Cmd/Ctrl+A` 全选与 `Cmd/Ctrl+C` 复制（只复制选中文字，不改动源文本或信号）。选区高亮为 `Accent` 25% 透明并随文本换行分段绘制，`MaxLines` 截断后拖拽定位仅在可见行命中，`Cmd/Ctrl+A` 全选并复制全部源文本（与 `RichText` 一致）。开启 Selectable 的 Wrap 悬停显示 I 型光标，但不进入 Tab 焦点链；未开启 Selectable 时点击仍会穿透到外层可点击容器。
- `Wrap` 与 `Text` 共用 `TextMeasurer`，macOS 后端由 CoreText 度量，Tester 使用确定性回退度量。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Wrap | `func Wrap[V StringValue](v V) *Node` | 自动换行文本；绑定字符串、Signal、Memo 或函数。 |
| Ellipsis | `func (n *Node) Ellipsis(symbol string) *Node` | 自定义 `MaxLines` 截断时追加的省略字符串（如 `"..."`、`"──"`）；传 `""` 恢复默认 `"…"`；Text、Wrap、RichText 通用。 |
| Selectable | `func (n *Node) Selectable(on ...bool) *Node` | 开启/关闭只读选择（默认 true），支持跨行拖选与剪贴板复制；同样作用于 RichText。 |
| MaxLines | `func (n *Node) MaxLines(lines int, ellipsis ...bool) *Node` | 限制最大绘制行数与受约束的自然高度；默认最后一行加 `…`（第二个参数可传 false 关闭），`lines <= 0` 取消。 |
| LineHeight | `func (n *Node) LineHeight(h float64) *Node` | 设置最小行盒高度（pt，大于字体/主题行高时生效，`<= 0` 清除），参与自然高度计算。 |
| LetterSpacing | `func (n *Node) LetterSpacing(pt float64) *Node` | 设置已排好行内的字符间距（pt）与绘制字距、行内对齐宽度；自动折行断点计算当前不计额外字距，字距较大时请给足显式 `Width` 余量。 |

## 相关组件

- [Text 文本](/components/text/)
- [Center 居中容器](/components/center/)
- [Scroll 滚动容器](/components/scroll/)
