---
title: "SelectGroups"
description: "高级输入（inputs）可选组件 SelectGroups。"
---

`SelectGroups` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.SelectGroups
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/select_components.go](https://github.com/amuluze/kite/blob/main/ui/inputs/select_components.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `SelectGroups` | `func SelectGroups(groups []SelectGroup, selected *ui.Signal[string], opts SelectGroupsOptions) *ui.Node` | SelectGroups renders a grouped dropdown bound to selected. The trigger opens a Popover panel listing group headings and selectable rows; Up/Down/Home/End move the active row and Enter chooses it while the trigger keeps focus. |
