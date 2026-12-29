---
title: "InputNumber"
description: "高级输入（inputs）可选组件 InputNumber。"
---

`InputNumber` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.InputNumber
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/input_number.go](https://github.com/amuluze/kite/blob/main/ui/inputs/input_number.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `InputNumber` | `func InputNumber(value *ui.Signal[float64], opts InputNumberOptions) *ui.Node` | InputNumber returns a numeric input bound to value with validation, stepper buttons and Up/Down key handling. Valid edits are written to value after clamping to [Min, Max]; invalid text leaves value untouched, marks the field with the error border, reports OnInvalid, and reverts on Enter or Escape. |
