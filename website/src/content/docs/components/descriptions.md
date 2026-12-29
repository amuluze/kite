---
title: "Descriptions"
description: "展示与排版（display）可选组件 Descriptions。"
---

`Descriptions` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/display"

_ = display.Descriptions
```

返回 [展示与排版（display）概览](/components/display/)。

源码：[ui/display/descriptions.go](https://github.com/amuluze/kite/blob/main/ui/display/descriptions.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Descriptions` | `func Descriptions(items []DescriptionItem, opts ...DescriptionsOptions) *ui.Node` | Descriptions renders a responsive label/value definition grid from real data. |
