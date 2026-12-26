---
title: "RichText 富文本"
description: "多段样式行内混排文本：同一行内混合字号、字重与颜色/主题色令牌，自动换行、MaxLines 与 .Selectable() 跨片段拖选复制。"
---

`RichText(spans...)` 创建一段由多个 `Span` 组成的富文本块：多个样式不同的行内片段排在同一行并按共同基线对齐，内容超宽时按单词空格或 CJK 字符边界换行，显式 `\n` 强制换行并保留空行。链式 `.Selectable()` 可开启跨 Span 只读拖选与剪贴板复制（与链接点击/键盘链接导航共存，规则见下文「边界」小节）。

[页面 API 源码（ui/rich_text.go）](https://github.com/amuluze/kite/blob/main/ui/rich_text.go)

## Span 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Text | `string` | 片段文本；可含 `\n` 显式换行，跨 Span 连续文字会自然拼接。 |
| FontSize | `float64` | 字号；`<= 0` 时继承 RichText 节点的 `FontSize`（默认 14）。 |
| FontWeight | `FontWeight` | 字重；零值为 `WeightRegular`，可设 `WeightMedium` / `WeightSemibold` / `WeightBold`。 |
| Color | `any` | `nil`（默认继承节点前景色，禁用时为 `Muted`）、具体 `Color` 或语义 `ThemeColor`（如 `ThemeAccent`）。 |
| Underline | `bool` | 非链接片段也绘制与文字同色的 1 pt 下划线（链接片段无论该项为何值都带下划线）。 |
| Strikethrough | `bool` | 为片段绘制穿过字形中部的 1 pt 删除线（位于基线上方约 `0.28 × FontSize` 处），颜色同文字。 |
| OnClick | `func()` | 非 nil 时该 Span 作为**行内链接**：绘制下划线，鼠标在链接文字矩形内按下并在同一链接矩形内释放时触发回调（按下期间绘制 `Hover` 浅底反馈）。便捷构造函数 `LinkSpan(text, fn)` 等价于 `Span{Text: text, Color: ThemeAccent, OnClick: fn}`。 |
| URL | `string` | 非空时同样使 Span 成为行内链接；当 `OnClick == nil` 时点击会交给 `Engine.SetURLOpener` 注册的处理器（通过 `kite` 原生窗口创建的应用默认使用 `NSWorkspace openURL:` 打开绝对 URL，并拒绝空串或无 `scheme` 的相对地址）。若同时设置 `OnClick` 与非空 `URL`，优先执行 `OnClick`，由回调自行决定是否打开 URL。便捷构造函数 `URLLinkSpan(text, url)` 返回 `Span{Text: text, Color: ThemeAccent, URL: url}`。 |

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

- `SetSpans(spans...)` 替换整组片段并触发重测与重排，调用时会拷贝切片（修改原切片不会影响节点）；若开启过 `.Selectable()`，替换片段会同时清空原有文本选区（`roSel` 归零）。
- `.MaxLines(n, ellipsis...)` 同样支持 RichText：限制最大行数时自然高度同步封顶，最后一行以 `…` 结尾并在混合样式片段间逐字收缩以保证 `…` 不超出内容宽度（`MaxLines(n, false)` 不加省略号硬裁剪，`MaxLines(0)` 取消限制）。原始 `spans` 不会被修改。

## 颜色与主题

- `ThemeColor` 类型的 `Span.Color` 在**绘制时**根据当前引擎主题解析，因此 `ui.SetTheme` 或 `Engine.SetTheme` 切换明暗主题时所有语义色片段立即更新，无需重新创建节点。
- 具体 `Color` 片段保持固定色；禁用节点时 `Color: nil` 的默认片段绘制为 `Muted`，显式颜色与主题令牌片段不受影响。

## 边界

- 暂不支持行内图片或图标、字符级上下标、段落两端对齐（justify）以及跨多个独立 RichText 控件的连续选区；`.Selectable()` 开启后的选区高亮是内置的选择着色（非任意背景高亮块样式），只读不写回 `spans`。
- **只读拖选与复制（`.Selectable()`）**：在 `RichText` 上链式 `.Selectable()`（或 `.Selectable(true)`）开启只读选择，支持单击放锚点、按住拖动选区（**可跨不同样式 Span 与软换行边界**）、Shift+点击扩选、双击选词、三击全选。高亮使用主题 `Accent` 25% 透明色绘制在字形下方，非链接区域悬停为 I 型光标（链接文字上仍为手型光标）。
  - **复制内容**：按源片段拼接后的纯文本 rune 序列取 `[start, end)` 区间（段落换行 `\n` 与软换行处被省略排版的空格在源序列中保留，跨段复制保留换行符，跨软换行复制保留词间空格；`…` 省略符本身不进高亮也不进源文本）。`Cmd/Ctrl+A` 全选全部源文本（与 `Wrap` 行为一致），`Cmd/Ctrl+C` 或 `MenuActionCopy` 复制当前选区，`Left`/`Right`/`Home`/`End`（含 Shift）调整文本选区，`Escape` 清除文本选区（无链接的 RichText 同时取消焦点）。`SetSpans` 或 `Selectable(false)` 清空选区。
  - **与链接点击/键盘共存**：普通单击链接（未拖出非空文本选区）仍在释放时正常触发 `OnClick` 或 `URL` 打开（含 `SetURLOpener`），**即使按下位置就在链接文字上，只要拖出了非空选区就视为选择而不触发链接**并取消链接按压浅底。含链接的 RichText 开启 `.Selectable()` 后仍保持链接组 Tab 焦点：当文本选区为空且未按 Shift 时，`Left`/`Right`/`Home`/`End` 继续在链接间移动焦点、`Enter`/空格激活链接；一旦按住 Shift 或已有非空文本选区，方向键/`Home`/`End` 优先调整文本选区。开启 `.Selectable()` 后点击非链接文本区域用于落锚点与选择，不再触发外层或自身的 `OnClick`（未开启 `.Selectable()` 时保持原有链接/非链接点击与 `OnClick` 行为不变）。`List` 行内的 RichText 在有非空文本选区时，`Cmd+C`/`MenuActionCopy` 优先复制 RichText 文本选区而非整行文本。
- 下划线与删除线通过 `Span.Underline` / `Span.Strikethrough` 独立控制，绘制在每个运行片段的精确宽度上并与节点 `OpClip` 一致；链接片段下划线与手动下划线不会重复绘制两条。`MaxLines` 截断时省略符默认是 `…`，可用 `.Ellipsis(symbol)` 自定义（如 `.Ellipsis("...")`），省略符自身不带链接点击属性。
- **行内链接交互与键盘激活**：鼠标左键点击在按下与释放落在同一链接片段可见矩形内时触发。含链接的 RichText 作为一个焦点组参与 Tab 焦点链（`Tab`/`Shift+Tab` 进出组，组内链接不逐个占用 Tab 停靠点）；组内按 `Left`/`Right`/`Up`/`Down` 前后切换链接片段（首尾不循环），`Home`/`End` 跳至首尾链接，当前链接各运行行绘制 `Focus` 焦点框；按 `Enter` 或空格激活当前链接（按住重复键忽略），无 `OnClick` 的 `URL` 链接默认经 `Engine.SetURLOpener` 注册的处理器打开。原生指针移入链接区域自动切换为手型光标（PointingHand）。链接片段与相邻非链接或不同回调片段不会合并；省略号 `…` 本身不作为链接目标。
- **点击不冒泡**：点击链接片段只触发该链接回调，不会触发外层容器或节点自身的 `OnClick`（开启 `.Selectable()` 且发生拖选时链接不触发，焦点留在 RichText 上）。未开启 `.Selectable()` 时，若 RichText 节点自身挂了 `.OnClick(...)`，点击非链接片段会走节点 `OnClick`；否则非链接区域点击只清空键盘焦点，不向外层容器冒泡。禁用 RichText 时链接与文本选择均不响应，下划线与文字一同按禁用色绘制。
- `Span.Color` 仅接受 `nil`、`ui.Color` 或 `ui.ThemeColor`；如需响应式切换整组片段或颜色值，可在事件或响应式绑定中调用 `SetSpans` 更新。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| RichText | `func RichText(spans ...Span) *Node` | 创建多段行内富文本节点（`spans` 拷贝）。 |
| Span | `type Span struct { Text string; FontSize float64; FontWeight FontWeight; Color any; OnClick func(); URL string; Underline, Strikethrough bool }` | 行内样式片段；字段默认值见上表，`OnClick` 或非空 `URL` 使其成为链接，`Underline`/`Strikethrough` 控制文本装饰线。 |
| LinkSpan | `func LinkSpan(text string, onClick func()) Span` | 便捷链接 Span（`ThemeAccent` 颜色加 `OnClick` 回调）。 |
| URLLinkSpan | `func URLLinkSpan(text, url string) Span` | 便捷 URL 链接 Span（`ThemeAccent` 颜色加 `URL`，点击默认通过 URL 处理器打开）。 |
| SetSpans | `func (n *Node) SetSpans(spans ...Span) *Node` | 原地替换 RichText 的片段列表并触发重测重排；非 RichText 节点忽略。 |
| MaxLines | `func (n *Node) MaxLines(lines int, ellipsis ...bool) *Node` | 限制最大行数并在超出行数时追加 `…`（RichText、Wrap、Text 通用）。 |
| Selectable | `func (n *Node) Selectable(on ...bool) *Node` | 开启/关闭只读拖选与复制（默认 true）：作用于 Text、Wrap 与 RichText（RichText 跨 Span 选区与链接共存规则见上文）。 |

## 相关组件

- [Text 文本](/components/text/)
- [Wrap 自动换行](/components/wrap/)
