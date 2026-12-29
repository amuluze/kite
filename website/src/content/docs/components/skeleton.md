---
title: "Skeleton"
description: "反馈（feedback）可选组件 Skeleton。"
---

`Skeleton` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/feedback/skeleton.go](https://github.com/amuluze/kite/blob/main/ui/feedback/skeleton.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [反馈（feedback）概览](/components/feedback/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/feedback"

_ = feedback.Skeleton
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Skeleton` | `func Skeleton(opts SkeletonOptions) *ui.Node` | Skeleton renders a static, measurable placeholder block using the SurfaceAlt theme token. It performs no animation and requests no frames. |

## 相关组件

- [反馈（feedback）概览](/components/feedback/)
- [Alert](/components/alert/)
- [Empty](/components/empty/)
- [Result](/components/result/)
- [Spinner](/components/spinner/)
- [ProgressRing](/components/progress-ring/)
- [Indicator](/components/indicator/)
