---
title: "Mentions"
description: "高级输入（inputs）可选组件 Mentions。"
---

`Mentions` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.Mentions
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/suggestions.go](https://github.com/amuluze/kite/blob/main/ui/inputs/suggestions.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Mentions` | `func Mentions(value *ui.Signal[string], users []string, opts MentionsOptions) *ui.Node` | Mentions renders a text input with @-mention suggestions bound to value. A trailing @token (characters without whitespace) filters users by substring; Up/Down move the active suggestion, Enter or a click replaces the token with "@user " and Escape dismisses the list until the next value change. |
