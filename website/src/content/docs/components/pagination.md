---
title: "Pagination"
description: "导航（navigation）可选组件 Pagination。"
---

`Pagination` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Pagination
```

返回 [导航（navigation）概览](/components/navigation/)。

源码：[ui/navigation/pagination.go](https://github.com/amuluze/kite/blob/main/ui/navigation/pagination.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Pagination` | `func Pagination(opts PaginationOptions) *ui.Node` | Pagination renders page navigation controls: Previous and Next buttons, a button for each page, and a textual "Page X of Y" status. The current page is clamped into range, the first and last boundaries disable Previous and Next respectively, and the active page is marked by heavier weight plus an accessibility value of "current". |
