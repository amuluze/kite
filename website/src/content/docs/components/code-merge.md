---
title: "CodeMerge 三方合并"
description: "代码（code）可选组件 CodeMerge 三方合并。"
---

`CodeMerge` / `MergeText` 来自可选组件包 `github.com/amuluze/kite/ui/code`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/code/merge.go）](https://github.com/amuluze/kite/blob/main/ui/code/merge.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [代码（code）概览](/components/code/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

### `CodeMerge`

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/code"
)

ui.Column().Children(func() {
	code.CodeMerge("", "", "")
})
```

### `MergeText`

```go
import "github.com/amuluze/kite/ui/code"

_ = code.MergeText("", "", "")
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `CodeMerge` | `func CodeMerge(base, current, incoming string, opts ...MergeOptions) *ui.Node` | CodeMerge returns a scrollable three-way merge view for base, current and incoming. Non-conflicting changes render with a "+" marker and success stripe, context lines with a muted space marker, and conflict blocks with warning styling and explicit "&lt;&lt;&lt;&lt;&lt;&lt;&lt; current", "\|\|\|\|\|\|\| base", "=======" and "&gt;&gt;&gt;&gt;&gt;&gt;&gt; incoming" markers. When MergeOptions.OnAccept is nil the view is read-only; when set, each conflict block also renders Accept current, Accept incoming and Accept both buttons whose clicks report the conflict index and choice to OnAccept. Identical inputs collapse to their shared content without conflicts; an empty merged result with non-empty inputs renders "Merged result is empty", while all-empty inputs render "No differences". The returned node is a vertically scrolling container. |
| `MergeText` | `func MergeText(base, current, incoming string) MergeResult` | MergeText performs a deterministic line-based three-way merge of base, current (ours) and incoming (theirs). Newlines are normalized to LF first. Same-input semantics are exact: if current and incoming match, the result is that text with no conflicts; if base matches current the result is incoming; if base matches incoming the result is current. Otherwise changes on non-overlapping base regions are auto-applied, identical overlapping changes are applied once, and overlapping different changes (including different insertions at the same base position) become conflict blocks. Empty text has zero lines; a trailing newline keeps the final empty line. |

### `MergeOptions`

MergeOptions configures CodeMerge.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Height` | `float64` | Height fixes the scroll viewport height in points; values &lt;= 0 use 240. |
| `OnAccept` | `func(conflict int, choice MergeChoice)` | OnAccept, when non-nil, makes conflict blocks render Accept current, Accept incoming and Accept both buttons that call it with the conflict index and chosen side. When nil conflict blocks render read-only markers. |

### `MergeResult`

MergeResult is the deterministic line-level result of MergeText. Lines contains every content line in merged order (conflict blocks appear as Base, Current then Incoming entries tagged with Conflict); Conflicts lists conflict blocks in order; Text is the clean merged text when Conflicts is empty, otherwise the diff3-style text with "&lt;&lt;&lt;&lt;&lt;&lt;&lt; current", "\|\|\|\|\|\|\| base", "=======", "&gt;&gt;&gt;&gt;&gt;&gt;&gt; incoming" markers.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Lines` | `[]MergeLine` | — |
| `Conflicts` | `[]MergeConflict` | — |
| `Text` | `string` | — |

#### 方法

| 方法 | 签名 | 说明 |
| --- | --- | --- |
| `Resolve` | `func (r MergeResult) Resolve(choices []MergeChoice) (string, bool)` | Resolve applies one MergeChoice per conflict in order and returns the resolved merged text. It reports false (and an empty string) when the number of choices does not equal len(Conflicts), when any choice is not MergeCurrent, MergeIncoming or MergeBoth, or when the result data is inconsistent. Resolve is valid for conflict-free results with zero choices. |

### `MergeChoice`

MergeChoice selects one side (or both) when resolving a conflict block.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `MergeChoice` | `type MergeChoice int` | MergeChoice selects one side (or both) when resolving a conflict block. |

### `MergeLine`

MergeLine is one content line in a MergeResult. Conflict is the zero-based conflict index, or -1 for non-conflict lines.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Kind` | `MergeLineKind` | — |
| `Text` | `string` | — |
| `Conflict` | `int` | — |

### `MergeConflict`

MergeConflict describes one overlapping region both sides changed differently. Base, Current and Incoming hold the normalized lines for the conflicted region in their respective side.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Index` | `int` | — |
| `Base` | `[]string` | — |
| `Current` | `[]string` | — |
| `Incoming` | `[]string` | — |

### `MergeLineKind`

MergeLineKind classifies one line in a three-way merge result.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `MergeLineKind` | `type MergeLineKind int` | MergeLineKind classifies one line in a three-way merge result. |

## 相关组件

- [代码（code）概览](/components/code/)
- [CodeDiff / ComputeDiff 代码差异](/components/code-diff/)
- [CodeEditor 代码编辑器](/components/code-editor/)
