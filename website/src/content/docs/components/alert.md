---
title: "Alert"
description: "反馈（feedback）可选组件 Alert。"
---

`Alert` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/feedback"

_ = feedback.Alert
```

返回 [反馈（feedback）概览](/components/feedback/)。

源码：[ui/feedback/alert.go](https://github.com/amuluze/kite/blob/main/ui/feedback/alert.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Alert` | `func Alert(opts AlertOptions) *ui.Node` | Alert renders a status banner with a semantic kind label, optional title and optional description. Its border and kind label use the ThemeAccent, ThemeSuccess, ThemeWarning or ThemeError token selected by Kind. |
