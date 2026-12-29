---
title: "可选组件包：代码展示与编辑（code）"
description: "Kite 可选代码组件包 ui/code：CodeDiff、CodeMerge、CodeEditor、ComputeDiff、MergeText，纯 Go 行级差异/合并与基于核心 TextArea 的编辑器。"
---

`ui/code` 提供按需引入的代码差异、三方合并与代码编辑器包装，使用等宽字体和主题语义 token；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/code/doc.go](https://github.com/amuluze/kite/blob/main/ui/code/doc.go)

## 示例

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/code"
)

source := ui.NewSignal("package main\n")
code.CodeEditor(source, code.EditorOptions{Height: 160, Label: "源码"})
code.CodeDiff("alpha\nbeta", "alpha\ngamma", code.DiffOptions{Height: 120})
```

## 使用边界

- `CodeEditor` 是基于核心 `TextArea` 的等宽、`NoWrap` 与行号槽包装：编辑、选区、撤销/重做与 IME 由 `TextArea` 提供，支持 `ReadOnly`、`Disabled` 与 `OnSubmit`（Cmd/Ctrl+Enter）；**不含语法高亮或 LSP**。
- `ComputeDiff`/`CodeDiff` 是行级 diff（Myers 编辑距离超过 2000 时回退为有界整段替换以控制内存），`MergeText`/`CodeMerge` 为三方文本合并与冲突标记，均非字符级或 AST 级合并。

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| CodeDiff / ComputeDiff | `CodeDiff`、`ComputeDiff`、`DiffLine`、`DiffLineKind`、`DiffOptions` | 行级差异计算与可滚动差异视图 |
| CodeMerge / MergeText | `CodeMerge`、`MergeText`、`MergeResult`、`MergeLine`、`MergeLineKind`、`MergeConflict`、`MergeChoice`、`MergeOptions` | 三方合并计算、冲突标记与接受回调 |
| CodeEditor | `CodeEditor`、`EditorOptions`、`EditorInputKey` | 基于核心 `TextArea` 的等宽编辑、行号、只读/禁用包装 |

## 相关组件

- [CodeEditor](/components/code-editor/) · [CodeDiff](/components/code-diff/) · [CodeMerge](/components/code-merge/)
- 底层文本输入：[TextArea](/components/textarea/)
