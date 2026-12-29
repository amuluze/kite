---
title: "Toggle"
description: "高级输入（inputs）可选组件 Toggle。"
---

`Toggle` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.Toggle
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/toggle.go](https://github.com/amuluze/kite/blob/main/ui/inputs/toggle.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Toggle` | `func Toggle(value *ui.Signal[bool], label string, opts ToggleOptions) *ui.Node` | Toggle returns a boolean toggle button bound to value. Unlike Switch, Toggle is a button-shaped control with a pressed appearance and a check indicator. Clicking, Enter and Space toggle it; focus is shown with a visible ring and the button exposes AXButton role, label and pressed value. |
