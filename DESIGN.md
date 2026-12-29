# Kite 设计意图基线

适用产品面：Kite 框架自带的参考窗口体验（`examples/counter`、`examples/gallery`）、组件默认主题，以及复用同一 `ui.Theme` 语义 token 基线的下游桌面应用组合（含 `apps/repolens` 三栏 Git 工作台；应用可组合更大的多栏布局与 `Dialog`/`Popover`/`Toast`，但不另建第二套配色或间距 token 体系）。
本文件只写设计意图；token 取值与组件实现以 `ui/theme.go`、`ui/style.go`、`ui/widgets.go` 为事实来源。
结构：受众与核心任务、视觉语言、语气与文案规则、本项目禁用的默认套路、唯一视觉主角。

## 受众与核心任务

- 受众：用 Go 写 macOS 桌面工具、设置面板、检查器与内部应用的开发者。
- 他们熟悉 Go 与服务端/命令行开发，但不想为一个小工具引入 WebView、Node 工具链、Rust 绑定或 cgo。
- 核心任务：在几分钟内写出能原生运行、可点可输入、空闲不耗 CPU 的窗口界面。
- 次要任务：在 `go test` 中无窗口驱动真实布局与事件，保证升级与重构可回归。
- 典型场景：计数器、表单设置、本地控制台、状态查看器；界面由少量控件与短文案组成。
- 典型窗口：约 420–720 pt 宽、320–600 pt 高；不假设全屏或超宽屏。
- 使用环境：桌面白天与夜间主题切换；界面必须靠控件位置与文本层级自解释，不能只靠颜色区分。
- 对“好看”的约束：像 macOS 系统工具一样克制、清晰、可预测；不为演示加入与控件无关的装饰。
- 成功标准：开发者打开示例窗口后，能立即看懂“标题 → 主操作 → 表单字段 → 状态反馈”的阅读顺序。
- 失败信号：窗口需要滚动才能找到主操作；主色铺满页面；文字层级依赖装饰效果而非字号与留白。

## 视觉语言

- 色彩模型：所有组件颜色来自 `ui.Theme` 的语义 token；light 与 dark 必须成对存在，并提供 `ui.Theme*` 语义令牌供运行时明暗切换；默认跟随 macOS 外观（`ThemeSystem`），可显式固定 `ThemeLight` / `ThemeDark`。
- 表面与背景：

| Token | Light | Dark | 用途 |
|---|---|---|---|
| `Background` | `#ffffff` | `#1e1e1e` | 窗口内容底色 |
| `Surface` | `#f5f5f7` | `#2a2a2c` | 次级容器 |
| `SurfaceAlt` | `#e8e8ed` | `#3a3a3c` | 中性按钮底色 |
| `Field` | `#ffffff` | `#2c2c2e` | 输入框与未选中框体 |

- 文本与弱化：

| Token | Light | Dark | 用途 |
|---|---|---|---|
| `Text` | `#1d1d1f` | `#f5f5f7` | 标题、正文、数值 |
| `Muted` | `#6e6e73` | `#98989d` | 副标题、字段标签、页脚 |

- 主色与交互：

| Token | Light | Dark | 用途 |
|---|---|---|---|
| `Accent` | `#007aff` | `#0a84ff` | 主按钮、选中态、滑块填充 |
| `AccentHover` | `#147efb` | `#409cff` | 主按钮悬停 |
| `AccentPressed` | `#0062cc` | `#006edb` | 主按钮按下 |
| `Focus` | `#007aff` | `#0a84ff` | 普通按钮与输入框聚焦描边 |

- 错误与状态：

| Token | Light | Dark | 用途 |
|---|---|---|---|
| `Error` | `#d70015` | `#ff453a` | 错误文本与校验提示 |

- 中性交互与分隔：

| Token | Light | Dark | 用途 |
|---|---|---|---|
| `Hover` | `#e5e5ea` | `#3a3a3c` | 中性按钮悬停 |
| `Pressed` | `#d1d1d6` | `#48484a` | 中性按钮按下 |
| `Border` | `#d2d2d7` | `#48484a` | 分隔线、边框、轨道底 |
| `Track` | `#d2d2d7` | `#48484a` | 滑块轨道背景 |

