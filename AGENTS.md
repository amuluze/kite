# Kite

纯 Go、无 cgo 的 macOS 原生桌面框架：MyGo 1.0 beta 的 one-time views + signals，加 Viva 风格的链式组件外观与主题 token，由 Kite 自身的纯 purego AppKit 桥和 CoreGraphics/CoreText CPU 路径绘制。

## 摘要

Kite 是一个 Go module（`github.com/amuluze/kite`），由一个平台无关 UI 层和一个 macOS 原生后端组成，目标是让桌面应用以单个纯 Go 可执行文件交付，不引入 WebView 与 cgo。

核心链路：

- **构建视图**：`kite.Run` / `App.NewWindow` → `ui.Engine.Build` → 视图函数只运行一次，创建 `ui.Node` 树，属性绑定到 `Signal`/`Memo`/函数。
- **状态更新**：事件处理器修改 `Signal` → `ui` 效果队列只重跑读取变化源的绑定 → 标记布局脏并回调 `Invalidate` → 原生 `setNeedsDisplay:`。
- **绘制**：`drawRect:` → `ui.Engine.Scene` 生成绘制列表 → `macos.PaintScene` 用 CoreGraphics/CoreText 画到视图；文字度量与布局共用 CoreText。
- **输入**：`KiteView` 的 AppKit 回调 → 坐标转换 → `ui.Engine` 命中测试/焦点/编辑/拖拽 → 状态与重绘。

## 文档地图

| 文档 | 说明 |
|------|------|
| `README.md` | 定位、特性、API、架构与当前边界 |
| `AGENTS.md` | 本文件：协作入口、命令、目录与约束 |
| `DESIGN.md` | 设计意图基线（受众、视觉语言、文案、禁用套路、视觉主角） |
| `DOCUMENT.md` | Kite 文档规范（事实归属、写作引用、同步触发与门禁映射） |
| `TEST.md` | Kite 测试与验证规范（分层、断言隔离、命令与证据四态） |
| `website/README.md` | 文档站维护手册（命令、页面契约、默认预设约束、品牌资产、容器部署与验证记录） |
| `website/src/content/docs/` | 文档站内容源：指南 `docs/`、组件页 `components/`、`api.mdx`、`docs.mdx`、`components.mdx` |
| `.github/workflows/ci.yml` | CI（`setup-go` 用 `go-version: '1.25'` + `check-latest: true` 取最新 Go 1.25.x 补丁版（`go.mod` 仍声明最低 `go 1.25.0`）；必需 `go` 在 `macos-15-intel`：原生 x86_64 AppKit 测试、gofmt、无 `import "C"`、`CGO_ENABLED=0` build/vet/test、`-race ./ui/... ./update ./apps/repolens/internal/appui`、darwin/arm64 及 linux/windows 交叉构建；非阻断 `go-arm64` 在 `macos-latest`（`continue-on-error: true`，`timeout-minutes: 20`）：校验 `arm64` 后跑原生 arm64 `build`/`test` 与上述 `-race`；必需 `docs` 在 `ubuntu-latest`：bun 锁定安装与 `doc:check`） |
| `.omp/skills/`（`.gitignore` 本地目录） | 从本地 skills 仓库安装的 Agent 技能集（domain、brainstorm、plan、implement、finish 等）；被 `.gitignore` 忽略、不随 git 分发，在干净 CI checkout 中不存在，因此不写进 `README.md` 与关键目录的受管目录地图 |

## 文档健康

