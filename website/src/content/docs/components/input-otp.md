---
title: "InputOTP"
description: "高级输入（inputs）可选组件 InputOTP。"
---

`InputOTP` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.InputOTP
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/input_otp.go](https://github.com/amuluze/kite/blob/main/ui/inputs/input_otp.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `InputOTP` | `func InputOTP(value *ui.Signal[string], opts InputOTPOptions) *ui.Node` | InputOTP returns a fixed-length one-time-code input bound to value. Each cell holds one filtered character; typing or pasting multiple characters distributes them across the following cells, and focus advances as cells are filled. Backspace on an empty cell clears and returns to the previous cell, while arrow keys and Home/End move between cells. External writes to value synchronize cells without moving focus. |
