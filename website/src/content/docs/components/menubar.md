---
title: "Menubar 菜单栏"
description: "导航（navigation）可选组件 Menubar 菜单栏。"
---

`Menubar` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/navigation/menus.go）](https://github.com/amuluze/kite/blob/main/ui/navigation/menus.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/navigation"
)

ui.Column().Children(func() {
	navigation.Menubar([]navigation.MenubarMenu{}, navigation.MenubarOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Menubar` | `func Menubar(menus []MenubarMenu, opts MenubarOptions) *ui.Node` | Menubar renders an in-window menubar with Popover menus anchored to each top-level trigger. Opening one menu closes the others; clicking an item closes the menu before running its callback; disabled triggers/items are inert and Escape or outside presses are handled by the core Popover contract. For the native macOS application menu use the root kite App.SetMenu API instead. |

### `MenubarMenu`

MenubarMenu declares one top-level menu in a Menubar.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the trigger text. |
| `Disabled` | `bool` | Disabled disables the trigger. |
| `Items` | `[]MenubarItem` | Items are the menu rows and separators. |

### `MenubarOptions`

MenubarOptions configures a Menubar.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the accessible name of the menubar. |
| `Disabled` | `bool` | Disabled disables every menu trigger. |
| `Width` | `float64` | Width is the menu panel width in points (&lt;= 0 defaults to 220). |
| `Key` | `string` | Key optionally assigns a stable key prefix to triggers and items. |

### `MenubarItem`

MenubarItem declares one entry in a MenubarMenu.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the visible row text. |
| `Disabled` | `bool` | Disabled disables the row. |
| `Separator` | `bool` | Separator renders a divider instead of an interactive row. |
| `OnSelect` | `func()` | OnSelect runs after the row is activated and the menu closes. |

## 相关组件

- [导航（navigation）概览](/components/navigation/)
- [Accordion 手风琴](/components/accordion/)
- [Collapsible 折叠面板](/components/collapsible/)
- [Anchor 锚点](/components/anchor/)
- [Breadcrumb 面包屑](/components/breadcrumb/)
- [Pagination 分页](/components/pagination/)
- [Steps 步骤条](/components/steps/)
- [Timeline 时间轴](/components/timeline/)
- [Dock 面板停靠](/components/dock/)
- [Sidebar 侧边栏](/components/sidebar/)
- [NavigationMenu 导航菜单](/components/navigation-menu/)
- [TreeNavigation 树形导航](/components/tree-navigation/)
- [OverflowList 折叠列表](/components/overflow-list/)
- [EditableTabs 可编辑标签页](/components/editable-tabs/)
