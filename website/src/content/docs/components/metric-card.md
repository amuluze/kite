---
title: "MetricCard"
description: "展示与排版（display）可选组件 MetricCard。"
---

`MetricCard` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/display"

_ = display.MetricCard
```

返回 [展示与排版（display）概览](/components/display/)。

源码：[ui/display/card.go](https://github.com/amuluze/kite/blob/main/ui/display/card.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `MetricCard` | `func MetricCard(opts MetricCardOptions) *ui.Node` | MetricCard renders a card that combines a statistic, optional subtitle, trend and footer. |