- 状态：代码以 `CGO_ENABLED=0 go test ./...` 与 `CGO_ENABLED=0 go build ./...` 退出码为准；文档站以 `cd website && npm run doc:check` 退出码为准（CI 在 `.github/workflows/ci.yml` 自动执行两者）
- 检查目标：`ui`（核心与 `ui/<domain>` 可选组件包）、`internal/macos`、`cmd/kite`、根 API、`examples/counter`、`examples/gallery`、`apps/repolens`（含主线程原生冒烟、import 边界与真实 `kite build` 打包测试）与 `website/`
- `doc:check` 覆盖内容：门禁反例自测（`scripts/*.test.mjs`）→ 源级结构、目录/计划布局、`go doc` 与 CLI 参数对账（`check-docs.mjs`：sidebar/卡片双向覆盖、页面契约、`checkRepoLayout` 目录地图与 `.plans/` 布局检查、源码/本地链接、函数签名与 struct 字段，`kite __flags-json` 参数名/默认值与 `packaging.md` 三张表逐项核对，`internal/tools/apidump` AST 清单驱动的公开符号反向覆盖 G5（要求 0 缺失，`api.mdx` 实验区单列 `Experimental:`）以及非 Experimental 导出符号/签名与 `website/scripts/api-freeze.json` 的 API 冻结基线对比 G8（增删改必须显式更新基线，`node scripts/check-docs.mjs --update-api-freeze` 仅用于有意变更））→ 代码块编译门禁（`check-code-blocks.mjs`，经 `internal/tools/docblockwrap` 在临时 module 实编译全部非 `no-compile` 块并核对带理由的 `no-compile` 清单）→ `astro check` → `astro build` → 产物链接与 `#` 锚点扫描（`check-links.mjs`）→ `check-sitemap.mjs`（校验 `sitemap.xml` 与 `robots.txt`）
- 建议：`ui` 行为变化先补 `Tester` 用例；原生后端变化运行 `internal/macos` 测试并实机启动示例；文档、公开 API 或站点内容变化在 `website/` 运行 `npm run doc:check`

## 关键目录

