---
title: "Spinner"
description: "反馈（feedback）可选组件 Spinner。"
---

`Spinner` 来自可选组件包 `github.com/amuluze/kite/ui/feedback`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/feedback/spinner.go](https://github.com/amuluze/kite/blob/main/ui/feedback/spinner.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [反馈（feedback）概览](/components/feedback/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/feedback"

_ = feedback.Spinner
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Spinner` | `func Spinner(opts SpinnerOptions) *ui.Node` | Spinner renders a deterministic static spinner from a track and a fixed 270-degree accent arc. It never runs an animation loop or idle frame timer. |

## 相关组件

- [反馈（feedback）概览](/components/feedback/)
- [Alert](/components/alert/)
- [Empty](/components/empty/)
- [Result](/components/result/)
- [Skeleton](/components/skeleton/)
- [ProgressRing](/components/progress-ring/)
- [Indicator](/components/indicator/)
