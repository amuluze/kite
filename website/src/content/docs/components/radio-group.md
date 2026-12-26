---
title: RadioGroup 单选组
description: 绑定字符串信号的互斥单选按钮组，支持 roving tabindex、循环方向键与 AX 单选角色。
---

`RadioGroup(options, selected)` 创建一组互斥的单选按钮，选中值即当前选中选项的字符串标签。它吸收系统设置面板常见的整组一个 Tab 停靠点模式（roving tabindex）：`Tab` 进入选中项，方向键在组内切换，再一次 `Tab` 离开整组。已从实验区转正纳入稳定 API（随 `v1.2.0` 正式生效，见[稳定性承诺与迁移](/docs/stability/)）。

[页面 API 源码（ui/radio.go）](https://github.com/amuluze/kite/blob/main/ui/radio.go)

## 示例

### 竖排与横排单选组

```go
size := ui.NewSignal("Medium")

ui.Column().Gap(12).Children(func() {
	ui.RadioGroup([]string{"Small", "Medium", "Large"}, size).RadioDirection(ui.Vertical)
	ui.Textf("Selected: %s", size).Foreground(ui.ThemeMuted)
})
```

```go
mode := ui.NewSignal("List")
ui.RadioGroup([]string{"List", "Grid"}, mode).RadioDirection(ui.Horizontal)
```

## 键盘与状态

| 按键 / 操作 | 行为 |
| --- | --- |
| 鼠标点击整行（圆点或标签） | 获得焦点并选中该项；点击已选中项**不会取消选中**。 |
| `Tab` / `Shift+Tab` | 每组只有一个 radio 在 Tab 链中（优先选中项；选中值不在 options 中时回退第一项），按 Tab 直接进出整组。 |
| `Up` / `Left` | 循环移动到上一个选项并选中、把焦点移到该项。 |
| `Down` / `Right` | 循环移动到下一个选项并选中、把焦点移到该项。 |
| `Home` / `End` | 选中第一项 / 最后一项并移动焦点。 |
| `Space` | 选中当前焦点所在项（不取消已有选中）。 |

## 视觉、主题与无障碍

- **指示器**：18 pt 圆形框（未选中填充 `Field`、1 pt `Border` 描边；选中填充 `Accent` 并绘制 `OnAccent` 内圆点），右侧以 `SpaceSM` 间距绘制 `FontSizeBody` 标签。聚焦且未禁用时在圆点外绘制 2 pt `Focus` 外环（不改变布局尺寸）；禁用态圆点与文字退化为 `Track`/`Muted`。
- **options 输入**：支持 `[]string`、`*Signal[[]string]`、`*Memo[[]string]`、`func() []string` 或 `nil`；其它非 nil 类型在构造时 panic。响应式源内容未变化时不重建行；选项变化时释放旧行绑定并重建行列表。外部 `selected.Set` 同步圆点与高亮 Tab 停靠位，但不会抢走键盘焦点。
- **选择信号**：`selected` 为 `nil` 时使用内部信号（点击依然能在界面上切换选中态）。`RadioDirection` 只接受 `Vertical`（默认）或 `Horizontal`，其它方向忽略；只作用于 RadioGroup。
- **无障碍**：容器角色为 `AXRadioGroup`，每行角色为 `AXRadioButton`，`Value` 为 `"1"`/`"0"`（`NumericValue`），AX `press` 动作与点击等价选中该项。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| RadioGroup | `func RadioGroup(options any, selected *Signal[string]) *Node` | 创建绑定字符串信号的互斥单选组。 |
| RadioDirection | `func (n *Node) RadioDirection(dir Direction) *Node` | 设置组内排列方向（Vertical/Horizontal）。 |

## 相关组件

- [Checkbox 复选框](/components/checkbox/)
- [Select 下拉选择](/components/select/)
- [FormField 表单字段](/components/form-field/)
