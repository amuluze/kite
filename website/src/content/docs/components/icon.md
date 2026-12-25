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

## 用 kite icon 在构建期编译 SVG

`kite icon` 是构建期 SVG → 纯 Go 编译器：它读取一个或多个 `.svg` 文件，把其中的**填充几何**转换成返回 `ui.Path` 的导出函数并写入一个 `.go` 文件。生成文件只 `import "github.com/amuluze/kite/ui"`，运行时**零 XML 解析、零新增第三方依赖、无 cgo**，与 `Icon` 组件“只接预编译 `ui.Path`、不做运行时 SVG 解析”的设计一致。

```sh
# 方式一：在 Kite 仓库内直接运行
go run ./cmd/kite icon -o internal/icons/icons.go -pkg icons -dir assets/icons

# 方式二：先安装 kite CLI 再使用
go install github.com/amuluze/kite/cmd/kite@latest
kite icon -o internal/icons/icons.go -pkg icons arrow-up.svg square.svg
```

多个 `<path>` 或多个形状（以及嵌套 `<g>` 中的形状）在**同一个 SVG 文件内合并为一个 `ui.Path`**：每个子路径以 `MoveTo` 开始，一次 `ui.Icon(path, size)` 即可绘制整个图标，多子路径的相对位置与孔洞关系保持不变（填充采用渲染器的非零环绕规则 `FillNonZero`）。`-dir` 与位置参数同时给出时会合并输入、按清理后的绝对路径去重，再按路径排序；生成函数按**导出符号名排序**输出，同一份输入多次生成字节完全一致。

