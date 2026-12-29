---
title: "Transfer"
description: "高级输入（inputs）可选组件 Transfer。"
---

`Transfer` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.Transfer
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/collection.go](https://github.com/amuluze/kite/blob/main/ui/inputs/collection.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Transfer` | `func Transfer(items []string, target *ui.Signal[[]string], opts TransferOptions) *ui.Node` | Transfer renders a two-pane transfer control bound to target. Clicking a source or target row selects it; the move buttons transfer the selected item on click or Enter/Space. Target order follows the order of moves. |
