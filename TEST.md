# Kite 测试与验证规范

> **项目版规范**：规定 Kite（纯 Go 无 cgo macOS UI 框架 + Starlight 文档站）的测试分层、放置位置、稳定性设计、验证命令与证据记录格式。
>
> 本文件由通用测试模板落地为 Kite 实例：Kite 没有服务端 handler/repository/数据库或独立 Web 前端组件运行时，UI 行为通过无窗口 `ui.NewTester`、同包 Go 单元测试与原生主线程测试验证；文档契约通过 `website/scripts/` 门禁验证。为兼容已安装技能（`.omp/skills/`），保留 §0–§10 编号与 §3、§4、§5、§6、§7、§8.1 等章节锚点。文档治理与门禁目标见配套规范 `DOCUMENT.md`。

## 0. 规范定位

### 0.1 回答的问题

本文回答「什么行为必须有测试、测试放在哪、如何稳定运行、如何证明」。它不替代：

| 文档 / 机制 | 职责 |
|-------------|------|
| `website/src/content/docs/`（指南、组件页）与可选 `.specs/domain/` | 对外行为、边界与使用契约的文字说明（Domain Spec 为可选长期不变量目录） |
| `AGENTS.md`、`website/README.md` | 开发/测试/门禁命令与执行目录登记 |
| `.github/workflows/ci.yml` | CI 实际执行矩阵（必需 `go` 在 `macos-15-intel` 跑原生 x86_64 测试并交叉编译 arm64；非阻断 `go-arm64` 在 `macos-latest` 跑原生 arm64 测试与竞态测试；必需 `docs` 在 `ubuntu-latest` 跑纯 Go 对账与 Starlight 构建） |
| `website/scripts/` 门禁与自测 | 文档结构、链接/锚点与 `go doc` 签名/字段契约的自动核对 |

规范性用语（必须 / 应 / 可以）见 `DOCUMENT.md` §0.2；验证结果四态见本文 §8.1。

### 0.2 测试与验证体系

Kite 按证据成本从低到高分为以下层级。原则：先用最低成本层级锁定行为，再按风险补原生主线程或实机证据；不要用打开窗口的手动测试替代可以写进 `go test` 的确定性断言。

| 层级 | 目标 | Kite 典型形态 |
|------|------|---------------|
| 静态检查 | 编译、类型、vet、格式、无 cgo | `CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go vet ./...`、`gofmt -l`、`astro check` |
| Go 单元测试 | 响应式、布局、样式、组件状态、边界与失败语义、打包逻辑、自动更新与可选组件包 | `ui/*_test.go`、`ui/<domain>/*_test.go`（可选组件包）、`update/*_test.go`、`app/*_test.go`、`cmd/kite/*_test.go`、`internal/macos/*_test.go` |
| 无窗口 UI 行为测试 | 真实布局、场景绘制、命中、焦点、键盘、指针、拖拽、IME 与剪贴板 | `ui.NewTester` 驱动 `ClickText`/`Press`/`Drag`/`Type` 后断言 `Texts()`、`Scene()`、`Bounds()`、信号值 |
| 契约 / 门禁测试 | 文档结构与组件章节契约、目录/计划/Task Spec 布局、可选组件清单、站内链接与锚点、公开 API 签名/字段与 G8 冻结、CLI 参数与代码块编译 | `website/scripts/*.test.mjs` 隔离自测 + `check-docs.mjs` / `check-code-blocks.mjs` / `check-links.mjs` / `check-sitemap.mjs` 对真实仓库执行 |
| 原生主线程与后端测试 | AppKit 回调、purego 桥接、CoreText 度量/绘制、菜单校验、无障碍桥接、窗口生命周期 | `internal/macos` 与 `app` 包 darwin 测试（部分使用子进程主 OS 线程冒烟，如 `TestMain` 模式） |
| 文档站构建与浏览器检查 | Starlight 构建、类型、Pagefind 索引、站内路由、亮暗主题与响应式布局 | `cd website && npm run doc:check` + 真实浏览器打开预览 |
| 性能与长时 soak 探针 | 冷启动/空闲/过渡指标采样、纯空闲或程序化高频交互长时稳定性与 footprint/CPU 曲线 | `go run ./internal/tools/perfprobe`（`-runs`，默认 8 次子进程）与 `go run ./internal/tools/soakprobe`（`-mode idle` 或 `-mode interactive`；darwin 实现、其它平台桩，探针运行**不进 `go test ./...` 也不进 CI**；仅其 `proc_pid_rusage` 采样缓冲区尺寸有单元回归测试 `TestSampleProcDoesNotOverflowStruct`） |
| 实机人工冒烟 | 真实输入法候选窗、VoiceOver/辅助功能权限、文件拖入、打包后 `.app` 签名运行 | `CGO_ENABLED=0 go run ./examples/...` 或构建产物在 macOS 上实机操作并记录环境与结果 |

### 0.3 Kite 工具链与命令

Kite 全仓统一使用以下命令（不引入 Vitest、数据库迁移或服务端 runner）：

