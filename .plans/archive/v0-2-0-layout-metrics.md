# v0.2.0 类型化布局与主题 metrics（P1-A）实施 Plan

> 状态: done
> task-id: v0-2-0-layout-metrics
> 最后更新: 2026-12-24
> 来源: 用户 2026-12-23 要求按 `.plans/archive/roadmap-v0-2-v1.md` §3.1 实现 v0.2.0；2026-12-24 用户在本地门禁全过后明确选择方案 3「提交推送开 PR，CI 通过后合并并发布 v0.2.0」；未建独立 `.specs/tasks/`，以路线图 §3.1 与 §4 作为验收规格来源，无 Domain Spec（约束落点见 `README.md`、`DESIGN.md`、`website/src/content/docs/docs/layout.md` 与 `styling.md`）。
> 进度说明: 已按用户授权完成分支提交、PR #2（CI 通过）squash 合并到 `main`、annotated tag `v0.2.0` 与公开 GitHub Release 发布及全部回读核验，2026-12-24 收口为 `done`。

## 范围与硬约束

- 交付 WP1（`Percent`/`DimPercent`、泛型 `MinWidth`/`MaxWidth`/`MinHeight`/`MaxHeight` 入 `styleOwners`、`Padding`/`PaddingXY`/`PaddingLTRB`/`Gap` 顶层 Attr 支持 `NumberValue` 响应式、链式保持 float64）、WP2（`Grow`/`Shrink`/`Basis`/`NoShrink`/`Margin`/`MarginXY`/`MarginLTRB`/`AlignSelf`/`JustifyAround`/`JustifyEvenly`、两阶段 Flex 分配与 min/max 冻结迭代、横向自动最小宽、`Flow()` 横向换行）、WP3（`Theme.Metrics` 为 `ThemeMetrics` 子结构，控件默认值改读 `n.theme.Metrics`，非颜色 metrics 变化触发 layout dirty 且显式 `FontSize`/`Radius` 覆盖保留）。
- 发布路径（用户 2026-12-24 授权）：特性分支 `feat/v0.2.0-layout-metrics` → PR（必需 `go`/`docs`）→ squash 合并 `main` → 在合并提交打 annotated tag `v0.2.0` 并发布公开源码 GitHub Release（不附未公证二进制）。对外版本声明（README `当前版本` 与 `go get @v0.2.0`、`getting-started.md`）在 PR 内同步为 `v0.2.0`，保证 tag 指向的合并提交自身声明一致；`AGENTS.md` 的发布与版本节写的是当前发布流程与历史首发 `v0.1.0` 状态，按事实补 v0.2.0 发布事实。
- 非目标（沿用路线图）：CSS Grid、RTL 镜像、`s.Of` unsafe/样式 interning、把 `Flow` 做成隐式 `Row` 换行或虚拟列表。
- 硬约束：`CGO_ENABLED=0`、禁 `import "C"`；`ui` 只依赖标准库与平台无关布局；不新增第二套间距/圆角/字号体系（默认值登记在 `Theme.Metrics` 与 `DESIGN.md`）；追加枚举值不重排 `DimMode`/`JustifyMode`/`styleProp` 数值；文档公开签名同步 `api.mdx` 与对应组件页 `## API`。

## 调用方与设计闸门

调用方用法示例：

```go
gap := ui.NewSignal[float64](8)
ui.Flow().Width(360).Style(ui.Gap(gap)).Children(func() {
    ui.Button("Alpha").Style(ui.Margin(4), ui.MinWidth(ui.Px(64)), ui.MaxWidth(ui.Percent(50)))
    ui.Wrap("long label text").Style(ui.Shrink(1))
})
ui.Row().Height(40).Justify(ui.JustifyAround).Children(func() {
    ui.Column().Grow(1).Basis(ui.Px(40))
    ui.Column().Grow(2).AlignSelf(ui.AlignEnd)
})
t := ui.DefaultTheme
t.Metrics.FontSizeBody = 16
t.Metrics.SpaceSM = 12
eng.SetTheme(t) // metrics 变化触发重排；已 .FontSize(20) 或 .Radius(9) 的节点不被覆盖
```

