---
title: "可选组件包：导航（navigation）"
description: "Kite 可选导航组件包 ui/navigation：Accordion、Collapsible、Anchor、Breadcrumb、Pagination、Steps、Timeline、OverflowList、Sidebar、NavigationMenu、Menubar、EditableTabs、Dock、TreeNavigation。"
---

`ui/navigation` 提供按需引入的导航、页面结构与窗口内菜单组件。窗口内 `Menubar` 与 macOS 原生 `App.SetMenu` 不同；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/navigation/doc.go](https://github.com/amuluze/kite/blob/main/ui/navigation/doc.go)

## 示例

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/navigation"
)

navigation.Collapsible(navigation.CollapsibleOptions{
	Title: "可选折叠区", DefaultOpen: true,
}, func() {
	ui.Text("内容由核心 Show 挂载并在折叠时释放。").FontSize(12)
})
```

## 使用边界

- 窗口内 `Menubar` 是绘制在应用窗口中的组件菜单栏；macOS 屏幕顶部原生应用菜单栏仍使用 `App.SetMenu` / `DefaultMainMenu`。
- `Collapsible`/`Accordion` 折叠关闭时释放内容绑定；`TreeNavigation` 基于核心 `Tree` 构建层级导航。

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| Accordion / Collapsible | `Accordion`、`AccordionItem`、`AccordionOptions`、`Collapsible`、`CollapsibleOptions` | 可折叠内容区，关闭时释放绑定 |
| Anchor | `Anchor`、`AnchorItem`、`AnchorOptions` | 页面目录/锚点导航 |
| Breadcrumb | `Breadcrumb`、`BreadcrumbItem`、`BreadcrumbOptions` | 面包屑路径 |
| Pagination | `Pagination`、`PaginationOptions` | 分页导航与边界夹取 |
| Steps | `Steps`、`StepItem`、`StepsOptions` | 步骤条与当前步状态 |
| Timeline | `Timeline`、`TimelineEvent`、`TimelineStatus`、`TimelineOptions` | 时间线事件列表 |
| OverflowList | `OverflowList`、`OverflowListItem`、`OverflowListOptions` | 溢出折叠列表与菜单 |
| Sidebar | `Sidebar`、`SidebarItem`、`SidebarOptions` | 垂直侧边导航栏 |
| NavigationMenu | `NavigationMenu`、`NavigationMenuItem`、`NavigationMenuOptions` | 水平导航菜单 |
| Menubar | `Menubar`、`MenubarMenu`、`MenubarItem`、`MenubarOptions` | 窗口内菜单栏与弹层菜单 |
| EditableTabs | `EditableTabs`、`EditableTabsOptions` | 可选中/重命名/关闭/新增标签 |
| Dock | `Dock`、`DockItem`、`DockOptions` | 水平图标停靠栏 |
| TreeNavigation | `TreeNavigation`、`TreeNavigationNode`、`TreeNavigationOptions` | 层级导航树（基于核心 Tree） |

## 相关组件

- [Collapsible](/components/collapsible/) · [Breadcrumb](/components/breadcrumb/) · [Pagination](/components/pagination/) · [Menubar](/components/menubar/) · [TreeNavigation](/components/tree-navigation/)
- 核心导航基础：[Tabs](/components/tabs/) · [Tree](/components/tree/)
