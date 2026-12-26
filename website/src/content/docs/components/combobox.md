---
title: Combobox 可输入下拉
description: 单选可输入过滤下拉框：子串过滤、虚拟列表浮层、键盘导航与非模态外部点击关闭。
---

`Combobox(options, selected)` 返回一个可直接输入的单行输入框（本质为 `kindTextInput`，可正常使用 `.Width`、`.Placeholder`、`.Key`、`.Disabled`），下拉列表绘制在窗口级浮层中，不会被外层滚动容器裁剪。选项提交到 `selected` 字符串信号。`Combobox` 已纳入 G8 稳定 API 基线（随 `v1.3.0` 正式生效）。

[页面 API 源码（ui/combobox.go）](https://github.com/amuluze/kite/blob/main/ui/combobox.go)

## 示例

### 城市过滤选择

```go
city := ui.NewSignal("Shanghai")
ui.Combobox([]string{"Shanghai", "Shenzhen", "Suzhou", "Hangzhou", "Beijing", "Chengdu"}, city).
	Placeholder("输入城市名过滤").
	Width(240)
```

### 在表单字段中使用

```go
city := ui.NewSignal("Hangzhou")
ui.FormField("城市", ui.Combobox([]string{"Hangzhou", "Shanghai", "Suzhou"}, city).Width(220)).
	FieldHelp("支持输入关键字过滤，Enter 提交")
```

## 键盘与交互

| 操作 | 行为 |
| --- | --- |
| 点击右侧箭头热区（末 24 pt） | 打开 / 关闭下拉列表，焦点保持在输入框；箭头图标随开关上下翻转。点击箭头区不会移动文本光标。 |
| 点击文本区 | 正常聚焦并定位光标，**不**主动开关下拉。 |
| 输入文字 / 退格 | 按不区分大小写的子串过滤 options（保持原顺序），若未打开则自动打开列表，高亮第 0 项并滚回顶部；过滤为空时浮层显示 `No matches` 占位行。 |
| 下拉关闭时 `Down` / `Up` | 打开下拉并显示全部选项，初始高亮当前选中项（不在列表中为第 0 项）。 |
| 下拉打开时 `Down` / `Up` | 在过滤结果中移动高亮（首尾夹紧不循环，焦点留在输入框），列表自动 `EnsureVisible` 滚动露出。移动高亮**不会**立即写入 `selected`。 |
| `Enter` | 提交当前高亮项；高亮无效时若输入文本与某选项大小写不敏感精确相等则提交首个匹配项；随后关闭浮层。最后若用户挂了 `.OnSubmit` 回调会被调用一次。 |
| 鼠标点击下拉行 | 按下即提交该行对应选项并关闭浮层，焦点回到输入框。重复 label 的选项按原始下标区分 key。 |
| `Escape`（打开时） | 关闭浮层，放弃未提交输入并把文本恢复为 `selected` 当前值；焦点保留在输入框。 |
| `Escape`（关闭时） | 不拦截，按输入框默认行为失焦。 |
| 点击浮层外区域 | 关闭浮层、恢复输入文本到 `selected` 值；这次点击**继续传递**给外部被点控件（非模态，不拦截外部按钮点击）。窗口失焦同样关闭并恢复文本。 |

## 数据、外观与边界

- **选中显示**：初始输入文本取 `selected` 当前值；若 `selected` 不在 options 中也原样显示其字符串，**不会**像 `Select` 那样回退首项显示或要求首项匹配。下拉关闭时外部 `selected.Set` 会同步输入文本（不触发打开浮层）。`selected` 传 `nil` 时使用内部信号。
- **浮层视觉**：圆角取 `Metrics.RadiusLarge`（10 pt），1 pt `ThemeBorder` 边框、`ThemeSurface` 背景，行高默认 `Metrics.RowHeight`（`SetTheme` 改 RowHeight/RadiusLarge 后打开的浮层跟随更新）。最多显示 7 行，超出后内部虚拟滚动；浮层宽度取 `max(输入框宽, 160)` 且不超过窗口宽，优先在下方 4 pt 处显示，下方不足时翻到上方并夹取在窗口内。浮层在输入框禁用或随 `Show` 移除时自动关闭清理。
- **options**：支持 `[]string`、`*Signal[[]string]`、`*Memo[[]string]`、`func() []string` 或 `nil`；其它非 nil 类型 panic。
- **边界**：本版只支持从 options 中选择提交（自由文本未匹配时不会作为新值写入 `selected`，只会保留在输入中直到下次关闭恢复）；暂不支持多选与分组表头。无障碍上输入框为 `AXTextField`，浮层选项通过 `AXList`/`AXRow` 暴露。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Combobox | `func Combobox(options any, selected *Signal[string]) *Node` | 创建可输入过滤的单选下拉输入框。 |

## 相关组件

- [Select 下拉选择](/components/select/)
- [TextInput 输入框](/components/text-input/)
- [FormField 表单字段](/components/form-field/)
