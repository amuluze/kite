---
title: "Breadcrumb 面包屑"
description: "导航（navigation）可选组件 Breadcrumb 面包屑。"
---

`Breadcrumb` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/navigation/breadcrumb.go）](https://github.com/amuluze/kite/blob/main/ui/navigation/breadcrumb.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/navigation"
)

ui.Column().Children(func() {
	navigation.Breadcrumb(navigation.BreadcrumbOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Breadcrumb` | `func Breadcrumb(opts BreadcrumbOptions) *ui.Node` | Breadcrumb renders a navigation breadcrumb trail of clickable segments separated by text. The current segment is rendered as static, semibold text with an accessibility value of "current"; disabled segments stay visible but do not respond to pointer or keyboard input. |

### `BreadcrumbOptions`

BreadcrumbOptions configures a Breadcrumb trail.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]BreadcrumbItem` | Items lists path segments from root to current page. |
| `Separator` | `string` | Separator is drawn between segments. It defaults to "/". |
| `OnSelect` | `func(index int, item BreadcrumbItem)` | OnSelect runs with the segment index and item when a clickable segment is activated. |
| `Disabled` | `bool` | Disabled disables every clickable segment. |
| `Label` | `string` | Label overrides the accessibility label of the breadcrumb group. |
| `Key` | `string` | Key assigns a stable key prefix to the root and segment nodes. |

### `BreadcrumbItem`

BreadcrumbItem describes one segment in a Breadcrumb trail.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the visible segment text. |
| `Current` | `bool` | Current marks the current-page segment. When no item is marked, the last item is treated as current. |
| `Disabled` | `bool` | Disabled prevents activating a non-current segment. |
| `OnClick` | `func()` | OnClick runs when a non-current, enabled segment is activated. |

## 相关组件

- [导航（navigation）概览](/components/navigation/)
- [Accordion 手风琴](/components/accordion/)
- [Collapsible 折叠面板](/components/collapsible/)
- [Anchor 锚点](/components/anchor/)
- [Pagination 分页](/components/pagination/)
- [Steps 步骤条](/components/steps/)
- [Timeline 时间轴](/components/timeline/)
- [Dock 面板停靠](/components/dock/)
- [Sidebar 侧边栏](/components/sidebar/)
- [NavigationMenu 导航菜单](/components/navigation-menu/)
- [Menubar 菜单栏](/components/menubar/)
- [TreeNavigation 树形导航](/components/tree-navigation/)
- [OverflowList 折叠列表](/components/overflow-list/)
- [EditableTabs 可编辑标签页](/components/editable-tabs/)
