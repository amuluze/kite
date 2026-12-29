---
title: "Breadcrumb"
description: "导航（navigation）可选组件 Breadcrumb。"
---

`Breadcrumb` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/navigation/breadcrumb.go](https://github.com/amuluze/kite/blob/main/ui/navigation/breadcrumb.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Breadcrumb
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Breadcrumb` | `func Breadcrumb(opts BreadcrumbOptions) *ui.Node` | Breadcrumb renders a navigation breadcrumb trail of clickable segments separated by text. The current segment is rendered as static, semibold text with an accessibility value of "current"; disabled segments stay visible but do not respond to pointer or keyboard input. |

## 相关组件

- [导航（navigation）概览](/components/navigation/)
- [Accordion](/components/accordion/)
- [Collapsible](/components/collapsible/)
- [Anchor](/components/anchor/)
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
