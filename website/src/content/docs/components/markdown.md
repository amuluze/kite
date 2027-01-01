---
title: "Markdown 文本"
description: "Markdown（markdown）可选组件 Markdown 文本。"
---

`Markdown` 来自可选组件包 `github.com/amuluze/kite/ui/markdown`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/markdown/markdown.go）](https://github.com/amuluze/kite/blob/main/ui/markdown/markdown.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [Markdown（markdown）概览](/components/package-markdown/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/markdown"
)

ui.Column().Children(func() {
	markdown.Markdown("")
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Markdown` | `func Markdown[V ui.StringValue](source V, opts ...Options) *ui.Node` | Markdown renders a lightweight, pure-Go subset of Markdown built only on the public ui package. It supports ATX headings (# through ######), paragraphs, bold and italic emphasis, unordered and ordered lists, block quotes, fenced code blocks, GFM pipe tables (with column alignment and inline cells), GFM task lists and strikethrough, thematic break dividers, inline code (monospace), and inline links. Unsupported syntax degrades to literal text. source accepts anything implementing ui.StringValue (a static string, func() string, *ui.Signal[string] or *ui.Memo[string]); reactive sources rebuild only the rendered blocks when their text changes. |

### `Options`

Options configures a Markdown component.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `OnLink` | `func(url string)` | OnLink overrides how Markdown links handle their destination. When nil, links are rendered with ui.URLLinkSpan and activate through the Engine URL opener (installed with Engine.SetURLOpener), leaving URL opening policy to the core runtime. When set, clicking a link calls OnLink with the destination URL instead. |

## 相关组件

- [Markdown（markdown）概览](/components/package-markdown/)
