---
title: "Collapsible 折叠面板"
description: "导航（navigation）可选组件 Collapsible 折叠面板。"
---

`Collapsible` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/navigation/collapsible.go）](https://github.com/amuluze/kite/blob/main/ui/navigation/collapsible.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/navigation"
)

ui.Column().Children(func() {
	navigation.Collapsible(navigation.CollapsibleOptions{}, func() {})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Collapsible` | `func Collapsible(opts CollapsibleOptions, content func()) *ui.Node` | Collapsible renders a collapsible section whose header button toggles conditionally mounted content. Content is mounted through ui.Show so closing the section detaches it and disposes every binding and cleanup registered by content. |

### `CollapsibleOptions`

CollapsibleOptions configures a Collapsible disclosure section.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` | Title is the visible header label. |
| `Open` | `*ui.Signal[bool]` | Open binds the expanded state to an external signal. When nil the component owns an internal boolean signal initialized from DefaultOpen. |
| `DefaultOpen` | `bool` | DefaultOpen sets the initial expanded state when Open is nil. |
| `Disabled` | `bool` | Disabled prevents pointer and keyboard toggling when true. |
| `Label` | `string` | Label overrides the accessibility label of the section group. |
| `Key` | `string` | Key assigns a stable key prefix to the root, header and content nodes. |

## 相关组件

- [导航（navigation）概览](/components/navigation/)
- [Accordion 手风琴](/components/accordion/)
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
- [OverflowList 折叠列表](/components/overflow-list/)
- [EditableTabs 可编辑标签页](/components/editable-tabs/)
