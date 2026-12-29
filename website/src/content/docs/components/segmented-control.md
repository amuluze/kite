---
title: "SegmentedControl"
description: "高级输入（inputs）可选组件 SegmentedControl。"
---

`SegmentedControl` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.SegmentedControl
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/segmented_control.go](https://github.com/amuluze/kite/blob/main/ui/inputs/segmented_control.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `SegmentedControl` | `func SegmentedControl(options []string, selected *ui.Signal[string], opts SegmentedControlOptions) *ui.Node` | SegmentedControl returns a single-select segmented control bound to selected. Clicking a segment selects it; Left/Right arrows move selection and focus with wrapping, Home/End select the first/last segment, and Tab enters only the active segment. The group exposes AXRadioGroup/AXRadioButton roles. |
