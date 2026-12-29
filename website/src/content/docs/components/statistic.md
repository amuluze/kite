---
title: "Statistic"
description: "展示与排版（display）可选组件 Statistic。"
---

`Statistic` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/display"

_ = display.Statistic
```

返回 [展示与排版（display）概览](/components/display/)。

源码：[ui/display/statistic.go](https://github.com/amuluze/kite/blob/main/ui/display/statistic.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Statistic` | `func Statistic(value string, opts ...StatisticOptions) *ui.Node` | Statistic renders a prominent numeric value with optional title, units and trend indicator. |
