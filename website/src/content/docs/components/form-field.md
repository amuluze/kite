---
title: FormField 表单字段
description: 组合字段标签、控件、帮助文本与校验错误提示的纵向容器，统一消费 caption/间距 token。
---

`FormField(label, control)` 把标签、任意控件、可选帮助文本与可选错误信息按统一节奏纵向排列。错误不仅改颜色，还同时绘制独立 `!` 标记并写入控件的无障碍提示，符合“不只靠颜色区分状态”的基线。已从实验区转正纳入稳定 API（随 `v1.2.0` 正式生效，见[稳定性承诺与迁移](/docs/stability/)）。

[页面 API 源码（ui/formfield.go）](https://github.com/amuluze/kite/blob/main/ui/formfield.go)

## 示例

### 绑定信号的非空校验

```go
name := ui.NewSignal("")
email := ui.NewSignal("bad")

ui.Column().Width(320).Pad(16).Children(func() {
	ui.FormField("Name", ui.TextInput(name).FillWidth()).
		FieldHelp("Used as the display name").
		FieldError(func() string {
			if name.Get() == "" {
				return "Name is required."
			}
			return ""
		})
	ui.FormField("Email", ui.TextInput(email).FillWidth()).
		FieldError(func() string {
			if len(email.Get()) < 5 {
				return "Email address is too short."
			}
			return ""
		})
})
```

也可直接传入字符串、`func() string`、`*Signal[string]` 或 `*Memo[string]` 作为帮助或错误源：

```go
errText := ui.NewSignal("")
ui.FormField("Port", ui.TextInput(ui.NewSignal("8080"))).FieldError(errText)
// 事件处理中：errText.Set("Port must be between 1 and 65535.")
```

## 布局与样式 token

- **垂直结构**：`Column` 内依次为 caption 标签（`FontSizeCaption` = 12、`ThemeMuted`）、`control`（原样放入，不强制修改控件的 `Width` 或样式；需要控件铺满标签列宽时给控件链式 `.FillWidth()`）、条件显示的帮助行与错误行。行与行之间的 `Gap` 默认取 `Metrics.SpaceXS`（4 pt），FormField 默认下外边距 `MarginBottom` 取 `Metrics.SpaceLG`（24 pt）作为表单项之间的节奏。
- **Metric 联动与覆盖**：上述 Gap 与下外边距随 `SetTheme` 修改 Metrics 自动更新；如果你显式调用 `.Gap(...)` 或 `.Margin(...)`/`.MarginLTRB(...)`（如 `.Margin(0)`），显式声明优先、不会被 `SetTheme` 覆盖。
- **`control` 归属**：构造函数会把传入的 `control` 从构建时所在的外层容器中取出并放入 FormField 内部（避免在调用方的 `Row`/`Column` 中留下重复节点）；`control` 传 `nil` 也允许（只渲染标签与帮助/错误）。

## 帮助与校验错误行为

- **`FieldHelp(v)` / `FieldError(v)`**：`v` 支持 `string`、`func() string`、`*Signal[string]`、`*Memo[string]` 四种写法。值为空字符串时对应行隐藏，非空时显示。只作用于 FormField 创建的节点（其它节点调用无效果），`nil` 接收者安全忽略。
- **多次调用**：后一次 `.FieldHelp` / `.FieldError` 调用会取代前一次的绑定（内部按调用代次过滤旧信号回调），不会在多次链式调用时互相打架；所有内部 Effect 均随 FormField 所在 owner 释放。
- **错误呈现**：错误行由粗体 `!` 标记与精确错误消息 `Text` 并排组成（`Gap` 4 pt），两者均为 `FontSizeCaption` 与 `th.Error` 色（随主题明暗切换更新）。同时错误消息会写入 `control` 的 AX 提示（`Hint`），错误清空后恢复 `control` 原有的 AX 提示；`FieldError` **不覆盖**控件的背景色或边框色，也不阻止控件获得焦点或编辑——清除错误文本后即可恢复正常视觉。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| FormField | `func FormField(label string, control *Node) *Node` | 创建标签 + 控件 + 帮助/错误槽位的表单字段容器。 |
| FieldHelp | `func (n *Node) FieldHelp(help any) *Node` | 设置帮助文本源（string 或响应式字符串源），空串隐藏。 |
| FieldError | `func (n *Node) FieldError(err any) *Node` | 设置校验错误文本源并同步 AX Hint 与 `!` 错误行，空串清除。 |

## 相关组件

- [TextInput 输入框](/components/text-input/)
- [Combobox 可输入下拉](/components/combobox/)
- [RadioGroup 单选组](/components/radio-group/)
