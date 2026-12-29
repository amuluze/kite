---
title: "ExpandableText"
description: "展示与排版（display）可选组件 ExpandableText。"
---

`ExpandableText` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/display"

_ = display.ExpandableText
```

返回 [展示与排版（display）概览](/components/display/)。

源码：[ui/display/expandable.go](https://github.com/amuluze/kite/blob/main/ui/display/expandable.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ExpandableText` | `func ExpandableText(text string, opts ...ExpandableTextOptions) *ui.Node` | ExpandableText renders long text truncated to CollapsedLines with an accessible toggle button. |