| 层 | 命令 | 工作目录 |
|----|------|----------|
| 格式与静态检查 | `gofmt -l .`（改动文件无输出）；`CGO_ENABLED=0 go vet ./...` | 仓库根目录 |
| Go 单元 / 无窗口 UI 测试 | `CGO_ENABLED=0 go test ./...`；按包缩小用 `CGO_ENABLED=0 go test ./ui` 或 `-run <TestName>` | 仓库根目录 |
| 竞态验证 | `CGO_ENABLED=0 go test -race ./ui/... ./update ./apps/repolens/internal/appui`（与 CI `go` job 竞态步骤一致） | 仓库根目录 |
| Go 构建 | `CGO_ENABLED=0 go build ./...` | 仓库根目录 |
| 无 cgo 产物确认 | `CGO_ENABLED=0 go build -o /tmp/kite-counter ./examples/counter && go version -m /tmp/kite-counter \| grep CGO_ENABLED` | 仓库根目录 |
| 文档门禁（含文档契约测试） | `npm run doc:check`（顺序：门禁自测 `scripts/*.test.mjs` → `check-docs.mjs` → `check-code-blocks.mjs` → `astro check`（即 `npm run check`）→ `astro build` → `check-links.mjs` → `check-sitemap.mjs`；快速源级回路用 `npm run check:docs`） | `website/` |
| 文档站类型检查 / 构建 | `npm run check` / `npm run build`（TypeScript 6 + Node >= 22.12） | `website/` |
| 打包 CLI 测试 | `CGO_ENABLED=0 go test ./cmd/kite` | 仓库根目录 |

CI 通过标准以 `CGO_ENABLED=0` 构建与测试退出码为准；`purego/internal/fakecgo` 是 purego 的纯 Go 兼容层，不算 cgo。

## 1. 分层与所有权

| 层 | 所有者 | 放置位置 | 不应测什么 |
|----|--------|----------|------------|
| Go 单元 / 组件逻辑 | 对应包维护者 | 同包 `*_test.go`（如 `ui/color_test.go`） | 私有实现细节、无意义的内部调用次数 |
| 无窗口 UI 行为 | `ui` 维护者 | `ui/*_test.go`，使用 `ui.NewTester`（或 `NewEngine`） | 把 `NewTester` 当截图像素比对工具；测试纯绘制像素应走 CoreGraphics 后端测试 |
| 原生 / 后端桥接 | `internal/macos` 与 `app` 包维护者 | `internal/macos/*_test.go`、`app/*_darwin_test.go` | 需要用户交互点击的真实输入法弹窗断言塞进无头 CI |
| 打包 CLI 与 bundle 实现 | `cmd/kite`、`internal/bundle` 维护者 | `cmd/kite/*_test.go`、`internal/bundle/*_test.go` | 写真实用户目录、覆盖非 `.app` 目录、依赖真实 Apple 证书 |
| 文档契约 / 门禁 | 文档与门禁维护者 | `website/scripts/*.test.mjs` 与门禁脚本 | 在自测中修改真实仓库文档；断言易变散文措辞 |
| 浏览器 / 实机冒烟 | 变更执行者 + 评审 | 记录于 `website/README.md` 验证记录或任务 `.plans/` 证据表 | 把未执行的实机操作写成通过 |

测试代码与生产代码同属交付物：必须可读、可维护、随行为变化更新；临时调试脚本验证后必须删除或转为正式测试，不作为仓库残留。

## 2. 命令与运行环境

### 2.1 本地快速回路

- 根目录优先跑目标包测试：`CGO_ENABLED=0 go test ./ui -run TestName`；公开行为或跨包改动完成后跑 `CGO_ENABLED=0 go test ./...`。
- 文档改动在 `website/` 跑 `npm run check:docs` 做快速源级对账，交付前必须跑完整 `npm run doc:check`。
- 提交前确保 `CGO_ENABLED=0` 构建通过（防止误引入依赖 cgo 的写法）。

禁止在 CI 或自动化验收中使用 watch 模式（`astro dev` 常驻、测试 watch）、交互式提示或依赖本地未提交文件的路径。

### 2.2 CI 基线

Kite 的 CI 定义在 `.github/workflows/ci.yml`（必需 `go` 用 `macos-15-intel`；非阻断 `go-arm64` 用 `macos-latest`（arm64）；必需 `docs` 用 `ubuntu-latest`）。必需门禁保留 Intel macOS runner 的原因：2026-12-23 两个独立 workflow 的 `macos-latest`（arm64）job 均在 15m1s 后以 GitHub 注释 `The job was not acquired by Runner of type hosted even after multiple attempts` 被取消（0 步骤执行），为避免 arm64 池排队阻塞合并与打 tag，必需门禁在 Intel 池原生执行 x86_64 AppKit/purego 测试并交叉编译 `darwin/arm64`；同时提供**非阻断**原生 arm64 job（`continue-on-error: true`、`timeout-minutes: 20`），既能在 arm64 runner 可用时给出真实 Apple Silicon 运行与竞态信号，又保证 arm64 容量波动绝不阻塞分支保护：

