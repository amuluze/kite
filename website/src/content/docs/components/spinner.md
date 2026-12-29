---
title: "Spinner"
description: "反馈（feedback）可选组件 Spinner。"
---

`Spinner` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/feedback"

_ = feedback.Spinner
```

返回 [反馈（feedback）概览](/components/feedback/)。

源码：[ui/feedback/spinner.go](https://github.com/amuluze/kite/blob/main/ui/feedback/spinner.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Spinner` | `func Spinner(opts SpinnerOptions) *ui.Node` | Spinner renders a deterministic static spinner from a track and a fixed 270-degree accent arc. It never runs an animation loop or idle frame timer. |
