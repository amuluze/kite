# Kite

纯 Go、无 cgo 的 macOS 原生桌面框架：一次性构建视图（one-time views）+ 信号（signals）驱动更新，链式组件样式与主题 token，由 Kite 自身的纯 purego AppKit 桥与 CoreGraphics/CoreText CPU 路径绘制（支持自适应局部损伤重绘与 `CVDisplayLink` 显示时钟，另提供默认关闭的 opt-in 纯 purego Metal 渲染器）。

## 摘要

Kite 是一个 Go module（模块路径 `github.com/amuluze/kite`），桌面应用/窗口壳层公开包位于 `app/`（导入路径 `github.com/amuluze/kite/app`，`package app`），另有平台无关核心 UI 包 `ui/`、自动更新包 `update/` 与 macOS 原生后端 `internal/macos`，目标是让桌面应用以单个纯 Go 可执行文件交付，不引入 WebView 与 cgo。仓库根目录不存放 `.go` 源文件。

核心链路：

- **构建视图**：`app.Run` / `App.NewWindow` → `ui.Engine.Build` → 视图函数只运行一次，创建 `ui.Node` 树，属性绑定到 `Signal`/`Memo`/函数。
- **状态更新**：事件处理器修改 `Signal` → `ui` 效果队列只重跑读取变化源的绑定 → 标记布局脏并回调 `Invalidate` → 原生 `setNeedsDisplay:`。
- **绘制**：`drawRect:` → `ui.Engine.Scene` 生成绘制列表 → `macos.PaintScene` 用 CoreGraphics/CoreText 画到视图；文字度量与布局共用 CoreText。
- **输入**：`KiteView` 的 AppKit 回调 → 坐标转换 → `ui.Engine` 命中测试/焦点/编辑/拖拽 → 状态与重绘。

## 文档地图

| 文档 | 说明 |
|------|------|
| `DOCUMENT.md` | Kite 文档规范：事实归属、写作引用、同步触发与门禁映射 |
| `TEST.md` | Kite 测试与验证规范：分层、断言隔离、命令与四态证据 |
| `AGENTS.md` | 本文件：协作入口、命令、关键目录与关键约束 |
| `DESIGN.md` | 设计意图基线：受众、视觉语言、文案、禁用套路、视觉主角 |
| `website/README.md` | 文档站维护手册：命令、页面契约、默认预设约束、品牌资产、容器部署与验证记录 |
| `website/src/content/docs/` | 文档站内容源：指南 `docs/`、组件页与可选包概览 `components/`、`api.mdx`、`docs.mdx`、`components.mdx`、`showcase.mdx` |
| `.github/workflows/ci.yml` / `.github/workflows/release.yml` | CI（`go`/`docs` 必需与 `go-arm64` 非阻断）与 Release 流水线（tag preflight、无证书 `dry-run`、受保护签名发布）；细节见 `TEST.md` §2.2 与工作流文件 |
| `.specs/domain/component-extension.md` | 组件扩展与可选包分层 Domain Spec（`stable`）：公开包分层、依赖边界、扩展契约、稳定化与文档/门禁同步不变量 |
| `README.md` | 用户入口：定位、特性、API 速览、打包、架构、当前边界与文档索引 |
| `.omp/skills/`（`.gitignore` 本地目录） | 从本地 skills 仓库安装的 Agent 技能集（domain、brainstorm、plan、implement、finish 等）；不随 git 分发，不进入干净 CI checkout 或受管目录地图 |

## 文档健康

- 状态：以当前检出执行 `CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go test ./...` 与 `cd website && npm run doc:check` 的退出码为准（CI 在 `.github/workflows/ci.yml` 自动执行代码与文档门禁）；禁止保存未经执行的「通过」。
- 检查目标：`app`（壳层 API）、`ui`（核心与 13 个 `ui/<domain>` 可选包）、`update`、`internal/macos`、`cmd/kite`、`examples/`、`apps/repolens`（含主线程原生冒烟、import 边界与真实 `kite build` 打包测试）与 `website/`；各门禁分层与覆盖项的唯一映射见 `DOCUMENT.md` §8.2。
- 建议：`ui` 行为变化先补 `Tester` 用例；原生后端变化运行 `internal/macos` 测试并实机启动示例；文档、公开 API 或站点内容变化在 `website/` 运行 `npm run doc:check`。

