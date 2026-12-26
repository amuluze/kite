# 第二梯队推进（v1.2.0 准备：原语、转正、RepoLens 驱动扩展）

> 状态: done（2026-12-25 完成全部 Wave 1/2 切片与文档收口、全量 Go 与 `doc:check` 验证；收尾将分支指针退回 `origin/main` 并保留未提交工作树，未推送）
> task-id: second-tier-v1.2-prep
> 来源: 用户指令「继续按第二梯队推进」。

## 范围（对应第二梯队三项建议）

1. **工具型桌面 UI 原语（全部 `Experimental:`，不进 G8 基线）**
   - **等宽字体**：`(*Node).Monospace(on ...bool) *Node`；可选扩展接口 `MonospaceMeasurer`（不修改冻结的 `TextMeasurer`）；`OpKind` 尾部追加 `OpTextMono`（不修改冻结 `Op` 字段）；`internal/macos` 用 `NSFont monospacedSystemFontOfSize:weight:` 与独立 CTLine/字体缓存条目；`ui` 启发式度量与布局/绘制同源；覆盖 Text/Wrap/TextInput/TextArea（RichText 由实现评估并记录边界）。
   - **语义色**：`ThemeColor` 尾部追加 `ThemeSuccess`/`ThemeWarning` 常量，`(*Theme).color` 按主题背景明暗解析（不改冻结 `Theme` struct 字段）：Light success `#1a7f37` / warning `#9a6700`；Dark success `#3fb950` / warning `#d29922`。
   - **日期输入**：`DateInput(value *Signal[string], opts ...DateInputOptions) *Node`（`YYYY-MM-DD` 校验、`Min`/`Max`/`Required`、内联错误、Up/Down ±1 天步进）；RepoLens 提交过滤增加"起始日期"过滤。
2. **Experimental → Stable 转正（为 v1.2.0 准备，更新 G8 基线）**
   - 转正：`Splitter`/`(*Node).MinPane`、`RadioGroup`/`(*Node).RadioDirection`、`FormField`/`(*Node).FieldHelp`/`(*Node).FieldError`、`Title`（共 8 个符号，G8 809 → **817**，`api-freeze.json` 由 `--update-api-freeze` 显式更新；`api.mdx` 重生成）。
   - 继续留实验区：`Combobox`、`Table`、`Tree`、`Tooltip`、`Dialog`/`Popover`/`Toaster`、Tester 诊断、本轮新增原语。
   - RepoLens 设置页主题控制改用 `RadioGroup`（横向）验证转正组件真实使用。
3. **RepoLens 真实驱动的大组件扩展（`Experimental:`）**
   - `TableColumn` 新增 `Resizable bool`、`MinWidth float64`：表头边界拖拽调整列宽（指针捕获、最小宽度、排序点击不冲突、单元格与表头同步）；RepoLens 提交表启用。
   - `TreeMulti[T,K,V](roots, childrenOf, key, label, selected *Signal[[]K]) *Node`：多选树（Plain 点击替换、Cmd/Ctrl 切换、Shift 范围、键盘/展开收起/锚点与外部信号同步）；RepoLens 提供本地分支多选与批量删除（确认 Dialog）。
   - `update.UpdatePromptView(model, opts)`（`update` 包 `Experimental` 轻量更新弹窗内容：状态/版本/进度/错误/检查/下载/安装/取消/打开设置，`OnInstall` 回调、可覆盖文案与状态格式化）；RepoLens 更新 Dialog 改用它。

## 实施步骤与并行切分

1. **Wave 1（5 个独立 ovnfs checkout 并行；仅改各自文件，不碰共享文档）**
   - `T2MonoColor`：`ui` 样式/文本/绘制/引擎测量 + `internal/macos` 字体/绘制/测量 + 测试（`ui/monospace_test.go`、主题色测试、`internal/macos` 等宽测试）；不更新 `api.mdx`/`api-freeze`。
   - `T2DateInput`：新建 `ui/dateinput.go` + `ui/dateinput_test.go`。
   - `T2TableResize`：`ui/table.go` + `ui/table_resize_test.go`。
   - `T2TreeMulti`：`ui/tree.go`（及必要的 `ui/list.go` 内部钩子）+ `ui/tree_multi_test.go`。
   - `T2UpdatePrompt`：新建 `update/prompt.go` + `update/prompt_test.go`。
