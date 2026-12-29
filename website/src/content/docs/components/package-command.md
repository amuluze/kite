---
title: "可选组件包：命令面板（command）"
description: "Kite 可选命令面板组件包 ui/command：Command 命令面板，支持过滤、键盘导航、禁用项与核心 Dialog/Popover 契约。"
---

`ui/command` 提供按需引入的命令面板，基于核心 `Dialog`/`Popover`、`TextInput` 与列表契约；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/command/doc.go](https://github.com/amuluze/kite/blob/main/ui/command/doc.go)

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| Command | `Command`、`Item`、`Options` | 打开/关闭、过滤、上下键/Enter、禁用跳过与回调 |