## 关键目录

| 目录 | 职责 |
|------|------|
| `app/` | 公开桌面壳层包 `github.com/amuluze/kite/app`（`package app`，2026-12-29 经用户授权预采用期一次性由 module 根迁入，迁移后路径重新冻结）：`App`/`Window`/`Config`/`Menu`/`Dialog`/`Notify`/`StatusItem`/`Version`；按 build tag 与职责分文件——跨平台类型/配置在 `config.go`、`window.go`、`dialog.go`、`menu.go`、`desktop.go` 与 `native_stats.go`，macOS 实现在 `app_darwin.go`、`window_shell_darwin.go`、`desktop_darwin.go` 与 `native_stats_darwin.go`，非 darwin 桩在 `app_other.go` 与 `native_stats_other.go`；测试按跨平台与 `darwin && !ios` 分组，`TestMain` 独立在 `main_thread_smoke_test.go`，全仓 AST 无 cgo 扫描在 `nocgo_test.go`（从模块根 `..` 遍历），darwin-only 符号只在 `_darwin_test.go` 引用（CI 以 linux/windows 交叉 `go vet ./app` 守护） |
| `ui/` | 核心公开跨平台 UI 包：信号/绑定、元素与基础组件、`Sheet`/`Drawer`、样式与主题、布局、场景、事件引擎、无窗口 Tester、只读诊断；13 个按需引入的可选子包均直接位于 `ui/` 下，其中 12 个已纳入 G8，`ui/terminal/`（字符网格视图）的全部导出符号标 `Experimental:`、待 gallery 与真实应用验证后再稳定化（各子包源码如 `ui/display/`、`ui/inputs/`、`ui/code/`、`ui/terminal/` 等，完整列表见 `README.md` 目录树与 `website/scripts/optional-components.json`） |
| `update/` | 显式 opt-in 的纯 Go 自动更新包（不进 `ui` 依赖闭包）：Ed25519 签名 JSON appcast canonical 编码与验证、严格 SemVer 防降级、HTTPS 强制下载、ZIP/DMG 提取、codesign/Team ID/stapler/spctl 校验、纯 Go `__kite_updater_helper` 同卷切换与崩溃自动回滚、可选 `UpdaterModel` |
| `internal/tools/` | 内部可执行工具统一目录（所有内部 `package main` 辅助命令都放这里，`internal/` 顶层只放库包）：`updatetool`（更新签名 `keygen`/`selftest`/`manifest`，供本地与 `release.yml` 生成 `appcast.json`）、`apidump`（公开导出符号 AST 清单）、`docblockwrap`（文档 Go 代码片段编译包装）、`gen_grapheme`（UAX #29 字素表生成）、`perfprobe`（启动/空闲/过渡测量）、`soakprobe`（idle/interactive soak 采样与判据）、`releasenotes`（统一四段 Release Notes 模板 `render` 生成与发布前 `check` 校验） |
| `update/internal/testapp/` | updater 进程级测试专用夹具可执行程序（随 `update` 消费者内聚，仅 `update` 测试构建，不进入任何产品二进制） |
| `.plans/` | 任务 Plan 过程产物：顶层只放 `planned` / `in_progress` 活动计划；完成（`done`）或废弃（`dropped`）后移入 `.plans/archive/`（两者均在门禁 `checkRepoLayout` 中对账） |
| `.specs/domain/` | Domain Spec 长期不变量：当前 `component-extension.md` 约束 Kite 组件扩展与可选包分层、依赖边界、公开扩展契约、稳定化门禁与文档/门禁同步 |
| `.specs/` | 规格根目录：`domain/` 入 git 长期维护；`tasks/*.md` 本地活动 Task Spec 被 `.gitignore` 忽略，完成后标 `done`/`dropped` 并移入 `tasks/archive/` 入 git（归档状态由 `checkRepoLayout` 按候选跟踪集核对） |
| `internal/macos/` | purego + Objective-C Runtime 的 AppKit 窗口/事件；CoreGraphics/CoreText 绘制与度量 |
| `cmd/kite/` | 纯 Go 打包、资源与静态检查 CLI 入口（`kite build`、`kite dmg`、`kite notarize`、`kite icon`、`kite vet` 子命令；打包参数共享 FlagSet；`icon` 经 `internal/iconc` 在构建期把 SVG 编译为纯 Go `ui.Path`；`vet` 由 `internal/vetcheck` 执行 Kite 响应式静态检查） |
| `internal/bundle/` | 打包与分发实现：`.app`/`Info.plist` 合并、entitlements/hardened runtime/timestamp codesign、`universal2` lipo 合并、DMG（hdiutil）生成、notarytool 公证与 staple/spctl、rename+备份回滚严格原子替换与目录覆盖保护 |
| `internal/iconc/` | 纯标准库 SVG 子集 → `ui.Path` 构建期编译器（路径/arc 三次贝塞尔拆段、形状、仿射变换、`go/format` 确定性源码生成；纯描边 `fill="none"` 与 `<line>` 明确报错不静默画错），由 `kite icon` 调用 |
| `examples/counter/` | 参考应用，覆盖计数、文本输入、勾选、滑块与 `Show` |
| `examples/gallery/` | 综合示例应用，覆盖 Tabs、Select、Slider.Step、Progress、混合态 Checkbox、RichText 链接、菜单栏/右键菜单与 `optional` 可选组件演示页 |
| `apps/repolens/` | 非示例真实产品检验应用：本地 Git 仓库工作台（三栏 Splitter + Table/Tree/Combobox、Async diff、新建分支 Dialog/Popover/Toast、主菜单/快捷键/StatusItem、双窗口设置与持久化、Ed25519 自动更新）；私有实现内聚在 `apps/repolens/internal/`（`appui`、`gitsvc`、`prefs`、`updsvc`、`appbundle`、`appicons`）与 `assets/icons/`，只准 import 公开 `app`（`github.com/amuluze/kite/app`）/`ui`（含 `ui/<domain>` 可选组件包）/`update` 与标准库（由 AST import 门禁守护） |
| `website/` | Astro 6 + Starlight 0.40 默认预设中文文档站：内容在 `src/content/docs/`（`docs/` 指南、核心组件页、可选包概览页与生成组件条目页、`api.mdx`）；`scripts/` 存放门禁、`*.test.mjs` 自测、`api-freeze.json`、`optional-components.json` 与两个生成脚本；`src/pages/` 仅有 `sitemap.xml.ts` 与 `robots.txt.ts` 静态端点，无自定义页面/布局/样式覆盖；维护手册见 `website/README.md` |
| `.github/workflows/` | GitHub Actions：`ci.yml`（Go 检查与文档站 `doc:check`）与 `release.yml`（tag preflight、无证书 dry-run、`release` Environment 签名公证发布） |