- 强调前景：`OnAccent` 与 `CheckMark` 固定为 `#ffffff`；只放在 Accent 实心背景之上。主按钮聚焦时使用 `OnAccent` 2 pt 内缩焦点环，与 Accent 背景保持对比。
- 字体：系统字体栈（CoreText `NSFont systemFontOfSize:weight:`），中文由系统自动回退，不打包自定义字族。
- 字重：仅 Regular、Medium、Semibold、Bold 四档；Medium 用于按钮，Bold 用于标题与关键数值。
- 尺寸 Metrics 归属：主题尺度统一来自 `ui.Theme.Metrics`（`ThemeMetrics`，取值事实见 `ui/theme.go`）；明暗默认主题 Metrics 相同，显式 `FontSize`/`Radius`/`Padding` 覆盖不被 `SetTheme` 改写。
- 字号档位与用途：`Metrics.FontSizeBody`（14，正文、按钮、输入框等未显式字号控件默认）、`Metrics.FontSizeCaption`（12，字段标签/说明 token，用于 `FormField` 标签/帮助/错误、`Tooltip` 气泡与 `Table` 表头默认）、`Metrics.FontSizeTitle`（26，页面标题 token，`Title` 组件默认）；11（页脚）、44（关键数值）作为示例/页面的显式局部展示字号，不另建全局散值档。
- 圆角：`Metrics.RadiusSmall`（4，复选框方框默认）、`Metrics.RadiusControl`（6，按钮、输入框、Select 默认；按钮原 7 统一为 6）、`Metrics.RadiusLarge`（10，大面板/下拉浮层 token，`Combobox` 浮层默认使用，普通容器默认仍为 0）；2 用于滑块轨道；圆形与胶囊控件使用半径一半。
- 间距节奏：`Metrics.SpaceXS`（4，紧凑间距 token，`FormField` 内部间距与 `Tooltip` 垂直内边距默认）、`Metrics.SpaceSM`（8，复选框/单选项标签间距默认）、`Metrics.SpaceMD`（14，按钮水平内边距默认与区块间距档）、`Metrics.SpaceLG`（24，区块/表单节奏 token，`FormField` 默认下外边距）；控件组局部间距 10 仍可用显式 `.Gap(10)`。响应式间距走顶层 `ui.Padding*`/`ui.Gap`（`NumberValue`）。
- 阴影层级：静态表面不设阴影或发光；层级只靠留白、`Divider` 与明度差表达。
- 边框：默认 1 pt；输入框聚焦时边框变为 `Focus`，不叠加光晕。普通按钮聚焦绘制 2 pt 内缩 `Focus` 焦点环，主按钮使用 `OnAccent`；复选框与滑块聚焦绘制 2 pt 外环，焦点环不改变布局。
- 自定义状态外观优先级：未显式声明 `Background` 的内置可点击控件沿用主题 `Hover`/`Pressed`（主按钮 `AccentHover`/`AccentPressed`）；一旦用户显式设置 `Background` 或使用 `StyleWhen` 覆盖背景，通用 hover 色不再无条件覆盖它。`Base` 无外观控件不画默认焦点环与底色，由组件/用户在 `BaseStyle` 与 `StyleWhen(Focused()/Hovered()/Pressed())` 中决定焦点可见性（仍须满足焦点可见与不只靠颜色区分的基线）。
- 行高：单行与默认多行由 CoreText 的 ascent + descent 决定（`ceil`）；`Metrics.LineHeight`（默认 0）作为 `Wrap`/`TextArea` 最小行高 pt，自然高度、绘制、滚动、光标/选区与 IME 矩形共用同一行高。

### 品牌标识与资产

品牌母题是 **Squircle Cut**：圆角方形内嵌一条 45° 圆角负空间槽，形成「界面窗口 / 上升光束 / 方向轨迹」的抽象符号；不依赖具象鸟形、羽毛或字母 K。单一颜色剪影在 16 px 仍可辨认，不使用渐变、描边、阴影或发光。

| 资产 | 路径 | 用途与规则 |
|---|---|---|
| 标记 | `website/src/assets/logo.svg` | Starlight 页眉与常规品牌标记；`#007aff` 单色剪影（64×64 网格、1 条复合路径含负空间孔、14 anchors），透明底 |
| 单色标记 | `website/src/assets/logo-mono.svg` | 单色印刷/浅色底的 `#1d1d1f` 变体，几何与主标记一致 |
| 横排 lockup（浅色） | `website/src/assets/logo-lockup.svg` | README 首图与浅色底品牌位；标记 + 矢量 `Kite` 字标（无活文本），`i` 点为 `#007aff` |
| 横排 lockup（深色） | `website/src/assets/logo-lockup-dark.svg` | 深色底品牌位；标记/点为 `#0a84ff`，字标为 `#f5f5f7` |
| 站点图标 | `website/public/favicon.svg` | 白底圆角方底（`rx=14/64`）+ `#007aff` 标记（缩放约 0.86） |
| 主屏幕图标 | `website/public/apple-touch-icon.png` | 180×180 不透明全出血白底 + `#007aff` 标记（缩放约 0.95），由同一 64×64 标记几何栅格化 |

| 项 | 规则 |
|---|---|
| 品牌色 | 浅色 `#007aff`（`ThemeAccent` light）、深色 `#0a84ff`（`ThemeAccent` dark）；字标浅色底 `#1d1d1f`、深色底 `#f5f5f7`；图标底 `#ffffff` + `#007aff` 标记 |
| 最小尺寸 | 标记 ≥ 16 px（推荐 ≥ 20 px）；横排 lockup 宽度 ≥ 96 px；站点图标 ≥ 16 px |
| 留白 | 标记与 lockup 外部留白 ≥ 标记高度 25%；tile 内标记保留约 13–16% 边距 |
| 禁止 | 改变宽高比、旋转、拉伸、倾斜、加描边/投影/发光/渐变、给标记换色（单色变体除外）、在深色底使用浅色 lockup 或在浅色底使用深色 lockup、给标记再套一层圆角方形底板、改变 45° 槽角度或负空间宽度、把负空间改成具象鸟形/羽毛/字母 K、给字标添加活 `<text>` |
| 品牌位 | 横排 lockup 用于 README 首图、文档头图与网站品牌位；Starlight 页眉只放标记并以页面标题显示 `Kite`，不在产品界面内重复叠加字标 |

