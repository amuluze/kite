---
title: "SplitButton"
description: "高级输入（inputs）可选组件 SplitButton。"
---

`SplitButton` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.SplitButton
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/split_button.go](https://github.com/amuluze/kite/blob/main/ui/inputs/split_button.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `SplitButton` | `func SplitButton(label string, onAction func(), actions []SplitButtonAction, opts SplitButtonOptions) *ui.Node` | SplitButton returns a primary action button joined to a dropdown trigger. The menu is rendered with the public Popover contract; activating an enabled item closes the menu and runs its callback. The trigger opens the menu on click, Enter/Space or Down arrow, and Escape/outside presses close it. |
