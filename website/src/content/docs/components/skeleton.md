---
title: "Skeleton"
description: "反馈（feedback）可选组件 Skeleton。"
---

`Skeleton` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/feedback"

_ = feedback.Skeleton
```

返回 [反馈（feedback）概览](/components/feedback/)。

源码：[ui/feedback/skeleton.go](https://github.com/amuluze/kite/blob/main/ui/feedback/skeleton.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Skeleton` | `func Skeleton(opts SkeletonOptions) *ui.Node` | Skeleton renders a static, measurable placeholder block using the SurfaceAlt theme token. It performs no animation and requests no frames. |
