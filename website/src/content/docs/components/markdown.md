---
title: "Markdown"
description: "Markdown（markdown）可选组件 Markdown。"
---

`Markdown` 来自可选组件包 `github.com/amuluze/kite/ui/markdown`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/markdown/markdown.go](https://github.com/amuluze/kite/blob/main/ui/markdown/markdown.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [Markdown（markdown）概览](/components/package-markdown/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/markdown"

_ = markdown.Markdown[string]
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Markdown` | `func Markdown[V ui.StringValue](source V, opts ...Options) *ui.Node` | Markdown renders a lightweight, pure-Go subset of Markdown built only on the public ui package. It supports ATX headings (# through ######), paragraphs, bold and italic emphasis, unordered and ordered lists, block quotes, fenced code blocks, inline code (monospace), and inline links. Unsupported syntax degrades to literal text. source accepts anything implementing ui.StringValue (a static string, func() string, *ui.Signal[string] or *ui.Memo[string]); reactive sources rebuild only the rendered blocks when their text changes. |

## 相关组件

- [Markdown（markdown）概览](/components/package-markdown/)
