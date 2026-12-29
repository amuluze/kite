---
title: "Rate"
description: "高级输入（inputs）可选组件 Rate。"
---

`Rate` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.Rate[int]
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/rate.go](https://github.com/amuluze/kite/blob/main/ui/inputs/rate.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Rate` | `func Rate[V ~int \| ~float64](value *ui.Signal[V], opts RateOptions) *ui.Node` | Rate returns a star rating bound to an int or float64 signal. Clicking, dragging and arrow keys change the rating clamped to [0, Max]; Home and End jump to the minimum and maximum. ReadOnly and Disabled prevent changes. |
