---
title: "CodeMerge"
description: "代码（code）可选组件 CodeMerge。"
---

`CodeMerge` / `MergeText` 来自可选组件包 `github.com/amuluze/kite/ui/code`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/code/merge.go](https://github.com/amuluze/kite/blob/main/ui/code/merge.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [代码（code）概览](/components/code/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/code"

_ = code.CodeMerge
_ = code.MergeText
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `CodeMerge` | `func CodeMerge(base, current, incoming string, opts ...MergeOptions) *ui.Node` | CodeMerge returns a scrollable three-way merge view for base, current and incoming. Non-conflicting changes render with a "+" marker and success stripe, context lines with a muted space marker, and conflict blocks with warning styling and explicit "<<<<<<< current", "\|\|\|\|\|\|\| base", "=======" and ">>>>>>> incoming" markers. When MergeOptions.OnAccept is nil the view is read-only; when set, each conflict block also renders Accept current, Accept incoming and Accept both buttons whose clicks report the conflict index and choice to OnAccept. Identical inputs collapse to their shared content without conflicts; an empty merged result with non-empty inputs renders "Merged result is empty", while all-empty inputs render "No differences". The returned node is a vertically scrolling container. |
| `MergeText` | `func MergeText(base, current, incoming string) MergeResult` | MergeText performs a deterministic line-based three-way merge of base, current (ours) and incoming (theirs). Newlines are normalized to LF first. Same-input semantics are exact: if current and incoming match, the result is that text with no conflicts; if base matches current the result is incoming; if base matches incoming the result is current. Otherwise changes on non-overlapping base regions are auto-applied, identical overlapping changes are applied once, and overlapping different changes (including different insertions at the same base position) become conflict blocks. Empty text has zero lines; a trailing newline keeps the final empty line. |

## 相关组件

- [代码（code）概览](/components/code/)
- [CodeDiff / ComputeDiff](/components/code-diff/)
- [CodeEditor](/components/code-editor/)
