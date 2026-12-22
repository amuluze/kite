---
title: "Wrap 自动换行文本"
description: "按节点内容宽度自动换行，保留显式换行；英文优先空格断行，中文按字符断行。"
---

`Wrap(v)` 显示会按内容宽度自动换行的文本。`v` 可为字符串、信号、Memo 或 `func() string`；文本随信号变化时自动重新换行与布局。英文等拉丁文本优先在空格处断行，CJK 文本与超长单词按 rune 断行；显式 `\n` 始终保留。行高使用当前字号与字重的共享文本度量（`TextMeasurer`）。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go) · [换行实现（ui/text.go）](https://github.com/amuluze/kite/blob/main/ui/text.go)

## 示例

```go
msg := ui.NewSignal("这是一段会随窗口宽度自动换行的说明文字。\n第二段。")

ui.Column().Width(320).Gap(8).Children(func() {
	ui.Wrap(msg).Key("note")
})
```

在固定宽度或受限的父容器（例如 `Column().Width(320)`、滚动容器或 `FillWidth` 的子节点）里，`Wrap` 会按可用宽度换行；在宽度不受限的父容器中它展开为自然宽度。需要居中或右对齐每行时使用 `.TextAlign(ui.TextCenter)` / `.TextAlign(ui.TextEnd)`，`TextAlignment` 同样生效。

## 行为与边界

- 每次布局/绘制按字号与字重独立计算换行；未做缓存，避免跨字号/宽度误用结果。
- 只按 rune 与空格断行：暂不支持连字符、UAX #14 复杂断行、字距调整跨行，也不提供行数限制、省略号或选中文本。
- `Wrap` 与 `Text` 共用 `TextMeasurer`，macOS 后端由 CoreText 度量，Tester 使用确定性回退度量。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Wrap | `func Wrap[V StringValue](v V) *Node` | 自动换行文本；绑定字符串、Signal、Memo 或函数。 |

## 相关组件

- [Text 文本](/components/text/)
- [Center 居中容器](/components/center/)
- [Scroll 滚动容器](/components/scroll/)
