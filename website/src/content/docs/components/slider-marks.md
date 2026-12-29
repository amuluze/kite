---
title: "SliderMarks"
description: "高级输入（inputs）可选组件 SliderMarks。"
---

`SliderMarks` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.SliderMarks
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/slider_marks.go](https://github.com/amuluze/kite/blob/main/ui/inputs/slider_marks.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `SliderMarks` | `func SliderMarks(value *ui.Signal[float64], min, max float64, marks []SliderMark, opts SliderMarksOptions) *ui.Node` | SliderMarks returns a core Slider bound to value with drawn tick marks at the given values and optional labels below the track. Marks outside [min, max] and non-finite values are ignored. Signal binding, keyboard, pointer and Disabled behavior are inherited from the public Slider control. |
