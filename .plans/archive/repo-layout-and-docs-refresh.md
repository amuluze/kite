# 仓库目录结构整理与文档系统同步 Plan

> 状态: done（2026-12-25 完成目录迁移、`checkRepoLayout` 目录/计划布局门禁与文档系统全面对齐；本地全部门禁通过，按仓库约定未提交/未推送）
> task-id: repo-layout-and-docs-refresh
> 最后更新: 2026-12-25
> 来源: 用户指令「分析当前仓库的现状，对目录结构进行调整，并更新仓库的文档系统」。
> 基线: `main` `8a9fe10`（PR #17 已合并，工作树开始时干净）；本轮未获提交/推送授权。

## 现状诊断（基于仓库实测）

1. **公开 import 面稳定不可动**：`kite`（根）、`ui`、`update` 为 G8 冻结/下游契约包（G8 基线 809），移动公开包会破坏消费者且违反 1.0 承诺；保持原路径。
2. **内部目录职责混居**：`internal/` 顶层同时平铺产品实现（`macos`/`bundle`/`iconc`/`updatetool`）、纯文档门禁工具（`apidump`、`docblockwrap`）与 updater 测试假应用（`updatetestapp`）；`internal/tools/p2perf` 与 `bench_perf_p2_test.go`/`bench_p2_perf_test.go` 把临时计划编号留在永久树中。
3. **过程产物未生命周期分层**：`.plans/` 顶层 18 个文件全部已完成（17 个 `done`；`roadmap-v0-2-v1.md` 仍标 `planned` 但 v0.2.0–v1.0.0 已全部发布），其中 4 个 priority 计划头部仍写“未提交/未推送”（实际已合并为 PR #14 `37f1ab8`、#15 `b2650d0`、#16 `0a89e13`、#17 `8a9fe10`）。
4. **文档与门禁漂移**：
   - `DOCUMENT.md` §3.8 仍称“发布非事务替换、DMG/公证/自动更新未实现不得写成可用命令”，与 `replaceBundleAtomically`（rename+备份回滚）和 `kite dmg`/`kite notarize`/`update` 已实现的事实冲突；
   - `DOCUMENT.md`/`TEST.md`/`AGENTS.md` 竞态命令写 `-race ./ui`，CI（`.github/workflows/ci.yml`）实际为 `-race ./ui ./update`；
   - `README.md` `## 目录` 树漏 `update/`、`internal/iconc/`、`internal/updatetool/`、`update/` 竞态与布局门禁说明；
   - 目录地图（`AGENTS.md` 关键目录表、README 目录树、`.plans` 存放位置）没有自动对账门禁，只能靠人工同步。
5. **组件/边界叙述滞后**：README 特性控件段与 `architecture.md` 组件表未完整列出 `Dialog`/`Popover`/`Toaster` 等弹层组件；`docs/input.md` 焦点链/Escape 段未概括模态弹层圈定与 LIFO 关闭规则；`docs/stability.md` 缺少 v1.1.0 后 `main` 上 `Experimental` 增量未发布的说明；`DESIGN.md` 适用产品面与假设 1 仍只提 `examples/counter`。

## 目标与非目标

目标：
- 公开 Go 包路径（`kite`、`ui`、`update`）与 G8 基线（809）零变化，零行为回归。
- 内部辅助目录职责归位：产品实现包在 `internal/<domain>/`，文档/代码生成/性能测量辅助工具在 `internal/tools/`，updater 测试专用可执行夹具随消费者放在 `update/internal/testapp/`。
- `.plans/` 只保留活动计划（`planned`/`in_progress`），`.plans/archive/` 存放 `done`/`dropped` 归档；历史引用全部改指新路径。
- 新增 `checkRepoLayout` 目录/计划布局门禁（正例 + 可复现反例自测），接入 `check-docs.mjs` 与 `doc:check`。
- 同步更新根规范/入口/设计文档与文档站对应指南，按 `TEST.md` §8.1 四态记录验证证据。

非目标：
- 不移动 `ui`、`update`、根包或 `internal/macos`、`internal/bundle`、`internal/iconc`、`internal/updatetool`（它们本身已是干净的领域实现包）。
- 不改公开 API 签名、不改 G3 三张打包参数表、不新增 `customCss`、不动根 `docs/` 目录（避免与 Starlight 路由混淆）。

## 实施顺序

