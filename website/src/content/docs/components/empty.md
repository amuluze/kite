---
title: "Empty 空状态"
description: "反馈（feedback）可选组件 Empty 空状态。"
---

`Empty` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/feedback/empty.go）](https://github.com/amuluze/kite/blob/main/ui/feedback/empty.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [反馈（feedback）概览](/components/feedback/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/feedback"
)

ui.Column().Children(func() {
	feedback.Empty(feedback.EmptyOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Empty` | `func Empty(opts EmptyOptions) *ui.Node` | Empty renders a centered empty-state panel with an optional action button. No action button is rendered unless both ActionLabel and OnAction are provided. |

### `EmptyOptions`

EmptyOptions configures an Empty placeholder state.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` | Title is the optional heading; an empty string omits it. |
| `Description` | `string` | Description is the optional supporting copy; an empty string omits it. |
| `ActionLabel` | `string` | ActionLabel is the optional action button label. The button renders only when both ActionLabel and OnAction are provided. |
| `OnAction` | `func()` | OnAction is invoked when the optional action button is activated. |
| `Disabled` | `bool` | Disabled disables the optional action button without hiding the copy. |

## 相关组件

- [反馈（feedback）概览](/components/feedback/)
- [Alert 警告](/components/alert/)
- [Result 结果页](/components/result/)
- [Skeleton 骨架屏](/components/skeleton/)
- [Spinner 加载中](/components/spinner/)
- [ProgressRing 环形进度](/components/progress-ring/)
- [Indicator 角标](/components/indicator/)
