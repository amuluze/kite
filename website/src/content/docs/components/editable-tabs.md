---
title: "EditableTabs 可编辑标签页"
description: "导航（navigation）可选组件 EditableTabs 可编辑标签页。"
---

`EditableTabs` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/navigation/editable_tabs.go）](https://github.com/amuluze/kite/blob/main/ui/navigation/editable_tabs.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/navigation"
)

tabs := ui.NewSignalFunc([]string{}, nil)
active := ui.NewSignal("")

ui.Column().Children(func() {
	navigation.EditableTabs(tabs, active, navigation.EditableTabsOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `EditableTabs` | `func EditableTabs(tabs *ui.Signal[[]string], active *ui.Signal[string], opts EditableTabsOptions) *ui.Node` | EditableTabs renders a tab strip bound to tabs and active with inline rename (Enter commits, Escape cancels), active-tab close, and add-tab actions. Tab labels are kept unique and non-empty when renamed; closing the last tab leaves active empty. |

### `EditableTabsOptions`

EditableTabsOptions configures an EditableTabs strip.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the accessible name of the tab strip. |
| `Disabled` | `bool` | Disabled disables tab selection, rename, close and add actions. |
| `Key` | `string` | Key optionally assigns a stable key prefix to tabs and actions. |
| `OnChange` | `func(tabs []string, active string)` | OnChange runs after selection, rename, close or add changes the tab state. |

## 相关组件

- [导航（navigation）概览](/components/navigation/)
- [Accordion 手风琴](/components/accordion/)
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