1. **目录迁移（`git mv`）**：`internal/apidump` → `internal/tools/apidump`、`internal/docblockwrap` → `internal/tools/docblockwrap`、`internal/tools/p2perf` → `internal/tools/perfprobe`、`internal/updatetestapp` → `update/internal/testapp`；benchmark 文件改领域名；17 个 `done` 计划与已完成路线图移入 `.plans/archive/` 并更新状态与交叉引用。
2. **引用批量更新**：更新 `check-docs.mjs`、`generate-api-reference.mjs`（并重生成 `api.mdx`）、`check-code-blocks.mjs`、`update/install_live_darwin_test.go`、`performance.md` 命令与 blob 链接、`perfprobe` 程序内字符串等全部引用，grep 复核零残留旧路径（除带日期历史快照说明）。
3. **布局门禁**：在 `website/scripts/check-docs.mjs` 实现并导出 `checkRepoLayout({ repoRoot })`（AGENTS 关键目录表路径存在与顶层非隐藏目录覆盖、README 目录树路径存在、`.plans` 活动/`.plans/archive` 归档状态枚举检查），接入 `runDocChecks` 并在 `check-docs.test.mjs` 补正反例。
4. **文档系统对齐**：更新 `DOCUMENT.md`（§0.3/§2.2/§3.8/§3.10/§8.2/§9/§10）、`TEST.md`（`-race ./ui ./update`）、`AGENTS.md`（关键目录、开发命令、协作工作流、发布版本段）、`README.md`（特性、目录树、边界与脚本说明）、`DESIGN.md`（适用产品面与假设）、`website/README.md`（G1/G5/G6 路径与新门禁说明及验证记录）与相关指南页。
5. **全量验证与归档**：跑 gofmt/无 cgo、`build/vet/test ./...`、`-race ./ui ./update`、四平台交叉构建、`website/npm run doc:check`，浏览器抽检改动页面；完成后将本 Plan 状态改 `done` 并 `git mv` 到 `.plans/archive/`，再跑一次 `check-docs.mjs` 验证自指门禁通过。

## 证据映射

| 验收项 | 证据类型与命令 | 通过判据 |
| --- | --- | --- |
| 内部目录迁移无悬空引用、测试夹具可编译执行 | `CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go test ./update ./internal/... -count=1` | 退出码 0，`updatetestapp` 新路径构建成功且 live 测试通过 |
| 公开 API 与 G8 零变更 | `website/` `node scripts/check-docs.mjs`（含 G5 与 G8） | 809 冻结基线不变、导出符号反向覆盖 0 缺失、无 API 签名漂移 |
| 新布局门禁能区分对错 | `website/` `node --test scripts/*.test.mjs` 与 `npm run check:docs` | 正例通过，反例精确报出目录缺失/未登记、README 树坏路径、计划未归档或归档状态非法 |
| 文档链接、代码块与站点产物一致 | `website/` `npm run doc:check` | 自测、`check-docs`、`check-code-blocks`、`astro check/build`、`check-links`、`check-sitemap` 全部退出 0 |
| 跨平台编译与并发无回归 | 根目录四平台 `CGO_ENABLED=0 go build ./...` 与 `go test -race ./ui ./update` | 全部退出 0 |
| 入口页与指南渲染正常 | Chromium 桌面/移动 × 明/暗抽检 `/docs/architecture/`、`/docs/input/`、`/docs/performance/`、`/docs/stability/` | 无横向溢出、H1/sidebar 正常、0 JS 错误 |

## 风险与回滚

1. **移动辅助包导致脚本或 CI 硬编码路径失效**：grep 全仓（含 `.github/`、`website/`、Markdown 代码段）清理引用；`check-docs.mjs` 与 `doc:check` 会立即暴露任何漏改；回滚只需反向 `git mv` 并还原引用。
2. **`update/internal/testapp` 被非 `update/` 包 import 导致 internal 可见性限制**：全仓 grep 确认仅 `update/install_live_darwin_test.go` 引用它，位于 `update` 父目录下，可见性合法。
3. **`api.mdx` 再生成覆盖人工内容**：仅重跑既有 `generate-api-reference.mjs`（只更新标记区间），随后用 `git diff --stat website/scripts/api-freeze.json` 确认冻结基线未变。
4. **门禁误伤合成 fixture**：`checkRepoLayout` 对不存在 `AGENTS.md` 关键目录节、README 目录树或 `.plans/` 的夹具按缺省跳过；现有 `check-docs.test.mjs` 全量回归验证。

## 实施结果与四态验证证据（2026-12-25）

环境：macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · `CGO_ENABLED=0`。所有迁移均通过 `git mv` 保留历史。

