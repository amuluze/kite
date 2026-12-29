---
title: "可选组件包：Markdown（markdown）"
description: "Kite 可选 Markdown 渲染组件包 ui/markdown：Markdown 支持标题、段落、强调、列表、引用、代码块、行内代码与链接。"
---

`ui/markdown` 提供纯 Go 的轻量 Markdown 解析与渲染，不引入第三方依赖；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/markdown/doc.go](https://github.com/amuluze/kite/blob/main/ui/markdown/doc.go)

## 示例

```go
import "github.com/amuluze/kite/ui/markdown"

markdown.Markdown("## 更新摘要\n\n支持 **强调**、列表、`code` 行内代码与链接。")
```

## 使用边界

- 这是纯 Go 轻量 Markdown 子集渲染器，支持标题、段落、强调、列表、引用、代码块、行内代码与链接；未列出的完整 CommonMark/GFM 扩展语法不默认承诺支持。
- 不引入 HTML WebView 渲染，也不执行内嵌 HTML/脚本；链接点击遵循核心 URL 打开/回调策略。

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| Markdown | `Markdown`、`Options` | 静态/响应式 Markdown 文档渲染，支持链接回调与核心 URL 打开策略 |

## 相关组件

- [Markdown 组件条目](/components/markdown/)
- 富文本替代方案：[RichText](/components/rich-text/) · [Wrap](/components/wrap/)
