---
title: "MultiSelect"
description: "高级输入（inputs）可选组件 MultiSelect。"
---

`MultiSelect` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.MultiSelect
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/select_components.go](https://github.com/amuluze/kite/blob/main/ui/inputs/select_components.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `MultiSelect` | `func MultiSelect(options []string, selected *ui.Signal[[]string], opts MultiSelectOptions) *ui.Node` | MultiSelect renders a vertical checkbox list bound to selected. Rows toggle on click and on Enter/Space, preserve option order in the selection slice, and expose checkbox roles/labels/values through the accessibility snapshot. |
