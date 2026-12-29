---
title: "可选组件包：代码展示与编辑（code）"
description: "Kite 可选代码组件包 ui/code：CodeDiff、CodeMerge、CodeEditor、ComputeDiff、MergeText，纯 Go 行级差异/合并与基于核心 TextArea 的编辑器。"
---

`ui/code` 提供按需引入的代码差异、三方合并与代码编辑器包装，使用等宽字体和主题语义 token；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/code/doc.go](https://github.com/amuluze/kite/blob/main/ui/code/doc.go)

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| CodeDiff / ComputeDiff | `CodeDiff`、`ComputeDiff`、`DiffLine`、`DiffLineKind`、`DiffOptions` | 行级差异计算与可滚动差异视图 |
| CodeMerge / MergeText | `CodeMerge`、`MergeText`、`MergeResult`、`MergeLine`、`MergeLineKind`、`MergeConflict`、`MergeChoice`、`MergeOptions` | 三方合并计算、冲突标记与接受回调 |
| CodeEditor | `CodeEditor`、`EditorOptions`、`EditorInputKey` | 基于核心 `TextArea` 的等宽编辑、行号、只读/禁用包装 |
