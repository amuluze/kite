---
title: "TreeNavigation 树形导航"
description: "导航（navigation）可选组件 TreeNavigation 树形导航。"
---

`TreeNavigation` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/navigation/tree_navigation.go）](https://github.com/amuluze/kite/blob/main/ui/navigation/tree_navigation.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/navigation"
)

selected := ui.NewSignal("")

ui.Column().Children(func() {
	navigation.TreeNavigation([]navigation.TreeNavigationNode{}, selected, navigation.TreeNavigationOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `TreeNavigation` | `func TreeNavigation(roots []TreeNavigationNode, selected *ui.Signal[string], opts TreeNavigationOptions) *ui.Node` | TreeNavigation renders a hierarchical navigation tree backed by the core Tree component, so disclosure expansion, keyboard navigation, typeahead and accessibility rows stay consistent with the core control. Nodes start collapsed; selected binds the selected node key. |

### `TreeNavigationNode`

TreeNavigationNode is one hierarchical entry in a TreeNavigation.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `ID` | `string` | ID is the stable node identifier written to the selected signal. |
| `Label` | `string` | Label is the visible node text. |
| `Children` | `[]TreeNavigationNode` | Children are expanded beneath this node. |

### `TreeNavigationOptions`

TreeNavigationOptions configures a TreeNavigation.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the accessible name of the tree. |
| `Disabled` | `bool` | Disabled disables selection and keyboard interaction. |
| `Height` | `float64` | Height fixes the scroll viewport height in points (&lt;= 0 defaults to a bounded row-based height). |
| `Key` | `string` | Key optionally assigns a stable lookup key to the tree. |
| `OnSelect` | `func(string)` | OnSelect runs after the selected key changes. |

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
- [OverflowList 折叠列表](/components/overflow-list/)
- [EditableTabs 可编辑标签页](/components/editable-tabs/)
