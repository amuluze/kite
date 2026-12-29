---
title: "InputTag"
description: "高级输入（inputs）可选组件 InputTag。"
---

`InputTag` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.InputTag
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/input_tag.go](https://github.com/amuluze/kite/blob/main/ui/inputs/input_tag.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `InputTag` | `func InputTag(value *ui.Signal[[]string], opts InputTagOptions) *ui.Node` | InputTag returns a tag editor bound to value. Pressing Enter in the draft field adds the trimmed text when it is valid; each chip has a remove button. Blank input is cleared without adding a tag and invalid additions leave the bound value unchanged. |