2. **主进程并行**：转正 go doc 注释（`ui/splitter.go`、`ui/radio.go`、`ui/formfield.go`）与三张组件页去 Experimental 措辞。
3. **合入与基线圈**：`ovnfs land` 依次合入 Wave 1；`ui`/`update`/`internal/macos` 相关测试全绿；`node website/scripts/generate-api-reference.mjs`；`node website/scripts/check-docs.mjs --update-api-freeze`（809 → 817，核对恰为 8 个转正符号）；更新 `docs/styling.md`、`text.md`、`table.md`、`tree.md`、`text-input`/新 `date-input` 页（含 sidebar/`components.mdx`）、`updating.md`、`stability.md`（新增 `v1.1.1` 之后 `main` 未发布增量与 809→817 说明）、`architecture.md`、`README.md`、`AGENTS.md`（含 OpKind 数量）。
4. **Wave 2（RepoLens 集成与测试）**：在合入后的主分支开 checkout 完成 RepoLens 侧：Diff 等宽与 `ThemeSuccess`、`RadioGroup` 设置、`DateInput` 日期过滤（`gitsvc` 可选 since）、可调整列宽提交表、`TreeMulti` 批量删除本地分支（`gitsvc` DeleteBranch + 确认 Dialog）、`UpdatePromptView` 接入；补 `appui`/`gitsvc` 测试并保持 Tester 诊断零误报。
5. **验证与收尾**：本地安静机器串行采集（如需）不新增性能声明；最终运行全量 Go 门禁（build/vet/test/race/四平台交叉/gofmt/零 cgo）、`cd website && npm run doc:check`；归档本 Plan；跨平台 chrome 抽检新增/更新页面（若有 new page）；工作树保持未提交并汇报四态。

## 证据映射

| 验收项 | 四态目标 | 证据 / 判据 |
| --- | --- | --- |
| 等宽字体度量/绘制一致 | `通过` | `ui` 启发式与 `internal/macos` CoreText 测试：等宽下 ASCII 单字宽一致且 `OpTextMono` 发射；Text/Wrap/TextInput/TextArea 布局与绘制同源；Tester `Texts()` 仍可读等宽文本 |
| 语义色 Success/Warning | `通过` | DefaultTheme/DarkTheme 下 Foreground(ThemeSuccess/ThemeWarning) 渲染颜色与切换主题后重解析测试 |
| DateInput 校验与步进 | `通过` | Tester 测试：格式/范围/Required 错误内联显示、Up/Down ±1 天、外部信号同步、诊断零误报 |
| Experimental 转正与 G8 基线圈 | `通过` | 三文件 go doc 无 `Experimental:` 首行；`generate-api-reference.mjs` + `--update-api-freeze` 恰新增 8 符号（809→817）且其余符号零变化；`doc:check` 通过 |
| Table 列宽拖拽 | `通过` | Tester 拖拽边界后表头/单元格宽度同步变化、MinWidth 夹取、非 Resizable 列不影响排序点击 |
| Tree 多选 | `通过` | 点击/Cmd/Shift/键盘/外部信号/折叠剪枝/泄漏回收测试通过 |
| 更新提示组件 | `通过` | Tester 覆盖各状态按钮显隐/禁用、进度、错误、OnInstall 回调与失败显示、文案覆盖 |
| RepoLens 集成 | `通过` | `go test ./apps/repolens/...`（含真实 git 仓库测试、appui Tester 测试、`TestGalleryAllTabsHaveCleanTesterDiagnostics` 类诊断零误报）|
| 全量门禁与文档 | `通过` | `CGO_ENABLED=0 go build/vet/test ./... -count=1`、`-race ./ui ./update`、四平台交叉构建、`cd website && npm run doc:check` 退出 0；新增/改动页浏览器检查 |

## 风险与回滚

- **冻结面**：`TextMeasurer`、`Op`、`Theme`、`TextMetrics`、`ThemeMetrics` 字段零改动；新原语全部 `Experimental:`；`OpTextMono`/`ThemeSuccess`/`ThemeWarning` 仅在常量尾部追加；G8 仅因 8 个显式转正符号更新。
- **等宽传播重构**：`ui` 文本测量调用点较多（layout/paint/textarea_wrap/rich_text/static_select/tabs/composition/ime_index/tooltip）；必须保留比例字体路径行为不变（全量既有 `ui` 测试回归）。
- **Table/Tree 交互回归**：现有 `Table`/`Tree` 单选用法与 `TableSort`/`ExpandAll` 必须保持；新能力默认关闭/新构造器，避免影响既有用法与 RepoLens 主流程。
- **RepoLens 诊断**：新增 View 代码不得引入 `Untracked`/`OwnedWrites`/`StaticEffects` 误报（内部簿记用 `derivedWriteScope`）。
- **回滚**：整批为纯增量；若某切片不稳定可独立 revert 对应提交/文件，不触碰 v1.1.1 已发布内容。