- `go` job（必需）：checkout、`setup-go`（`go-version: '1.25'` + `check-latest: true` 解析最新 Go 1.25.x 补丁版；`go.mod` 保持 `go 1.25.0` 最低版本声明不抬高下游门槛）后执行 gofmt 检查、无 `import "C"` 扫描、`TestNoCgoImportsAST`（AST 级 `import "C"` 检查）、`CGO_ENABLED=0 go build ./...`（含 darwin/x86_64 原生构建）、`GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go vet ./...`、`CGO_ENABLED=0 go test ./...`、`CGO_ENABLED=0 go test -race ./ui/... ./update ./apps/repolens/internal/appui`，以及 `GOOS=linux/GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...` 桩交叉编译与 `GOOS=linux/GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./app` 壳层包测试交叉类型检查（保证无标签测试不引用 darwin-only 符号）。
- `go-arm64` job（非阻断）：`macos-latest`、`continue-on-error: true`、`timeout-minutes: 20`；`uname -s`/`uname -m` 校验 Darwin/arm64 后执行 `CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go test ./... -count=1` 与 `CGO_ENABLED=0 go test -race ./ui/... ./update ./apps/repolens/internal/appui`（不纳入分支保护必需检查）。
- `docs` job：checkout、`setup-go`（供 `go doc` 对账使用）、`setup-node`（Node 22）、`setup-bun`（1.4.2）后，在 `website/` 执行 `bun install --frozen-lockfile`（锁定 `bun.lock`，与 Dockerfile 一致）与 `bun run doc:check`。
- `main` 分支保护要求通过 PR 且 `go`、`docs` 两个必需 status check 成功（strict 要求分支最新；0 审批人数；`enforce_admins=false` 保留管理员紧急绕过——管理员直推会绕过 PR/检查并在 GitHub 输出 bypass 记录，但不豁免打 tag 前的远端 CI 门禁）。`ci.yml` 配置 `concurrency: group: ${{ github.workflow }}-${{ github.ref }}, cancel-in-progress: true`：同一分支连续快速推送会取消前一次 run 中尚未完成的 job（常见于非阻断 `go-arm64` 排队/运行阶段被取消），使该次 run 整体显示 `cancelled` 或 `failure` 而其 `go`/`docs` job 实际已为 `success`（如 2026-12-29 `1f93aa7` 与 `6776da1` 的 run）。判断某提交的 CI 是否达标必须查该 commit SHA 上名为 `go`/`docs` 的最新 check-runs（与 `release.yml` preflight 同一口径），不能只看历史 run 的整体颜色。
- `release.yml` preflight 对**所有**推送的 `v*` tag（含 `v1.5.0-rc.1` 这类 RC 预发布 tag）强制校验：严格 SemVer、tag 提交在 `origin/main` 祖先链上、`README.md` 含 ``当前版本：`tag` ``（默认 `README_VERSION_CHECK=1`）、该提交 SHA 上 `go` 与 `docs` check-runs 最新状态均为 `completed/success`，以及同名 Release 若存在则资产数为 0。因此预发布候选同样不得绕开「tag 提交必需 CI 先绿」；框架仓 `KITE_SIGNED_RELEASE` 未设置时只跑 preflight + 无证书 `dry-run`，该 Release workflow 通过后 GitHub Release 需另行以 `gh release create` 创建，正文统一使用 `internal/tools/releasenotes` 生成的四段模板并通过其 `check` 门禁：

  - **模板单一来源**：固定 4 个二级标题且严格按 `## 安装与升级`（`go get` 代码块 + 升级/迁移要点）、`## 主要变化`（1–8 条精炼 bullet，详细技术清单收进 `<details>`）、`## API 与兼容性`（G8/Experimental/签名兼容）、`## 边界与验证`（四态与沿用豁免摘要）排列；正文不重复 `# ` 一级标题、可见区不写死 `` `/releases/latest` 指向某版本 `` 的易过期字样、不留 `待填写`/`TODO` 占位。
  - **四态与豁免完整性**：详细 CI run/job、基准/soak 表格与豁免原文放进对应栏目下的 `<details><summary>…</summary>`（`<summary>` 后与 `</details>` 前必须留空行）。已签署豁免与发布当时的历史四态快照必须逐字保留（可折入 `<details>` 或在摘要加注后续补测结论），绝不删改篡改；`v1.0.0` 签字豁免条目按规范保留在可见区。
  - **固定创建步骤**（先确认目标 tag 的 `preflight` 与 `dry-run` 均 `success`）：
    1. 生成草稿：`CGO_ENABLED=0 go run ./internal/tools/releasenotes render -tag <tag> -prev <上一正式tag> -out /tmp/<tag>-notes.md`（RC 自动识别预发布标签；预发布绝不传 `--latest`）。
    2. 填实模板内所有 `待填写` 提示并核对 G8/四态事实。
    3. 发布前门禁：`CGO_ENABLED=0 go run ./internal/tools/releasenotes check -tag <tag> -file /tmp/<tag>-notes.md` 退出码必须为 0（退出非 0 禁止 `gh release create`）。
    4. 创建 Release：`gh release create <tag> --title "Kite <tag>" --notes-file /tmp/<tag>-notes.md`（RC 加 `--prerelease`，正式版不加；不给 RC 传 `--latest`），正式版创建后用 GitHub API 复核 `/releases/latest` 指向新正式版且 `draft=false`、`prerelease=false`。
  - **既有 Release 整理规范**：用 `gh release edit <tag> --notes-file …` 只做正文或标题美化（不碰 tag 提交、`target_commitish`、`--latest` 与资产）；整理前先本地备份全部原始正文与 API 元数据，任何删减只针对重复模板话术，实质事实与豁免原文必须原样保留或完整移入折叠区。

新增 / 删除 CI job、测试脚本或门禁步骤时，必须同步 `.github/workflows/ci.yml`、`website/package.json`、`AGENTS.md`（开发命令）与 `DOCUMENT.md` §8（门禁映射）。平台或权限限制导致 CI 无法覆盖的检查（如真实公证证书、完整 VoiceOver），必须在文档中标明需本地/实机验收。

