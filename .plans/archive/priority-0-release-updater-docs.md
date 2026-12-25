# Priority 0：发布闭环、updater 安全与文档漂移修复

> 状态: done（2026-12-25 完成实现与验证，经 PR #14 squash 合并至 `main`（提交 `37f1ab8`），远端 CI 双绿；真实 Apple 云端公证与未打 tag 边界按原豁免记录保持四态标注）
> task-id: priority-0-release-updater-docs
> 基线: `main` `86df5ec`（`v1.1.0` 收尾提交；本地 `git status` 干净）
> 来源: 2026-12-25 深入实现审计「优先级 0（止血与治理修正）」；用户指令：发布闭环、updater 安全和文档漂移一起处理。
> 规范: `DOCUMENT.md` §5/§6/§8，`TEST.md` §3/§4/§8.1，`AGENTS.md`（无 cgo、无公开冻结签名破坏、未授权不提交不推送）。

## 目标与范围

1. **发布闭环（`.github/workflows/release.yml` + 契约测试 + 文档）**
   - 消除 preflight / publish 与「先建源码 Release 再推 tag」SOP 的互斥死锁：
     - 允许同名 GitHub Release 已存在但 `assets` 为空（纯源码 Release）时继续执行并在签名验证后**首次上传资产**（`gh release upload`，无 `--clobber`，不改写维护者既有 Release Notes）；
     - Release 不存在时仍由 `gh release create` 创建并附带资产（含 `-` 的 tag 带 `--prerelease`）；
     - Release 已含任何资产时 preflight 与 publish 双重拒绝覆盖。
   - `build-signed` 增加显式仓库 Variable 开关 `vars.KITE_SIGNED_RELEASE == 'true'`（同时要求 push tag）：未配置签名 Environment/secrets 的框架源码仓，tag push 也能在 preflight + 真实 ad-hoc universal2 dry-run 通过后以 `success` 结束，不再稳定产出失败 run；需要正式签名分发的下游应用开启 Variable 并配置 `release` Environment 即走完整签名公证上传。
   - 参数化应用归属：`APP_PACKAGE` / `APP_NAME` / `APP_SLUG`（产物文件前缀与 zip/dmg 名）/ `APP_BUNDLE_ID` 提到 job `env`（`dry-run` 与 `build-signed` 同步使用），可执行文件查找不再硬编码 `Contents/MacOS/KiteCounter`，appcast artifact URL 与 Release Notes 的固定 appcast 链接自动指向当前 `${GITHUB_REPOSITORY}` 和实际产物文件名。`preflight` 的 README `当前版本` 检查支持 `README_VERSION_CHECK`（默认 `"1"`）关闭开关，便于下游应用 README 格式不同。
2. **updater 安全（`update/`）**
   - helper 读取 `--job` 前先校验：job 文件必须为非符号链接普通文件、属主为当前 euid、权限 `0600`，父目录非符号链接且权限 `0700`、属主为当前 euid；`ResultPath` / `MarkerPath` 必须位于 job 文件所在目录内（禁止 JSON 任意路径覆写）；`PID > 1`；`ExecRel` 为干净的 `Contents/MacOS/` 下相对路径且无 `..`；`TargetApp` 与 `SourceApp` 必须是真实非符号链接目录、绝对路径且解析符号链接后等于自身；`BackupApp` 必须是目标同级 `.old-<token>`。
   - 安装阶段在复制出 `.kite-new-<token>.app`（`0700`）之后、首次 `Rename` 之前：
     - 从**现有目标 `TargetApp`**（安装前磁盘上的旧包）读取真实 code identity（TeamID / ad-hoc），不信任 job JSON 声明的 TeamID；
     - 比对 `localStage` 与 `TargetApp` 的 `CFBundleIdentifier`（非空且完全一致），拒绝跨应用同 TeamID 换包；
     - 对 `localStage` 运行真实 `codesign --verify --deep --strict`、TeamID/ad-hoc 匹配以及 TeamID 包的 `stapler validate` / `spctl`（ad-hoc 目标走 codesign-only）；失败在触碰旧包前退出并清理 `.kite-new-*`。非 darwin（仅跨编译/桩路径）不执行 codesign 子命令。
   - 同时清理下载 staging 与安装 job 缓存的可回收边界：保持现有下载语义不扩大改动；本 Plan 不做 bsdiff 增量或 UI 更新窗。
