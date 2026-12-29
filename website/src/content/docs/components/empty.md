---
title: "Empty"
description: "反馈（feedback）可选组件 Empty。"
---

`Empty` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/feedback/empty.go](https://github.com/amuluze/kite/blob/main/ui/feedback/empty.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [反馈（feedback）概览](/components/feedback/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/feedback"

_ = feedback.Empty
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Empty` | `func Empty(opts EmptyOptions) *ui.Node` | Empty renders a centered empty-state panel with an optional action button. No action button is rendered unless both ActionLabel and OnAction are provided. |

## 相关组件

- [反馈（feedback）概览](/components/feedback/)
- [Alert](/components/alert/)
- [Result](/components/result/)
- [Skeleton](/components/skeleton/)
- [Spinner](/components/spinner/)
- [ProgressRing](/components/progress-ring/)
- [Indicator](/components/indicator/)
