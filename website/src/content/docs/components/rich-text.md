---
title: "RichText 富文本"
description: "多段样式行内混排文本：同一行内混合字号、字重与颜色/主题色令牌，自动换行并支持 MaxLines。"
---

`RichText(spans...)` 创建一段由多个 `Span` 组成的富文本块：多个样式不同的行内片段排在同一行并按共同基线对齐，内容超宽时按单词空格或 CJK 字符边界换行，显式 `\n` 强制换行并保留空行。

[页面 API 源码（ui/rich_text.go）](https://github.com/amuluze/kite/blob/main/ui/rich_text.go)

## Span 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Text | `string` | 片段文本；可含 `\n` 显式换行，跨 Span 连续文字会自然拼接。 |
| FontSize | `float64` | 字号；`<= 0` 时继承 RichText 节点的 `FontSize`（默认 14）。 |
| FontWeight | `FontWeight` | 字重；零值为 `WeightRegular`，可设 `WeightMedium` / `WeightSemibold` / `WeightBold`。 |
| Color | `any` | `nil`（默认继承节点前景色，禁用时为 `Muted`）、具体 `Color` 或语义 `ThemeColor`（如 `ThemeAccent`）。 |

## 示例

```go
ui.RichText(
    ui.Span{Text: "状态："},
    ui.Span{Text: "运行中", FontWeight: ui.WeightBold, Color: ui.ThemeAccent},
    ui.Span{Text: "（CPU "},
    ui.Span{Text: "12%", FontSize: 16, FontWeight: ui.WeightSemibold},
    ui.Span{Text: "）"},
).Width(260)
```

## 换行、度量与对齐

- **断行规则**：与 `Wrap` 一致——优先在拉丁空格处折行并去掉行尾空格，空格处放不下的换行点退回上一个空格，CJK 或超长单词按字符硬折行；`\n` 始终保留，连续两个 `\n` 之间保留一个空白行（高度取默认字号行高）。
- **共同基线与行高**：一行内的多个 Span 共用同一条基线，整行高度为该行的最大 `ascent + descent`，因此较大字号的 Span 会抬高该行自然高度而不挤压相邻行。
- **自然尺寸**：自然外宽为内容最大行宽加节点左右内边距（固定 `Width` 或父容器约束时按约束宽度换行），自然外高为各行高度之和加节点上下内边距；节点内容区始终绘制 `OpClip`/`OpUnclip` 裁剪。
- **对齐与样式**：`.TextAlign(ui.TextCenter)` / `.TextEnd` 按整行内容宽度对齐；`.Pad`、`.Background`、`.Border` 等通用节点样式同样生效。Span 的 `FontWeight` 独立于节点 `.Bold()`，请直接在 Span 上指定字重。

## 动态更新与行数限制

- `SetSpans(spans...)` 替换整组片段并触发重测与重排，调用时会拷贝切片（修改原切片不会影响节点）。
- `.MaxLines(n, ellipsis...)` 同样支持 RichText：限制最大行数时自然高度同步封顶，最后一行以 `…` 结尾并在混合样式片段间逐字收缩以保证 `…` 不超出内容宽度（`MaxLines(n, false)` 不加省略号硬裁剪，`MaxLines(0)` 取消限制）。原始 `spans` 不会被修改。

## 颜色与主题

- `ThemeColor` 类型的 `Span.Color` 在**绘制时**根据当前引擎主题解析，因此 `ui.SetTheme` 或 `Engine.SetTheme` 切换明暗主题时所有语义色片段立即更新，无需重新创建节点。
- 具体 `Color` 片段保持固定色；禁用节点时 `Color: nil` 的默认片段绘制为 `Muted`，显式颜色与主题令牌片段不受影响。

## 边界

- 暂不支持可点击超链接/行内链接回调、行内图片或图标、字符级下划线/删除线修饰、段落两端对齐（justify），以及鼠标选择静态富文本（当前边界）。
- `Span.Color` 仅接受 `nil`、`ui.Color` 或 `ui.ThemeColor`；如需响应式切换整组片段或颜色值，可在事件或响应式绑定中调用 `SetSpans` 更新。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| RichText | `func RichText(spans ...Span) *Node` | 创建多段行内富文本节点（`spans` 拷贝）。 |
| Span | `type Span struct { Text string; FontSize float64; FontWeight FontWeight; Color any }` | 行内样式片段；字段默认值见上表。 |
| SetSpans | `func (n *Node) SetSpans(spans ...Span) *Node` | 原地替换 RichText 的片段列表并触发重测重排；非 RichText 节点忽略。 |
| MaxLines | `func (n *Node) MaxLines(lines int, ellipsis ...bool) *Node` | 限制最大行数并在超出行数时追加 `…`（RichText、Wrap、Text 通用）。 |

## 相关组件

- [Text 文本](/components/text/)
- [Wrap 自动换行](/components/wrap/)
