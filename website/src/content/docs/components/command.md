---
title: "Command"
description: "命令面板（command）可选组件 Command。"
---

`Command` 来自可选组件包 `github.com/amuluze/kite/ui/command`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/command"

_ = command.Command
```

返回 [命令面板（command）概览](/components/package-command/)。

源码：[ui/command/command.go](https://github.com/amuluze/kite/blob/main/ui/command/command.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Command` | `func Command(open *ui.Signal[bool], items []Item, opts Options) *ui.Node` | Command builds a modal command palette bound to open and scoped to the returned host node. It composes the core Dialog, TextInput, Scroll, Each and Show widgets publicly, so focus trapping/restoration, Escape and scrim close remain owned by the core Dialog. Enter, click, or AX press runs the selected item once and closes the palette; items are filtered case-insensitively by Label and Keywords, and empty input shows every item. |
