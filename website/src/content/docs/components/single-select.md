---
title: "SingleSelect"
description: "高级输入（inputs）可选组件 SingleSelect。"
---

`SingleSelect` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.SingleSelect
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/select_components.go](https://github.com/amuluze/kite/blob/main/ui/inputs/select_components.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `SingleSelect` | `func SingleSelect(options []string, selected *ui.Signal[string], opts SingleSelectOptions) *ui.Node` | SingleSelect renders a virtualized single-choice list bound to selected. Up/Down/Home/End/Enter and pointer clicks are inherited from the core List; external writes to selected update the active row without invoking OnChange. |
