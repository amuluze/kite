---
title: "Steps"
description: "导航（navigation）可选组件 Steps。"
---

`Steps` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Steps
```

返回 [导航（navigation）概览](/components/navigation/)。

源码：[ui/navigation/steps.go](https://github.com/amuluze/kite/blob/main/ui/navigation/steps.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Steps` | `func Steps(opts StepsOptions) *ui.Node` | Steps renders a step sequence indicator derived from the current index: steps before current are done, the current step is active, and later steps are pending. Each state is distinguished by glyph, status text, weight and color, and exposed through accessibility values. Click, Enter/Space and Left/Right/Up/Down/Home/End update the bound current index. |
