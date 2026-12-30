---
title: "Anchor 锚点"
description: "导航（navigation）可选组件 Anchor 锚点。"
---

`Anchor` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/navigation/anchor.go）](https://github.com/amuluze/kite/blob/main/ui/navigation/anchor.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/navigation"
)

ui.Column().Children(func() {
	navigation.Anchor(navigation.AnchorOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Anchor` | `func Anchor(opts AnchorOptions) *ui.Node` | Anchor renders a page table-of-contents navigation list whose active entry is tracked by index. The active entry is marked by a filled glyph, heavier weight and accent styling, and exposes an accessibility value of "current". Pointer click, Enter/Space and Up/Down/Home/End select entries. |

### `AnchorOptions`

AnchorOptions configures an Anchor table-of-contents list.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]AnchorItem` | Items lists the entries in display order. |
| `Active` | `*ui.Signal[int]` | Active binds the selected index to an external signal. When nil the component owns an internal signal initialized from DefaultActive. |
| `DefaultActive` | `int` | DefaultActive sets the initial index when Active is nil. Values are clamped to the item range. |
| `OnSelect` | `func(index int, item AnchorItem)` | OnSelect runs with the selected index and item on click, keyboard selection, or accessibility press. |
| `Disabled` | `bool` | Disabled disables the whole list. |
| `Label` | `string` | Label overrides the accessibility label of the navigation group. |
| `Key` | `string` | Key assigns a stable key prefix to the root and entry nodes. |

### `AnchorItem`

AnchorItem describes one entry in a page table-of-contents list.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the visible entry text. |
| `Disabled` | `bool` | Disabled prevents selecting this entry. |

## 相关组件

- [导航（navigation）概览](/components/navigation/)
- [Accordion 手风琴](/components/accordion/)
- [Collapsible 折叠面板](/components/collapsible/)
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
