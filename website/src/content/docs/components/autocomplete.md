---
title: "Autocomplete"
description: "高级输入（inputs）可选组件 Autocomplete。"
---

`Autocomplete` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.Autocomplete
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/suggestions.go](https://github.com/amuluze/kite/blob/main/ui/inputs/suggestions.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Autocomplete` | `func Autocomplete(value *ui.Signal[string], options []string, opts AutocompleteOptions) *ui.Node` | Autocomplete renders a text input with a filtered suggestion list bound to value. Suggestions appear while value contains a non-empty query (or a non-empty initial value); Up/Down move the active row, Enter commits it and Escape dismisses the list until the next value change. |
