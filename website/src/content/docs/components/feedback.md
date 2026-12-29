---
title: "可选组件包：反馈（feedback）"
description: "Kite 可选反馈组件包 ui/feedback：Alert、Empty、Result、Skeleton、Spinner、ProgressRing、Indicator，使用主题 token 与可访问语义。"
---

`ui/feedback` 是按需引入的可选反馈组件包。颜色只使用 `ui.Theme*` 语义 token，明暗主题一致；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/feedback/doc.go](https://github.com/amuluze/kite/blob/main/ui/feedback/doc.go)

## 示例

```go
import "github.com/amuluze/kite/ui/feedback"

feedback.Alert(feedback.AlertOptions{
	Title:       "构建完成",
	Description: "Alert、Result 与 ProgressRing 等反馈组件可按需引入。",
})
```

## 使用边界

- `Skeleton` 是静态占位块（不运行无限动画），`Spinner` 为确定性静态/受控加载指示器，不擅自启动后台帧循环。
- `Empty` 在未提供操作时不会渲染占位假按钮；`Indicator` 叠加状态点/计数徽标时不吞掉底层点击。

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| Alert | `Alert`、`AlertOptions`、`Kind` | 行内警示/状态提示，语义色映射主题 token |
| Empty | `Empty`、`EmptyOptions` | 空状态展示，无操作时不渲染假按钮 |
| Result | `Result`、`ResultOptions` | 结果状态页（成功/失败等）与操作 |
| Skeleton | `Skeleton`、`SkeletonOptions` | 静态占位块，不运行无限动画 |
| Spinner | `Spinner`、`SpinnerOptions` | 确定性静态/受控加载指示器 |
| ProgressRing | `ProgressRing`、`ProgressRingOptions` | 绑定数值源的环形进度，边界夹取 |
| Indicator | `Indicator`、`IndicatorOptions` | 叠加状态点/计数徽标，不吞掉底层点击 |

## 相关组件

- [Alert](/components/alert/) · [Empty](/components/empty/) · [Result](/components/result/) · [ProgressRing](/components/progress-ring/) · [Indicator](/components/indicator/)
- 核心提示与进度：[Progress](/components/progress/) · [Toast](/components/toast/)
