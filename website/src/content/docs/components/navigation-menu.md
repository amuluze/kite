---
title: "NavigationMenu 导航菜单"
description: "导航（navigation）可选组件 NavigationMenu 导航菜单。"
---

`NavigationMenu` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/navigation/menus.go）](https://github.com/amuluze/kite/blob/main/ui/navigation/menus.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/navigation"
)

active := ui.NewSignal("")

ui.Column().Children(func() {
	navigation.NavigationMenu([]navigation.NavigationMenuItem{}, active, navigation.NavigationMenuOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `NavigationMenu` | `func NavigationMenu(items []NavigationMenuItem, active *ui.Signal[string], opts NavigationMenuOptions) *ui.Node` | NavigationMenu renders a horizontal navigation bar bound to active. Items expose button roles, Enter/Space activation, Left/Right/Home/End focus movement, selected marker bar plus accessibility state, and disabled state. |

### `NavigationMenuItem`

NavigationMenuItem is one entry in a NavigationMenu.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `ID` | `string` | ID is the stable item identifier written to the active signal. |
| `Label` | `string` | Label is the visible item text. |
| `Disabled` | `bool` | Disabled disables selection and keyboard navigation. |
| `OnSelect` | `func()` | OnSelect runs after the item becomes active. |

### `NavigationMenuOptions`

NavigationMenuOptions configures a NavigationMenu.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the accessible name of the navigation group. |
| `Disabled` | `bool` | Disabled disables every item. |
| `Key` | `string` | Key optionally assigns a stable key prefix to items. |
| `OnChange` | `func(string)` | OnChange runs after a user selection changes active. |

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
- [Menubar 菜单栏](/components/menubar/)
- [TreeNavigation 树形导航](/components/tree-navigation/)
- [OverflowList 折叠列表](/components/overflow-list/)
- [EditableTabs 可编辑标签页](/components/editable-tabs/)
