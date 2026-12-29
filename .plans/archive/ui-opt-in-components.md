# Kite 可选组件包与组件补齐实施计划

> 状态: done
> task-id: ui-opt-in-components
> 关联 Task Spec: `.specs/tasks/archive/ui-opt-in-components.md`
> Domain Spec: `.specs/domain/component-extension.md`
> 基线: `main` `493d067eb5f7f4f2c503ff1e422dd84a1a60913d`（G8 922 / 公开导出 922 / 0 Experimental）；工作树中并行 soak 改动不属于本任务。
> 收口: 2026-12-29 已归档（工作树改动未创建提交、未打新 tag；用户未要求提交）。

## 实施约定

- 按 Task Spec 的 S1–S5 与 Domain Spec `UI001–UI012` 分批推进；Wave 1→3 的每一批都在 `doc:check` 与对应 Go 测试通过后再进入下一批。
- 新包只依赖公开 `ui` 与标准库；初始导出统一标 `Experimental:`；稳定化前不更新 `api-freeze.json`。
- 每批交付必须同时包含：组件实现、`ui.NewTester` 行为测试、gallery 示例、组件文档页与 sidebar/卡片登记。
- 当前为单写入者流程；各域包之间无共享可变状态，可在同一波次内并行实现，但 `GO_PACKAGES`、sidebar、`AGENTS.md`、`README.md` 与 `api.mdx` 由单一批次统一合并，避免门禁交叉冲突。
- 计划阶段不执行测试或探测命令；以下命令取自 `AGENTS.md`、`TEST.md` §0.3 与仓库现有脚本，实际执行结果按 `TEST.md` §8.1 写入本计划证据表。

## 实施顺序

1. **目录与门禁基建（先做）**
   - 建立 `ui/display`、`ui/feedback`、`ui/overlay`、`ui/inputs`、`ui/navigation`、`ui/media`、`ui/data`、`ui/calendar`、`ui/chart`、`ui/command`、`ui/markdown`、`ui/code` 可选包骨架；共享非公开辅助按需放 `ui/internal/`。
   - 写包文档与 import 边界测试（禁止 `internal/`、`internal/macos`、其他域包与 cgo 依赖）；扩展 `website/scripts/check-docs.mjs` 的 `GO_PACKAGES`/apidump 脚手架与 sidebar/卡片占位规则。
   - 同步 `AGENTS.md` 关键目录表与 `README.md` 目录树；可选包初始导出标 `Experimental:`。
   - 检查：`CGO_ENABLED=0 go test ./ui -run TestOptInImportBoundary`；`CGO_ENABLED=0 go build ./...`；`go list -deps ./examples/counter` 不含任一新域包；`cd website && npm run check:docs`。

2. **核心扩展契约 spike（引擎耦合项先行）**
   - 最小原型验证 `Drawer`/`Sheet` overlay、`AlertDialog`、多栏 `Splitter`/`resizable`、新组件 AX Role/Action、`Select` 分组、`Slider` 刻度。
   - 必须触碰引擎状态的先落核心 `ui` 公开 API，并补 `ui.NewTester` 与必要的原生桥测试；确认可由公开 API 组合的项记录边界，不在子包复制状态机。
   - 检查：`CGO_ENABLED=0 go test ./ui ./internal/macos -run 'Overlay|Dialog|Splitter|AX|Select|Slider'`；`CGO_ENABLED=0 go build ./...`；结论写入证据表。

3. **Wave 1：高频基础组件**
   - 交付 `ui/display`、`ui/feedback`、`ui/overlay` 基础项、`ui/inputs` 基础项与 `ui/navigation` 简单项（对应 Task Spec 分包表；优先 `label`/`card`/`badge`/`tag`/`kbd`、`alert`/`empty`/`result`/`skeleton`/`spinner`、`alert-dialog`/`dropdown-menu`、`form`/`input-number`/`input-otp`/`input-tag`/`rate`/`toggle`/`toggle-group`、`accordion`/`breadcrumb`/`pagination`/`steps`/`timeline`/`anchor`）。
   - 每个组件补 `NewTester` 正常/边界/禁用/焦点键盘测试、主题与 AX 断言、gallery 页面、组件页（API/Frontmatter/sidebar/卡片）。
   - 检查：`CGO_ENABLED=0 go test ./ui/display ./ui/feedback ./ui/overlay ./ui/inputs ./ui/navigation`；`cd website && npm run check:docs`；`CGO_ENABLED=0 go build ./examples/gallery`。

