---
title: "InputGroup"
description: "高级输入（inputs）可选组件 InputGroup。"
---

`InputGroup` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.InputGroup
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/input_group.go](https://github.com/amuluze/kite/blob/main/ui/inputs/input_group.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `InputGroup` | `func InputGroup(opts InputGroupOptions, control func() *ui.Node, addons ...func()) *ui.Node` | InputGroup frames an input control with optional prefix/suffix text and trailing addon controls (typically buttons). control builds the main input inside the group builder so it participates in normal focus and editing. Clicking the prefix or suffix text returns focus to the control without disturbing its value or caret. |
