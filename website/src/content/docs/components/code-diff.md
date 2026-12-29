---
title: "CodeDiff"
description: "代码（code）可选组件 CodeDiff。"
---

`CodeDiff` / `ComputeDiff` 来自可选组件包 `github.com/amuluze/kite/ui/code`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/code/diff.go](https://github.com/amuluze/kite/blob/main/ui/code/diff.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [代码（code）概览](/components/code/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/code"

_ = code.CodeDiff
_ = code.ComputeDiff
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `CodeDiff` | `func CodeDiff(oldText, newText string, opts ...DiffOptions) *ui.Node` | CodeDiff returns a scrollable, read-only line-level diff view between oldText and newText. Rows use monospaced text, a leading stripe and marker ("-", "+", or space), optional old/new line number columns, and semantic theme tokens for light and dark themes. Identical empty inputs render a muted "No differences" row; identical non-empty inputs render their context lines. Very large inputs use the bounded fallback documented on ComputeDiff. The returned node is a vertically scrolling container. |
| `ComputeDiff` | `func ComputeDiff(oldText, newText string) []DiffLine` | ComputeDiff returns a deterministic minimal line-level diff between oldText and newText. CRLF and lone CR newlines are normalized to LF before splitting, empty text has zero lines, and a trailing newline keeps the final empty line. Changed runs list deletions before insertions. Very large edits (Myers edit distance above 2000) fall back to replacing all differing lines so memory stays bounded. |

## 相关组件

- [代码（code）概览](/components/code/)
- [CodeEditor](/components/code-editor/)
- [CodeMerge / MergeText](/components/code-merge/)
