---
title: "Spacer 弹性留白"
description: "沿父容器主轴占用剩余空间，用于两端对齐或把页脚推到底部。"
---

Spacer() 没有自然尺寸，在 Row 中分配剩余宽度，在 Column 中分配剩余高度。若兄弟元素也使用 Fill()/FillWidth()/FillHeight()，剩余空间会在它们之间均分。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### 行内两端对齐

把右侧操作推到行末尾。

```go
ui.Row().FillWidth().Align(ui.AlignCenter).Children(func() {
	ui.Text("Auto-save")
	ui.Spacer()
	ui.Button("Change…").OnClick(func() {
		// 修改设置
	})
})
```

### 把页脚推到底部

页面 Column 使用 Fill() 获得高度后，Spacer 把版本说明推到底边。

```go
ui.Column().Fill().Pad(24).Gap(12).Children(func() {
	ui.Text("Preferences").FontSize(26).Bold()
	ui.Text("Changes are saved automatically.")
	ui.Spacer()
	ui.Text("Kite v0.1.0").FontSize(11).Foreground(ui.DefaultTheme.Muted)
})
```

## 布局与规则

- Spacer 只在父容器主轴上生效：Column 分配高度，Row 分配宽度。
- 父容器主轴必须有确定尺寸（例如 .Fill() 或固定高度）才有剩余空间可分配；否则 Spacer 尺寸为 0。
- 多个弹性元素（Spacer 与 Fill 兄弟）会平均分配剩余空间。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Spacer | `func Spacer() *Node` | 创建沿父容器主轴占用剩余空间的弹性留白节点。 |

## 相关组件

- [Column 列](/components/column/)
- [Row 行](/components/row/)
- [Divider 分隔线](/components/divider/)