3. **原生与 UI 小缺陷（`internal/macos`、`ui`）**
   - 本地通知 `requestWithIdentifier:` 使用每次调用生成的非空随机 UUID/hex 标识替代恒空串（不改动导出 `NotifySpec` / 根包公开 struct 字段）。
   - `macos.NewApp()` 改为 `(*App, error)`（`internal/` 非冻结 API）：非初始 OS 主线程直接返回 `nil, error` 且不 `LockOSThread`、不触碰 AppKit；主线程正常 `LockOSThread` 初始化。根包 `kite.NewApp() *App` 签名不变，记录未导出 `initErr`，`NewWindow` / `Run` 返回该错误，`Quit` / `Run` 对 nil `app` 安全。原先在后台测试线程直接调 `macos.NewApp` 的 `cursor_test` / `window_close_test` 改经 `TestMain` 子进程主 OS 线程执行。
   - `Engine.ensureBuilt` 在 `e.view()` 正常返回后才置 `built = true`；若根视图 panic，在 defer 中清理本次创建的 `e.root.children` 与 `e.root.owner` 下新增子 owner/cleanups（复用 `disposeOwned`，清理 panic 不遮蔽原视图 panic），保留 `e.built=false` 使后续 `Build`/`Scene` 可干净重试。
4. **文档与示例漂移**
   - `MyGo 1.0` → 明确为 `MyGo 1.0 beta`（上游无正式 v1.0.0 tag，最新 `v1.0.0-beta.16`）：`README.md`、`AGENTS.md`、`kite.go`、`ui/reactive.go`、`ui/binding.go`、`website/src/content/docs/index.mdx`、`architecture.md`、`api.mdx` 手维护入口表描述。
   - 修正 Viva 归因：Viva CPU 兜底是自研软件光栅器（非 CoreGraphics）且 Viva 在 macOS 使用 cgo、有 6 个直接依赖；Kite 的「1 个直接依赖 + 纯 purego 无 cgo」与「纯 CoreGraphics/CoreText CPU 渲染（无 GPU 主路径）」是自身取舍，去掉误导性的「CPU 渲染兜底/CPU 兜底绘制」和「每帧重跑」表述（改为「每次重绘重跑页面声明，靠 Memo/Each 保留重放」）。链式样式注明 `any` 运行时校验与顶层泛型 Attr 编译期约束的区别（仅已有内容处顺带校准，不改代码）。同步 `roadmap-v0-2-v1.md` 原则 3 的「每帧重跑」措辞。
   - `architecture.md`：修正 `Engine.Post` 为每引擎私有队列（`ui.Post` 才是进程级兼容队列）、场景 Op 列表补全至 `OpPath`..`OpPushTransform`（0..13）与载荷表索引、工程边界表「尚未支持」移除已实现的 DMG/公证调用/自动更新（改为真实剩余边界：真实云端公证凭据与干净机 Gatekeeper 未验证）。
   - `DOCUMENT.md` §8.2/§8.3 修正代码块编译门禁描述（现已有 `check-code-blocks.mjs` 实编译非 `no-compile` 块）并补 G5/G8/CLI 参数/产物链接与 sitemap 对账现状。
   - `packaging.md` / `updating.md` / `README.md` / `AGENTS.md`：同步新的 `release.yml` 触发条件（`KITE_SIGNED_RELEASE` Variable）、空源码 Release 首次资产上传语义、无资产拒绝覆盖、`APP_*` 参数化与下游应用仓库 appcast URL 归属（示例不再误导用户把框架仓 Counter 当应用更新源）；补充 updater helper 安装前复核 codesign/TeamID/BundleID 与 `0600`/`0700` job 文件校验说明；把 `updating.md` 固定 Appcast 段中关于 `v1.0.0` 前的过时叙述更新为当前真实状态。
   - `examples/counter/main.go` 页脚去掉硬编码 `Kite v0.1.0`（改静态准确文案，不依赖链接期注入）；`README.md` 代码块行首多余空格修正；`input.md` Sogou 基础验证与多输入法矩阵粒度写清。
   - `getting-started.md` 主线程约束段同步 `NewApp` 非初始线程守卫与 `LockOSThread` 行为；`README.md`「当前边界」中关于 `release.yml` 签名链路未在 CI 实跑的现状如实说明（区分历史 tag run 失败原因与修复后未在真实 tag 重跑的四态）。

## 非目标