### 2.3 可选与外部环境

- 需要真实 macOS 图形会话、辅助功能权限或外部设备（特定输入法、外接屏）的检查，不得在缺环境的 CI 里静默冒充通过；无法在当前环境执行时在验证记录中标 `不可验证` 或 `未执行` 并写明原因。
- `internal/macos` 中需要主 OS 线程或子进程隔离的测试沿用仓库现有模式（例如子进程 `TestMain` 冒烟），新增此类测试必须保证非交互、可超时退出且不弹出常驻窗口。
- 跳过不等于通过；证据记录必须如实写明是自动跳过还是人为未运行。

## 3. 变更到测试矩阵

| 变更 | 最低测试 / 门禁 | 进一步证据 |
|------|-----------------|------------|
| 纯文案 / 格式 / 注释（不改行为） | 文档门禁 `cd website && npm run doc:check`（含签名对账与链接检查） | 浏览器目视检查排版与表格渲染 |
| 文档站脚本 / 门禁规则变更 | 在 `website/scripts/*.test.mjs` 补正例与可复现反例，跑 `node --test scripts/*.test.mjs` 与完整 `npm run doc:check` | 在临时分支构造真实反例确认 CI 失败 |
| `ui` 响应式、Memo、绑定、Batch、Post | 同包单元测试（含相等值不触发、teardown/泄漏、跨线程投递与 Close 边界） | 竞态测试 `CGO_ENABLED=0 go test -race ./ui/... ./update ./apps/repolens/internal/appui` |
| `ui` 布局、尺寸、滚动、文本度量/换行/省略 | `ui` 测试断言 `Bounds()`、场景 `Op` 列表与偏移夹取 | 原生 CoreText 度量测试与像素/裁剪测试（`internal/macos` 或既有绘制测试） |
| 组件交互、键盘、焦点、指针拖拽、禁用、IME、菜单路由 | 用 `ui.NewTester` 或 `Engine` 写确定性行为测试（覆盖正常 + 边界/禁用/移出树路径） | 原生 `NSMenu`/菜单校验、主线程事件冒烟测试 |
| 公开 API 签名、导出符号或 struct 字段变更 | 受影响包 `go test` + 同步 `api.mdx` / 组件页 `## API`，有意 minor 增量时运行 `cd website && node scripts/check-docs.mjs --update-api-freeze` 更新冻结基线，再跑 `npm run doc:check`（`go doc` 对账 + G8 冻结基线） | 检查示例代码块是否仍编译合理、根 `README.md` 摘要是否同步 |
| AppKit 窗口、外观、`NSAppearance`、purego 调用、剪贴板、拖放桥接 | `internal/macos` 与 `app/*_darwin_test.go`（必要时子进程主线程模式） | `CGO_ENABLED=0 go run ./examples/gallery` 实机冒烟 |
| 打包、Info.plist、universal2、签名参数与覆盖保护（`cmd/kite`、`internal/bundle`） | 打包单测：临时目录构建、失败注入（伪 codesign/lipo 或无效参数）、不覆盖无 `Info.plist` 目录（`go test ./cmd/kite ./internal/bundle`） | 真机 `codesign --verify --strict` 与启动 `.app`（未执行标 `未执行`） |
| 文档站主题、首页、卡片导航、自定义配置 | `npm run doc:check`（含 `astro check`、构建、链接与 `#` 锚点） | 真实浏览器检查 Starlight 亮/暗主题与移动视口 |

## 4. 测试设计与数据

### 4.1 行为与断言

- 每个测试围绕一个可观察行为；命名说明输入 / 条件 / 预期（如 `TestColorPickerExternalSetKeepsSignal`），不使用 `test1` 或只写函数名。
- 断言可观察结果：信号值、`Tester.Texts()`/`Scene()` 绘制操作、节点 `Bounds()`、焦点键、错误返回或文件产物内容；不只断言函数被调用。
- 优先断言公开或包内稳定契约；不断言私有字段的内部排布、无关日志原文或整段源码文本。
- 表驱动测试覆盖正常、空、边界、非法参数与取消/失败路径中适用的部分。
- 测试期望值来自需求、设计意图、文档契约或明确算法推导，不从未经确认的代码运行输出直接反抄（golden 快照若确需使用必须人工逐项核对）。
- 文档与门禁测试断言稳定的结构契约（如缺少 `## API`、签名参数类型不符、坏 `#anchor` 被报出），不断言页面长文案。

### 4.2 确定性与隔离

- 禁止测试依赖真实外网、用户主目录文件、真实系统剪贴板残留、真实钥匙串证书、未固定随机数或真实共享桌面窗口。
- 文件系统测试一律用 `t.TempDir()`（Go）或 `fs.mkdtempSync(path.join(os.tmpdir(), ...))`（Node）并在 `t.Cleanup` / `finally` 中清理；不得污染仓库工作区（例如不在仓库根留下 `dist/` 临时 bundle 当测试输出）。
- 时间相关逻辑（如 Select 前缀跳转 700 ms 窗口、长按重复键）优先注入时间源、显式模拟时间参数或可控同步原语；必须等待时使用带超时的轮询，禁止用长 `sleep` 碰运气。
- 涉及全局状态（全局 `Theme`、`Post` 队列、响应式 owner）的测试不得并行污染其他测试；测试结束恢复全局默认并关闭创建的 `Engine`（`defer eng.Close()` 或 `t.Cleanup`）。
- 门禁测试注入合成 `go doc` 文本（通过 `runGoDoc` 参数）与临时目录夹具，不在自测里调用会改真实仓库的命令。

