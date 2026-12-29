---
title: "DropdownMenu"
description: "浮层（overlay）可选组件 DropdownMenu。"
---

`DropdownMenu` 来自可选组件包 `github.com/amuluze/kite/ui/overlay`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/overlay"

_ = overlay.DropdownMenu
```

返回 [浮层（overlay）概览](/components/overlay/)。

源码：[ui/overlay/dropdown_menu.go](https://github.com/amuluze/kite/blob/main/ui/overlay/dropdown_menu.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `DropdownMenu` | `func DropdownMenu(trigger *ui.Node, open *ui.Signal[bool], opts DropdownMenuOptions) *ui.Node` | DropdownMenu anchors a menu panel to trigger and returns trigger. If trigger is nil, an inert zero-size anchor node is created and returned for placement; if open is nil, an internal signal is created and trigger clicks toggle the menu. With a caller-supplied open signal, trigger activation is left to the caller unless ToggleOnClick is set. |
