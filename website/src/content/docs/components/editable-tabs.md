---
title: "EditableTabs"
description: "导航（navigation）可选组件 EditableTabs。"
---

`EditableTabs` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.EditableTabs
```

返回 [导航（navigation）概览](/components/navigation/)。

源码：[ui/navigation/editable_tabs.go](https://github.com/amuluze/kite/blob/main/ui/navigation/editable_tabs.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `EditableTabs` | `func EditableTabs(tabs *ui.Signal[[]string], active *ui.Signal[string], opts EditableTabsOptions) *ui.Node` | EditableTabs renders a tab strip bound to tabs and active with inline rename (Enter commits, Escape cancels), active-tab close, and add-tab actions. Tab labels are kept unique and non-empty when renamed; closing the last tab leaves active empty. |