### 4.3 Mock 与边界

- 外部边界用接口或注入函数替代：剪贴板用 `Engine.SetClipboard` 注入测试实现，Select 弹出用 `SetSelectPopupHandler` 注入同步返回，URL 打开用 `Engine.SetURLOpener` 捕获参数而不真打开浏览器，文本度量在无窗口测试使用引擎默认启发式度量。
- 原生签名/打包测试可用临时假可执行脚本模拟外部工具失败，但不得伪造「真跑过 Apple codesign 公证」的结论。
- 安全与边界行为必须有拒绝路径测试，例如：
  - `.Password()` 下 `Copy`/`Cut` 不写出明文；
  - URL 打开器拒绝空串与无 `scheme` 相对地址；
  - 打包工具拒绝覆盖没有 `Contents/Info.plist` 标记的普通目录、拒绝非法 bundle id；
  - 禁用控件吞掉指针按下不穿透、不触发回调、不进入 Tab 链。
- 测试凭据必须为合成值；禁止提交真实 Token、证书私钥或开发者证书密码。

## 5. 分层测试要求

### 5.1 Go 与 `ui` 包

- 使用标准库 `testing`；表驱动用 `t.Run` 子测试；资源清理用 `t.Cleanup` 或 `defer`。
- `ui` 包测试保持平台无关：不 import `internal/macos`、不调用 AppKit；跨线程投递测试用 `ui.Post` + `DrainPosted`/`Tester.Pump` 并覆盖关闭后投递返回 false 的语义。
- 有 goroutine 并发的测试（`Post` 多生产者 FIFO、跨线程唤醒、后台任务投递回 UI）在本地或专项验证中补 `CGO_ENABLED=0 go test -race ./ui/... ./update ./apps/repolens/internal/appui`。
- 测试辅助函数放在 `*_test.go` 内，不导出生产 API；禁止为测试给生产代码加特殊分支（既有公开 `Tester`/`Engine` 测试接口除外）。
- 涉及 `Show`/`Each` 动态分支的测试应断言旧分支绑定被释放（信号变化不再触发已移除子树的副作用），避免泄漏回归。

### 5.2 文档站与浏览器验收

- 文档站内容以代码块展示 Kite 原生组件，不写模拟 Web 组件，因此文档测试集中在：frontmatter 与组件页章节契约、sidebar/卡片双向覆盖、目录/计划布局与可选清单一致性、链接与锚点有效性、`go doc` 签名/字段一致性与 G5/G8（`check-docs.mjs`、`check-links.mjs`），以及非 `no-compile` Go 代码块实编译（`check-code-blocks.mjs`）。
- 视觉布局、亮暗主题切换、导航折叠与搜索交互不能只靠 `astro build` 退出码证明；改动涉及站点布局/首页 hero/导航分组/品牌资产展示时，必须补真实浏览器验收（桌面 1280px 与移动 ~390px 视口、亮暗主题），并在记录中写明日期与环境。
- Starlight 默认预设检查：确认未添加 `customCss` 或自定义覆盖文件（详见 `AGENTS.md` 关键约束）。

### 5.3 契约与门禁

- 文档结构、公开 API 签名与 struct 字段、站内链接/锚点、Go 编译/静态检查由对应命令执行；CI 必须真实运行它们。
- 新增或修改门禁规则必须先写反例自测（在临时目录或合成输入下产生预期失败），证明规则能区分对错，而不只是当前仓库恰好全绿。
- 门禁自测随 `npm run doc:check` 一起运行（`node --test scripts/*.test.mjs`）；门禁自测绝不以真实仓库文件作为可变夹具。
- 验证记录里引用的测试名、脚本名和命令必须真实存在；不得只写不存在的测试函数名。

### 5.4 打包与发布验证

- `cmd/kite` 变更必须有临时目录隔离测试，覆盖：正常 bundle 布局与 `Info.plist` 字段、参数默认值与非法值校验、外部命令失败时不破坏旧有效 bundle、非 `.app` 目录保护、`-universal` 参数传递顺序（lipo 合并后才签名）。
- 测试不写 `/Applications`、真实用户 `~/Library` 或远端；需要 `codesign`/`lipo` 真实执行的检查在 macOS 上运行，无法运行项标 `不可验证` 并写明缺少的条件（如 Developer ID 证书、公证凭据）。
- 文档站的容器验证（`docker compose build` 等）未执行时不得写成通过；参考 `website/README.md` 带日期的验证记录格式。

### 5.5 长时 soak 探针与「已记录失败」管理

`internal/tools/soakprobe` 是独立于 `go test` 与 CI 的手工长时压力验收工具（darwin 原生窗口，其它平台为桩）。它用父进程管理内部 `-child` 子进程并带父进程死亡自退出看门狗，子进程异常退出且未产出报告时父进程以非零码退出并输出 `soak failed: soak child failed ... wall=<秒>s`；不要把内部 `-child` 参数当作用户调用方式。包内仅有 `proc_pid_rusage` 采样缓冲区尺寸的轻量回归测试，探针本体不由 `go test` 或 CI 运行。`internal/tools/perfprobe` 同样为 darwin 手工测量工具（默认 `-runs 8` 个独立子进程），不进 `go test` 或 CI。

常用命令（工作目录均为仓库根目录，macOS 图形会话下执行）：

