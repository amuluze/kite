---
title: "可选组件包：命令面板（command）"
description: "Kite 可选命令面板组件包 ui/command：Command 命令面板，支持过滤、键盘导航、禁用项与核心 Dialog/Popover 契约。"
---

`ui/command` 提供按需引入的命令面板，基于核心 `Dialog`/`Popover`、`TextInput` 与列表契约；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/command/doc.go](https://github.com/amuluze/kite/blob/main/ui/command/doc.go)

## 示例

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/command"
)

open := ui.NewSignal(false)
last := ui.NewSignal("尚未执行")
ui.Button("打开命令面板").OnClick(func() { open.Set(true) })
command.Command(open, []command.Item{
	{Label: "刷新数据", OnRun: func() { last.Set("刷新数据") }},
	{Label: "打开设置", OnRun: func() { last.Set("打开设置") }},
}, command.Options{Title: "命令面板"})
ui.Textf("最近执行: %s", last)
```

## 使用边界

- 面板开关由调用方 `open` 信号控制；关闭、Escape 与焦点圈定复用核心弹层契约，键盘上下移动会跳过禁用项。
- 命令项执行的是普通 `OnRun` 回调，不负责注册全局快捷键或操作系统菜单命令；全局快捷键与应用菜单项仍在 `App.SetMenu` 中配置。

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| Command | `Command`、`Item`、`Options` | 打开/关闭、过滤、上下键/Enter、禁用跳过与回调 |

## 相关组件

- [Command 组件条目](/components/command/)
- 相关核心与可选组件：[Dialog](/components/dialog/) · [Popover](/components/popover/) · [TextInput](/components/text-input/) · [DropdownMenu](/components/dropdown-menu/)
