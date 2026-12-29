---
title: "LabeledDivider"
description: "展示与排版（display）可选组件 LabeledDivider。"
---

`LabeledDivider` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/display"

_ = display.LabeledDivider
```

返回 [展示与排版（display）概览](/components/display/)。

源码：[ui/display/aspectdivider.go](https://github.com/amuluze/kite/blob/main/ui/display/aspectdivider.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `LabeledDivider` | `func LabeledDivider(label string, opts ...LabeledDividerOptions) *ui.Node` | LabeledDivider renders a horizontal rule interrupted by a muted label. |
