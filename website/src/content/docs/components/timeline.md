---
title: "Timeline"
description: "导航（navigation）可选组件 Timeline。"
---

`Timeline` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/navigation/timeline.go](https://github.com/amuluze/kite/blob/main/ui/navigation/timeline.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Timeline
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Timeline` | `func Timeline(opts TimelineOptions) *ui.Node` | Timeline renders a non-interactive chronological list of events. Each event shows a colored status dot containing a glyph, plus a status text label mapped from ThemeAccent, ThemeSuccess, ThemeWarning and ThemeError. |

## 相关组件

- [导航（navigation）概览](/components/navigation/)
- [Accordion](/components/accordion/)
- [Collapsible](/components/collapsible/)
- [Anchor](/components/anchor/)
- [Breadcrumb](/components/breadcrumb/)
- [Pagination](/components/pagination/)
- [Steps](/components/steps/)
- [Dock](/components/dock/)
- [Sidebar](/components/sidebar/)
- [NavigationMenu](/components/navigation-menu/)
- [Menubar](/components/menubar/)
- [TreeNavigation](/components/tree-navigation/)
- [OverflowList](/components/overflow-list/)
- [EditableTabs](/components/editable-tabs/)