关键取舍（与路线图选项对齐）：

1. 保留 `Dim` 名称，`DimPercent` 追加在 `DimFill` 之后，`Percent(p float64) Dim` 的 `p` 取百分数（`Percent(50)` = 50%）；`.Width("50%")` 仍 panic（字符串仅 `"fill"`，与路线图迁移条款一致）。`Min/Max` 用 `LengthValue`（清除约束传 `Dim{}`），拒绝 `DimFill`/字符串 `"fill"` 并 fail-fast panic（避免 min=整屏歧义）；`min > max` 时 `min` 优先（CSS 语义）。
2. 主轴 `definite` 判定沿用现有 `kindRoot || st 主轴 != DimAuto`；`Percent` 仅在确定主轴/交叉轴及 `Stack` 上解析为父内容区对应百分比，在 `Scroll`/`HorizontalScroll` 主轴无界轴退化为自然尺寸（交叉轴仍按视口尺寸解析）。`DimFill` 无显式 `Basis` 时 flex base 记 0、隐式 `Grow=1`（无 `Grow` 声明时），保持既有 Fill/Spacer 均分剩余空间；显式 `Basis` 或显式 `Grow` 按 base+权重增量分配。默认 `Shrink=1`，`NoShrink()` 等价 `Shrink(0)`，`NoShrink(false)` 恢复默认 1；Shrink 负分配按 `ShrinkWeight*base` 加权并对 min/max 冻结重分配（上限 `len(children)+1` 轮，保证收敛）。显式 `MinWidth`/`MaxWidth` 会覆盖对应自动 min；横向自动 `min-width:auto`：Button/单行 Text 取内容宽+水平内边距、Wrap 取最长单词宽+内边距、Scroll 取 0、其它节点取 0（纵向自动 min 取 0，显式 `MinHeight` 生效）。垂直/横向非滚动主轴按“边框盒尺寸（不含 margin）”参与分配，margin 计入外占位、推进 cursor 与交叉轴可用空间；`Stack` 与 `Scroll` 同步支持 margin 与显式 min/max。`JustifySpaceBetween`/`Around`/`Evenly` 按 slack 均匀分配（`Between` 在原有 Gap 上累加 slack/(n-1)，保留基准间距）。
3. `Flow()` 返回横向 `kindBox`（`flowWrap=true`），链式 `.Flow(on ...bool)` 可开关非滚动容器的横向换行（`Row()` 不隐式换行）。行内子项宽取自身 Fixed/Percent（有界交叉宽）或自然宽并夹取 Min/MaxWidth，不做 Grow 分配；`Gap` 同时作为行间（垂直）与列间（水平）间距；`Align`/`AlignSelf` 控制行内垂直对齐（`AlignStretch` 对 Auto 高子项拉伸到行高减 margin）；自然高与放置共享同一换行规则，`JustifyStart/Center/End` 决定每行水平起点。
4. `ThemeMetrics` 字段与默认值：`FontSizeBody=14`、`FontSizeCaption=12`、`FontSizeTitle=26`（>0，<=0 回默认），`RadiusSmall=4`、`RadiusControl=6`、`RadiusLarge=10`（允许 0），`SpaceXS=4`、`SpaceSM=8`、`SpaceMD=14`、`SpaceLG=24`（0 有效），`ControlHeight=28`、`RowHeight=30`（<=0 回默认），`LineHeight=0`（0=自动，正数作为 Wrap/TextArea 最小行高 pt）。`Theme.Metrics` 类型名取 `ThemeMetrics`，与 `ThemeColor` 命名一致。
5. metrics 默认消费点（默认值保持现有几何，除 Button 圆角 7 统一为 `RadiusControl` 6，并在 DESIGN.md 同步）：`defaultStyleFor` 与各文本类控件默认字号取 `FontSizeBody`；Button 水平内边距取 `SpaceMD`、Button/TextInput/TextArea/Select 自然最小高 `max(ControlHeight-padY, lineH)`；Checkbox 标签间距与 Switch 标签间距取 `SpaceSM`（绘制与测量共用 helper）；Checkbox 默认方框圆角取 `RadiusSmall`、按钮/输入框/Select 默认圆角取 `RadiusControl`；Tabs 自然高取 `RowHeight`（替换常量 `tabStripHeight` 30）；`LineHeight` 统一驱动 Wrap 与 TextArea 的测量、绘制、滚动同步、光标/选区/IME 矩形（含 `composition.go`、`ime_index.go`、`text.go`、`paint.go` 和 Wrap 的 `static_select.go`）。`FontSizeCaption`/`FontSizeTitle`/`SpaceXS`/`SpaceLG`/`RadiusLarge` 作为公开尺度 token 供用户通过 `DefaultTheme.Metrics` 或自定义主题引用，不强制改内置组件外观。显式 `FontSize`（含响应式）与显式 `Radius` 通过 `styleOwners` 登记识别，`applyTheme` 不覆盖；metrics 不变（仅颜色变化）的 `SetTheme` 保持 paint-only，metrics 变化调 `markAllLayoutDirty()` + `invalidateNow()`。
6. 零分配热路径：Flex 与 Flow 的逐项 scratch 结构切片复用挂在父 `Node` 的私有字段（类似 `layoutKids`），每轮布局不新建 slice/map，保证 `BenchmarkLayout` 稳态 `0 B/op / 0 allocs/op`。

