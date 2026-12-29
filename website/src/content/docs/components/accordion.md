---
title: "Accordion"
description: "导航（navigation）可选组件 Accordion。"
---

`Accordion` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Accordion
```

返回 [导航（navigation）概览](/components/navigation/)。

源码：[ui/navigation/accordion.go](https://github.com/amuluze/kite/blob/main/ui/navigation/accordion.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Accordion` | `func Accordion(opts AccordionOptions) *ui.Node` | Accordion renders an accordion of collapsible sections with single-open or multi-open semantics. Header buttons participate in the Tab order, toggle with pointer click or Enter/Space, and Up/Down/Home/End move focus between enabled headers. |