## 开发命令

```bash
# 验证（与 CI 一致；另需 gofmt 与零 import "C"）
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go test -race ./ui/... ./update ./apps/repolens/internal/appui
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build ./...
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go vet ./app    # 壳层包测试跨平台类型检查（防 darwin-only 符号混入无标签测试）
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./app

# 运行参考应用（会打开原生窗口，不用于 CI）
CGO_ENABLED=0 go run ./examples/counter

# 确认产物不含 cgo
CGO_ENABLED=0 go build -o /tmp/kite-counter ./examples/counter
go version -m /tmp/kite-counter | grep CGO_ENABLED

# 打包 CLI 与测试
CGO_ENABLED=0 go test ./cmd/kite ./internal/bundle
go run ./cmd/kite build -h
go run ./cmd/kite dmg -h
go run ./cmd/kite notarize -h
go run ./cmd/kite icon -h

# 文档站（Astro 6 + Starlight 0.40 默认预设；Node >= 22.12；CI 以 bun.lock 锁定安装；需本机 Go 供 go doc 与 CLI 参数对账）
cd website && bun install --frozen-lockfile
cd website && npm run check
cd website && npm run build
cd website && npm run check:docs   # 仅源级结构、链接与 go doc 签名对账（快速回路）
cd website && npm run doc:check    # 门禁自测 + 源级/目录/API/CLI 对账 + 代码块实编译 + astro check/build + 链接/锚点 + sitemap/robots
```