- 不提交、不推送、不打 tag、不创建或修改远端 Release/Environment/secrets/Variables；`release` Environment 与真实 Apple 公证凭据仍缺失，真实云端公证与 tag push 实跑仍标 `不可验证`/`未执行`。
- 不改任何 G8 冻结导出签名或 struct 导出字段（`kite.NewApp()` 仍 `func NewApp() *App`，`NotifySpec` 不加导出字段）；`macos.NewApp` 属 `internal/` 不在 G8 范围。
- 不改 `UpdaterModel` 现有 `ui.Post` 投递语义、不做 Metal/GPU、不做 bsdiff、不扩组件集。

## TDD 与测试计划

1. `internal/bundle/release_workflow_test.go`（先 RED）：
   - 更新静态契约：允许 `KITE_SIGNED_RELEASE` 开关、无 `--clobber`、无 `pull_request`、参数化 `APP_SLUG`。
   - 提取并实跑 `preflight` bash：Release 不存在→通过；存在且 `assets=[]`→通过；存在且 `assets` 含文件→失败；`README_VERSION_CHECK=0` 时跳过 README 字符串校验。
   - 提取并实跑 `Publish GitHub Release from verified artifacts` bash：Release 不存在走 `gh release create`（无 `--clobber`、预发布带 `--prerelease`）；Release 存在且 0 资产走 `gh release upload`（无 `--clobber`、不调用 create、产物名含自定义 `APP_SLUG`）；存在非 0 资产拒绝上传。
   - `TestReleaseSignedStepScriptTrapAndSecretSafety` 用自定义 `APP_SLUG` 验证 zip/dmg 命名与 appcast URL/size/sha 对账。
2. `update/install_test.go` 与 `update/install_live_darwin_test.go`（先 RED）：
   - 纯校验表驱动：符号链接或 `0644` job 文件、`0755` job 目录、越界 `ResultPath`/`MarkerPath`、越界 `ExecRel`、非规范 `TargetApp`、非法 `BackupApp` 均被拒绝；合法 0600/0700 job 通过。
   - darwin 实进程/实 codesign 负例：目标与 staged BundleID 不一致→`aborted_verify` 且旧包不变；staged 被篡改导致 `codesign --verify` 失败（或换为不同 ad-hoc 内容未重签）→旧包不变且不留 `.kite-new-*`。正例由现有 `TestLiveHelperUpdateHappyPathAndRollbackOnExitAndCrash`（真实 ad-hoc 签名）继续覆盖。
3. `internal/macos` 与根包 / `ui`（先 RED）：
   - `ensureBuilt` 根视图第一次构建 panic（含绑定与 `OnCleanup`）后 `Build`/`Scene` 第二次重试成功；断言半成品节点不残留、第一次创建的清理回调与订阅已释放、`e.built` 可重入。
   - `macos.NewApp` 在非主 OS 线程（`go` + `LockOSThread`）返回 `nil, err`；根包在非主线程 `NewApp()` 后 `NewWindow`/`Run` 返回错误且不 panic。cursor/window-close 测试迁移主线程子进程后仍全过。
   - 通知 ID 生成函数纯单测：非空、多次互不相同（可在无 bundle 测试环境直接跑，不触碰 UNUserNotificationCenter）。
4. 本地 git tag fetch refspec：为 `remote.origin.fetch` 增加 tags refspec 并 `git fetch` 拉齐远端 tags（仅本地 `.git` 配置，不推远端）。

## 验证命令

- `gofmt -l` 改动 `.go` 文件无输出；`CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go vet ./...`
- `CGO_ENABLED=0 go test ./update ./internal/bundle ./ui -count=1` 与 `CGO_ENABLED=0 go test -race ./update ./ui`
- `CGO_ENABLED=0 go test ./internal/macos ./examples/gallery . -count=1`（覆盖主线程窗口 smoke、cursor/windowClose 子进程、根主线程 smoke、示例）
- 交叉构建：`GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...`、`GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...`、`GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build ./...`（本机 arm64 可再交叉 x86_64）
- `cd website && node scripts/check-docs.mjs && npm run doc:check`（本机 Node/依赖可用性先检查，缺工具如实记四态）

## 风险与回滚

- `build-signed` 默认跳过：框架仓在未设 `KITE_SIGNED_RELEASE=true` 前 tag push 只发源码 Release（行为与现状一致，但 Release workflow 状态由 `failure` 变为 `success`）；下游应用必须显式开 Variable 才会运行签名 job。
- updater helper 收紧权限与 BundleID/签名校验：旧版本应用（不含本次 helper 逻辑）的下载目录若被外部工具手工改动权限将不能手调 helper 安装——helper 仅供 `InstallAndRelaunch` 内部调用，不属公开跨版本协议（`stability.md` 已声明 `job.json` 字段布局非承诺）。真实 Developer ID + stapler 链路仍受凭据限制标 `不可验证`。

