---
title: "Indicator"
description: "反馈（feedback）可选组件 Indicator。"
---

`Indicator` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/feedback"

_ = feedback.Indicator
```

返回 [反馈（feedback）概览](/components/feedback/)。

源码：[ui/feedback/indicator.go](https://github.com/amuluze/kite/blob/main/ui/feedback/indicator.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Indicator` | `func Indicator(opts IndicatorOptions, child func()) *ui.Node` | Indicator overlays a count badge or status dot on top of its child without creating a hit target: clicks over the badge pass through to the child underneath. |
