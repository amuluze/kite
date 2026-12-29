---
title: "可选组件包：Markdown（markdown）"
description: "Kite 可选 Markdown 渲染组件包 ui/markdown：Markdown 支持标题、段落、强调、列表、引用、代码块、行内代码与链接。"
---

`ui/markdown` 提供纯 Go 的轻量 Markdown 解析与渲染，不引入第三方依赖；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/markdown/doc.go](https://github.com/amuluze/kite/blob/main/ui/markdown/doc.go)

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| Markdown | `Markdown`、`Options` | 静态/响应式 Markdown 文档渲染，支持链接回调与核心 URL 打开策略 |
