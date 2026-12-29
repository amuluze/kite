---
title: "Upload"
description: "高级输入（inputs）可选组件 Upload。"
---

`Upload` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.Upload
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/collection.go](https://github.com/amuluze/kite/blob/main/ui/inputs/collection.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Upload` | `func Upload(opts UploadOptions) *ui.Node` | Upload renders a file drop zone with an optional browse action. Dropped files are recorded in a local list and reported through OnDrop; keyboard activation of the zone invokes OnBrowse. The node uses the core file-drop target contract so disabled zones ignore drops. |
