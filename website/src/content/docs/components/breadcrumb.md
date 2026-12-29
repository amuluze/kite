---
title: "Breadcrumb"
description: "导航（navigation）可选组件 Breadcrumb。"
---

`Breadcrumb` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Breadcrumb
```

返回 [导航（navigation）概览](/components/navigation/)。

源码：[ui/navigation/breadcrumb.go](https://github.com/amuluze/kite/blob/main/ui/navigation/breadcrumb.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Breadcrumb` | `func Breadcrumb(opts BreadcrumbOptions) *ui.Node` | Breadcrumb renders a navigation breadcrumb trail of clickable segments separated by text. The current segment is rendered as static, semibold text with an accessibility value of "current"; disabled segments stay visible but do not respond to pointer or keyboard input. |
