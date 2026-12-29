---
title: "CodeEditor"
description: "代码（code）可选组件 CodeEditor。"
---

`CodeEditor` 来自可选组件包 `github.com/amuluze/kite/ui/code`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/code/editor.go](https://github.com/amuluze/kite/blob/main/ui/code/editor.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [代码（code）概览](/components/code/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/code"

_ = code.CodeEditor
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `CodeEditor` | `func CodeEditor(value *ui.Signal[string], opts ...EditorOptions) *ui.Node` | CodeEditor returns a real code editor node built on the core ui.TextArea bound to value. When value is nil an internal signal is used. The wrapped TextArea has Monospace and NoWrap enabled, with the code font size, row line height and theme colors; a scrollable viewport hosts a line number gutter beside it so gutter and code scroll together (the TextArea itself fills the content height, so vertical wheel scrolling and ScrollTo act on the returned Scroll; long lines still scroll horizontally inside the TextArea). Editing, undo/redo, selection and IME stay in the core TextArea. ReadOnly blocks mutating keys and AX setValue while preserving navigation and copy; Disabled disables the subtree. Line numbers rebuild deterministically from the bound signal's line count. The returned node is a vertically scrolling container. |

## 相关组件

- [代码（code）概览](/components/code/)
- [CodeDiff / ComputeDiff](/components/code-diff/)
- [CodeMerge / MergeText](/components/code-merge/)