补充（用户随后授权顺手清理根目录 `v07` 文件名）：根目录 3 个测试文件在不移动目录的前提下纯改名——`desktop_v07_test.go` → `desktop_shell_test.go`、`menu_v07_test.go` → `menu_default_test.go`、`main_thread_root_v07_test.go` → `main_thread_smoke_test.go`；其中 `main_thread_smoke_test.go` 内的测试专用环境变量与函数名/标记去掉 `V07`（`KITE_ROOT_MAIN_SMOKE` 等），不含任何公开导出符号变更。已实测 `go test -run '^TestNoCgoImportsAST$' .` 与根包 `go test .` 通过。归档历史 `v0-7-0-desktop-shell-transitions.md` 正文里的旧测试文件名属于历史快照正文，按规范保留不改。

| 检查项 | 结果 | 实际命令与证据 |
| --- | --- | --- |
| `checkRepoLayout` 在真实仓库上的 RED → GREEN | `通过` | 迁移目录后未更新文档时直接调用 `checkRepoLayout` 精确报出 `AGENTS.md 关键目录表登记的目录不存在：internal/apidump/` 与 `internal/docblockwrap/`；更新 `AGENTS.md`/`README.md` 后为 0 errors |
| 门禁正反例自测 | `通过` | `website/`：`node --test scripts/*.test.mjs` → **23 pass / 0 fail**（含 `checkRepoLayout` 正例、6 类反例、`runDocChecks` 集成反例与 `.gitignore` 本地忽略目录反例；临时目录夹具自动清理）。首轮 PR #18 CI 暴露 `.omp/skills/` 在本地存在（被 git 忽略）而在 CI 干净 checkout 不存在导致 `checkRepoLayout` 误用 `fs.existsSync` 分歧，已将存在性与顶层覆盖判断改为 `git ls-files --cached --others --exclude-standard` 候选跟踪集并移除目录地图中的 `.omp/skills/`，本地复跑与 CI 同逻辑通过 |
| 格式化与零 cgo、Go 构建/静态检查 | `通过` | 根目录：`find . -name '*.go' -not -path './.git/*' -exec gofmt -l {} +` 无输出；全源码无 `import "C"`；`CGO_ENABLED=0 go build ./...` 与 `go vet ./...` 退出 0 |
| 全量 Go 测试（含移动后的 `update/internal/testapp` 真实更新 E2E） | `通过` | 根目录：`CGO_ENABLED=0 go test ./... -count=1` 全部包 `ok`（`update` 6.250s，`internal/tools/apidump` 1.495s、`docblockwrap` 0.013s，原 `internal/apidump`、`internal/docblockwrap` 目录已不在包列表中）；`go run ./cmd/kite icon ... -check` 输出 `icon: up to date` |
| 竞态与四平台交叉构建 | `通过` | 根目录：`CGO_ENABLED=0 go test -race ./ui ./update -count=1` 通过（与 CI 一致）；`darwin/arm64`、`darwin/amd64`、`linux/amd64`、`windows/amd64` 均 `CGO_ENABLED=0 go build ./...` 通过（`perfprobe` 非 darwin 桩正常） |
| 完整文档门禁 `doc:check` | `通过` | `website/`：`npm run doc:check` 退出码 0：自测 22 pass；`check-docs` 55 页/54 sidebar/37 组件/13 指南，1062 签名、87 结构体、30 CLI 参数，反向覆盖 878 符号 0 缺失 0 豁免，G8 基线 **809 不变**，50 GitHub 链接与 239 本地链接通过，含目录地图/目录树对账；代码块 120 段 119 实编译 + 1 既有带原因 `no-compile`（经新路径 `internal/tools/docblockwrap` 实跑）；`astro check` 0 errors、构建 56 页、站内链接 5565 个 `href`/`src` 0 缺失、`sitemap.xml` 55 URL 与 `robots.txt` 通过 |
| 浏览器视觉抽检 | `通过` | Chromium preview（`astro preview`）抽检 `/docs/architecture/`、`/docs/input/`、`/docs/performance/`、`/docs/stability/` 在 1280×860 与 390×844 × 明/暗共 16 组下全部 H1 正常、无横向溢出、0 JS 错误，新增「仓库包与目录职责边界」小节出现在正文与右侧 TOC |
| 远端 CI 与提交/PR | `通过`（以 PR 页最终 CI 为准） | 写表时未授权提交；随后用户明确指令“连同目录整理一起提交推送开 PR”，并顺手完成根目录 3 个 `v07` 测试文件纯文件名清理（`desktop_shell_test.go`/`menu_default_test.go`/`main_thread_smoke_test.go`），随本次分支 PR 提交，远端 `go`/`docs` CI 结果见 PR 页 |