4. **Wave 2：复杂输入、导航、媒体、数据与 overlay 扩展**
   - 交付 `multi-select`/`select-groups`/`single-select`/`autocomplete`/`mentions`/`transfer`/`upload`/`questionnaire`，`sidebar`/`navigation-menu`/`menubar`（窗口内）/`editable-tabs`/`tree-navigation`/`dock`/`tour`。
   - 交付 `avatar`/`avatar-editor`/`attachment`/`carousel`/`image-preview`/`bubble`/`message`/`message-scroller`/`comment`，`column-resize`/`reorder-list`/`reorder-grid`；并完成 `Drawer`/`Sheet` 核心与子包闭环。
   - 重点回归禁用、焦点圈定/恢复、Pointer 捕获、关闭/摘除 owner 清理与 AX 树。
   - 检查：对应域包 `CGO_ENABLED=0 go test ./ui/...`（按批次精确包列表）；`CGO_ENABLED=0 go test ./ui/overlay ./ui/inputs ./internal/macos -run '...'`；gallery 构建。

5. **Wave 3：重型域包（按风险先 spike 后实现）**
   - `ui/calendar`：`calendar`/`date-picker`/`time-picker`（复用 `DateInput`+`Popover` 或最小核心扩展）。
   - `ui/markdown`：复用 `RichText`/`Wrap`/`ImageView`/`Scroll`，纯 Go 解析与渲染。
   - `ui/chart`：`Canvas`/`Draw`/`DrawOver` + `chart-downsample`/`graph`；`ui/command`：`Dialog`/`Popover`+`TextInput`+`List`。
   - 检查：各包 Tester 行为与确定性场景 Op/像素测试；`CGO_ENABLED=0 go test ./ui/calendar ./ui/markdown ./ui/chart ./ui/command`；gallery 构建；亮暗主题与 Reduce Motion 边界。

6. **`ui/code` 专项（最高风险，独立闸门）**
   - 先实现 `code-diff`/`code-merge` 只读渲染与虚拟滚动，再评估 `code-editor`。
   - 核心多行文本/IME/选区 API 足够则实现；不足则先补核心并更新 Task Spec/本计划依赖记录。
   - 无法闭环则拆出后续任务并标明未覆盖项，不提交占位、mock 或伪实现。
   - 检查：`CGO_ENABLED=0 go test ./ui/code`；涉及核心文本改动时追加 `CGO_ENABLED=0 go test ./ui -run 'Text|IME|Selection'` 与 `./internal/macos` 文本度量测试。

7. **文档/API/门禁与稳定化提升**
   - 补齐组件页、sidebar、`components.mdx` 卡片与可选包说明；新包加入 `GO_PACKAGES`/apidump/`api.mdx`。
   - 按 gallery + RepoLens dogfooding 逐批把验证通过的符号从 `Experimental:` 提升；仅对有意稳定增量运行 `cd website && node scripts/check-docs.mjs --update-api-freeze`。
   - 同步 CI `-race`/包列表、`AGENTS.md`、`README.md` 与架构文档。
   - 检查：`cd website && npm run doc:check`；`CGO_ENABLED=0 go test -race ./ui ./ui/<domain>/...`（按 CI 同步后的列表）。

8. **收口与归档**
   - 执行完整门禁并把命令、日期、环境与四态结果写入本计划证据表；稳定结论回写 README、架构文档与组件页。
   - 更新状态后用 `git mv` 归档至 `.plans/archive/ui-opt-in-components.md`，清理指向旧路径的引用；除非用户明确要求，不自动提交或推送。
   - 检查：`gofmt -l .`、`CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go vet ./...`、`CGO_ENABLED=0 go test ./...`、跨平台构建、`cd website && npm run doc:check`、人工 gallery 冒烟记录。

## 证据映射

