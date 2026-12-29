# Kite 可选组件包与组件补齐

> 状态: done
> task-id: ui-opt-in-components
> 来源: 2026-12-28 用户确认的 Kite 与 Viva 组件差距分析及目录/组件补齐方案

## 目标

在不改变 Kite 现有公开包路径与既有导出符号的前提下，新增 `ui/<domain>/` 可选组件包，按域补齐 Viva 对照中 90 个非直接等价组件（70 缺失 + 20 部分覆盖），并同步目录地图、文档站、API/G8 门禁与示例验证。

## 范围

### S1 可选组件目录与依赖边界

根因：当前 `ui/` 单包承载全部组件；把 90 个新增组件继续堆入核心会扩大依赖闭包、公开 API 与文档门禁，无法按需引入。

- 验收 1.1：新增 `ui/display`、`ui/feedback`、`ui/overlay`、`ui/inputs`、`ui/navigation`、`ui/media`、`ui/data`、`ui/calendar`、`ui/chart`、`ui/command`、`ui/markdown`、`ui/code` 可选包（必要时 `ui/internal/` 放非公开共享辅助）；不移动根包、`ui`、`update` 既有目录与导出符号。
- 验收 1.2：可选包只依赖公开 `ui` 与标准库，不能 import `internal/`、`internal/macos` 或其他域包；保持无 cgo、无 macOS 依赖。
- 验收 1.3：只 import 核心 `ui` 的示例（`examples/counter`）依赖闭包不包含任何 `ui/<domain>` 包。

### S2 核心扩展契约

根因：overlay、焦点、AX、多栏分栏等能力属于引擎状态机，若在子包复制会破坏单一场景语言、焦点圈定与无障碍一致性。

- 验收 2.1：`Drawer`/`Sheet`、`AlertDialog` 所需 overlay 能力、`Splitter` 多栏 `resizable`、新组件所需 AX Role/Action、`Select` 分组选项、`Slider` 刻度等按 spike 结论落为核心 `ui` 公开 API 或确认可由公开 API 组合；核心实现须带 `ui.NewTester` 及必要的原生桥测试。
- 验收 2.2：核心新增只做最小必要扩展；原有 G8 导出（当前 922 项）无删除、无签名变更，新增符号在稳定化前保持 `Experimental:`。

### S3 组件分批补齐

根因：上一轮分析中 Viva 116 仅 26 个有直接等价；缺少 70 个、20 个部分覆盖，缺口集中在输入、导航、反馈、媒体与重型域组件。

- 验收 3.1：按下表将 90 个非直接等价项归属到对应包并按 Wave 1→3 实现（Wave 4 长尾按 dogfooding 决定是否保留）；不要求为凑 116 数量实现无使用场景 API。

| 包 | 目标组件 |
|---|---|
| 核心 `ui` 扩展 | `drawer`、`sheet`、`resizable`（复用/扩展 `Splitter` 多栏能力） |
| `ui/display` | `label`、`card`、`badge`、`tag`、`kbd`、`item`、`aspect-ratio`、`labeled-divider`、`marker`、`typography`、`expandable-text`、`color-swatch`、`button-group`、`descriptions`、`statistic`、`metric-card`、`icon-hover` |
| `ui/feedback` | `alert`、`empty`、`result`、`skeleton`、`spinner`、`progress-ring`、`indicator` |
| `ui/overlay` | `alert-dialog`、`dropdown-menu`、`popconfirm`、`hover-card`、`tour` |
| `ui/inputs` | `form`、`input-group`、`input-number`、`input-otp`、`input-tag`、`autocomplete`、`mentions`、`multi-select`、`select-groups`、`single-select`、`rate`、`toggle`、`toggle-group`、`segmented-control`、`split-button`、`slider-marks`、`transfer`、`upload`、`questionnaire` |
| `ui/navigation` | `accordion`、`collapsible`、`anchor`、`breadcrumb`、`pagination`、`steps`、`timeline`、`dock`、`sidebar`、`navigation-menu`、`menubar`（窗口内版本，区别于 macOS 原生 `App.SetMenu`）、`tree-navigation`、`overflow-list`、`editable-tabs` |
| `ui/media` | `avatar`、`avatar-editor`、`attachment`、`carousel`、`image-preview`、`bubble`、`message`、`message-scroller`、`comment` |
| `ui/data` | `column-resize`、`reorder-list`、`reorder-grid` |
| `ui/calendar` | `calendar`、`date-picker`、`time-picker` |
| `ui/chart` | `chart`、`chart-area`、`chart-bar`、`chart-downsample`、`graph` |
| `ui/command` | `command` |
| `ui/markdown` | `markdown` |
| `ui/code` | `code-diff`、`code-editor`、`code-merge` |