## 协作工作流

- 先读本文件和目标代码；设计/文档任务读 `DESIGN.md` 与相关技能。
- 行为变化优先在 `ui` 用 `NewTester` 写可重放断言；事件/布局/绑定都要有确定性测试。
- 文档与注释表述聚焦 Kite 自身：直接说明 Kite 的编程模型、组件与绘制/测试设计，不写外部框架的借鉴来源、路线对标比较或外部组件库文档组织参考叙述（已归档的历史快照除外；规则见 `DOCUMENT.md` 写作规范）。
- 文档同步遵守 `DOCUMENT.md`：公开 API 签名/struct 字段变更必须同步 `api.mdx` 与对应组件页 `## API`；组件行为变更同步组件页并检查 `docs/input.md` 等跨组件列表；新增/移动指南或组件必须同步 `astro.config.mjs` sidebar 与 `docs.mdx`/`components.mdx` 卡片。
- 原生后端变化保持 `internal/macos` 仅依赖 purego 与系统框架，禁止 `import "C"`；用 `CGO_ENABLED=0` 构建验证。
- 新组件/样式先复用 `ui.Theme` token 与现有布局语义，不新增第二套配色或间距体系。
- 过程产物放 `.specs/`、`.plans/`（活动 `planned`/`in_progress` Plan 放 `.plans/` 顶层，`done`/`dropped` 移入 `.plans/archive/`；`.specs/tasks/*.md` 本地活动草稿被 `.gitignore` 忽略，完成后标 `done`/`dropped` 移入 `.specs/tasks/archive/` 并随 git 分发）；稳定结论回写 README/DESIGN/文档站对应页面。目录新增/移动时必须同步本文件「关键目录」表与 `README.md`「目录」树（`check-docs.mjs` 的 `checkRepoLayout` 按 git 候选跟踪集对账，含受 git 跟踪的隐藏顶层目录）。提交仅在用户明确要求时进行，推送单独确认。

## 技术栈

- 语言：Go 1.25+，唯一直接依赖 `github.com/ebitengine/purego v0.11.1`
- 平台：macOS（darwin && !ios）；AppKit、CoreGraphics、CoreText、CoreFoundation 运行时加载
- 绘制：CoreGraphics + CoreText（CPU/系统合成器路径，无 Metal 自定义管线）
- 测试：`go test` + `ui.NewTester` 无窗口驱动；`internal/macos` CoreText 度量测试
- 文档站：Astro 6.4.8 + Starlight 0.40.0 默认预设（默认样式/颜色/布局，无 `customCss` 与组件覆盖）；内容为 `src/content/docs/` 下的 Starlight docs collection；内置 Pagefind 搜索与 Expressive Code 高亮，侧边栏在 `astro.config.mjs` 配置

## 关键约束

