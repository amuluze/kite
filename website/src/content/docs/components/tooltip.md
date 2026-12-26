---
title: Tooltip 悬浮提示
description: 悬停延迟显示的窗口级提示气泡：不被 Scroll 裁剪、不拦截鼠标、随主题与字号 token 更新。
---

`n.Tooltip(text)` 给任意节点挂上悬停提示气泡。气泡挂在窗口级浮层层（在所有页面内容之上绘制，不受外层 `Scroll` 视口裁剪），默认悬停满 500 ms 后出现在目标上方；`Tooltip` 与 `TooltipDelay` 已纳入 G8 稳定 API 基线（随 `v1.3.0` 正式生效）。

[页面 API 源码（ui/tooltip.go）](https://github.com/amuluze/kite/blob/main/ui/tooltip.go)

## 示例

### 按钮与容器提示

```go
ui.Row().Gap(12).Children(func() {
	ui.Button("Save").Tooltip("Save workspace settings").OnClick(func() {})
	ui.Button("Delete").TooltipDelay(200 * time.Millisecond).Tooltip("Delete selected item")
})
```

### 虚拟时钟下的确定性测试

```go
// 测试代码内：
// tt := ui.NewTester(view, 400, 300)
// tt.SetClock(time.Unix(1000, 0)) —— 设置虚拟时钟后，延迟完全由 tt.Advance 驱动，无需 time.Sleep。
```

## 交互与显示规则

- **悬停计时**：指针进入目标节点（含其后代区域）开始计时；移入目标内部不同子节点之间不会重置计时。离开目标的悬停链会立即取消未到期计时；若气泡已显示则立即关闭。`TooltipDelay` 传入负值按 `0` 处理。
- **计时源**：正常运行（未启用虚拟时钟）时使用真实延时定时器，并通过窗口私有 `Engine.Post` 回到 UI 线程显示；在 `Tester.SetClock` 启用虚拟时钟后，延时改由引擎虚拟时钟队列管理，只在 `tt.Advance` 时触发。
- **气泡外观**：背景为 `ThemeSurface`、1 pt `ThemeBorder` 边框、圆角取 `Metrics.RadiusControl`；文字为单行省略（`MaxLines(1)`），字号取 `Metrics.FontSizeCaption`、前景色为 `ThemeText`。水平内边距基于 `Metrics.SpaceSM`，垂直内边距取 `Metrics.SpaceXS`；切换主题时颜色、字号和垂直内边距会跟随更新（显式设置对应样式可覆盖）。
- **位置**：默认在目标上方 6 pt 处水平居中；上方空间不足（距窗口顶小于约 4 pt）且下方更宽松时翻到目标下方。气泡宽度按文本自然度量计算并限制在窗口宽度减 16 pt 以内，水平与垂直坐标夹取在窗口内。
- **鼠标穿透与关闭**：气泡不截获鼠标命中，点击落在气泡覆盖区域会穿透到下面的按钮/控件。气泡在鼠标左键按下、窗口失焦、目标被禁用或目标随 `Show` 分支移除时关闭；按 `Escape` 且当前没有更高优先级的非穿透浮层（如下拉列表）时也会关闭气泡。
- **唯一性**：同一窗口同一时刻最多显示一个 Tooltip 气泡；切换到另一个带提示的目标时旧气泡自动关闭。
- **文本更新**：`Tooltip` 接收字符串 `string`。若需修改提示内容，在事件处理器里再次调用 `.Tooltip(newText)`；空字符串会禁用提示并立即关闭已显示气泡。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Tooltip | `func (n *Node) Tooltip(text string) *Node` | 设置节点悬停提示文本；空串禁用提示。 |
| TooltipDelay | `func (n *Node) TooltipDelay(d time.Duration) *Node` | 设置悬停触发延迟（默认 500 ms，负值按 0）。 |

## 相关组件

- [Combobox 可输入下拉](/components/combobox/)
- [Button 按钮](/components/button/)
- [Text 文本](/components/text/)