## 实施结果与验证证据（2026-12-25）

本地特性分支 `feat/second-tier-v1.2-prep` 已推进全部三项目标（未推送；收尾退回未提交工作树）：主要提交 `dceb8e4`（Plan）、`422027d`（转正 8 符号）、`c997be2`（DateInput）、`5a343dc`（TreeMulti）、`7b9b608`（UpdatePrompt）、`210864b`（Table resize）、`5d7ce12`（Monospace + ThemeSuccess/Warning）、`9b80db2`（docs + api-freeze 809→817 + api.mdx）、`763b6ca`（RepoLens 集成）、`38c8e30`（UpdatePrompt VersionText 本地化）。

| 验收项 | 四态 | 实际证据 |
| --- | --- | --- |
| 等宽字体 + ThemeSuccess/ThemeWarning | `通过` | `ui/monospace_test.go`、`ui/theme_semantic_test.go`、`internal/macos/text_mono_test.go`；`CGO_ENABLED=0 go test ./ui ./internal/macos -count=1` 通过 |
| DateInput | `通过` | `ui/dateinput_test.go`（格式/闰日/范围/Required 校验、内联错误、Up/Down 夹取、外部同步、诊断/泄漏）；`CGO_ENABLED=0 go test ./ui -run DateInput -count=1` 与全 `./ui` 通过 |
| Experimental 转正与 G8 基线圈 | `通过` | 8 个符号移除 `Experimental:`；`node scripts/check-docs.mjs --update-api-freeze` 输出 **817**（精确新增 8 项、0 删除）；`api.mdx` 重生成（916 导出符号 0 缺失）；`check-docs.mjs` 通过 |
| Table 列宽拖拽 | `通过` | `ui/table_resize_test.go`（表头/单元格同步、相邻列补偿、MinWidth 夹取、末列/非 Resizable/排序/选中/滚动保持、诊断零误报）；`go test ./ui -run Table` 与全 `./ui` 通过 |
| TreeMulti | `通过` | `ui/tree_multi_test.go`（普通/Cmd/Shift、外部 `[]K` 同步、折叠剪枝保留外部值、键盘/展开收起/循环保护/诊断/泄漏）；`go test ./ui -run Tree` 与全 `./ui` 通过 |
| UpdatePrompt | `通过` | `update/prompt_test.go`（各状态/版本/进度/错误/按钮启禁、OnInstall 失败显示、设置/取消、nil model、Labels/StatusText/VersionText 覆盖、Dialog/诊断）；`go test ./update -count=1` 通过 |
| RepoLens 真实集成 | `通过` | `763b6ca` + `38c8e30`；`CGO_ENABLED=0 go test ./apps/repolens/... -count=1` 全部通过（import 边界、gitsvc 日期过滤/`DeleteBranch`、prefs `since_date`、appui Diff 等宽+`ThemeSuccess`/RadioGroup/DateInput/可调列宽/`TreeMulti` 批量删除/`UpdatePromptView` 中文 `VersionText` 与诊断零误报） |
| 全量 Go 门禁 | `通过` | gofmt 无未格式化、零 `import "C"`；`CGO_ENABLED=0 go build ./...`、`go vet ./...`、`go test ./... -count=1` 全 ok；`go test -race ./ui ./update -count=1` 通过；darwin/arm64、darwin/amd64、linux/amd64、windows/amd64 交叉构建通过 |
| 文档门禁与站点 | `通过` | `cd website && npm run doc:check` 退出 0（门禁自测 23/23、56 内容页/55 sidebar/38 组件页/13 指南、1070 签名/91 struct/30 CLI、916 导出符号 0 缺失、G8 817、代码块实编译、站内链接与 sitemap 通过；详见 `website/README.md` 验证记录与 `stability.md`） |
| 浏览器页面抽检 | `通过` | 无头 WebKit（omp managed）对 `/components/date-input/`、`/components/table/`、`/components/tree/`、`/docs/real-app/`、`/docs/stability/`、`/components/text/`、`/docs/styling/` 7 页 × 桌面 1280×800 + 移动 390×844 × 明/暗检查：h1 正确、`data-theme` 切换生效、无横向溢出、0 JS 错误；DateInput 明/暗截图目检正常。 |