- **无 cgo**：源码禁止 `import "C"`；构建与测试必须 `CGO_ENABLED=0` 通过。`purego/internal/fakecgo` 是 purego 的纯 Go 兼容层，不是 cgo。
- **macOS 原生主线程**：`NewApp` 必须在初始 OS 主线程（主 goroutine）调用，守卫通过后才 `LockOSThread`；非初始线程调用不会触碰 AppKit，后续 `NewWindow`、`Run` 返回错误。`NewWindow`、`Run` 必须在主线程调用；UI 状态写入与事件处理当前按主线程单线程模型设计。
- **视图只运行一次**：视图函数不得在重绘时重复执行；结构变化用 `Show`（或后续动态组件），属性变化用 `Signal`/`Memo`/`Bind`。
- **单一场景语言**：`ui` 跨平台，只通过 `Scene` 与回调接口与后端交互；不要在 `ui` 引入 macOS 依赖。
- **主题唯一来源**：全局颜色/圆角/字号默认值来自 `ui/theme.go` 与 `ui/style.go`；示例不得散落第二套主色。
- **文档与测试按 `DOCUMENT.md` / `TEST.md`**：事实写当前内容；验证结果四态为 `通过` / `失败` / `未执行` / `不可验证`（`TEST.md` §8.1），未执行不得写通过，无证据的事实判断标 `INCONCLUSIVE`（`DOCUMENT.md` §6.1）。
- **文档站默认预设**：不要给 Starlight 添加 `customCss`、主题/颜色 token 定制、布局/组件覆盖或自定义预览样式；页面内容使用 Starlight 默认布局与内置组件（`Card`/`CardGrid`/`LinkCard`/`Aside` 等），详见 `website/README.md`。
- **品牌标识语义**：Kite 品牌符号为 **Squircle Cut**：圆角方形内嵌一条 45° 圆角负空间槽，表达界面窗口、上升与方向感，不依赖具象鸟形、羽毛或字母 K；`website/src/assets/logo.svg`（标记）、`logo-mono.svg`、`logo-lockup.svg`/`logo-lockup-dark.svg`、`website/public/favicon.svg`、`website/public/apple-touch-icon.png` 均使用该几何；构造、色值、最小尺寸与禁用规则见 `DESIGN.md`「品牌标识与资产」。
- **公开包与目录归口**：公开包为 `app/`（`package app`，桌面壳层）、`ui/`（核心 UI）、`update/`（更新）与 13 个 `ui/<domain>` 子包（其中 `terminal` 为 Experimental）；经 2026-12-29 一次性预采用期迁移后路径重新冻结，不因内部整理移动（例外规则见 `.specs/domain/component-extension.md` UI001）。module 根目录不放 `.go` 文件；`internal/` 顶层只放库包（`macos`、`bundle`、`iconc`、`vetcheck`），内部 `package main` 工具统一放 `internal/tools/`（含 `updatetool`），对外 CLI 为 `cmd/kite`。
- **分支保护、CI 取消与 tag 门禁**：`main` 开启分支保护，要求通过 PR 且 `go`、`docs` 两个必需 CI job 成功（0 审批人数，strict 要求分支最新；`enforce_admins=false` 允许管理员紧急绕过并产生 GitHub bypass 记录，但绕过 push 门禁不等于免除 tag preflight 的 CI 校验）。`ci.yml` 同一分支 `cancel-in-progress: true`：连续快速直推会取消上一轮未跑完的 job（常为 `go-arm64`），导致旧 run 整体显示 `cancelled`/`failure` 而其 `go`/`docs` 已为 `success`；判读与打 tag 一律以目标 commit SHA 上 `go`/`docs` 最新 check-runs 为准（详见 `TEST.md` §2.2）。`release.yml` preflight 对所有 `v*` tag（含 RC）强制检查祖先为 `origin/main`、`README.md` 含 ``当前版本：`tag` ``、目标提交 `go`/`docs` 最新为 `completed/success` 且无资产覆盖。远端必需 CI 未实际通过时不得打任何 tag 或创建 Release。
- **已修复 `失败` 与四态诚实规则**：高频交互 soak（`soakprobe -mode interactive`，手工探针、探针运行不进 `go test`/CI）2026-12-28 在第 `1919.6s` 以 `SIGSEGV` `失败`（GC 相关堆/指针损坏），**2026-12-29 根因定位并修复**：`soakprobe` 的 `rusageInfoV4` 只镜像 80 字节而 `proc_pid_rusage` 按 `RUSAGE_INFO_V4` 写入 296 字节，越界覆盖相邻 Go 堆对象；已补全 296 字节镜像并加回归测试 `TestSampleProcDoesNotOverflowStruct`。**2026-12-29 按原失败命令与参数复跑 2h `通过`**（`SOAK_VERDICT ok=true wall=7299.5s samples_idle=240 fp_growth_median=2.39MB cpu_median=9003.2ms/w step_p95_max=19.13ms reasons=[]`，退出码 0）；纯空闲 2h soak 亦为 `通过`。写「测试全绿/通过」时仍须区分「CI/`go test` 门禁通过」与「手工 soak 专项通过」（后者不在 CI 门禁内）；2026-12-24 签字豁免只覆盖 `不可验证`/`未执行` 项、**不豁免 `失败`**；`GOGC=off` 只是诊断性消融证据，严禁当作产品修复或用户规避方案写进文档（完整纪律见 `TEST.md` §5.5）。

