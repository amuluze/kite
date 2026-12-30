---
title: "Alert 警告"
description: "反馈（feedback）可选组件 Alert 警告。"
---

`Alert` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/feedback/alert.go）](https://github.com/amuluze/kite/blob/main/ui/feedback/alert.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [反馈（feedback）概览](/components/feedback/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/feedback"
)

ui.Column().Children(func() {
	feedback.Alert(feedback.AlertOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Alert` | `func Alert(opts AlertOptions) *ui.Node` | Alert renders a status banner with a semantic kind label, optional title and optional description. Its border and kind label use the ThemeAccent, ThemeSuccess, ThemeWarning or ThemeError token selected by Kind. |

### `AlertOptions`

AlertOptions configures an Alert banner.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Kind` | `Kind` | Kind selects the semantic tone and theme token (default KindInfo). |
| `Title` | `string` | Title is the optional heading. An empty string omits the heading. |
| `Description` | `string` | Description is the optional body text. An empty string omits the body. |

### `Kind`

Kind selects the semantic tone used by feedback components.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `Kind` | `type Kind uint8` | Kind selects the semantic tone used by feedback components. |

## 相关组件

- [反馈（feedback）概览](/components/feedback/)
- [Empty 空状态](/components/empty/)
- [Result 结果页](/components/result/)
- [Skeleton 骨架屏](/components/skeleton/)
- [Spinner 加载中](/components/spinner/)
- [ProgressRing 环形进度](/components/progress-ring/)
- [Indicator 角标](/components/indicator/)
