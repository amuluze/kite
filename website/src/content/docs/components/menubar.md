---
title: "Menubar"
description: "导航（navigation）可选组件 Menubar。"
---

`Menubar` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Menubar
```

返回 [导航（navigation）概览](/components/navigation/)。

源码：[ui/navigation/menus.go](https://github.com/amuluze/kite/blob/main/ui/navigation/menus.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Menubar` | `func Menubar(menus []MenubarMenu, opts MenubarOptions) *ui.Node` | Menubar renders an in-window menubar with Popover menus anchored to each top-level trigger. Opening one menu closes the others; clicking an item closes the menu before running its callback; disabled triggers/items are inert and Escape or outside presses are handled by the core Popover contract. For the native macOS application menu use the root kite App.SetMenu API instead. |