## 实施摘要（2026-12-25）

- **发布闭环（`.github/workflows/release.yml`）**：
  - preflight 与 publish 改为检查 `gh release view --json assets`：Release 不存在时 `gh release create`（新建 Release 加自动 Notes，预发布 tag 加 `--prerelease`）；已存在但 `assets` 为 0 的纯源码 Release 用无 `--clobber` 的 `gh release upload` 首次上传 5 个产物且不覆盖维护者原 Notes；已有任意资产在 preflight 和 publish 双重拒绝。
  - `build-signed` 条件改为 `push` tag 且仓库 Variable `vars.KITE_SIGNED_RELEASE == 'true'`，框架源码仓未开开关时 tag push 只跑 preflight + 参数化 `dry-run` 并以 `success` 结束，不再因缺 Environment/secrets 或先建源码 Release 稳定失败。`dry-run` 也参数化 `APP_PACKAGE`/`APP_NAME`/`APP_SLUG`/`APP_BUNDLE_ID` 并自动查找 `Contents/MacOS` 可执行文件跑 `lipo`。
  - 产物 zip/dmg 名改为 `${APP_SLUG}-${VERSION}-universal2.*`，appcast artifact URL 和 Notes 固定 appcast 地址按 `${GITHUB_REPOSITORY}` 与 `${APP_SLUG}` 派生；preflight 支持 `README_VERSION_CHECK`（默认 `"1"`）。
- **updater 安全（`update/`）**：
  - 新增 `validateInstallJob`（job 文件 `0600` 非符号链接属主为 euid、父目录 `0700` 属主为 euid、`ResultPath`/`MarkerPath` 仅限 job 目录直属子项且不能覆盖 job/helper 自身、`PID > 1`、字母数字 `Token`、`BackupApp` 同级 `.old-<token>`、`TargetApp`/`SourceApp` 规范真实 `.app` 目录、`ExecRel` 限 `Contents/MacOS/` 内干净相对路径）；`runHelperCLI` 在写任何结果文件前执行，失败 stderr + 退出码 2。`launchInstallHelperWithTimings` 对复用 jobDir 也强制 `chmod 0700`。
  - 同卷复制出 `.kite-new-<token>.app`（收紧 `0700`）后、`Rename` 旧包前，darwin 下运行 `verifyInstallLocalBundle`：读取磁盘旧 `TargetApp` 的 code identity、比对双方非空相等 `CFBundleIdentifier`、对 `localStage` 跑 `macVerifier`（`codesign --verify --deep --strict` + TeamID/ad-hoc 比对 + TeamID 时 stapler/spctl，60s context 超时）；失败 `aborted_verify`（退出码 4）并清理暂存。
  - `copyTreeNoFollow` 通过 `copy_xattr_darwin.go` / `copy_xattr_other.go` 仅保留 `com.apple.cs.*` 代码签名扩展属性（不带 quarantine 等其他 xattr），修复 loose 文件（如 `version.txt`/`mode.txt`）分离签名在复制后 `codesign --verify` 失败的问题；附带修复测试夹具 `builtFixturePath` 跨子测试指向已删除临时目录的缓存问题。
- **原生与 UI 稳定性**：
  - `internal/macos.NewApp()` 改为 `(*App, error)`，先用独立解析的 `pthread_main_np`（不依赖 `load()` 初始化的 `mainNPFn`）守卫初始 OS 主线程，非主线程在 `LockOSThread`/`load()` 前返回错误；根 `kite.NewApp() *App` 签名不变，用未导出 `initErr` 传递，后续 `NewWindow`/`Run` 返回错误、`Quit` 安全空操作。`cursor_test`/`window_close_test` 迁至既有 `TestMain` 子进程主线程执行；`examples/gallery` 测试改用新增的 `macos.EnsureLoaded()` 只加载框架符号（不读真实剪贴板）。`Notify` 改用每次调用 16 字节随机 hex request identifier。
  - `ensureBuilt` 仅在 `e.view()` 正常返回后设 `built=true`；panic 解栈 defer 中只摘除本次新增的根子节点与新增 owner/cleanups（先截断切片再 `disposeOwned`、隔离清理 panic 以免遮蔽原视图 panic），保留已有根子节点并恢复 dirty 标志，支持后续干净重试。
