---
title: "Anchor"
description: "导航（navigation）可选组件 Anchor。"
---

`Anchor` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/navigation/anchor.go](https://github.com/amuluze/kite/blob/main/ui/navigation/anchor.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Anchor
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Anchor` | `func Anchor(opts AnchorOptions) *ui.Node` | Anchor renders a page table-of-contents navigation list whose active entry is tracked by index. The active entry is marked by a filled glyph, heavier weight and accent styling, and exposes an accessibility value of "current". Pointer click, Enter/Space and Up/Down/Home/End select entries. |

## 相关组件

- [导航（navigation）概览](/components/navigation/)
- [Accordion](/components/accordion/)
- [Collapsible](/components/collapsible/)
- [Breadcrumb](/components/breadcrumb/)
- [Pagination](/components/pagination/)
- [Steps](/components/steps/)
- [Timeline](/components/timeline/)
- [Dock](/components/dock/)
- [Sidebar](/components/sidebar/)
- [NavigationMenu](/components/navigation-menu/)
- [Menubar](/components/menubar/)
- [TreeNavigation](/components/tree-navigation/)
- [OverflowList](/components/overflow-list/)
- [EditableTabs](/components/editable-tabs/)
