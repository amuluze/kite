---
title: "Sidebar"
description: "导航（navigation）可选组件 Sidebar。"
---

`Sidebar` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Sidebar
```

返回 [导航（navigation）概览](/components/navigation/)。

源码：[ui/navigation/sidebar_dock.go](https://github.com/amuluze/kite/blob/main/ui/navigation/sidebar_dock.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Sidebar` | `func Sidebar(items []SidebarItem, active *ui.Signal[string], opts SidebarOptions) *ui.Node` | Sidebar renders a vertical navigation panel bound to active. Items expose button roles, keyboard Enter/Space activation, Up/Down/Home/End focus movement, selected styling (accent bar plus glyph), and disabled state. |
