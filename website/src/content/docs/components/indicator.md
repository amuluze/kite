---
title: "Indicator 角标"
description: "反馈（feedback）可选组件 Indicator 角标。"
---

`Indicator` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/feedback/indicator.go）](https://github.com/amuluze/kite/blob/main/ui/feedback/indicator.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [反馈（feedback）概览](/components/feedback/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/feedback"
)

ui.Column().Children(func() {
	feedback.Indicator(feedback.IndicatorOptions{}, func() {})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Indicator` | `func Indicator(opts IndicatorOptions, child func()) *ui.Node` | Indicator overlays a count badge or status dot on top of its child without creating a hit target: clicks over the badge pass through to the child underneath. |

### `IndicatorOptions`

IndicatorOptions configures an Indicator overlay badge.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Count` | `int` | Count is the notification count. Values &lt;= 0 omit the count badge. |
| `Max` | `int` | Max caps the displayed count; counts above Max render as "&lt;Max&gt;+". Values &lt;= 0 default to 99. |
| `Dot` | `bool` | Dot renders a status dot when Count &lt;= 0. A non-zero Count takes precedence over Dot. |
| `Kind` | `Kind` | Kind selects the status dot color token (default KindInfo). |
| `Label` | `string` | Label is the accessible label for the status dot. Empty defaults to "Status". |

### `Kind`

Kind selects the semantic tone used by feedback components.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `Kind` | `type Kind uint8` | Kind selects the semantic tone used by feedback components. |

## 相关组件

- [反馈（feedback）概览](/components/feedback/)
- [Alert 警告](/components/alert/)
- [Empty 空状态](/components/empty/)
- [Result 结果页](/components/result/)
- [Skeleton 骨架屏](/components/skeleton/)
- [Spinner 加载中](/components/spinner/)
- [ProgressRing 环形进度](/components/progress-ring/)
