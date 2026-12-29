---
title: Splitter 分栏容器
description: 可拖拽与键盘调节的两栏分栏容器，支持最小栏宽、比例信号与原生调整光标。
---

`Splitter(dir, first, second, ratio)` 把区域分为左右（`Horizontal`）或上下（`Vertical`）两栏，中间由 9 pt 命中热区分隔条隔开，通过绑定 `ratio`（第一栏占扣除分隔条后主轴空间的比例）同步栏宽。已从实验区转正纳入稳定 API（随 `v1.2.0` 正式生效，见[稳定性承诺与迁移](/docs/stability/)）。

[页面 API 源码（ui/splitter.go）](https://github.com/amuluze/kite/blob/main/ui/splitter.go)

## 示例

### 左右双栏工作台

```go
ratio := ui.NewSignal(0.4)
left := ui.Column().Fill().Background(ui.ThemeSurface)
right := ui.Column().Fill()
ui.Splitter(ui.Horizontal, left, right, ratio).Fill().MinPane(120, 160)
```

### 上下分栏

```go
ratio := ui.NewSignal(0.6)
top := ui.Text("Preview").Pad(12)
bottom := ui.Text("Console").Pad(12)
ui.Splitter(ui.Vertical, top, bottom, ratio).Width(480).Height(300).MinPane(60, 60)
```

## 嵌套分栏（resizable）

`Splitter` 可相互嵌套组成任意多栏或横纵混合的可调整布局，因此可选组件映射中的 `resizable` 直接复用本组件，不新增独立 `Resizable` API。嵌套子分栏随父栏尺寸变化自动重排；每层独立持有比例信号、最小栏尺寸、拖拽、键盘与禁用语义，外层调整不会改写内层比例。

```go
outerRatio := ui.NewSignal(0.35)
innerRatio := ui.NewSignal(0.5)
left := ui.Splitter(ui.Vertical, ui.Text("Top"), ui.Text("Bottom"), innerRatio).MinPane(60, 60)
right := ui.Text("Right")
ui.Splitter(ui.Horizontal, left, right, outerRatio).Width(640).Height(320).MinPane(160, 200)
```

## 布局与比例

- **比例定义**：`ratio` 表示扣除 9 pt 分隔条后第一栏占主轴的比例（`0..1`）。外部写入 `ratio`（含超出 `[0,1]` 的值）会触发布局并按有效最小栏宽夹取**显示尺寸**，仅在拖拽或键盘调节时才把夹取后的有效比例写回 `ratio`。`ratio` 为 `nil` 时使用内部 `0.5` 信号。
- **最小栏尺寸**：默认两栏最小尺寸各为 48 pt，可用 `.MinPane(minFirst, minSecond)` 修改（负值归 0）。当可用主轴长度不足以放下两栏最小尺寸之和时，按比例空间不足的安全夹取规则分配，栏尺寸不会变成负数。
- **栏子节点尺寸**：分栏沿主轴直接放置两栏的外框（第一栏从 `cr.X` 起宽 `aMain`，分隔条占随后的 9 pt，第二栏占剩余宽度，交叉轴铺满内容区）。栏自身的 `Width`（横向分栏时）由分栏比例决定；在栏内部放带 `.Fill()` 的内容即可填满所在栏。`first` 或 `second` 传 `nil` 时允许作为空栏渲染。
- **自然尺寸**：未显式给定尺寸时，横向分栏自然宽为两栏自然宽之和加 9 pt、自然高取较高一栏；纵向分栏对调。
- **参数校验**：`dir` 只接受 `Horizontal` 或 `Vertical`，其它值构造时 panic；两栏传入同一非 nil 指针也 panic。

## 拖拽、键盘与无障碍

- **鼠标/触控板**：在分隔条 9 pt 热区按下即聚焦分隔条并更新比例，拖动过程中即使移出热区（指针捕获）也持续更新，释放结束。分隔条绘制 1 pt 分隔线，普通态为 `Border`，悬停、聚焦或拖拽时变为 `Focus`。
- **光标**：悬停在分隔条上以及拖拽移出热区时，指针显示原生横向/纵向调整大小光标（`NSCursor` 的 `resizeLeftRightCursor` / `resizeUpDownCursor`）。
- **键盘**：分隔条本身参与 Tab 焦点链（`Focusable`）。横向分栏用 `Left`/`Right` 每次减/增 `0.02` 比例，纵向分栏用 `Up`/`Down`；`Home` 到第一栏最小比例边界，`End` 到最大允许比例（保留第二栏最小尺寸）。另一轴方向键不消费、正常冒泡。焦点可见性通过 `Focus` 色线和分隔条焦点描边共同表达（不只靠颜色）。
- **禁用与无障碍**：对 `Splitter` 调用 `.Disabled(true)` 会同时禁用拖拽与键盘改值。分隔条 AX 角色为 `AXSplitter`，默认标签 `"Splitter"`。`.MinPane` 在非 Splitter 节点上是安全空操作。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Splitter | `func Splitter(dir Direction, first, second *Node, ratio *Signal[float64]) *Node` | 创建两栏可调整分栏容器。 |
| MinPane | `func (n *Node) MinPane(minFirst, minSecond float64) *Node` | 设置两栏主轴最小尺寸（默认 48）。 |

## 相关组件

- [Row 行](/components/row/)
- [Table 表格](/components/table/)
- [Tree 树](/components/tree/)
