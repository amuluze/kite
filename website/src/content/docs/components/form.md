---
title: "Form"
description: "高级输入（inputs）可选组件 Form。"
---

`Form` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.Form
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/form.go](https://github.com/amuluze/kite/blob/main/ui/inputs/form.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Form` | `func Form(opts FormOptions, children func()) *ui.Node` | Form returns a vertical form container using Column and FormField spacing, optional padding, an optional submit button and submit semantics. |
