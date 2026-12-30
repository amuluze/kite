---
title: "ChartDownsample 图表降采样"
description: "图表与图形（chart）可选组件 ChartDownsample 图表降采样。"
---

`ChartDownsample` 来自可选组件包 `github.com/amuluze/kite/ui/chart`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/chart/downsample.go）](https://github.com/amuluze/kite/blob/main/ui/chart/downsample.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [图表与图形（chart）概览](/components/package-chart/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/chart"

_ = chart.ChartDownsample([]float64{}, 0)
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ChartDownsample` | `func ChartDownsample(values []float64, target int) []float64` | ChartDownsample reduces a very long numeric series to at most target samples. It is a pure, deterministic function: the first and last input samples are always preserved, and each interior bucket emits its minimum and maximum in original index order so peaks and troughs survive. Finite samples are preferred inside a bucket; NaN or infinite samples are ignored there, and a bucket with no finite sample emits one NaN. When target is 1 only the first sample is returned; target &lt;= 0 or an empty input returns nil. When the input already fits in target, a copy of values is returned unchanged. |

## 相关组件

- [图表与图形（chart）概览](/components/package-chart/)
- [Chart 图表](/components/chart/)
- [ChartArea 面积图](/components/chart-area/)
- [ChartBar 柱状图](/components/chart-bar/)
- [Graph 关系图谱](/components/graph/)