### 参数一览

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-o` | `""`（必填） | 输出 `.go` 文件路径；为空时报错并以退出码 `2` 结束。父目录不存在时自动创建。 |
| `-pkg` | `"icons"` | 生成文件的 Go `package` 名；必须是合法非关键字标识符且不能为 `_`，否则退出码 `2`。 |
| `-prefix` | `"Icon"` | 自动派生导出函数名的前缀。文件名去掉目录与 `.svg` 后缀后按 `-`、`_`、`.`、空格等非字母数字字符分段做 PascalCase，如 `arrow-up.svg` → `IconArrowUp`、`24-clock.svg` → `Icon24Clock`。 |
| `-dir` | `""` | 扫描该目录**顶层**所有 `.svg` 文件（不递归子目录、忽略非 `.svg` 文件），可与位置参数 `.svg` 路径合并并去重。 |
| `-name` | `""` | 自定义导出函数名，仅在**恰好 1 个输入文件**时允许（否则退出码 `2`）。必须是首字母大写的合法非关键字标识符；小写开头报错 `exported symbol name must start with an uppercase letter`（退出码 `2`）。 |
| `-check` | `false` | 只校验不写文件：读取现有 `-o` 与本次应生成字节比较。一致时向 stdout 打印 `icon: up to date: <path>` 并返回 `0`；文件不存在或内容不一致时报错返回 `1`，且**不修改**原文件。 |

退出码约定：成功为 `0`（正常生成时向 stdout 打印输出文件路径）；`-h`/`--help` 为 `0`；参数用法错误（flag 解析失败、缺 `-o`、`-pkg`/`-name` 非法、`-name` 对应多个输入、无输入文件、派生符号重名）为 `2`；SVG 解析或编译失败（含纯描边报错）、文件读写失败与 `-check` 不一致为 `1`，错误信息输出到 stderr 并带 `kite icon:` 前缀。

为保证跨 CPU 架构的 `-check` 字节级一致性（Apple Silicon arm64 编译器默认融合 FMA 乘加，与 amd64 的非融合浮点运算在弧线/三角函数计算上会有约 `1e-15` 的舍入差），生成的所有坐标统一量化到 **4 位小数网格**（最大误差 `0.00005` 单位，对 24×24 图标不可感知），近零负噪声统一输出为 `0`。

### CI 一致性门禁（`-check`）

把 `kite icon` 加进生成步骤后，可在 CI 用 `-check` 防止源码图标改动后忘记重新生成：

```sh
kite icon -o internal/icons/icons.go -pkg icons -dir assets/icons -check
```

### 支持的 SVG 子集与明确非目标

**支持：**

- 绘制元素：`<path d>`、`<rect>`（含 `x`/`y`/`width`/`height`/`rx`/`ry` 圆角矩形，`rx`/`ry` 互缺时互相取值并夹紧到边长一半）、`<circle>`、`<ellipse>`、`<polyline>`（不闭合）、`<polygon>`（自动闭合）。
- `d` 完整路径语法：`M/m`、`L/l`、`H/h`、`V/v`、`C/c`、`S/s`、`Q/q`、`T/t`、`A/a`、`Z/z`。支持逗号/空白分隔、科学计数法（`1e-3`、`-2.5E+2`）、无空格紧贴数字（`M10-10`、`.5.25`）、省略命令字母的隐式参数重复（`M`/`m` 后续坐标对按隐式 `L`/`l` 处理）、`Z`/`z` 后当前点回到当前子路径起点、`S`/`T` 平滑控制点反射，以及 `A`/`a` 紧凑 flag 写法（如 `a1 1 0 011 1`）。椭圆弧按标准 endpoint→center 参数化拆成每段圆心角不超过 `90°` 的三次贝塞尔曲线（`rx` 或 `ry` 为 `0` 时降级为 `LineTo`，起终点相同则跳过，半径不足按比例放大修正）。
- 几何变换：`<g>` 嵌套与元素自身的 `transform` 属性，支持 `matrix(a b c d e f)`、`translate(tx [, ty])`、`scale(sx [, sy])`、`rotate(angle)`、`rotate(angle cx cy)`、`skewX(angle)`、`skewY(angle)`。子元素自身变换先作用于局部点，再依次应用祖先 `<g>` 变换（即 `M_total = M_parent * M_self`）。
- 命名空间细节：忽略 `<defs>`、`<title>`、`<desc>`、`<metadata>`、`<style>` 等非直接绘制子树与 XML 注释；根元素必须是 `<svg>`，XML 语法错误、非 `<svg>` 根、多根文档直接报错。

**明确非目标与报错规则（不静默画错）：**

- **不支持 stroke-to-path 描边轮廓化**：元素自身或祖先带有 `fill="none"` 且未被后代非 `none` 的 `fill` 覆盖时（纯描边图形），编译直接报错 `<...> stroke-only path (fill="none") is not supported; convert stroke to outline first`，请在 SVG 编辑器中先把描边转换为轮廓（Outline Stroke）再编译。显式写 `fill="currentColor"` 或具体颜色视为有效填充。
- **不支持 `<line>`**：`<line>` 是零面积开放线段，填充画不出任何像素，编译始终报错 `<line> has no fill area; convert stroke to outline or use <path>`（可改用细 `<rect>` 或转轮廓 `<path>`）。
- **非法几何报错**：`width`/`height`/`r`/`rx`/`ry` 为负值报错（`0` 宽/高/半径的空形状与空 `d` 忽略、不产生命令）；`<polyline>` 少于 2 点、`<polygon>` 少于 3 点、坐标数不是偶数时报错；未知命令字母、参数不足、`A` flag 非 `0`/`1`、非有限数（`NaN`/`Inf`）或坐标溢出、畸形 transform 均报错。
- **忽略颜色与 `stroke`/`fill-rule` 属性**：普通有填充图形忽略 `fill` 的具体色值与 `stroke` 颜色，着色完全由 `ui.Icon(path, size).Foreground(...)` 决定；`fill-rule="evenodd"` 属性不解析，统一使用非零环绕填充规则。
- **`viewBox` 不做缩放映射**：生成的 `ui.Path` 坐标保持 SVG 用户单位原值（`viewBox` 属性本身不转换成额外矩阵）。`ui.Icon(path, size)` 把 Path 局部原点 `(0, 0)` 平移到图标内容框左上角并按 Path 自身单位绘制，`size` 只决定组件布局框边长，因此建议图标 SVG 本身就在目标坐标范围（如 `0..24`）内绘制。

### 生成代码长什么样

例如把 `arrow-up.svg`（内容为 `<svg viewBox="0 0 24 24"><path d="M12 2L22 20H2Z"/></svg>`）用默认 `-prefix Icon` 编译，生成的 `IconArrowUp()` 等价于下面的纯 Go `ui.Path` 构造函数，可直接传给 `ui.Icon` 并跟随主题前景色：

```go
// 编译器输出结构的展开等价写法（生成文件中带 DO NOT EDIT 头并包名固定为 -pkg）。
func iconArrowUpCompiled() ui.Path {
	return ui.Path{}.
		MoveTo(12, 2).
		LineTo(22, 20).
		LineTo(2, 20).
		Close()
}

ui.Row().Gap(12).Children(func() {
	ui.Icon(iconArrowUpCompiled(), 24).Foreground(ui.ThemeAccent)
})
```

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