- 纯空闲模式（`-mode` 默认即 `idle`）：`caffeinate -dimsu go run ./internal/tools/soakprobe -mode idle -duration 2h -warmup 30s -settle 5s -sample 30s -out <临时输出目录>`（输出 `SOAK_REPORT_JSON=...`、`soak-samples.csv` 与周期心跳行）。
- 程序化高频交互模式：`caffeinate -dimsu go run ./internal/tools/soakprobe -mode interactive -duration 2h -warmup 60s -settle 15s -cooldown 20s -sample 30s -rate 25 -seed 20261228 -out <临时输出目录>`（`-rate` 默认 25 动作/秒，`-seed` 固定随机序列以便复现对比）。
- 接入 P1–P4 并开启 Metal 的综合交互模式（`-mode interactive -metal`）：在上一命令加 `-metal`。该开关（仅用于 `-mode interactive`）为探针窗口接入生产 `app` 同款的显示时钟（`EnableDisplayClock`）与 `TryPaintSceneMetal`/`win.PaintScene` RetainedPainter 路径，视图增加 `pulse` 驱动的 150ms 颜色 `Transition`，并按 30s 周期（`metalCycleWantsOn`：20s Metal 开启、10s 关闭走 CG RetainedPainter）切换 Metal 开关；冷却与 3s 空闲窗口前恢复 Metal 开启。除原有交互 soak 判据外额外要求：Metal 原生呈现帧 > 0、CG Retained 原生帧 > 0、Retained 局部重绘帧数 > 0、CVDisplayLink vsync 回调数 > 0、Metal 切换无失败，且 3s 冷却空闲窗口内 CVDisplayLink 回调增量为 0、显示时钟已停止。

当前已知状态（2026-12-29 复跑，完整数据见 `website/src/content/docs/docs/stability.md`「程序化高频交互 soak 实测记录」与 `README.md` 当前边界）：`-mode idle` 2h 于 2026-12-26 `通过`；`-mode interactive` 2h 于 2026-12-28 在 `wall=1919.6s` `失败`（`SIGSEGV`，GC 相关堆/字符串指针损坏，在 `lruCache.getOrAdd` 删除键哈希时解引用被改写指针）。**2026-12-29 根因已定位并修复**：`internal/tools/soakprobe` 的 `rusageInfoV4` 只镜像了 80 字节，而 `proc_pid_rusage` 按 `RUSAGE_INFO_V4` 写入完整 296 字节 `struct rusage_info_v4`，越界覆盖相邻 Go 堆对象（`GOGC=off` 下不触发 GC 扫描，故此前只表现为与 GC 强相关）；修复为完整 296 字节镜像并新增回归测试 `TestSampleProcDoesNotOverflowStruct`（修复前在偏移 80 抓到越界，修复后通过）。短窗加压回归（`GOGC=20`、`-rate 150`、`-sample 1s` 4 并发实例）：修复前 4 实例中 1 个在 `67.5s` 以 `runtime.(*mspan).typePointersOfUnchecked` `SIGSEGV` 崩溃；修复后 3 个实例各跑满 `180s` 无崩溃（另 1 个被外部 `timeout 220s` 回收，无崩溃输出）。**2026-12-29 按原失败命令（`-duration 2h -warmup 60s -settle 15s -cooldown 20s -sample 30s -rate 25 -seed 20261228`）复跑 `通过`**：`SOAK_VERDICT ok=true wall=7299.5s idle_elapsed=7200.0s samples_idle=240 fp_growth_median=2.39MB fp_min/max=90.7/115.7MB cpu_median/p95/max=9003.2/9280.6/9595.6ms/w paints_median/max=860.0/910 diag_stable=true final_ping=true reasons=[]`（退出码 0；详细指标：达成动作率 `25.00 动作/秒`（`179998` 动作、`293485` 次绘制）、步延迟 p95 最大 `19.13 ms`、冷却后 `ActiveTransitions=0`、3s 静置原生 `OnPaint=1`）。该历史 `失败` 已按规则 3 以原命令复跑关闭，本项现为 `通过`；此外 2026-12-30 接入 P1–P4 并开启 Metal 的 2h 交互 soak（`-metal`）发布后补跑 `通过`（`wall=7301.1s`、footprint 中位增长 `7.06 MB`、24.99 动作/秒、冷却空闲 CVDisplayLink 回调增量 0 且已停表，详见 `website/src/content/docs/docs/stability.md`「接入 P1–P4 并开启 Metal 的 2h 交互 soak」），而 P1–P4 后的纯 `-mode idle` 2h soak 仍为 `未执行`；在本文件与对外文档中仍必须按下列规则处理：