- 验收 3.2：每个交付组件提供 `*ui.Node` 构造器/状态 API、主题 token 与链式样式、键盘/指针/焦点/禁用行为、AX Role/Value/Action、`ui.NewTester` 正常与边界/禁用/失败测试、`examples/gallery` 示例与组件文档页。
- 验收 3.3：`ui/code` 先 `code-diff`/`code-merge` 后评估 `code-editor`；若核心文本 API 不足，先补核心或拆为后续任务并记录缺口，不能留占位实现。

### S4 文档、API 与门禁同步

根因：新增目录/公开包会触发布局地图、sidebar/卡片覆盖、G5/G8 与 `go doc` 对账门禁；不同步会让 `doc:check` 失效或产生未登记公开符号。

- 验收 4.1：同步 `AGENTS.md` 关键目录表与 `README.md` 目录树/架构说明；新组件页沿用 `website/src/content/docs/components/<slug>.md` 扁平 slug；更新 sidebar、`components.mdx` 卡片与可选包说明。
- 验收 4.2：扩展 `website/scripts/check-docs.mjs` 的 `GO_PACKAGES`/apidump 覆盖；新包 `Experimental:` 期间不改 `api-freeze.json`；稳定化时显式更新基线并同步 `api.mdx`。
- 验收 4.3：CI 与开发命令中的 `-race`/测试包集合覆盖新增公开包；`cd website && npm run doc:check` 通过。

### S5 示例、dogfooding 与稳定化

根因：目录/组件扩展若只靠单元测试，无法证明真实应用可用与渲染/无障碍边界；新公开 API 也需 dogfooding 后再进入 G8。

- 验收 5.1：`examples/gallery` 按域提供可运行示例；至少一批组件在 RepoLens 或等价真实应用中完成 dogfooding，记录发现与修复。
- 验收 5.2：所有新组件先标 `Experimental:`；经 gallery/真实应用验证后，稳定项才提升为 G8 并更新基线；未验证项保留 Experimental，不冒充稳定或通过。
- 验收 5.3：无 cgo 构建/测试与跨平台桩构建通过；窗口/gallery 真实运行等人工项按 `TEST.md` §8.1 四态记录，未执行不写通过。

## 非目标

1. 不修改根包、`ui`、`update` 既有公开包目录、导入路径与既有导出签名（1.0/G8 稳定承诺）；不删除或重命名现有组件。
2. 不为追平 Viva 116 个目录页 1:1 复制无需求长尾组件；不提供无证据的 stub、占位或伪实现。
3. 不引入 cgo、WebView、GPU 渲染或外部运行时依赖；不建立第二套主题、样式或布局体系。
4. 不允许可选包访问 `ui` 未导出实现，或复制 overlay/焦点/文本/表格引擎状态机。
5. 本任务不执行正式 Release、打 tag、公证或修改发布签名流程。

## Domain Spec 同步说明

已启用 `.specs/domain/`，本任务遵守 `.specs/domain/component-extension.md`（`UI001–UI012`）：核心/可选包分层、依赖边界、公开扩展契约、稳定化门禁、主题/AX/文档同步与可回滚幂等均以该文档为最高约束。其他长期约束落点：`AGENTS.md`（无 cgo、单一场景语言、主题唯一来源、公开包保护）、`README.md` 与 `website/src/content/docs/docs/architecture.md`（包边界与架构）、对应组件页（用户契约）；目录变更按 `DOCUMENT.md` §3.10 同步 `AGENTS.md` 关键目录表与 README 目录树。实现若触发领域边界变更，先修订该 Domain Spec 并同步本 Task Spec/Plan。

## 验证

按 `TEST.md` §3 与 §8.1 执行并记录：新增包定向 `CGO_ENABLED=0 go test ./ui/<domain>/...`；全量 `CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go vet ./...`、`CGO_ENABLED=0 go test ./...`、`gofmt -l .`；CI 同等 `-race` 与 `GOOS=darwin GOARCH=arm64`、`GOOS=linux GOARCH=amd64`、`GOOS=windows GOARCH=amd64` 构建；文档 `cd website && npm run doc:check`；真实窗口 gallery 冒烟按人工步骤记录四态。公开 API 变更同步 `api.mdx`/组件页并核对 G8 冻结基线。
