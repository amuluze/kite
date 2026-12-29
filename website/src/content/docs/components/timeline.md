---
title: "Timeline"
description: "导航（navigation）可选组件 Timeline。"
---

`Timeline` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Timeline
```

返回 [导航（navigation）概览](/components/navigation/)。

源码：[ui/navigation/timeline.go](https://github.com/amuluze/kite/blob/main/ui/navigation/timeline.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Timeline` | `func Timeline(opts TimelineOptions) *ui.Node` | Timeline renders a non-interactive chronological list of events. Each event shows a colored status dot containing a glyph, plus a status text label mapped from ThemeAccent, ThemeSuccess, ThemeWarning and ThemeError. |