## 发布与版本

当前状态速查（历史逐批演进不在本节重复，统一见 `website/src/content/docs/docs/stability.md` 与 `website/README.md` 带日期验证记录）：

- **最新已发布正式 tag**：`v1.5.3`（2027-01-01 发布的 patch 功能增量源码正式 Release，REST ID `506283647`，`draft=false`、`prerelease=false`、`/releases/latest` 指向它，0 个预构建二进制资产；annotated tag 对象 `e627ed3aa55e888f1d792996b99888d0656103d4` peel 至提交 `74f5bb0676ffa180c361da7965ccf9b3fc4019ef`，该提交 main CI run `53113652222` 的 `go`（job `164472904693`）/`docs`（job `164472905000`）/非阻断 `go-arm64`（job `164472904935`）与 tag Release workflow run `53114420752` 的 `preflight`（job `164475335372`）/无证书 `dry-run`（job `164475370567`）均实测 `通过`（`build-signed` 按设计 `skipped`）；G8 与公开稳定导出保持 **1769**（与 `v1.5.2` 完全一致、0 稳定增删改），新增 7 个 `Experimental:` 符号与 13 个实验结构体字段（总公开导出 **1789**，`Experimental:` **7**），并新增 `kite vet` 静态检查子命令（KV101–KV105）、`kite build -tags` 构建标签透传、可选组件文档页增强与 `releasenotes` 发布模板工具；下游独立 module `go get .../app@v1.5.3` 源码树与 `git archive v1.5.3` 零差异、`go mod verify` 与无 cgo 原生窗口 E2E 均 `通过`；P1–P4 后的纯 idle 2h soak 仍为 `未执行`）。上一正式版 `v1.5.2`（G8 **1769**，文档与验证收口正式版，tag peel 至 `7fd0890`，REST ID `503577899`）；更早 `v1.5.1`（G8 **1769**，性能与渲染正式版，tag peel 至 `47347ace`，REST ID `503434347`）；早期 `v1.5.0`（2026-12-29，G8 **1766**，tag peel 至 `3cfe4bb`）包含壳层包迁入 `app`。许可证为 Apache License 2.0（`LICENSE`）。
- **历史预发布候选 tag**：`v1.5.0-rc.1`（2026-12-29 发布的 `prerelease` 源码候选 Release，不占 `latest`；annotated tag peel 至提交 `6776da16b055460a14cf5416bf06e59f33ee70cf`，该提交必需 `go`/`docs` CI 与 tag Release workflow 的 preflight/无证书 universal2 `dry-run` 均实测 `通过`）。自该候选版起桌面壳层包位于 `github.com/amuluze/kite/app`（`package app`）；`v1.5.0` 正式版在其基础上完成 soak 修复与文档收口。
- **当前 `main` API 面（截至 2027-01-01）**：`apidump` 公开导出 **1851** 个符号，G8 冻结基线 **1769**（`v1.5.0` tag 的 G8 为 1766；P3/P4 合计纯增量 +3 方法后自 `v1.5.1` 起 G8=1769，`v1.5.2` 与 `v1.5.3` 均 0 稳定增删改，`main` 在 `v1.5.3` 之后新增的符号全部标 `Experimental:`、基线未动）。公开包当前共 **42** 个 `Experimental:` 符号，均不进 G8：`ui` 10 个（`v1.5.3` 引入的 `IMESurface`/`IMESurfaceState`/`Node.IMESurface`、`MonoSpan`/`Canvas.DrawText`/`Canvas.DrawMonoLine` 与 `Engine.ReadClipboardText`，以及 `v1.5.3` 之后 `main` 新增的 `MeasuredList`/`Node.EstimateRowHeight`/`Node.RowGap`），加上第 13 个可选包 `ui/terminal`（Experimental 字符网格视图 `New`：`Screen` 只读拉取接口、`Driver` 输入路由、IME 表面与 resize 协议，只依赖公开 `ui` 与标准库；32 个导出符号与 27 个实验结构体字段全部标 `Experimental:`，待 gallery 与真实应用验证后再稳定化）；12 个 `ui/<domain>` 可选包与核心 `Sheet`/`Drawer` 均已转正。G8 与 `go doc` 门禁覆盖 `check-docs.mjs` 的 `GO_PACKAGES` 全部 16 个公开包（`app`、`ui`、`update` 与全部 13 个 `ui/<domain>` 子包，`ui/terminal` 只进入实验区）；`api.mdx` 保留「实验区」标题锚点供未来实验符号使用。
- **发布与打包边界**：`app` 包提供 `Version`/`ResolveVersion()`；`cmd/kite` 提供 `kite build`/`dmg`/`notarize`/`icon`/`vet`，`.github/workflows/release.yml` 在 tag push 通过 preflight 后运行无证书 universal2 `dry-run`，仅在仓库 Variable `KITE_SIGNED_RELEASE=true` 且 push tag 时进入 GitHub Environment `release` 做签名公证发布（手动 `workflow_dispatch` 只跑 dry-run）。preflight 与 publish 拒绝覆盖已有任意资产的 Release；对 0 资产的纯源码 Release 用无 `--clobber` 的 `gh release upload` 首次上传且不改动既有 Release Notes。Release Notes 统一使用四段模板（`安装与升级`/`主要变化`/`API 与兼容性`/`边界与验证` + `<details>` 明细）：框架源码 Release 手工创建前必须跑 `CGO_ENABLED=0 go run ./internal/tools/releasenotes check -tag <tag> -file <notes.md>` 通过（草稿由同工具 `render` 生成），签署豁免与历史四态快照逐字保留、可见区不写死 `` `/releases/latest` 指向 `` 字样（完整流程与规则见 `TEST.md` §2.2）；`release.yml` 签名发布步骤的内嵌 `NOTES` 也已采用同一四段模板。无 Apple 公证凭据/干净机时对应实机项只能标 `不可验证` 或 `未执行`，不得把伪工具契约测试或 ad-hoc 签名写成真实公证通过。
- **自动更新发布约定**：`update/` 显式 opt-in（Ed25519 appcast、纯 Go helper 同卷切换与回滚；helper 校验 `0600` job 文件/`0700` 目录并在切换前按旧包身份复核 staged 包签名、TeamID/ad-hoc 与 BundleID）。`release.yml` 使用 secrets `UPDATE_ED25519_PRIVATE_KEY`/`UPDATE_ED25519_PUBLIC_KEY` 为 `APP_PACKAGE` 生成 `appcast.json`；应用固定 appcast 地址用**应用自身仓库**的 `releases/latest/download/appcast.json`（框架仓 `amuluze/kite` 默认只发源码 Release，不提供框架 appcast；框架预发布候选亦以 `--prerelease` 发布且不改动 `/releases/latest`），RC 演练钉住具体版本 Release URL。自 `v1.0.0-rc.1` 起非安全/数据损坏缺陷不改稳定导出签名（`Experimental:` 除外；包路径迁移仅发生过 2026-12-29 经 UI001 特批的一次性预采用期例外，迁移后新路径重新冻结）。
- **历史计划**：v0.2–v1.4 路线图与各专项 Plan 均已归档在 `.plans/archive/`（如 `roadmap-v0-2-v1.md`、`ui-opt-in-components.md`），归档计划不作为当前事实来源。

未来若新增实验性能力，须在 GoDoc 首行标 `Experimental:`（自动列入 `api.mdx` 实验区且不进入 G8 基线）；转正或新增稳定符号须显式更新 `api-freeze.json` 并跑完整 `npm run doc:check`。
