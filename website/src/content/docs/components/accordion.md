---
title: "Accordion 手风琴"
description: "导航（navigation）可选组件 Accordion 手风琴。"
---

`Accordion` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/navigation/accordion.go）](https://github.com/amuluze/kite/blob/main/ui/navigation/accordion.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/navigation"
)

ui.Column().Children(func() {
	navigation.Accordion(navigation.AccordionOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Accordion` | `func Accordion(opts AccordionOptions) *ui.Node` | Accordion renders an accordion of collapsible sections with single-open or multi-open semantics. Header buttons participate in the Tab order, toggle with pointer click or Enter/Space, and Up/Down/Home/End move focus between enabled headers. |

### `AccordionOptions`

AccordionOptions configures an Accordion.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]AccordionItem` | Items lists the accordion sections in display order. |
| `Multiple` | `bool` | Multiple allows several sections to stay open at once. When false, opening a section closes the previously open one. |
| `DefaultOpen` | `[]string` | DefaultOpen lists item IDs expanded initially. Individual items may also set AccordionItem.DefaultOpen. Disabled items are ignored. |
| `OnChange` | `func(open []string)` | OnChange reports the open item IDs in item order after a toggle. |
| `Disabled` | `bool` | Disabled disables every section header. |
| `Label` | `string` | Label overrides the accessibility label of the accordion group. |
| `Key` | `string` | Key assigns a stable key prefix to the root and section nodes. |

### `AccordionItem`

AccordionItem describes one Accordion section.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `ID` | `string` | ID identifies the item in DefaultOpen and OnChange. An empty ID falls back to the item's zero-based index as a decimal string. |
| `Title` | `string` | Title is the header label. |
| `Content` | `func()` | Content builds the section body when expanded. It runs inside ui.Show, so its bindings and cleanups are released when the item collapses. |
| `Disabled` | `bool` | Disabled prevents toggling this section. |
| `DefaultOpen` | `bool` | DefaultOpen expands the section initially. |

## 相关组件

- [导航（navigation）概览](/components/navigation/)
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
- [OverflowList 折叠列表](/components/overflow-list/)
- [EditableTabs 可编辑标签页](/components/editable-tabs/)
