---
title: "Empty"
description: "反馈（feedback）可选组件 Empty。"
---

`Empty` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/feedback"

_ = feedback.Empty
```

返回 [反馈（feedback）概览](/components/feedback/)。

源码：[ui/feedback/empty.go](https://github.com/amuluze/kite/blob/main/ui/feedback/empty.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Empty` | `func Empty(opts EmptyOptions) *ui.Node` | Empty renders a centered empty-state panel with an optional action button. No action button is rendered unless both ActionLabel and OnAction are provided. |
