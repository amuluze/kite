---
title: "Timeline 时间轴"
description: "导航（navigation）可选组件 Timeline 时间轴。"
---

`Timeline` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/navigation/timeline.go）](https://github.com/amuluze/kite/blob/main/ui/navigation/timeline.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/navigation"
)

ui.Column().Children(func() {
	navigation.Timeline(navigation.TimelineOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Timeline` | `func Timeline(opts TimelineOptions) *ui.Node` | Timeline renders a non-interactive chronological list of events. Each event shows a colored status dot containing a glyph, plus a status text label mapped from ThemeAccent, ThemeSuccess, ThemeWarning and ThemeError. |

### `TimelineOptions`

TimelineOptions configures a Timeline event list.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Events` | `[]TimelineEvent` | Events lists timeline entries in display order. |
| `Label` | `string` | Label overrides the accessibility label of the timeline group. |
| `Key` | `string` | Key assigns a stable key prefix to the root and event nodes. |

### `TimelineEvent`

TimelineEvent describes one Timeline entry.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Time` | `string` | Time is the timestamp or date label. |
| `Title` | `string` | Title is the event headline. |
| `Description` | `string` | Description is optional supporting text. |
| `Status` | `TimelineStatus` | Status selects the semantic state. The zero value is TimelineAccent. |

### `TimelineStatus`

TimelineStatus selects a Timeline event state. Each status maps to a theme token and also renders a distinct glyph and text label so the state is never conveyed by color alone.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `TimelineStatus` | `type TimelineStatus uint8` | TimelineStatus selects a Timeline event state. Each status maps to a theme token and also renders a distinct glyph and text label so the state is never conveyed by color alone. |

## 相关组件

- [导航（navigation）概览](/components/navigation/)
- [Accordion 手风琴](/components/accordion/)
- [Collapsible 折叠面板](/components/collapsible/)
- [Anchor 锚点](/components/anchor/)
- [Breadcrumb 面包屑](/components/breadcrumb/)
- [Pagination 分页](/components/pagination/)
- [Steps 步骤条](/components/steps/)
- [Dock 面板停靠](/components/dock/)
- [Sidebar 侧边栏](/components/sidebar/)
- [NavigationMenu 导航菜单](/components/navigation-menu/)
- [Menubar 菜单栏](/components/menubar/)
- [TreeNavigation 树形导航](/components/tree-navigation/)
- [OverflowList 折叠列表](/components/overflow-list/)
- [EditableTabs 可编辑标签页](/components/editable-tabs/)
