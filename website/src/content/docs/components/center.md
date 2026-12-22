---
title: "Center 居中容器"
description: "在可用区域内水平与垂直居中子元素；需要 .Fill() 或确定尺寸才有居中空间。"
---

`Center()` 返回纵向容器，`Align(AlignCenter)` 与 `Justify(JustifyCenter)` 同时生效：子元素按其自然尺寸在容器的内容区水平、垂直居中。容器自身默认按子元素自然尺寸测量；只有通过 `.Fill()`、`FillWidth`/`FillHeight` 或固定宽高获得更大区域时，居中才有额外空间。`Node.Center()` 可对任意容器链式开启同样的双轴居中。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

```go
ui.Center().Fill().Children(func() {
	ui.Column().Width(240).Height(120).Children(func() {
		ui.Text("居中卡片")
	})
})
```

或者对已有容器链式设置：

```go
ui.Column().Fill().Center().Children(func() {
	ui.Text("水平与垂直居中")
})
```

## 行为与边界

- 居中只影响直接子元素；子元素内部布局仍由它自己的 `Align` / `Justify` 决定。
- 容器自然尺寸等于子元素最大自然尺寸；不要在未 `.Fill()` / 未固定尺寸的父容器里期待居中生效。
- 读取布局结果可通过 `Tester.FindKey(...).Bounds()`。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Center | `func Center() *Node` | 创建双轴居中容器。 |
| Node.Center | `func (n *Node) Center() *Node` | 链式设置 `AlignCenter` + `JustifyCenter`。 |

## 相关组件

- [Column 列](/components/column/)
- [Row 行](/components/row/)
- [Stack 叠层](/components/stack/)
- [Wrap 自动换行文本](/components/wrap/)
