---
title: "Skeleton 骨架屏"
description: "反馈（feedback）可选组件 Skeleton 骨架屏。"
---

`Skeleton` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/feedback/skeleton.go）](https://github.com/amuluze/kite/blob/main/ui/feedback/skeleton.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [反馈（feedback）概览](/components/feedback/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/feedback"
)

ui.Column().Children(func() {
	feedback.Skeleton(feedback.SkeletonOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Skeleton` | `func Skeleton(opts SkeletonOptions) *ui.Node` | Skeleton renders a static, measurable placeholder block using the SurfaceAlt theme token. It performs no animation and requests no frames. |

### `SkeletonOptions`

SkeletonOptions configures a static Skeleton placeholder block.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Width` | `float64` | Width is the placeholder width in points. Zero, negative or NaN values use Metrics.SpaceLG * 6. |
| `Height` | `float64` | Height is the placeholder height in points. Zero, negative or NaN values use Metrics.SpaceMD. |
| `Radius` | `float64` | Radius is the corner radius in points. Zero, negative or NaN values use Metrics.RadiusSmall; chain .Radius(0) for square corners. |
| `Label` | `string` | Label is the accessible label. Empty defaults to "Loading". |
| `Disabled` | `bool` | Disabled marks the placeholder disabled in accessibility snapshots. |

## 相关组件

- [反馈（feedback）概览](/components/feedback/)
- [Alert 警告](/components/alert/)
- [Empty 空状态](/components/empty/)
- [Result 结果页](/components/result/)
- [Spinner 加载中](/components/spinner/)
- [ProgressRing 环形进度](/components/progress-ring/)
- [Indicator 角标](/components/indicator/)