## 语气与文案规则

- 界面文案用简短、事实性的名词或动词短语，避免完整营销句。
- 字段标签用名词：`Name`、`Volume`、`Enable extra option`。
- 按钮用动词或动词短语：`Increment`、`Reset`；主操作使用强调按钮。
- 状态用完整短句，并以句号收尾：`Extra option is enabled.` / `Extra option is disabled.`。
- 数值直接呈现并带必要单位：`%d`、`%.0f`、`Volume: 40`；不在数值旁堆叠感叹号或表情。
- 示例与空态写实际行为，不写占位：初始值为 `0`、名字为 `Kite`、滑块为 `40`。
- 禁止 `Lorem ipsum`、`TODO`、`示例文本`、假按钮、假进度条等占位内容。
- 错误文案写事实与可执行下一步：`kite: NewWindow must be called on the main thread`。
- 限制说明直接陈述平台边界：`kite: native desktop UI is supported on macOS only`。
- 说明文字降级处理：副标题、字段标签与页脚使用 `Muted` 色与 11–12 号字。
- 正文与控件文案保持 14 号；标题 26 号；关键数值 44 号；不新增未登记字号。
- 中文文档与英文界面示例并存：README / AGENTS / DESIGN 用中文解释；组件默认标签用英文短词。
- 品牌名 `Kite` 只在标题与页脚各出现一次，不堆叠品牌口号。
- 不使用全大写标语、emoji 图标或无信息量的“欢迎使用”占位。
- 按钮状态反馈靠文案与颜色共同表达：`Increment` 为主操作，`Reset` 为中性操作。
- 勾选项用 `Enable ...` 句式；选中后在下方用完整句复述效果，让状态变化可见。

## 本项目禁用的默认套路

- 禁止引入第二个品牌主色族；主色只用于可点击、已选中与焦点位置。
- 禁止用主色铺大面积背景；主色面积只出现在主按钮、滑块填充段与小块选中态。
- 禁止高饱和渐变、发光、重投影与装饰性插画替代信息层级。
- 禁止用状态色铺大面积背景；勾选与滑块只用小块强调色。
- 禁止只做明或只做暗一套配色；新颜色必须同时在 `DefaultTheme` 与 `DarkTheme` 登记、在 `ThemeColor` 常量中登记并注明用途。
- 禁止在没有 token 归属的情况下写死新的全局字面色值、字号档、圆角档或间距档。
- 示例中的局部色值必须能回指 `ui/theme.go` 或明确标注为示例内容。
- 禁止 Web 营销页套路：巨大留白 + 居中大标题 + 三栏卖点卡片。
- 禁止“革命性/极致/AI 魔法”等空泛词；禁止用假数据或假进度条装饰。
- 禁止用 emoji、彩色图标块或动态特效制造“活泼”感；需要图标时优先文字标签与简短符号。
- 禁止把原生标题栏、应用菜单或系统外观替换成自定义皮肤。
- 禁止装饰性、无意义或无限循环的动画与空闲帧循环；空闲窗口不应为了“呼吸感”持续重绘（保持零空闲 CPU）。仅允许状态变化触发的短时交互过渡：只驱动 paint-only 属性（背景/前景/透明度/边框色，不做几何尺寸或 FLIP 重排动画），默认 150ms、上限 300ms、easeOutCubic，中途改目标从当前显示值合并起算不排队，并严格尊重系统「减少动态效果」（Reduce Motion 开启时立即跳到终值，终态后停止一切帧请求与计时器）。
- 禁止为演示添加与主任务无关的侧边栏、卡片墙或统计数据块。

## 唯一视觉主角

- 唯一主角是窗口内可交互的控件组本身。
- 参考应用中为顶部“计数值 + 主按钮 `Increment`”这一组，主色只落在 `Increment` 与激活控件上。
- 其余元素克制：页面标题与副标题交代身份，字段标签、勾选、滑块与状态文本按顺序排列。
- 页脚只保留一行低对比度版本说明，不参与视觉竞争。
- 窗口外的演示周边不进入产品界面：截图、文档或 README 不添加与应用窗口竞争的视觉焦点。

**假设**（最多 5 条）：

1. Kite 共享一套设计意图基线（默认组件主题与参考窗口体验），不拆分模块级 DESIGN.md；`apps/repolens` 作为产品检验应用在同一 token 基线上组合三栏工作台与窗口弹层。
2. 明暗主题成对存在，具体取舍由用户后续决定；本基线不替换系统外观。
3. 默认字体依赖 CoreText 系统字体，不打包自定义字族。
4. 数值与状态展示优先单行，不需要图表或装饰图形。
5. 示例应用以英文界面文案为准，中文仅用于项目文档与注释。
