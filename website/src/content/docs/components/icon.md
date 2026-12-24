---
title: "Icon 图标"
description: "接预编译纯 Go Path 或 *Image 的轻量图标组件：Path 图标跟随 Foreground 与主题令牌着色，不引入运行时 SVG 解析。"
---

`Icon(src, size...)` 创建最小图标组件：`src` 接预编译的 `ui.Path`（由 `MoveTo`/`LineTo`/`Circle`/`Arc` 等方法构建）或 `LoadImage`/`NewImage` 解码得到的 `*Image`。图标绘制复用 v0.6 的 `OpPath` / `OpImage` 原语与 `.Draw` 回调，不做运行时 SVG XML 解析，也不在组件内部发起网络请求。

[页面 API 源码（ui/canvas.go）](https://github.com/amuluze/kite/blob/main/ui/canvas.go)

## 示例

```go
diamond := ui.Path{}.
	MoveTo(10, 1).LineTo(19, 10).LineTo(10, 19).LineTo(1, 10).Close()

ui.Row().Gap(12).Children(func() {
	ui.Icon(diamond, 20).Foreground(ui.ThemeAccent)
	ui.Icon(diamond).Foreground(ui.ThemeMuted)
})
```

## 绘制与行为规则

- **Path 图标**：按 `Path` 自身的坐标单位绘制，并把 Path 的局部原点 `(0, 0)` 平移到图标内容矩形的左上角（即内部绘制变换为 `Translate(r.X, r.Y)`，图标位于任意布局位置都画在自己的内容框内，不依赖屏幕原点）；填充色取节点当前解析后的 `Foreground`（默认取主题前景令牌，可用 `.Foreground(...)` 或 `StyleWhen` 覆盖）；节点被 `.Disabled()` 禁用时改用主题 `Muted` 色。默认尺寸 `20×20` pt，传第二个参数 `size` 指定正方形边长。建议按目标尺寸在 `0..size` 局部坐标系内预生成 `Path`（如 `20×20` 坐标系内构建）。**v0.7 修复**：修正了早期 `Icon` 未加内容区原点偏移导致非 `(0,0)` 位置图标画到窗口左上角的问题。
- **Image 图标**：`src` 为 `*Image` 时默认尺寸取图片自然像素宽高（1 px = 1 pt），传 `size` 则指定正方形边长；默认用 `FitContain` 居中缩放绘制，可用 `.Fit(...)` 与 `.Smoothing(...)` 覆盖缩放与采样插值模式，`.Radius(...)` 设置圆角裁剪半径。
- **传入其他类型**：`src` 既不是 `Path` 也不是非 nil 的 `*Image`（包括 nil `*Image`、字符串或整数）时，构造阶段 panic 并给出带类型名的清晰错误信息，不会静默显示空白。
- **重绘开销**：`Icon` 每次场景重建通过 `Draw` 回调重放少量原语；`Path` 值本身不可变可安全跨帧共享，后端按路径内容哈希缓存 CoreGraphics 路径，位图缓存按有界 LRU 淘汰。
- **交互**：`Icon` 默认不可聚焦；需要可点击图标按钮时，把 `Icon` 作为子节点放进带 `.OnClick(...)` 或 `ButtonBase` 的容器，或用 `.OnClick` 包在外层容器上统一处理 hover 外观。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Icon | `func Icon(src any, size ...float64) *Node` | 创建图标组件：`src` 为 `Path` 或 `*Image`，`size` 可选覆盖默认尺寸。 |
| Fit | `func (n *Node) Fit(fit ImageFit) *Node` | 设置图像型图标的 `ImageFit` 缩放模式（`FitContain` 默认、`FitCover`、`FitStretch`、`FitOriginal`）。 |
| Smoothing | `func (n *Node) Smoothing(s ImageSmoothing) *Node` | 设置图像型图标采样平滑参数（`SmoothAuto` 默认、`SmoothLinear`、`SmoothNearest`）。 |

## 相关组件

- [ImageView 图像](/components/image-view/)
- [Button 按钮](/components/button/)
- [Progress 进度条](/components/progress/)
