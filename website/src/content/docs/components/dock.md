---
title: "Dock"
description: "导航（navigation）可选组件 Dock。"
---

`Dock` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Dock
```

返回 [导航（navigation）概览](/components/navigation/)。

源码：[ui/navigation/sidebar_dock.go](https://github.com/amuluze/kite/blob/main/ui/navigation/sidebar_dock.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Dock` | `func Dock(items []DockItem, active *ui.Signal[string], opts DockOptions) *ui.Node` | Dock renders a horizontal icon rail bound to active. Items are button-shaped with accessible labels, selection indicator, Left/Right keyboard focus movement, and disabled state. |
