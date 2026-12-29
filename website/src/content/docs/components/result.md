---
title: "Result"
description: "反馈（feedback）可选组件 Result。"
---

`Result` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/feedback/result.go](https://github.com/amuluze/kite/blob/main/ui/feedback/result.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [反馈（feedback）概览](/components/feedback/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/feedback"

_ = feedback.Result
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Result` | `func Result(opts ResultOptions) *ui.Node` | Result renders a centered result summary with a semantic kind label, optional title, optional description and an optional action button. No action button is rendered unless both ActionLabel and OnAction are set. |

## 相关组件

- [反馈（feedback）概览](/components/feedback/)
- [Alert](/components/alert/)
- [Empty](/components/empty/)
- [Skeleton](/components/skeleton/)
- [Spinner](/components/spinner/)
- [ProgressRing](/components/progress-ring/)
- [Indicator](/components/indicator/)