1. **CI/单测通过不等于 soak 通过**：`CGO_ENABLED=0 go test ./...`、`-race` 或 CI `go`/`docs`/`go-arm64` 全绿只覆盖其执行的测试范围，不得用来推翻或稀释已记录的 soak `失败`；反向亦然，soak `失败` 不影响 `go test` 门禁本身的判定。写摘要时必须分别写明「CI 必需门禁 `通过`」与「高频交互 soak 专项 `通过`（2026-12-29 原参数 2h 复跑；2026-12-28 曾 `失败`、根因已修复）」两个独立范围。
2. **豁免只覆盖 `未执行`/`不可验证`，永不覆盖 `失败`**：2026-12-24 项目负责人签字豁免仅适用于缺凭据/未实机的人工项；已实际跑出 `失败` 的验收项不得以「沿用豁免」改写状态，也不得从摘要中删去。摘要里若写「无失败」，必须明确限定为「CI 必需门禁无失败」并紧邻披露该历史 soak `失败` 与 2026-12-29 修复后 `通过` 记录（当前无未解决 soak `失败`）。
3. **诊断性消融（如 `GOGC=off`）不是修复或用户规避方案**：`GOGC=off` 下不崩只能作为「与 GC 相关」的定位线索（本次根因已证实为 `soakprobe` 采样缓冲区越界写堆，关闭 GC 仅避免扫描损坏对象，内存仍会被越界写入）；严禁把设置 `GOGC=off` 写成产品修复、用户建议配置或文档推荐规避手段（关闭 GC 会导致内存无界增长）。只有不改运行参数跑原失败命令并在原判据下达到 `通过`，才可把该项标为修复后 `通过`（2026-12-29 已按原命令复跑通过）。
4. **发布分级披露**：预发布候选（`*-rc.N` 等 `prerelease=true` Release）在显著位置完整披露未解决 `失败` 项、且满足 release preflight 的 tag CI/README/祖先规则时，可以作为验证用途发布（如 `v1.5.0-rc.1`），但不占用 `/releases/latest`；正式 major/minor 发布不得把已知 `失败` 混入「全部通过」表述，`v1.0.0` 一类正式里程碑严格执行「任一必需项 `失败` 禁止发布」，后续正式 minor 是否放行任何非必需 `失败` 须由项目所有者显式裁决并写入该版本 `stability.md` 小节与 Release Notes。

## 6. 失败、跳过与不稳定测试

- 测试失败必须保留真实失败；不得通过放宽断言、删除测试、加大 sleep 或改写预期来掩盖产品缺陷。
- 跳过必须有条件、原因和处置；`t.Skip` 不得用来静默替代本可自动化的断言。人为没跑某项实机验收时在记录中写 `未执行` 并给原因。
- 偶发失败先定位共享全局状态、goroutine 泄漏、未清理 `Engine` 绑定、时间窗口或外部进程残留；禁止用无限重试掩盖。
- 修复失败测试时优先修正错误测试假设或暴露的真实缺陷；只有行为契约本身变更时才更新断言，并在变更说明中写明旧契约与新契约。
- 删除或替换测试必须说明原覆盖由谁替代；不得删掉唯一覆盖某负例（如密码框禁复制、目录覆盖保护）的测试。

## 7. 覆盖率与领域证据

- 覆盖率与测试数量是发现盲区的工具，不是验收目标；禁止为凑数添加无断言或只断言 `not nil` 的空洞测试。
- 行为约束（无论写在文档站组件页/指南，还是可选 `.specs/domain/` 的 Domain Spec）应能回链到具名测试或明确的人工验收步骤。
- 「部分覆盖」必须写明剩余缺口（例如「IME replacementRange 有 `ui` 单元测试，其他第三方输入法未实机验证」）；不能把多个测试名简单拼接成完整覆盖声明。
- 行为变更至少覆盖一个成功路径与一个相关失败/边界路径；安全、禁用、回滚、资源释放、并发变更必须覆盖拒绝/失败路径。
- 若启用 Domain Spec（§3.4）：每条约束编号对应一行证据（`文件路径::TestName`、断言摘要、覆盖状态 `部分覆盖` 或 `待专项验收`），约束编号前缀唯一且测试改名/删除时同步更新回链。

## 8. 证据与门禁

### 8.1 验证证据记录

适用于测试命令、门禁命令、实机冒烟与浏览器检查。每条记录必须包含：

| 字段 | 要求 |
|------|------|
| 命令 / 操作 | 可重跑的完整命令（含环境变量）或明确的实机步骤 |
| 工作目录 | 命令执行目录（如仓库根 `.`、`website/`） |
| 执行日期 / 环境 | 日期（YYYY-MM-DD）、平台（如 macOS arm64）、相关工具版本（Go / Node / Docker） |
| 结果 | 四态之一：`通过` / `失败` / `未执行` / `不可验证` |
| 原因或摘要 | 通过的关键指标（如测试包数、页面数来自当次输出）、失败摘要、未执行原因或不可验证阻塞项 |
| 证据位置（适用时） | 日志路径、截图文件、产物路径或 CI run 链接 |

结果四态的定义：

| 结果 | 含义 |
|------|------|
| `通过` | 本次已实际执行且满足通过判据（退出码为 0 或目视检查符合预期） |
| `失败` | 本次已实际执行但不满足判据；必须附失败摘要 |
| `未执行` | 人为未运行（超出本次范围、耗时或优先级原因）；必须附原因与处置 |
| `不可验证` | 当前环境或工具不具备（如无辅助功能权限、无 Developer ID 证书、无 Docker）；必须附阻塞项 |

全仓（`AGENTS.md`、本文件、`website/README.md`、任务证据表）统一使用上述四态；`INCONCLUSIVE` 用于事实性结论尚无证据时（见 `DOCUMENT.md` §6.1），与验证结果枚举区分。「已测试」「应该能过」不是有效记录。

### 8.2 行为证据回链

