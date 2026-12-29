---
title: "Collapsible"
description: "导航（navigation）可选组件 Collapsible。"
---

`Collapsible` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Collapsible
```

返回 [导航（navigation）概览](/components/navigation/)。

源码：[ui/navigation/collapsible.go](https://github.com/amuluze/kite/blob/main/ui/navigation/collapsible.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Collapsible` | `func Collapsible(opts CollapsibleOptions, content func()) *ui.Node` | Collapsible renders a collapsible section whose header button toggles conditionally mounted content. Content is mounted through ui.Show so closing the section detaches it and disposes every binding and cleanup registered by content. |
