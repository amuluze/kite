---
title: "Divider 分隔线"
description: "1 pt 水平分隔线，默认填满父容器宽度。"
---

Divider() 创建一条 1 pt 高的水平分隔线，默认宽度为 Fill、背景色取主题 Border token。常用于在 Column 中分隔表单区块或设置分组。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### 分组内容

在设置区块之间放置分隔线，宽度随 Column 内容区自动撑满。

```go
ui.Column().Fill().Pad(20).Gap(12).Children(func() {
	ui.Text("Account").Bold()
	ui.Text("Signed in as Kite").FontSize(12).Foreground(ui.DefaultTheme.Muted)
	ui.Divider()
	ui.Text("Billing").Bold()
	ui.Text("Manage plan").FontSize(12).Foreground(ui.DefaultTheme.Muted)
})
```

## 布局与规则

- 默认 Width=Fill、Height=1、Background=DefaultTheme.Border；在 Row 中使用时需显式设置宽度。
- 可用 .Background(...) 或 .Height(n) 自定义颜色与粗细。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Divider | `func Divider() *Node` | 创建一条 1 pt 水平分隔线。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Background / Height | `func (n *Node) Background(v any) *Node · Height(v any) *Node` | 覆盖分隔线颜色或高度。 |

## 相关组件

- [Column 列](/components/column/)
- [Spacer 弹性留白](/components/spacer/)