## 实施顺序

1. 登记基线与 Plan（已完成基线测量，见下）；写 `ui/layout_v02_test.go` 与 `ui/theme_metrics_test.go` RED 测试并运行，记录预期失败。
2. WP1/WP2 样式类型与属性：`ui/style.go` 扩展 `DimPercent`/`Percent`、Min/Max/Margin/Grow/Shrink/Basis/NoShrink/AlignSelf/JustifyAround/JustifyEvenly/Flow 属性与链式方法，泛型化顶层 `Padding`/`PaddingXY`/`PaddingLTRB`/`Gap`（保持链式 `.Pad`/`.Gap` 签名不变），全部接入 `styleOwners` 与脏标记；跑新增测试确认编译通过并观察行为断言。
3. 布局引擎：`ui/layout.go` 改 `measure`/`applyDims`/`measureContainer`（含 Flow 自然尺寸与 margin）与 `placeChildren`（两阶段 Flex、min/max 冻结、min-width:auto、Justify 分布、AlignSelf、Margin、Flow 放置、Scroll/HorizontalScroll/Overlay margin 与 Percent）；`ui/element.go` 挂私有复用 scratch 字段；跑 `ui` 布局相关测试并修复回归。
4. Theme.Metrics：`ui/theme.go` 定义 `ThemeMetrics`、`normalizeMetrics`、Default/Dark Metrics、快照归一化、`applyTheme` 默认 FontSize/Radius；`ui/widgets.go`/`ui/select.go`/`ui/rich_text.go`/`ui/tabs.go`/`ui/switch_progress.go`/`ui/paint.go`/`ui/text.go`/`ui/composition.go`/`ui/ime_index.go`/`ui/static_select.go`/`ui/engine.go` 接入默认 metrics、`SpaceSM` 标签间距 helper、`multiLineHeight` 与 metrics 变化 layout dirty；跑主题测试与全部 `ui` 测试。
5. 原生像素证据与基准对比：在 `internal/macos` 新增带 Margin/MinMax 按钮在窄 Row 下文字不被边框/背景外溢裁切且按钮几何正确的 bitmap 测试；跑 `internal/macos` 全量与根包测试；按 §4.2 复测 `BenchmarkLayout` 对比基线。开工 arm64 runner 探测用独立临时 PR（独立 job 名 `arm64`，`timeout-minutes` 与 15m 获取上限观察，不动必需 `go` context），若 arm64 恢复则评估保留非必需 arm64 烟跑 job，否则在证据中如实记 `失败/不可验证` 的 runner 容量结果并保持 CI 必需 `go`/`docs` 不变。
6. 文档同步：更新 `DESIGN.md`（Metrics token 归属、圆角/字号/间距/行高归属句）、`api.mdx`（Theme/ThemeMetrics struct 精确字段、全部新函数与方法精确签名、SetTheme 行为说明）、`docs/layout.md`、`docs/styling.md`、新增组件页 `components/flow.md`（同步 `astro.config.mjs` sidebar、`components.mdx` 卡片与 `api.mdx` 入口，避免容器组件缺页）并更新 `components/{column,row,stack,button,text-input,checkbox,switch,select,tabs,wrap,textarea}.md` 相关 `## API` 与默认样式说明、`README.md` 特性/边界摘要；跑 `bun run doc:check`。
7. 全量门禁、破坏性检查与只读复核：运行 AGENTS.md 登记的本地 CI 同口径命令、交叉编译、`internal/macos` 与 `ui` race、`doc:check`；做至少 1 轮测试破坏性检查（如改错 Shrink 权重或 `SetTheme` layout dirty 分支，确认测试变红后恢复）；子代理模型若恢复则委派只读 `reviewer`（开工时 scout 因 minimax 429 配额失败，若复核仍不可用由主 Agent 按清单自检并记录），处理发现后复检。

