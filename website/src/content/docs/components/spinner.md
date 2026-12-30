---
title: "Spinner 加载中"
description: "反馈（feedback）可选组件 Spinner 加载中。"
---

`Spinner` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/feedback/spinner.go）](https://github.com/amuluze/kite/blob/main/ui/feedback/spinner.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [反馈（feedback）概览](/components/feedback/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/feedback"
)

ui.Column().Children(func() {
	feedback.Spinner(feedback.SpinnerOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Spinner` | `func Spinner(opts SpinnerOptions) *ui.Node` | Spinner renders a deterministic static spinner from a track and a fixed 270-degree accent arc. It never runs an animation loop or idle frame timer. |

### `SpinnerOptions`

SpinnerOptions configures a deterministic Spinner indicator.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Size` | `float64` | Size is the outer diameter in points. Zero, negative or NaN values use Metrics.ControlHeight. |
| `Thickness` | `float64` | Thickness is the stroke width in points. Zero, negative or NaN values use Metrics.SpaceXS and clamp to half of Size. |
| `Phase` | `float64` | Phase rotates the fixed 270-degree arc as a fraction of a full turn. It is wrapped modulo 1; NaN or infinite values fall back to 0. The phase is static for a given node (no animation loop). |
| `Label` | `string` | Label is the accessible label. Empty defaults to "Loading". |
| `Disabled` | `bool` | Disabled paints muted tokens and marks the indicator disabled in AX. |

## 相关组件

- [反馈（feedback）概览](/components/feedback/)
- [Alert 警告](/components/alert/)
- [Empty 空状态](/components/empty/)
- [Result 结果页](/components/result/)
- [Skeleton 骨架屏](/components/skeleton/)
- [ProgressRing 环形进度](/components/progress-ring/)
- [Indicator 角标](/components/indicator/)
