---
title: "Tour"
description: "浮层（overlay）可选组件 Tour。"
---

`Tour` 来自可选组件包 `github.com/amuluze/kite/ui/overlay`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/overlay/tour.go](https://github.com/amuluze/kite/blob/main/ui/overlay/tour.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [浮层（overlay）概览](/components/overlay/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/overlay"

_ = overlay.Tour
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Tour` | `func Tour(open *ui.Signal[bool], opts TourOptions) *ui.Node` | Tour mounts a modal multi-step guide bound to open and returns the host node to place in the layout. The host renders no visible content itself; the dialog card appears above page content while open is true. |

## 相关组件

- [浮层（overlay）概览](/components/overlay/)
- [AlertDialog](/components/alert-dialog/)
- [DropdownMenu](/components/dropdown-menu/)
- [Popconfirm](/components/popconfirm/)
- [HoverCard](/components/hover-card/)
