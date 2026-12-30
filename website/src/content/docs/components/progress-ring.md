---
title: "ProgressRing 环形进度"
description: "反馈（feedback）可选组件 ProgressRing 环形进度。"
---

`ProgressRing` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/feedback/progress_ring.go）](https://github.com/amuluze/kite/blob/main/ui/feedback/progress_ring.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [反馈（feedback）概览](/components/feedback/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/feedback"
)

ui.Column().Children(func() {
	feedback.ProgressRing(0)
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ProgressRing` | `func ProgressRing[V ui.NumberValue](value V, opts ...ProgressRingOptions) *ui.Node` | ProgressRing renders a circular progress indicator bound to value (int, float64, func, *ui.Signal or *ui.Memo). Values are clamped to [Min, Max] and updates repaint the Canvas-drawn track and arc. |

### `ProgressRingOptions`

ProgressRingOptions configures a circular ProgressRing.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Min` | `float64` | Min is the lower bound of the progress range (default 0). When Max and Min are both zero the range defaults to 0..100. |
| `Max` | `float64` | Max is the upper bound of the progress range (default 100 when Min and Max are both zero). If Max &lt; Min the bounds are swapped. |
| `Size` | `float64` | Size is the outer diameter in points. Zero, negative or NaN values use Metrics.ControlHeight * 2. |
| `Thickness` | `float64` | Thickness is the stroke width in points. Zero, negative or NaN values use Metrics.SpaceXS and clamp to half of Size. |
| `Label` | `string` | Label is the accessible label. Empty defaults to "Progress". |
| `Disabled` | `bool` | Disabled paints muted tokens and marks the ring disabled in AX. |

## 相关组件

- [反馈（feedback）概览](/components/feedback/)
- [Alert 警告](/components/alert/)
- [Empty 空状态](/components/empty/)
- [Result 结果页](/components/result/)
- [Skeleton 骨架屏](/components/skeleton/)
- [Spinner 加载中](/components/spinner/)
- [Indicator 角标](/components/indicator/)
