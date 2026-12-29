---
title: "DropdownMenu"
description: "浮层（overlay）可选组件 DropdownMenu。"
---

`DropdownMenu` 来自可选组件包 `github.com/amuluze/kite/ui/overlay`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/overlay/dropdown_menu.go](https://github.com/amuluze/kite/blob/main/ui/overlay/dropdown_menu.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [浮层（overlay）概览](/components/overlay/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/overlay"

_ = overlay.DropdownMenu
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `DropdownMenu` | `func DropdownMenu(trigger *ui.Node, open *ui.Signal[bool], opts DropdownMenuOptions) *ui.Node` | DropdownMenu anchors a menu panel to trigger and returns trigger. If trigger is nil, an inert zero-size anchor node is created and returned for placement; if open is nil, an internal signal is created and trigger clicks toggle the menu. With a caller-supplied open signal, trigger activation is left to the caller unless ToggleOnClick is set. |

## 相关组件

- [浮层（overlay）概览](/components/overlay/)
- [AlertDialog](/components/alert-dialog/)
- [Popconfirm](/components/popconfirm/)
- [HoverCard](/components/hover-card/)
- [Tour](/components/tour/)
