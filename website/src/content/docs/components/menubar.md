---
title: "Menubar"
description: "导航（navigation）可选组件 Menubar。"
---

`Menubar` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/navigation/menus.go](https://github.com/amuluze/kite/blob/main/ui/navigation/menus.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Menubar
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Menubar` | `func Menubar(menus []MenubarMenu, opts MenubarOptions) *ui.Node` | Menubar renders an in-window menubar with Popover menus anchored to each top-level trigger. Opening one menu closes the others; clicking an item closes the menu before running its callback; disabled triggers/items are inert and Escape or outside presses are handled by the core Popover contract. For the native macOS application menu use the root kite App.SetMenu API instead. |

## 相关组件

- [导航（navigation）概览](/components/navigation/)
- [Accordion](/components/accordion/)
- [Collapsible](/components/collapsible/)
- [Anchor](/components/anchor/)
- [Breadcrumb](/components/breadcrumb/)
- [Pagination](/components/pagination/)
- [Steps](/components/steps/)
- [Timeline](/components/timeline/)
- [Dock](/components/dock/)
- [Sidebar](/components/sidebar/)
- [NavigationMenu](/components/navigation-menu/)
- [TreeNavigation](/components/tree-navigation/)
- [OverflowList](/components/overflow-list/)
- [EditableTabs](/components/editable-tabs/)
