---
title: "OverflowList 折叠列表"
description: "导航（navigation）可选组件 OverflowList 折叠列表。"
---

`OverflowList` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/navigation/overflow_list.go）](https://github.com/amuluze/kite/blob/main/ui/navigation/overflow_list.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/navigation"
)

ui.Column().Children(func() {
	navigation.OverflowList(navigation.OverflowListOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `OverflowList` | `func OverflowList(opts OverflowListOptions) *ui.Node` | OverflowList renders a horizontal list with an overflow menu, keeping at most MaxVisible item buttons inline. Remaining items are never dropped: they are reachable through a "+N" button that opens a Popover listing every overflow entry. Clicking an overflow entry selects it and closes the menu. |

### `OverflowListOptions`

OverflowListOptions configures an OverflowList.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]OverflowListItem` | Items lists entries in display order. |
| `MaxVisible` | `int` | MaxVisible limits how many items are shown inline. When &lt;= 0 all items are shown inline and no overflow button is rendered. |
| `OnSelect` | `func(index int, item OverflowListItem)` | OnSelect runs with the original item index and item when any visible or overflow menu entry is activated. |
| `Disabled` | `bool` | Disabled disables the list and its overflow menu button. |
| `Label` | `string` | Label overrides the accessibility label of the list group. |
| `Key` | `string` | Key assigns a stable key prefix to the root, item and overflow nodes. |

### `OverflowListItem`

OverflowListItem describes one item in an OverflowList.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the visible button text. |
| `Disabled` | `bool` | Disabled prevents selecting this item. |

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
- [Menubar 菜单栏](/components/menubar/)
- [TreeNavigation 树形导航](/components/tree-navigation/)
- [EditableTabs 可编辑标签页](/components/editable-tabs/)