- 组件页或指南中的重要边界声明（如禁用不穿透、`Span.URL` 默认打开策略、窗口关闭钩子绕过条件）应能定位到对应源码行为与测试入口；评审时对关键边界抽查测试是否存在。
- 若启用了 `.specs/domain/` 且存在约束编号，则为每条约束建立「证据（`文件::测试名`）、断言摘要、覆盖状态（`部分覆盖` / `待专项验收`）、尚缺证据」的回链；未建立 Domain Spec 时不伪造编号表。
- 门禁只对账结构（如 `go doc` 签名、文件集合、链接目标），不自动证明测试断言充分覆盖了行为契约。

### 8.3 门禁边界

- `npm run doc:check` 通过证明：门禁自测、文档结构/组件章节/目录与计划布局/可选清单契约通过、`go doc` 签名与 struct 字段对账、G5 反向覆盖与 G8 API 冻结通过、非 `no-compile` Go 代码块在临时 module 实编译通过、`astro check` 类型检查与站点构建通过、构建后站内链接与 `#` 锚点扫描以及 `sitemap.xml`/`robots.txt` 校验通过。它不证明组件业务代码正确（由 Go 测试证明），也不证明每段代码块在所属页面上下文中的业务语义或实机交互正确（代码块是逐段独立包装编译，`no-compile` 块按清单豁免实编译）。
- 证据汇总同样遵守 §5.5：CI 必跑门禁全绿（含非阻断 `go-arm64` 最新运行全绿）不代表仓库所有专项验收（如 `-mode interactive` soak）均无 `失败`；引用「全绿/全部通过」时必须写明具体命令范围。
- 执行验证（Go `build`/`vet`/`test`）只跑其命令定义的包集合；`CGO_ENABLED=0` 通过证明纯 Go 构建与对应测试通过，不代表公证、DMG 或全 VoiceOver 流程通过。
- 历史失败和未执行记录可以在带日期的验证记录中保留，但必须明确原因和处置，且当前检出的必跑门禁不得处于失败状态。

## 9. 新增与评审清单

新增测试前：

- [ ] 行为有明确落点（源码契约 + 文档站对应页面，或可选 Domain Spec）。
- [ ] 选择了最低成本层级；能用 `ui` 单测或 `NewTester` 覆盖就不引入真实窗口。
- [ ] 测试位置、命名与临时目录/fixture 符合同包现有约定。
- [ ] 正常、边界、禁用/错误路径按风险覆盖，特别是安全与覆盖保护负例。
- [ ] 无真实网络、不可控时钟、共享系统剪贴板、真实证书或跨测试全局状态污染。
- [ ] 创建的资源（`Engine`、临时目录、子进程）已用 `Cleanup`/`defer`/`finally` 释放。
- [ ] 失败断言信息足够定位（显示实际值与期望值）。
- [ ] 若新增门禁规则，已在 `website/scripts/*.test.mjs` 配齐反例自测且不修改真实仓库。
- [ ] 命令写明了工作目录，且在目标目录和对应 CI job（必需 `go` 为 `macos-15-intel` 并交叉编译 arm64，非阻断 `go-arm64` 为 `macos-latest` arm64，必需 `docs` 为 `ubuntu-latest`）环境中成立。

评审时必须检查：

- [ ] 测试断言验证可观察行为，而非内部实现细节或裸 `not nil`。
- [ ] 负例、边界、禁用和失败路径没有被只测「成功路径」替代。
- [ ] 测试没有依赖上一个测试的副作用或执行顺序。
- [ ] 跳过 / 失败 / 未执行 / 不可验证记录真实且带原因；未执行项没有被写成通过。
- [ ] `npm run doc:check` 与 `CGO_ENABLED=0 go build/vet/test ./...` 已按要求实际运行并退出码为 0（或如实报告失败）。

## 10. 快速参考

| 场景 | 命令（含工作目录） |
|------|--------------------|
| Go 全部单元/无窗口测试 | 根目录：`CGO_ENABLED=0 go test ./...` |
| 指定包/指定测试快速回路 | 根目录：`CGO_ENABLED=0 go test ./ui -run TestName` |
| 响应式并发竞态检查 | 根目录：`CGO_ENABLED=0 go test -race ./ui/... ./update ./apps/repolens/internal/appui` |
| Go 静态检查与构建（无 cgo） | 根目录：`CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go build ./...` |
| 打包 CLI 测试与帮助核对 | 根目录：`CGO_ENABLED=0 go test ./cmd/kite ./internal/bundle && go run ./cmd/kite build -h` |
| 文档快速源级对账 | `website/`：`npm run check:docs` |
| 文档完整门禁（自测+对账+代码块实编译+类型+构建+链接/锚点+sitemap） | `website/`：`npm run doc:check` |
| 长时纯空闲 / 高频交互 soak（手工压力探针，非 CI） | 根目录：`caffeinate -dimsu go run ./internal/tools/soakprobe -mode idle -duration 2h` 或 `-mode interactive`（详见 §5.5） |
| 启动/空闲/过渡性能采样（手工工具，非 CI） | 根目录：`go run ./internal/tools/perfprobe -runs 8`（仅 darwin 有测量实现） |
| 文档站单独类型检查 / 单独构建 / 单独链接扫描 | `website/`：`npm run check` / `npm run build` / `npm run check:links` |
| 文档站本地预览 | `website/`：`npm run preview`（默认 http://localhost:4321） |
| 原生示例实机冒烟 | 根目录：`CGO_ENABLED=0 go run ./examples/counter` 或 `./examples/gallery` |
| 容器构建与运行（可选，需 Docker） | `website/`：`docker compose up --build -d --wait`（详见 `website/README.md`） |
