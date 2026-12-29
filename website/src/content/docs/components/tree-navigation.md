---
title: "TreeNavigation"
description: "导航（navigation）可选组件 TreeNavigation。"
---

`TreeNavigation` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/navigation/tree_navigation.go](https://github.com/amuluze/kite/blob/main/ui/navigation/tree_navigation.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.TreeNavigation
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `TreeNavigation` | `func TreeNavigation(roots []TreeNavigationNode, selected *ui.Signal[string], opts TreeNavigationOptions) *ui.Node` | TreeNavigation renders a hierarchical navigation tree backed by the core Tree component, so disclosure expansion, keyboard navigation, typeahead and accessibility rows stay consistent with the core control. Nodes start collapsed; selected binds the selected node key. |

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
- [Menubar](/components/menubar/)
- [OverflowList](/components/overflow-list/)
- [EditableTabs](/components/editable-tabs/)
