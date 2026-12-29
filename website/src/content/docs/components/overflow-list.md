---
title: "OverflowList"
description: "导航（navigation）可选组件 OverflowList。"
---

`OverflowList` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.OverflowList
```

返回 [导航（navigation）概览](/components/navigation/)。

源码：[ui/navigation/overflow_list.go](https://github.com/amuluze/kite/blob/main/ui/navigation/overflow_list.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `OverflowList` | `func OverflowList(opts OverflowListOptions) *ui.Node` | OverflowList renders a horizontal list with an overflow menu, keeping at most MaxVisible item buttons inline. Remaining items are never dropped: they are reachable through a "+N" button that opens a Popover listing every overflow entry. Clicking an overflow entry selects it and closes the menu. |
