---
title: "Questionnaire"
description: "高级输入（inputs）可选组件 Questionnaire。"
---

`Questionnaire` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.Questionnaire
```

返回 [高级输入（inputs）概览](/components/inputs/)。

源码：[ui/inputs/collection.go](https://github.com/amuluze/kite/blob/main/ui/inputs/collection.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Questionnaire` | `func Questionnaire(questions []QuestionnaireQuestion, opts QuestionnaireOptions) *ui.Node` | Questionnaire renders questions with single-choice or multi-choice answers and a submit button. Required unanswered questions keep submit disabled; on submit the collected answers are passed to OnSubmit with copied slices. |
