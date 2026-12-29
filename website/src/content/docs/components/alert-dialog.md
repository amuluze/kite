---
title: "AlertDialog"
description: "浮层（overlay）可选组件 AlertDialog。"
---

`AlertDialog` 来自可选组件包 `github.com/amuluze/kite/ui/overlay`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/overlay"

_ = overlay.AlertDialog
```

返回 [浮层（overlay）概览](/components/overlay/)。

源码：[ui/overlay/alert_dialog.go](https://github.com/amuluze/kite/blob/main/ui/overlay/alert_dialog.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `AlertDialog` | `func AlertDialog(open *ui.Signal[bool], opts AlertDialogOptions) *ui.Node` | AlertDialog mounts a modal confirmation or warning dialog bound to open and returns the host node to place in the layout. The host renders no visible content itself; the modal card appears above page content while open is true. |
