---
title: "ProgressRing"
description: "反馈（feedback）可选组件 ProgressRing。"
---

`ProgressRing` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/feedback"

_ = feedback.ProgressRing[float64]
```

返回 [反馈（feedback）概览](/components/feedback/)。

源码：[ui/feedback/progress_ring.go](https://github.com/amuluze/kite/blob/main/ui/feedback/progress_ring.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ProgressRing` | `func ProgressRing[V ui.NumberValue](value V, opts ...ProgressRingOptions) *ui.Node` | ProgressRing renders a circular progress indicator bound to value (int, float64, func, *ui.Signal or *ui.Memo). Values are clamped to [Min, Max] and updates repaint the Canvas-drawn track and arc. |