- **文档与配置**：同步 `README.md`、`AGENTS.md`、`DOCUMENT.md`、`kite.go`/`ui` 注释与网站指南（MyGo 1.0 beta 归因、Viva cgo/自研光栅器/6 依赖真实事实、Kite 纯 CoreGraphics CPU 路径、`architecture.md` 私有队列/14 种 OpKind/`OpPopTransform=13`/已实现工程边界、`packaging.md`/`updating.md` 新发布与 helper 契约及下游 appcast 归属、Sogou 单点验证与多输入法矩阵粒度、`NewApp` 主线程守卫），修正 Counter 硬编码 `v0.1.0` 页脚与 README 行首空格；本地 `remote.origin.fetch` 增加 `+refs/tags/*:refs/tags/*` 并拉齐 `v1.0.0`/`v1.1.0` 本地 tag（仅本地 `.git`）。

## 验证证据与四态（2026-12-25，macOS 27.2.1 arm64 / Go 1.25.12 / Node 22.22.2）

| 验收项 | 四态 | 实际命令与证据 |
| --- | --- | --- |
| 发布 workflow 测试 RED → GREEN | `通过` | 修改测试后未改 YAML 先跑 `CGO_ENABLED=0 go test ./internal/bundle -run TestRelease -count=1`：静态 `KITE_SIGNED_RELEASE`/`APP_SLUG`、自定义 SampleApp DMG 缺失、空源码 Release upload 被拒、README_VERSION_CHECK=0 未生效等 6 处失败（RED 实证）；更新 YAML 后 `go test ./internal/bundle -run TestRelease` 通过，全量 `internal/bundle`（28.697s）通过 |
| updater 安全测试 RED → GREEN | `通过` | `TestValidateInstallJob`（17 子例 + 真实子进程伪造 `ResultPath` 不写出）与 darwin `TestHelperPreRenameVerifyRejectsMismatchedBundleID`（重签他 BundleID 包）/ `TestHelperPreRenameVerifyRejectsTamperedStagedBinary`（签后篡改二进制）先行失败（原实现会换包）；实现后连同原实进程切换/非零退出/SIGKILL 回滚正例在 `CGO_ENABLED=0 go test ./update -count=1`（5.741s）与 `-race`（7.586s）通过 |
| 根视图 panic 与 `NewApp` 守卫 RED → GREEN | `通过` | RED：`TestEnsureBuiltRootViewPanicRollbackAndRetry` 报 `engine marked built after root view panic`，`NewApp` 两返回值/根 `initErr` 编译失败；GREEN：新增测试与原 `ui` 全包（0.365s）、`ui -race`（1.719s）通过 |
| 原生主线程 smoke 与全包回归 | `通过` | `CGO_ENABLED=0 go test ./internal/macos . ./examples/counter ./examples/gallery -count=1` 全过（分别 8.008s / 2.817s / 0.009s / 0.038s，含主线程窗口生命周期/资源基线 smoke、cursor/window-close 主线程子进程检查、根桌面 smoke 与 `cmd/kite` 0.021s）；`CGO_ENABLED=0 go build ./...` 与 `go vet ./...` 退出 0 |
| 交叉构建与无 cgo 约束 | `通过` | darwin/amd64、darwin/arm64、linux/amd64、windows/amd64 四组 `GOOS=... GOARCH=... CGO_ENABLED=0 go build ./...` 全部退出 0；`TestNoCgoImportsAST` 随全包测试通过；G8 对账确认 809 个非 Experimental 冻结符号零变化 |
| 完整文档门禁 | `通过` | `cd website && npm run doc:check` 退出 0（门禁自测、`check-docs`：988 签名/79 struct/30 CLI/812 导出反向覆盖 0 缺失/809 冻结基线、`check-code-blocks`、`astro check`、构建 44 页、`check-links` 3812 引用 0 缺失、`check-sitemap` 43 URL 全部通过） |
| 修改后真实 tag push / GitHub Actions 端到端 | `未执行` | 本轮未获授权提交、推送或打 tag；新 preflight/publish 分支逻辑已由提取真实 bash 块的契约测试覆盖，但尚未在 GitHub Actions 上实跑 |
| 真实 Apple 云端公证 + stapler/spctl TeamID 分支与干净机 Gatekeeper | `不可验证` | 本机无 App Store Connect 公证凭据、GitHub `release` Environment/secrets 未配置（沿用既有阻塞条件）；ad-hoc codesign 与 BundleID 复核已实跑通过，不冒充 Developer ID 公证通过 |
| git commit / push | `未执行`（未授权） | 全部改动留在本地工作树，未提交、未推送 |
