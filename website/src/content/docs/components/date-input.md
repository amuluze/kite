---
title: DateInput 日期输入
description: 绑定字符串信号的 YYYY-MM-DD 日期输入：内联校验、Min/Max 范围与方向键按天步进。
---

`DateInput(value, opts)` 创建绑定到字符串信号的单行日期输入，采用严格 `YYYY-MM-DD` 格式；非空文本必须是真实日历日期且落在可选 `Min`/`Max` 闭区间内，非法输入会在输入下方显示内联错误文本（默认 `Invalid date (YYYY-MM-DD)`，可覆盖），不会丢弃正在编辑的文本。空值默认合法（`Required: true` 时空值为错误）。`DateInput` 与 `DateInputOptions` 已纳入 `main` 的 G8 稳定 API 基线（在 `v1.3.0` tag 之后的 `main` 转正，`v1.3.0` tag 中仍为 `Experimental:`）。

[页面 API 源码（ui/dateinput.go）](https://github.com/amuluze/kite/blob/main/ui/dateinput.go)

## 示例

```go
since := ui.NewSignal("")
ui.DateInput(since, ui.DateInputOptions{
	Placeholder:    "起始日期 YYYY-MM-DD",
	InvalidMessage: "日期格式应为 YYYY-MM-DD",
}).Key("since-date").Width(200)
```

带闭区间限制：

```go
day := ui.NewSignal("2026-01-15")
ui.DateInput(day, ui.DateInputOptions{Min: "2026-01-01", Max: "2026-12-31", Required: true})
```

## 校验与键盘

- **严格格式**：只接受零填充 `YYYY-MM-DD`（拒绝 `2026-1-2`、`2026-02-30`、`2023-02-29` 等）；`Min`/`Max` 非空时构造期严格校验，畸形或 `Min > Max` 会 panic。
- **错误展示**：非法状态下在输入下方显示 `InvalidMessage` 文本（`Foreground(ThemeError)`），合法时隐藏；输入本身保留用户文本以便继续编辑。
- **方向键步进**：输入聚焦且 `value` 为合法日期时，`Up` 增加一天、`Down` 减少一天（跨月/跨年正确），有 `Min`/`Max` 时夹取到边界；空值或非法日期不消费按键也不写值。
- **绑定**：`value` 为 `nil` 时使用内部空信号；返回节点是包含输入与错误行（Gap 4）的 `Column`，可对其链式 `.Key(...)`、`.Width(...)` 等；错误与校验状态由内部信号驱动，不产生 Tester 诊断误报。

## API

### 函数与类型

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| DateInput | `func DateInput(value *Signal[string], opts ...DateInputOptions) *Node` | 创建 `YYYY-MM-DD` 日期输入；仅读取第一个 options。 |
| DateInputOptions | `type DateInputOptions struct { Placeholder string; Min string; Max string; Required bool; InvalidMessage string }` | 占位符默认 `YYYY-MM-DD`；`Min`/`Max` 为闭区间；`Required` 时禁止空值；`InvalidMessage` 覆盖内联错误文案。 |

## 相关组件

- [TextInput 输入框](/components/text-input/)
- [FormField 表单字段](/components/form-field/)
- [Text 文本](/components/text/)
