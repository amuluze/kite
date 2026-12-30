---
title: "Command 命令面板"
description: "命令面板（command）可选组件 Command 命令面板。"
---

`Command` 来自可选组件包 `github.com/amuluze/kite/ui/command`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/command/command.go）](https://github.com/amuluze/kite/blob/main/ui/command/command.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [命令面板（command）概览](/components/package-command/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/command"
)

open := ui.NewSignal(false)

ui.Column().Children(func() {
	command.Command(open, []command.Item{}, command.Options{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Command` | `func Command(open *ui.Signal[bool], items []Item, opts Options) *ui.Node` | Command builds a modal command palette bound to open and scoped to the returned host node. It composes the core Dialog, TextInput, Scroll, Each and Show widgets publicly, so focus trapping/restoration, Escape and scrim close remain owned by the core Dialog. Enter, click, or AX press runs the selected item once and closes the palette; items are filtered case-insensitively by Label and Keywords, and empty input shows every item. |

### `Item`

Item describes one command in a Command palette.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the visible command title and primary filter text. |
| `Keywords` | `[]string` | Keywords are optional extra search terms matched case-insensitively alongside Label. |
| `Group` | `string` | Group is an optional section heading shown above grouped results. |
| `Shortcut` | `string` | Shortcut is an optional keyboard shortcut hint displayed at the row end. |
| `Disabled` | `bool` | Disabled marks the item as unavailable: it stays visible but is skipped by keyboard navigation and cannot be run. |
| `OnRun` | `func()` | OnRun runs when the command is activated via Enter, click, or AX press. |

### `Options`

Options configures a Command palette.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` | Title is rendered in the Dialog header when non-empty. |
| `Placeholder` | `string` | Placeholder is the input placeholder text (default "Type a command..."). |
| `EmptyText` | `string` | EmptyText is shown when no items match the query (default "No commands found"). |
| `InputLabel` | `string` | InputLabel is the input accessibility label (default "Command input"). |
| `Width` | `float64` | Width is the Dialog card width in points (&lt;= 0 defaults to 560). |
| `Height` | `float64` | Height optionally fixes the Dialog card height in points (&lt;= 0 natural). |
| `MaxListHeight` | `float64` | MaxListHeight caps the command list viewport height in points (&lt;= 0 defaults to 320). |
| `DisableEscape` | `bool` | DisableEscape keeps the palette open on Escape. |
| `DisableOutsideClose` | `bool` | DisableOutsideClose keeps the palette open on scrim presses. |
| `OnClose` | `func(ui.DialogCloseReason)` | OnClose runs at most once per opened instance, after open has been updated. |

## 相关组件

- [命令面板（command）概览](/components/package-command/)
