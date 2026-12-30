---
title: "CodeDiff 代码差异"
description: "代码（code）可选组件 CodeDiff 代码差异。"
---

`CodeDiff` / `ComputeDiff` 来自可选组件包 `github.com/amuluze/kite/ui/code`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/code/diff.go）](https://github.com/amuluze/kite/blob/main/ui/code/diff.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [代码（code）概览](/components/code/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

### `CodeDiff`

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/code"
)

ui.Column().Children(func() {
	code.CodeDiff("", "")
})
```

### `ComputeDiff`

```go
import "github.com/amuluze/kite/ui/code"

_ = code.ComputeDiff("", "")
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `CodeDiff` | `func CodeDiff(oldText, newText string, opts ...DiffOptions) *ui.Node` | CodeDiff returns a scrollable, read-only line-level diff view between oldText and newText. Rows use monospaced text, a leading stripe and marker ("-", "+", or space), optional old/new line number columns, and semantic theme tokens for light and dark themes. Identical empty inputs render a muted "No differences" row; identical non-empty inputs render their context lines. Very large inputs use the bounded fallback documented on ComputeDiff. The returned node is a vertically scrolling container. |
| `ComputeDiff` | `func ComputeDiff(oldText, newText string) []DiffLine` | ComputeDiff returns a deterministic minimal line-level diff between oldText and newText. CRLF and lone CR newlines are normalized to LF before splitting, empty text has zero lines, and a trailing newline keeps the final empty line. Changed runs list deletions before insertions. Very large edits (Myers edit distance above 2000) fall back to replacing all differing lines so memory stays bounded. |

### `DiffOptions`

DiffOptions configures CodeDiff.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Height` | `float64` | Height fixes the scroll viewport height in points; values &lt;= 0 use 240. |
| `HideLineNumbers` | `bool` | HideLineNumbers omits the old and new line number columns. |

### `DiffLine`

DiffLine is one line of a computed line-level diff. OldLine and NewLine are 1-based line numbers in the old and new text respectively; 0 means the line does not exist on that side.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Kind` | `DiffLineKind` | — |
| `OldLine` | `int` | — |
| `NewLine` | `int` | — |
| `Text` | `string` | — |

### `DiffLineKind`

DiffLineKind classifies one rendered line in a line-level diff.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `DiffLineKind` | `type DiffLineKind int` | DiffLineKind classifies one rendered line in a line-level diff. |

## 相关组件

- [代码（code）概览](/components/code/)
- [CodeEditor 代码编辑器](/components/code-editor/)
- [CodeMerge / MergeText 三方合并](/components/code-merge/)
