---
title: "Steps 步骤条"
description: "导航（navigation）可选组件 Steps 步骤条。"
---

`Steps` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/navigation/steps.go）](https://github.com/amuluze/kite/blob/main/ui/navigation/steps.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [导航（navigation）概览](/components/navigation/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/navigation"
)

ui.Column().Children(func() {
	navigation.Steps(navigation.StepsOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Steps` | `func Steps(opts StepsOptions) *ui.Node` | Steps renders a step sequence indicator derived from the current index: steps before current are done, the current step is active, and later steps are pending. Each state is distinguished by glyph, status text, weight and color, and exposed through accessibility values. Click, Enter/Space and Left/Right/Up/Down/Home/End update the bound current index. |

### `StepsOptions`

StepsOptions configures a Steps sequence indicator.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Steps` | `[]StepItem` | Steps lists stages in order. |
| `Current` | `*ui.Signal[int]` | Current binds the zero-based current step index to an external signal. When nil the component owns an internal signal initialized from DefaultCurrent. |
| `DefaultCurrent` | `int` | DefaultCurrent sets the initial zero-based step when Current is nil. Values are clamped to the step range. |
| `OnChange` | `func(index int)` | OnChange runs with the new index when the current step changes. |
| `Disabled` | `bool` | Disabled disables the whole indicator. |
| `Vertical` | `bool` | Vertical stacks steps instead of laying them out horizontally. |
| `Label` | `string` | Label overrides the accessibility label of the steps group. |
| `Key` | `string` | Key assigns a stable key prefix to the root and step nodes. |

### `StepItem`

StepItem describes one stage in a Steps indicator.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` | Title is the stage name. |
| `Description` | `string` | Description is optional supporting text. |
| `Disabled` | `bool` | Disabled prevents selecting this stage. |

## 相关组件

- [导航（navigation）概览](/components/navigation/)
- [Accordion 手风琴](/components/accordion/)
- [Collapsible 折叠面板](/components/collapsible/)
- [Anchor 锚点](/components/anchor/)
- [Breadcrumb 面包屑](/components/breadcrumb/)
- [Pagination 分页](/components/pagination/)
- [Timeline 时间轴](/components/timeline/)
- [Dock 面板停靠](/components/dock/)
- [Sidebar 侧边栏](/components/sidebar/)
- [NavigationMenu 导航菜单](/components/navigation-menu/)
- [Menubar 菜单栏](/components/menubar/)
- [TreeNavigation 树形导航](/components/tree-navigation/)
- [OverflowList 折叠列表](/components/overflow-list/)
- [EditableTabs 可编辑标签页](/components/editable-tabs/)
