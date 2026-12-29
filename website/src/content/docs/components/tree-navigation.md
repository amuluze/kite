---
title: "TreeNavigation"
description: "导航（navigation）可选组件 TreeNavigation。"
---

`TreeNavigation` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.TreeNavigation
```

返回 [导航（navigation）概览](/components/navigation/)。

源码：[ui/navigation/tree_navigation.go](https://github.com/amuluze/kite/blob/main/ui/navigation/tree_navigation.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `TreeNavigation` | `func TreeNavigation(roots []TreeNavigationNode, selected *ui.Signal[string], opts TreeNavigationOptions) *ui.Node` | TreeNavigation renders a hierarchical navigation tree backed by the core Tree component, so disclosure expansion, keyboard navigation, typeahead and accessibility rows stay consistent with the core control. Nodes start collapsed; selected binds the selected node key. |
