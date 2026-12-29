---
title: "Pagination"
description: "导航（navigation）可选组件 Pagination。"
---

`Pagination` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/navigation/pagination.go](https://github.com/amuluze/kite/blob/main/ui/navigation/pagination.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Pagination
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Pagination` | `func Pagination(opts PaginationOptions) *ui.Node` | Pagination renders page navigation controls: Previous and Next buttons, a button for each page, and a textual "Page X of Y" status. The current page is clamped into range, the first and last boundaries disable Previous and Next respectively, and the active page is marked by heavier weight plus an accessibility value of "current". |

## 相关组件

- [导航（navigation）概览](/components/navigation/)
- [Accordion](/components/accordion/)
- [Collapsible](/components/collapsible/)
- [Anchor](/components/anchor/)
- [Breadcrumb](/components/breadcrumb/)
- [Steps](/components/steps/)
- [Timeline](/components/timeline/)
- [Dock](/components/dock/)
- [Sidebar](/components/sidebar/)
- [NavigationMenu](/components/navigation-menu/)
- [Menubar](/components/menubar/)
- [TreeNavigation](/components/tree-navigation/)
- [OverflowList](/components/overflow-list/)
- [EditableTabs](/components/editable-tabs/)
