---
title: "Pagination 分页"
description: "导航（navigation）可选组件 Pagination 分页。"
---

`Pagination` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/navigation/pagination.go）](https://github.com/amuluze/kite/blob/main/ui/navigation/pagination.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/navigation"
)

ui.Column().Children(func() {
	navigation.Pagination(navigation.PaginationOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Pagination` | `func Pagination(opts PaginationOptions) *ui.Node` | Pagination renders page navigation controls: Previous and Next buttons, a button for each page, and a textual "Page X of Y" status. The current page is clamped into range, the first and last boundaries disable Previous and Next respectively, and the active page is marked by heavier weight plus an accessibility value of "current". |

### `PaginationOptions`

PaginationOptions configures a Pagination control.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `TotalPages` | `int` | TotalPages is the number of pages. Values below 1 are clamped to 1. |
| `Page` | `*ui.Signal[int]` | Page binds the current 1-based page to an external signal. When nil the component owns an internal signal initialized from DefaultPage. |
| `DefaultPage` | `int` | DefaultPage sets the initial page when Page is nil. Values are clamped to [1, TotalPages]. |
| `OnChange` | `func(page int)` | OnChange runs with the new page when the user changes it. |
| `Disabled` | `bool` | Disabled disables every pagination button. |
| `Label` | `string` | Label overrides the accessibility label of the pagination group. |
| `Key` | `string` | Key assigns a stable key prefix to the root and button nodes. |

## 相关组件

- [导航（navigation）概览](/components/navigation/)
- [Accordion 手风琴](/components/accordion/)
- [Collapsible 折叠面板](/components/collapsible/)
- [Anchor 锚点](/components/anchor/)
- [Breadcrumb 面包屑](/components/breadcrumb/)
- [Steps 步骤条](/components/steps/)
- [Timeline 时间轴](/components/timeline/)
- [Dock 面板停靠](/components/dock/)
- [Sidebar 侧边栏](/components/sidebar/)
- [NavigationMenu 导航菜单](/components/navigation-menu/)
- [Menubar 菜单栏](/components/menubar/)
- [TreeNavigation 树形导航](/components/tree-navigation/)
- [OverflowList 折叠列表](/components/overflow-list/)
- [EditableTabs 可编辑标签页](/components/editable-tabs/)