## 吞吐检查点

- 阻塞顺序：RED 失败证据 → 样式属性 → 布局算法 → Theme.Metrics/SetTheme → 原生像素与基准 → 文档签名对账 → 全量/交叉/race/复核 → 交回用户确认提交与推送。
- 可并行工作：只读勘察已完成；无并行写入者（`ui/layout.go`、`ui/style.go`、`ui/theme.go` 与共享 helper 高度耦合，由主 Agent 单点修改）；子代理仅用于只读复核。
- 基线记录（2026-12-23，macOS arm64 Apple M1 Pro，Go 1.25.12，`CGO_ENABLED=0`，未改生产源码 HEAD `8101ae6c586867d3db014dfaa600c09ee800f430`）：`CGO_ENABLED=0 go test -run='^$' -bench='BenchmarkLayout$' -benchmem -count=5 ./ui` → 5 次 `78267, 78131, 88227, 80596, 82225 ns/op`（中位数 **80596 ns/op**），每次 **0 B/op、0 allocs/op**。复测判据：同机同参数中位耗时回退 ≤20%（≤96715 ns/op）且稳态 `0 B/op, 0 allocs/op`。

## 证据登记表

| 验收项（来源路线图 §3.1 / §4） | 证据类型与命令（工作目录） | 通过判据 | 结果 |
| --- | --- | --- | --- |
| RED 可区分对错 | `CGO_ENABLED=0 go test ./ui -count=1 -run 'TestV02|TestThemeMetrics'`（根目录） | 新 API 未实现时失败；最小实现后新增测试转绿 | `失败`（预期 RED，2026-12-23 macOS arm64 Go 1.25.12，退出码 1：`undefined: Percent` / `Grow` / `Basis` 等编译失败，日志 `/tmp/v02-red.log`）；实现完成后同一命令与全量 `ui` 均 `通过`。 |
| Grow 1:2:3、Shrink 按权重且不低于 min、min-width:auto（Button/Text/Wrap/Scroll）、Margin 不重叠 | `CGO_ENABLED=0 go test ./ui -count=1`（根目录，含 `TestV02FlexGrowWeightsAndBasis`、`TestV02FlexShrinkWeightsMinFreezeAndNoShrink`、`TestV02AutomaticMinWidthByWidgetKind`、`TestV02MarginNonOverlapNaturalSizeAndStack`、`TestV02ChainLayoutHelpers`） | Bounds 精确符合需求推导值；Shrink 触及 min 冻结重分配；显式 MinWidth(0) 可突破自动 min；Scroll 自动 min=0；正 margin 外框互不重叠 | `通过`（1:2:3 Grow 得 100/200/300 且 Basis+Grow 170/230；Shrink 1:2 得 250/3 与 200/3；触及 min 得精确 80/50/50；NoShrink 100/50；Button/Text/Wrap 自动 min 精确等于内容宽/最长词宽，显式 MinWidth(0) 突破，Scroll 缩至 20；Margin 相邻 X 精确 10/81 不重叠，Auto Column 高含 Margin+Gap 为 68）。 |
| Percent 有界/无界轴、显式 Width 容器不被子内容撑爆、min/max 链式覆盖顺序 | `CGO_ENABLED=0 go test ./ui -count=1`（含 `TestV02PercentBoundedAndUnboundedAxes`、`TestV02ExplicitContainerWidthNotInflated`、`TestV02MinMaxOrderPercentAndOwnership`、`TestV02PercentConstraintUnboundedScrollAndInvalidInput`） | Row/Stack 与交叉轴 Percent 生效；Scroll 主轴 Percent 退化自然尺寸；固定 Width 容器不被内容撑爆；Min/Max 后声明顺序与 fail-fast 生效 | `通过`（Column 主轴 50% 得 200、交叉 50% 得 100、Stack 100×50；Scroll 主轴 Percent 退化自然高 60/宽 80 而交叉 Percent 100/50；固定容器 120/110 不膨胀；Min(150)>Max(120) 得 150、Percent MinWidth(25%) of 300 得 75、信号与后声明静态 MinWidth 所有权顺序生效、`"fill"` panic；无界横滚主轴忽略 Percent MinWidth 不爆炸、负/NaN Percent 归 0）。 |
| Padding/Gap 响应式更新与局部重排、JustifyAround/Evenly、AlignSelf、Flow 换行 | `CGO_ENABLED=0 go test ./ui -count=1`（含 `TestV02ReactivePaddingGapAndLocalRelayout`、`TestV02JustifyAroundEvenlyAndAlignSelf`、`TestV02FlowWrapContainer`） | Signal 改 Padding/Gap 立即重排且局部访问数少于全量；Around/Evenly/AlignSelf 坐标精确；Flow 按宽换行、行间距/行内对齐/自然高度正确 | `通过`（响应式 `*Signal[float64]` 与 `*Signal[int]` PaddingLTRB 更新后 `layoutGen` 递增且 `layoutVisits < fullVisits`；后声明静态 `Gap(12)` 屏蔽旧 Gap 信号；Around X=40/140/240、Evenly X=60/140/220、AlignSelf End/Center/Stretch 精确；Flow 5 项在 200 宽折两行：相对 X=0/70/140/0/70、Y=0/0/0/30/30、自然高 50，AlignCenter 行内 20 项在 30 行高偏移 5，`.Flow(false)` 恢复单行；`Row` 不隐式换行）。 |
| Theme.Metrics 字号/圆角/Spacing/行高/控件高生效、显式 FontSize/Radius 保留、colors-only paint-only、ThemeDark pin 不串色 | `CGO_ENABLED=0 go test ./ui -count=1 -run 'ThemeMetrics'` 及 `./` 根包测试（根目录） | 改 metrics 重排且几何变化，显式覆盖保留；颜色-only 不重排；pin 引擎不被全局覆盖；LineHeight 测量/绘制/命中/滚动一致 | `通过`（改 FontSizeBody=18 后普通 Text H=18、显式 FontSize(20) 保留 20；Button ControlHeight=40 外高 40、SpaceMD=20 水平内边距、RadiusControl=9 生效而显式 `.Radius(11)` 保留；Checkbox SpaceSM=12 标签 X 与 RadiusSmall=2 方框 Op 精确；Tabs RowHeight=36；Wrap LineHeight=24 自然高 48 且绘制/选择 baseline 步进 24；TextArea 自然高 72+14=86、点击 line2 索引 2、固定 50 高 scrollMax=72-36；颜色-only 全局 `SetTheme` `layoutGen` 不变；pin `DarkTheme` 不受全局改 Metrics/颜色覆盖，未 pin 引擎跟随到 H=26；零 Metrics 字面量回退 FontSize 14、H≥28）。 |
| 1k 节点布局基线/回退与 0 alloc | `CGO_ENABLED=0 go test -run=^$ -bench=BenchmarkLayout -benchmem -count=5 ./ui`（根目录，无并发任务） | 中位耗时回退 ≤20%，0 B/op、0 allocs/op | `通过`（2026-12-23 Apple M1 Pro Go 1.25.12：基线中位 **80596 ns/op**；最终 5 次 `87734, 87339, 87201, 87355, 88386 ns/op`，中位 **87355 ns/op**，回退 **+8.4%** ≤ 20% 预算；每次 **0 B/op、0 allocs/op**。日志 `/tmp/v02-bench-baseline.txt`、`/tmp/v02-bench-final.txt`）。 |
| 原生 bitmap 带 Margin/MinMax 按钮文字不裁切溢出 | `CGO_ENABLED=0 go test ./internal/macos -count=1`（根目录） | CoreText bitmap 断言按钮几何在 Min/Max 内、Margin 不重叠且文字墨水在按钮内；包测试退出码 0 | `通过`（`TestBitmapMarginMinMaxButtonKeepsTextInsideButton` CoreText 实际度量与 CoreGraphics bitmap 像素通过；`internal/macos` 全包 1.63–2.18s 通过，含隐藏主线程原生窗口生命周期 smoke 与既有像素回归）。 |
| 无 cgo、静态、race、跨平台桩 | `CGO_ENABLED=0 go build ./... && CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./... -count=1 && CGO_ENABLED=0 go test -race ./ui -count=1`；`GOOS=darwin GOARCH=arm64` / `GOOS=linux GOARCH=amd64` / `GOOS=windows GOARCH=amd64` 各 `CGO_ENABLED=0 go build ./...`（根目录） | 全部退出码 0；gofmt 与 `import "C"` 扫描无输出 | `通过`（全部命令退出码 0；`go test ./...` 7 包 `ok`、counter 无测试文件；`ui` race `ok` 1.14s；三平台交叉 build 全过；全量已跟踪+未跟踪 Go 文件 gofmt 扫描空输出、`import "C"` 扫描无匹配）。 |
| 文档与 API 对账 | `cd website && bun install --frozen-lockfile && bun run doc:check` | 退出码 0 | `通过`（门禁自测 `# pass 9`、`# fail 0`；36 内容页、35 sidebar 项、23 组件页对账（含新增 `components/flow.md` 及 sidebar/卡片双向登记）与 8 篇指南，**296 条函数签名与 12 个 struct 字段**核对通过、28 个 GitHub 源码链接与 122 个本地链接通过；astro check 0 errors；构建 37 页、**2791 个链接含锚点 0 缺失**；仅保留未配置 `site` 的 sitemap 提示。最终同步 `v0.2.0` 版本声明、`AGENTS.md` 与迁移说明后于 2026-12-24 复跑，日志 `/tmp/v02-doc-check-pr.log`；同日 Go build/vet/test/race 与三平台交叉构建全部复跑通过）。 |
| 破坏性检查（变异测试） | 在 ovnfs 隔离检出 `v02-mut-flex`、`v02-mut-theme` 分别移除 `clampItemMain` 下限夹取与把 `setThemeSnapshot` 的 `metricsChanged` 改为 `false` 后跑 `go test ./ui`（检出目录） | 变异必须被测试抓出（非零退出），随后销毁检出 | `通过`（flex 变异退出码 1：`TestV02FlexShrinkWeightsMinFreezeAndNoShrink` 报 `clamped first shrink min W = 60, want 80`；theme 变异退出码 1：`SetTheme with changed Metrics did not run layout` 等 2 项失败；两个 ovnfs 检出均已 `ovnfs rm` 销毁，日志在 `/tmp/v02-mut-flex.log`、`/tmp/v02-mut-theme.log`，用户工作树未被变异）。 |
| 代码复核 | 只读 `reviewer` 子代理 + 主 Agent 按 Plan/路线图自检 | 无未处理 P0/P1 发现 | `通过`（主 Agent 自检发现并修复 3 项边界：`applyDims` 对固定 Width 节点的 Percent Min/Max 误以自身宽为基准、无界滚动哨兵参与 Percent MinWidth 运算、负/NaN Percent 未归 0；核查父子嵌套 scratch 隔离、Flow measure/place 共用换行函数、LineHeight 全链路一致）。只读子代理独立复核 `不可验证`：配置的 minimax 子代理模型 Token Plan 配额耗尽（`scout` 与 `reviewer` 各尝试 1 次均在约 1s 返回 HTTP 429 code 2056，未读取代码）。 |
| arm64 hosted runner 容量探测 | 临时分支独立 `arm64` job（`macos-latest` 或 `macos-15`）跑 PR checks | 记录是否获得 runner；必需 `go` context 保持不变 | `未执行`（按用户 2026-12-24 选择的方案 3，本 PR 只跑既有必需 `go`/`docs` 检查，未引入额外 `arm64` job；`.github/workflows/ci.yml` 保持不变，继续维持已实测稳定的 `macos-15-intel` 原生 `go`（本次 PR 与 main 分别 119s/93s 直接成功）加 `darwin/arm64` 交叉编译）。 |
| 远端 PR CI、合并 main、main CI、tag 与 Release | `gh pr checks 2`、`gh pr merge 2 --squash --delete-branch`、`gh run list --branch main`、`gh api .../git/refs/tags/v0.2.0`、`gh release view v0.2.0` | PR 必需 `go`/`docs` 通过；合并 commit 在 `main` 且 CI 绿；annotated tag `v0.2.0`（非轻量 tag）指向合并 commit；Release 公开 non-draft/non-prerelease；分支保护保留 | `通过`（2026-12-24：特性分支提交 `a686c7e90306387847407844371223f32d7f835b`；PR #2 https://github.com/amuluze/kite/pull/2 run `51486433237` 中 `go` job `159111325865` 119s `success`、`docs` job `159111326314` 26s `success`；squash 合并为 `main` 提交 `3e3afc1997ea4594aa698fdac90040106a45d399`（mergedAt `01:55:49Z`），远端分支已删除；`main` CI run `51486809945` 通过（`go` job `159112564837` 93s、`docs` job `159112565171` 36s）；annotated tag 对象 `ca8da839b18a1d0a7560792f9893e507221a1b66`（type `tag`、message `Kite v0.2.0`）指向合并 commit `3e3afc1`，本地 tag 对象与远端一致；Release https://github.com/amuluze/kite/releases/tag/v0.2.0 `isDraft=false`、`isPrerelease=false`、`publishedAt=2026-12-24T01:59:12Z`、`targetCommitish=main`、仅 GitHub 自动源码归档无二进制资产；分支保护回读 `strict=true`、必需检查 `go`/`docs`、禁强推/删分支保持原配置；README/AGENTS/getting-started 版本声明已在合并提交中更新为 `v0.2.0`。注：执行过程中本机代理 `127.0.0.1:7897` 到 GitHub 的上游隧道故障（`SSL_ERROR_SYSCALL`），本次 GitHub 操作通过会话命令内临时绕过代理直连完成，未修改用户代理软件或 `.gitconfig`。） |

