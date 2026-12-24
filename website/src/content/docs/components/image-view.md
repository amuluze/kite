---
title: "ImageView 图像"
description: "显示解码后 RGBA 图像的组件，支持 Contain/Cover/Stretch/Original 缩放、插值平滑与圆角裁剪。"
---

`ImageView(img)` 显示一张平台无关位图句柄 `*ui.Image`（由 `LoadImage` 解码 PNG/JPEG/GIF 或 `NewImage` 从原始 RGBA 字节构造）。组件通过 v0.6 的 `OpImage` 原语绘制，后端用 `CGDataProvider`/`CGImage` 按有界 LRU 缓存位图，不在每帧重建原生图像，也不自动发起网络请求。`Image` 类型名已占用包级标识符，因此图像组件构造函数命名为 `ImageView`。

[组件源码（ui/canvas.go）](https://github.com/amuluze/kite/blob/main/ui/canvas.go) · [图像解码源码（ui/image.go）](https://github.com/amuluze/kite/blob/main/ui/image.go)

## 示例

```go
// 也可直接用 ui.LoadImage(reader) 解码 PNG / JPEG / GIF。
pix := make([]byte, 16*16*4)
for i := 0; i < len(pix); i += 4 {
	pix[i], pix[i+1], pix[i+2], pix[i+3] = 40, 120, 240, 255
}
im, err := ui.NewImage(16, 16, pix)
if err != nil {
	panic(err)
}

ui.Row().Gap(12).Children(func() {
	ui.ImageView(im).Width(64).Height(64).Fit(ui.FitContain).Radius(8)
	ui.ImageView(im).Width(64).Height(32).Fit(ui.FitCover)
})
```

## 图像解码与线程边界

- `LoadImage(r io.Reader)` 仅用标准库解码 PNG、JPEG、GIF；非法字节、空输入或 nil reader 返回 `error`，绝不 panic。`NewImage(width, height, rgba)` 对非正宽高报错，且字节长度必须严格等于 `width*height*4`（非预乘 straight-alpha RGBA，每像素 4 字节 R 在前），内部一次性转为预乘 RGBA 存储，调用后修改输入切片不影响图像。
- `LoadImage` 在**调用方当前 goroutine 同步解码**。大文件建议先由应用的 `Async` 在后台 goroutine 下载字节并调用 `LoadImage` 解码，再把得到的 `*Image` 通过信号或 `Engine.Post` 切回主线程赋给界面；不要把下载或解码放进视图函数或 `.Draw` 回调里。网络 URL 加载不进入核心组件。

## 缩放、平滑与外观

- 默认自然宽高为 `img.Width() × img.Height()` pt；显式 `.Width(...)`/`.Height(...)` 后图像绘制在节点的内容区 `contentRect` 内（受内边距影响）。传 nil `*Image` 给 `ImageView(nil)` 不会 panic（尺寸为 0 且不发射图像 op）。
- `ImageFit` 模式：
  - `FitContain`（默认）：等比缩放完整放入目标框内并居中，多余边留白（露出底层背景）；
  - `FitCover`：等比缩放铺满目标框并居中，超出目标框的部分**始终裁剪到目标框**内；
  - `FitStretch`：横纵独立拉伸恰好填满目标框（可能改变宽高比）；
  - `FitOriginal`：按图像像素尺寸 1 px = 1 pt 居中绘制，超出部分裁剪到目标框。
- 圆角与平滑：`.Radius(r)` 同时作为 `OpImage` 的圆角裁剪半径（`FitCover` 溢出也不会越过圆角边界）；`.Smoothing(...)` 控制缩放插值（`SmoothAuto` 后端默认、`SmoothLinear` 线性平滑、`SmoothNearest` 近邻采样适合像素画）。
- 后端位图缓存上限为 64 个条目与 32 MiB 像素字节预算，按最近最少使用淘汰并释放原生 `CGImage`；稳态重复帧直接复用已缓存位图。`Image` 像素缓冲创建后不可变，可安全跨帧与跨 goroutine 只读共享。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| ImageView | `func ImageView(img *Image) *Node` | 创建图像显示组件（自然尺寸取 `img` 像素宽高，默认 `FitContain`）。 |
| NewImage | `func NewImage(width, height int, rgba []byte) (*Image, error)` | 从非预乘 straight-alpha RGBA 字节构造不可变图像句柄；尺寸或长度非法返回 error。 |
| LoadImage | `func LoadImage(r io.Reader) (*Image, error)` | 标准库解码 PNG/JPEG/GIF 到 `*Image`；解码失败或 nil reader 返回 error 不 panic。 |
| Image 方法 | `func (im *Image) Width() int · func (im *Image) Height() int · func (im *Image) PremultipliedRGBA() []byte · func (im *Image) DrawRect(dst Rect, fit ImageFit) Rect` | 图像像素宽高、只读预乘 RGBA 像素切片（后端零拷贝用，不可修改）与 `fit` 下目标绘制框计算。 |
| Fit | `func (n *Node) Fit(fit ImageFit) *Node` | 设置 `ImageView` 或 `Icon` 图像的 `ImageFit` 缩放模式。 |
| Smoothing | `func (n *Node) Smoothing(s ImageSmoothing) *Node` | 设置 `ImageView` 或 `Icon` 图像的 `ImageSmoothing` 采样插值质量。 |
| ImageFit / ImageSmoothing / ImageOp | `type ImageOp struct { Img *Image; Fit ImageFit; Smoothing ImageSmoothing }` | `ImageOp` 是 `OpImage` 的 Scene 表载荷；`ImageFit` 常量 `FitContain`/`FitCover`/`FitStretch`/`FitOriginal`，`ImageSmoothing` 常量 `SmoothAuto`/`SmoothLinear`/`SmoothNearest`。 |

## 相关组件

- [Icon 图标](/components/icon/)
- [Canvas 自定义绘制](/docs/custom-components/#自定义绘制draw--drawover--canvas)
- [Async 异步任务](/docs/programming-model/)
