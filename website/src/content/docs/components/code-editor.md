---
title: "CodeEditor 代码编辑器"
description: "代码（code）可选组件 CodeEditor 代码编辑器。"
---

`CodeEditor` 来自可选组件包 `github.com/amuluze/kite/ui/code`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/code/editor.go）](https://github.com/amuluze/kite/blob/main/ui/code/editor.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [代码（code）概览](/components/code/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/code"
)

value := ui.NewSignal("")

ui.Column().Children(func() {
	code.CodeEditor(value)
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `CodeEditor` | `func CodeEditor(value *ui.Signal[string], opts ...EditorOptions) *ui.Node` | CodeEditor returns a real code editor node built on the core ui.TextArea bound to value. When value is nil an internal signal is used. The wrapped TextArea has Monospace and NoWrap enabled, with the code font size, row line height and theme colors; a scrollable viewport hosts a line number gutter beside it so gutter and code scroll together (the TextArea itself fills the content height, so vertical wheel scrolling and ScrollTo act on the returned Scroll; long lines still scroll horizontally inside the TextArea). Editing, undo/redo, selection and IME stay in the core TextArea. ReadOnly blocks mutating keys and AX setValue while preserving navigation and copy; Disabled disables the subtree. Line numbers rebuild deterministically from the bound signal's line count. The returned node is a vertically scrolling container. |

### `EditorOptions`

EditorOptions configures CodeEditor.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Height` | `float64` | Height fixes the scroll viewport height in points; values &lt;= 0 use 240. |
| `HideLineNumbers` | `bool` | HideLineNumbers omits the line number gutter. |
| `ReadOnly` | `bool` | ReadOnly blocks edits (typing, paste, cut, delete, undo/redo and AX setValue) while keeping focus, caret movement, selection and copy. |
| `Disabled` | `bool` | Disabled disables the whole editor: no focus, input or AX actions, and content paints muted. |
| `Placeholder` | `string` | Placeholder is passed to the wrapped TextArea. |
| `Label` | `string` | Label sets the TextArea accessibility label; empty uses "Code editor". |
| `OnSubmit` | `func()` | OnSubmit is called on Cmd/Ctrl+Enter inside the wrapped TextArea. |

## 相关组件

- [代码（code）概览](/components/code/)
- [CodeDiff / ComputeDiff 代码差异](/components/code-diff/)
- [CodeMerge / MergeText 三方合并](/components/code-merge/)