| 验收 | 证据类型 | 命令 / 路径（工作目录） | 通过判据 | 记录方式 |
|---|---|---|---|---|
| S1.1/S1.2 | 静态 + Go 单测/门禁 | `.`：`CGO_ENABLED=0 go test ./ui -run TestOptInImportBoundary`；`gofmt -l .` | 可选包目录存在、无禁止 import、无 cgo/macOS 依赖 | 计划证据表 + CI 日志 |
| S1.3 | 静态 | `.`：`go list -deps ./examples/counter` | 输出不含任一新 `github.com/amuluze/kite/ui/<domain>` 包 | 计划证据表 |
| S2.1/S2.2 | Go 单测 + 无窗口 UI + 原生桥 | `.`：`CGO_ENABLED=0 go test ./ui ./internal/macos -run '...'`；`cd website && npm run doc:check` | 核心新增有正常/边界/失败用例；既有 G8 922 项无删除/签名变更 | 计划证据表 |
| S3.1/S3.2 | 无窗口 UI + 单元 + 构建 | `.`：`CGO_ENABLED=0 go test ./ui/<domain>/...`；`CGO_ENABLED=0 go build ./examples/gallery` | 每组件有 Tester 断言、文档页/卡片/侧栏覆盖、gallery 示例 | 分波次计划证据表 |
| S3.3 | 单元/无窗口 + 人工评审 | `.`：`CGO_ENABLED=0 go test ./ui/code`；核心变更追加 `./ui`、`./internal/macos` 测试 | diff/merge 先可用；editor 有明确核心能力结论，缺失项不伪装完成 | 计划证据表（四态） |
| S4.1/S4.2/S4.3 | 文档/API 门禁 | `website/`：`npm run doc:check` | `check-docs`/apidump/G5/G8/链接/构建全通过；Experimental 未误改基线 | 计划证据表 + CI `docs` |
| S5.1/S5.2 | 实机/人工 + dogfooding | `.`：`CGO_ENABLED=0 go run ./examples/gallery`、RepoLens 构建/测试；对应验证记录 | 验证通过的项才提升 G8；未验证标 `未执行/不可验证`；无占位组件 | 计划证据表 |
| S5.3 | 静态 + Go + 跨平台 | `.`：`gofmt -l .`、`CGO_ENABLED=0 go build ./...`、`go vet ./...`、`go test ./...`；`GOOS=darwin GOARCH=arm64`、`GOOS=linux GOARCH=amd64`、`GOOS=windows GOARCH=amd64` 构建 | 全退出码 0；人工窗口项如实四态 | 计划证据表 + CI `go` |

## 风险与回滚 / 幂等语义

1. **新目录与公开包导致文档/API 门禁或 API 面膨胀**
   - 新包初始 `Experimental:`，同批更新 `GO_PACKAGES`/sidebar/卡片/目录地图；失败仅回滚新增包及门禁条目，不触碰既有公开包。
   - 稳定化前不改 `api-freeze.json`；门禁更新与组件变更同批提交，保证 `doc:check` 可重跑且不产生重复登记。
2. **Overlay/焦点/AX/文本引擎扩展风险**
   - 先 spike 再决定最小核心 API；引擎/原生桥测试失败时停止新组件波次，先修核心契约。
   - 回滚核心提交时同步移除依赖它的子包入口，避免保留半套状态机。
3. **`ui/code` 与重型域组件可能缺核心原语**
   - 独立闸门，`code-editor` 可拆为后续任务；不允许 stub、mock 或未执行冒烟冒充通过。
   - 计划中如实记录未覆盖项与四态，不把扩展缺口写成已实现。
4. **长尾组件无 dogfooding 造成 API 冗余**
   - Wave 4 仅保留有真实使用或示例价值项；删除未验证包时同步移除文档、sidebar、卡片、`GO_PACKAGES` 与目录地图。
   - 生成/登记步骤保持幂等：重复运行不产生重复 sidebar、卡片或基线条目。
5. **并行改动与提交边界**
   - 当前 `internal/tools/soakprobe` 等并行改动不属于本任务；实现与提交仅限本任务路径。
   - 不自动提交、推送或打 tag（除非用户明确要求）；回滚按新增目录/文件逐批移除，不影响用户并行改动。

## 验证证据（2026-12-29，darwin/arm64）

- `gofmt -l .`：无输出；`CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go vet ./...`：通过。
- `CGO_ENABLED=0 go test -count=1 ./...`：全部通过（根包、ui、12 个可选包、update、cmd、internal、RepoLens、gallery）；`CGO_ENABLED=0 go test -race ./ui/...`：14 个 ui 包全部通过；`GOOS=darwin GOARCH=arm64`、`GOOS=linux GOARCH=amd64`、`GOOS=windows GOARCH=amd64` 的 `go build ./...`：通过。
- `go list -deps ./examples/counter`：不含任何 `ui/<domain>` 可选包；`TestOptInImportBoundary`：通过；RepoLens 已接入 `display.Badge` 工具条 dogfooding，`./apps/repolens/internal/appui` 与 `./apps/repolens` 测试通过。
- `cd website && npm run doc:check`：通过（自测 23/23；68 内容页/67 侧栏项/50 组件页；G5 反向覆盖 1766 导出符号缺失 0；G8 基线 922 不变；代码块 126/127 编译 + 1 已注明 no-compile；astro build 69 页；站内链接 7552/0 缺失；sitemap/robots 通过）。
- 真实窗口 gallery 人工冒烟：`未执行`（当前无交互桌面验收会话；按 TEST.md §8.1 四态记录，不写成通过；自动化 gallery Tester 与诊断检查通过）。