| 目录 | 职责 |
|------|------|
| `kite.go`、`app_darwin.go`、`app_other.go` | `Config`、`App`、`Window`、`Run` 与平台装配 |
| `ui/` | 核心公开跨平台 UI 包：信号/绑定、元素与基础组件、样式与主题、布局、场景、事件引擎、无窗口 Tester、只读诊断；可选组件子包 `ui/display`、`ui/feedback`、`ui/overlay`、`ui/inputs`、`ui/navigation`、`ui/media`、`ui/data`、`ui/calendar`、`ui/chart`、`ui/command`、`ui/markdown`、`ui/code` 按需引入（详见 README 目录树） |
| `update/` | 显式 opt-in 的纯 Go 自动更新包（不进 `ui` 依赖闭包）：Ed25519 签名 JSON appcast canonical 编码与验证、严格 SemVer 防降级、HTTPS 强制下载、ZIP/DMG 提取、codesign/Team ID/stapler/spctl 校验、纯 Go `__kite_updater_helper` 同卷切换与崩溃自动回滚、可选 `UpdaterModel` |
| `internal/updatetool/` | 纯 Go 更新签名工具（`keygen`/`selftest`/`manifest`），供本地签名与 `release.yml` 生成 `appcast.json`；私钥只经 `0600` 文件读取 |
| `internal/tools/` | 开发、文档门禁与性能辅助工具（与 `internal/` 顶层的产品实现包分开）：`apidump`（公开导出符号 AST 清单，与 `go doc` 交叉核对）、`docblockwrap`（文档 Go 代码片段 AST 编译包装）、`gen_grapheme`（UAX #29 字素表生成）、`perfprobe`（原生启动/空闲/过渡指标测量）、`soakprobe`（`-mode idle` 连续空闲或 `-mode interactive` 生产 `NSApp.run` 循环高频交互 soak 采样与 footprint/CPU/绘制/诊断判据校验，子进程带父进程死亡自退出看门狗，darwin 实现 + 其它平台桩） |
| `update/internal/testapp/` | updater 进程级测试专用夹具可执行程序（随 `update` 消费者内聚，仅 `update` 测试构建，不进入任何产品二进制） |
| `.plans/` | 任务 Plan 过程产物：顶层只放 `planned` / `in_progress` 活动计划；完成（`done`）或废弃（`dropped`）后移入 `.plans/archive/`（两者均在门禁 `checkRepoLayout` 中对账） |
| `.specs/domain/` | Domain Spec 长期不变量：当前 `component-extension.md` 约束 Kite 组件扩展与可选包分层、依赖边界、公开扩展契约、稳定化门禁与文档/门禁同步 |
| `internal/macos/` | purego + Objective-C Runtime 的 AppKit 窗口/事件；CoreGraphics/CoreText 绘制与度量 |
| `cmd/kite/` | 纯 Go 打包与资源 CLI 入口（`kite build`、`kite dmg`、`kite notarize`、`kite icon` 子命令；打包参数共享 FlagSet；`icon` 经 `internal/iconc` 在构建期把 SVG 编译为纯 Go `ui.Path`） |
| `internal/bundle/` | 打包与分发实现：`.app`/`Info.plist` 合并、entitlements/hardened runtime/timestamp codesign、`universal2` lipo 合并、DMG（hdiutil）生成、notarytool 公证与 staple/spctl、rename+备份回滚严格原子替换与目录覆盖保护 |
| `internal/iconc/` | 纯标准库 SVG 子集 → `ui.Path` 构建期编译器（路径/arc 三次贝塞尔拆段、形状、仿射变换、`go/format` 确定性源码生成；纯描边 `fill="none"` 与 `<line>` 明确报错不静默画错），由 `kite icon` 调用 |
| `examples/counter/` | 参考应用，覆盖计数、文本输入、勾选、滑块与 `Show` |
| `examples/gallery/` | 综合示例应用，覆盖 Tabs、Select、Slider.Step、Progress、混合态 Checkbox、RichText 链接、静态文本选择与菜单栏/右键菜单 |
| `apps/repolens/` | 非示例真实产品检验应用：本地 Git 仓库工作台（三栏 Splitter + Table/Tree/Combobox、Async diff、新建分支 Dialog/Popover/Toast、主菜单/快捷键/StatusItem、双窗口设置与持久化、Ed25519 自动更新）；只准 import 公开 `kite`/`ui`（含 `ui/<domain>` 可选组件包）/`update` 与标准库（由 AST import 门禁守护） |
| `website/` | Astro 6 + Starlight 0.40 默认预设中文文档站：首页、指南、组件目录/详情、API、案例；内容在 `src/content/docs/` |
| `website/README.md` | 文档站命令、Starlight 内容维护、链接门禁、容器部署与品牌资产约定 |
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
cd website
bun install --frozen-lockfile
npm run check
npm run build
npm run check:docs   # 仅源级结构、链接与 go doc 签名对账（快速回路）
npm run doc:check    # 门禁自测 + 源级对账 + 类型检查 + 构建 + 站内链接与 # 锚点扫描
```

## 协作工作流

- 先读本文件和目标代码；设计/文档任务读 `DESIGN.md` 与相关技能。
- 行为变化优先在 `ui` 用 `NewTester` 写可重放断言；事件/布局/绑定都要有确定性测试。
- 文档同步遵守 `DOCUMENT.md`：公开 API 签名/struct 字段变更必须同步 `api.mdx` 与对应组件页 `## API`；组件行为变更同步组件页并检查 `docs/input.md` 等跨组件列表；新增/移动指南或组件必须同步 `astro.config.mjs` sidebar 与 `docs.mdx`/`components.mdx` 卡片。
- 原生后端变化保持 `internal/macos` 仅依赖 purego 与系统框架，禁止 `import "C"`；用 `CGO_ENABLED=0` 构建验证。
- 新组件/样式先复用 `ui.Theme` token 与现有布局语义，不新增第二套配色或间距体系。
- 过程产物放 `.specs/`、`.plans/`（仅活动 `planned`/`in_progress` 计划放 `.plans/` 顶层，`done`/`dropped` 移入 `.plans/archive/`）；稳定结论回写 README/DESIGN/文档站对应页面。目录新增/移动时必须同步本文件「关键目录」表与 `README.md`「目录」树（`check-docs.mjs` 自动对账）。提交仅在用户明确要求时进行，推送单独确认。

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
- **品牌标识语义**：Kite 对应“鸢”（翱翔的猛禽），不是纸鸢；`website/src/assets/logo.svg`（页眉 logo）、`website/public/favicon.svg`、`website/public/apple-touch-icon.png` 均使用展翅、深叉尾、带钩喙的鸢形（俯视滑翔猛禽），新增品牌资产沿用该语义。
- **分支保护与合并门禁**：`main` 开启分支保护，要求通过 PR 且 `go`、`docs` 两个必需 CI job 成功（0 审批人数，strict 要求分支最新；管理员保留紧急绕过）。远端 CI 未实际通过时不得打 tag 或创建正式 Release。

