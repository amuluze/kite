---
title: "NavigationMenu"
description: "导航（navigation）可选组件 NavigationMenu。"
---

`NavigationMenu` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.NavigationMenu
```

返回 [导航（navigation）概览](/components/navigation/)。

源码：[ui/navigation/menus.go](https://github.com/amuluze/kite/blob/main/ui/navigation/menus.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `NavigationMenu` | `func NavigationMenu(items []NavigationMenuItem, active *ui.Signal[string], opts NavigationMenuOptions) *ui.Node` | NavigationMenu renders a horizontal navigation bar bound to active. Items expose button roles, Enter/Space activation, Left/Right/Home/End focus movement, selected marker bar plus accessibility state, and disabled state. |