## 风险与回滚 / 幂等语义

- **既有 Fill/布局回归**：将 `DimFill` 无显式 `Basis` 的 base 固定为 0 且只在 `definite` 主轴扩展、Shrink 自动 min 限定横向，优先保证现有 `ui` 布局测试零改动通过；任何因新 CSS 语义必须更新的旧断言须先在 Plan 说明理由，不为过测试而放宽新契约。回滚可整批 revert 本工作树改动（尚未 commit 时不可用 `git checkout .` 误伤用户改动；按本任务文件清单恢复）。
- **性能与分配**：Flex scratch 若每帧 `append` 超容量会产生一次性分配但稳态复用不增长；warm-up 后 `BenchmarkLayout` 必须 `0 allocs/op`，若超预算先查闭包/slice 逃逸再交付。
- **LineHeight 与 IME/选区错位**：多行 lineH 必须集中在同一 helper 计算并覆盖 measure/paint/scroll/caret/selection/IME 全链路，用新增 LineHeight 单测断言 caret/选区几何与实际 Op 行距一致，防只改绘制漏改命中。
- **SetTheme 双态**：`setThemeSnapshot` 比较归一化后的 `Metrics` 决定 `markAllLayoutDirty`；测试结束后恢复全局 `DefaultTheme`（`defer SetTheme(old)`）并关闭引擎，避免跨测试污染。
