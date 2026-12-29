---
title: "Command"
description: "命令面板（command）可选组件 Command。"
---

`Command` 来自可选组件包 `github.com/amuluze/kite/ui/command`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/command/command.go](https://github.com/amuluze/kite/blob/main/ui/command/command.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [命令面板（command）概览](/components/package-command/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/command"

_ = command.Command
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Command` | `func Command(open *ui.Signal[bool], items []Item, opts Options) *ui.Node` | Command builds a modal command palette bound to open and scoped to the returned host node. It composes the core Dialog, TextInput, Scroll, Each and Show widgets publicly, so focus trapping/restoration, Escape and scrim close remain owned by the core Dialog. Enter, click, or AX press runs the selected item once and closes the palette; items are filtered case-insensitively by Label and Keywords, and empty input shows every item. |

## 相关组件

- [命令面板（command）概览](/components/package-command/)