## 发布与版本

当前 `main`（2026-12-29）：新增 12 个 `ui/<domain>` 可选组件包与核心 `Sheet`/`Drawer` 接口；12 个可选组件包与核心 `Sheet`/`Drawer` 均已转正纳入 G8 稳定面，`main` 当前 0 个 `Experimental:`；`apidump` 公开导出 **1766** 个符号，G8 冻结基线 **1766**（922 + 12 个稳定可选包 832 项 + Sheet/Drawer 12 项，0 删除 0 签名变更），完整 Go 门禁与 `website/` `npm run doc:check` 通过（未打新 tag；验证记录见 `website/README.md` 与 `.plans/archive/ui-opt-in-components.md`）。

当前源码版本与最新已发布正式 tag 为 `v1.4.0`（minor：`DateInput`/`DateInputOptions`、`.Monospace()`/`MonospaceMeasurer` 与 `update.UpdatePromptView`/`UpdatePrompt`/`UpdatePromptOptions`/`UpdatePromptLabels` 从 `Experimental:` 转正纳入 G8 稳定面，G8 非 Experimental 冻结基线由 866 纯增量增为 **901**（0 删除 0 签名变更），常规 UI 组件与更新提示组件全部脱离 `Experimental:`；`v1.3.0` 为上一 minor（Table/Tree/Combobox 与弹层转正及 Toast 语义色对齐），`v1.2.0` 为再上一 minor，`v1.0.0` 为首个 major 正式版，`v1.0.0-rc.1` 为已发布预发布候选，首发公开 tag 为 `v0.1.0`；沿用 2026-12-24 未验证/未执行非关键边界签字豁免并写入 Release Notes），采用 Apache License 2.0（见 `LICENSE`）。分发形式以源码与 Go module 为基础；仓库已内置 `kite build`（hardened runtime/timestamp/entitlements、Info.plist 合并、默认 `LSMinimumSystemVersion=12.0`、真实 icns 校验与 rename+备份回滚严格原子替换）、`kite dmg`（HFS+/APFS DMG 与 `/Applications` 链接）、`kite notarize`（keychain profile 或 App Store Connect API Key，拒绝明文 `--password`，有界 `notarytool` 提交/wait/info Accepted/stapler/spctl 链路与 submission ID 续查）、`kite icon`（构建期 SVG → 纯 Go `ui.Path` 编译）以及 `.github/workflows/release.yml`（`push` tag 通过 preflight 后运行真实无证书 universal2 `dry-run`；只有仓库 Variable `KITE_SIGNED_RELEASE=true` 且 push tag 时才进入 GitHub Environment `release` 的 `build-signed` 签名公证发布，手动 `workflow_dispatch` 只跑无证书 dry-run）。preflight 与 publish 均拒绝覆盖已有任意资产的 Release，但允许向 0 资产的纯源码 Release 首次上传产物（`gh release upload`，无 `--clobber`，不改既有 Release Notes）。没有 Apple Developer ID 证书和公证凭据的环境只能标 `不可验证`，不得把伪工具契约测试写成真实公证通过；自动更新由显式 opt-in 独立包 `update/` 提供（Ed25519 appcast 与纯 Go helper 回滚；helper 安装前校验 `0600` job 文件/`0700` 目录与路径边界，并在同卷暂存后按目标旧包签名身份复核 staged 包的 codesign、TeamID/ad-hoc 与 BundleID），`release.yml` 用 `UPDATE_ED25519_PRIVATE_KEY`/`UPDATE_ED25519_PUBLIC_KEY` secrets 为所配置的应用 `APP_PACKAGE` 签名生成 `appcast.json`；应用固定 appcast 地址用**该应用自身仓库**的 `releases/latest/download/appcast.json`（只解析非预发布 Release；框架仓 `amuluze/kite` 默认只发源码 Release，不提供框架的 appcast），预发布 RC 演练钉住版本 Release URL。自 `v1.0.0-rc.1` 起非安全/数据损坏缺陷不改稳定导出签名，`Experimental:` 符号除外。1.0 迁移与四态矩阵见 `website/src/content/docs/docs/stability.md`。v0.2.0–v1.0.0 历史路线图与 post-1.0 优先级 0–3 专项 Plan 均已完成并归档在 `.plans/archive/`（如 `.plans/archive/roadmap-v0-2-v1.md`）。截至 2026-12-26，最新已发布正式 tag 为 `v1.4.0`（该 tag 的 G8 非 Experimental 冻结基线为 **901**）；`v1.4.0` 之后的 `main` 已把最后一批实验辅助接口（`Remake`/`Remakes`/`ViewRuns`/`Untracked`/`OwnedWrites`/`StaticEffects`/`FindAX`/`PressAX`、`WriteClipboardText`、`Canvas.CachedPath`、`update.EncodeManifestJSON`、`FormModalHandle.Engine`）在收敛边界契约后全部转正，`main` 的 G8 基线已显式更新为 **916**（自 901 纯增量 +15，0 删除 0 签名变更），使该批合入时的全部 916 个公开导出符号 100% 进入 G8（该批合入后公开包一度为 0 个 `Experimental:` 标注）。此后 `main` 新增实验接口 `ui.TableMulti` 与 `(*ui.Node).CopyText`（G8 保持 **916** 不变，二者单列在 `api.mdx` 实验区）；随后第二批在 `main` 将既有 `(*ui.Node).Selectable` 扩展支持 `RichText` 跨 Span 拖选复制（签名不变、仍属 G8，兼容含链接链接组键盘/点击共存），并新增 `Experimental:` 滚动接口 `(*Node).ScrollbarAutoHide`（叠加滚动条默认闲置约 800ms 自动隐藏，挂载未滚动时不建定时器）、`(*Node).ScrollToSmooth`/`(*Node).ScrollToXSmooth`（220ms easeOutCubic、Reduce Motion 立即到位/中途开启立即对齐、滚轮/拖拽/即时 ScrollTo 中断、收敛后帧泵清零）——G8 保持 **916** 不变，这 3 个新导出方法单列在 `api.mdx` 实验区（均未打新 tag）。此外 `main` 已完成 AX 原生桥代码底座专项（`internal/macos/ax.go`）：`KiteAXElement` 实例池按 `Target()` 稳定复用与原地刷新（旧引用读最新值/标签、非 AX 窗口零快照开销、引用计数池与数组分账配平），`NSAccessibilityPostNotification` diff 通知（值/标题/成员布局/焦点，空闲零通知），`accessibilityFocused`/`setAccessibilityFocused:` 双向焦点与 `accessibilityHitTest:`；`ui.AccessibilityNodeAction` 新增字符串 action `"focus"`（方法签名不变、无新增导出符号，当时 G8 仍为 916）；真人 VoiceOver 听读仍如实记 `未执行`。随后滚动手感补漏把 `(*Node).ScrollbarAutoHide` 从 `Experimental:` 转正纳入 G8 冻结基线（`main` G8 **916 → 917**，恰新增该方法 1 项、既有 916 项 0 删除 0 签名变更；剩余 4 个 `Experimental:` 符号为 `TableMulti`、`CopyText`、`ScrollToSmooth`、`ScrollToXSmooth`），并补齐键盘选中 reveal（`applyPendingScroll` 改变 `scrollY` 时）与轨道悬停（含驻留保持与 `HandleMouseLeave` 复位）点亮滚动条（默认自动隐藏开关享有与默认行为一致的 G8 承诺；仍未打新 tag）。随后剩余 4 个 `Experimental:` 符号在真实 dogfooding（RepoLens 提交列表用 `TableMulti` + `.CopyText` 做多选完整哈希复制并保留 Toast 与单选详情同步；`gallery` layout 页用 `ScrollToSmooth`/`ScrollToXSmooth` 做纵向与横向平滑滚动按钮）验证后全部转正：`main` 的 G8 冻结基线由 **917 → 921**（恰新增 1 函数 `TableMulti` + 3 方法 `CopyText`/`ScrollToSmooth`/`ScrollToXSmooth`，既有 917 项 0 删除 0 签名变更），`apidump` 公开导出总数 **921** 与 G8 **921** 完全相等、**`main` 当前为 0 个 `Experimental:`**（未打新 tag，`v1.4.0` tag 仍为 G8 901）；同批为 `List`/`Table`/`Tree` 内层列表补齐 `PageUp`/`PageDown` 翻页（`max(1, int(contentRect.H/rowH)-1)` 步进、首尾夹取、Shift 扩选复用 `listState.handleListKey`）。随后 AX 语义结构专项在 `ui` 快照补齐 `Tabs` 的可见 `AXRoleTab` 子项与 `AccessibilityAction` 分项 `press`/`focus`（非导出 `axSubIndex` 平行映射，`AXNode` 字段与所有公开签名不变），原生桥实现 `AXList`→`AXRow` 与 `AXTabGroup`→`AXTab` 嵌套（池键对 `AXTab` 用 `(node, PosInSet)` 区分标签槽位，`OnAXAction` 在 `app_darwin.go` 接线、容器 `accessibilityChildren` 数组与弱 `accessibilityParent` 无环持有，`accessibilityHitTest` 改按池键取元素）——G8 保持 **921** 不变、导出仍 **921**、0 Experimental；真人 VoiceOver 听读仍 `未执行`。随后键盘优先级 3 剩余项落地：新增 `Experimental:` 方法 `(*Node).Typeahead(on ...bool)`（List/Table/Tree 外层均可链，默认关闭的 700ms 前缀跳转，复用 `Select` 的 Engine typeahead 缓冲与 `handleListKey` 抽出的 `commitListKeyboardSelection`；Tree 仅匹配可见展开行、Left/Right 清缓冲，RepoLens 分支树 `rl-refs-tree` 默认开启 dogfooding）——G8 保持 **921** 不变（`api-freeze.json` 未改）、公开导出 **921 → 922**、`Experimental:` 符号 **0 → 1**（引入时 `main` 有 1 个 `Experimental:` 符号；随后 `(*Node).Typeahead` 经 RepoLens 分支树与 `gallery` `tools` 页 `Table`/`Tree` dogfooding 后**转正纳入 G8**：G8 由 **921 → 922**（恰 +1 项、0 删除 0 签名变更，`api-freeze.json` 显式更新），公开导出总数 **922** 与 G8 完全相等，`main` 再次 **0 个 `Experimental:`**，`api.mdx` 实验区保留标题锚点但无 Experimental 条目）。随后优先级 4 外部验证批次在跨进程 `AXUIElement`/`AXObserver` IPC 测试中抓到并修复了三处进程内 selector smoke 漏掉的原生桥缺陷（`NSAccessibilityPostNotification` 误传符号名字符串改为传 AppKit C 全局真实 `"AX..."` 通知字符串、`KiteView` 补 `accessibilityFocusedUIElement` 返回引擎焦点池元素、`KiteAXElement` 覆写 `accessibilityAttributeValue:` 处理 `AXFocused` 且子项不共享 focused 状态）；真人 VoiceOver 听读仍 `未执行`，Apple 公证仍 `不可验证`（当前钥匙串 0 codesign 身份、无 API Key，已写 `packaging.md` Runbook）（该批时点 G8 为 921、导出 922、Experimental 1；随后 Typeahead 转正批已把当前 `main` 更新为 G8 **922**、导出 **922**、Experimental **0**）。`api.mdx` 保留「实验区」小节用于收纳 `Experimental:` 符号。未来若新增实验性能力须在 GoDoc 首行标 `Experimental:`（自动列入 `api.mdx` 实验区、不进入 G8 基线）（详见 `website/src/content/docs/docs/stability.md`）。
