# v1.1.1 发布（lineCache LRU、updater/lifecycle 加固、Experimental 增量收口）

> 状态: done（2026-12-25 完成版本/文档收口、PR #20 CI 双绿合并、main CI 双绿、annotated tag `v1.1.1`、`release.yml` 首次全绿与公开源码 Release 创建回读；发布后收尾提交记录见文末补记）
> task-id: v1-1-1-release
> 基线: `main` `316d74b`（PR #19 squash 合并；本地 `git status` 干净）
> 授权: 用户指令「继续推进 v1.1.1 发布」。

## 版本定位与范围

- **SemVer**：patch 版本（`v1.1.1`）。非 `Experimental:` 导出签名与 `website/scripts/api-freeze.json`（G8 基线 **809** 个符号）零改动；无既有稳定组件默认行为破坏。
- **相对 `v1.1.0` 的主要内容**（6 个已合并 PR：#14–#19）：
  - **`Experimental:` 增量**：`Table`/`Tree`/`Combobox`/`FormField`/`Splitter`/`RadioGroup`/`Tooltip`/`Title`；`(*Node).Dialog`/`(*Node).Popover`/`ui.NewToaster`（含 `Options`）；`Tester` 诊断 `Remakes`/`ViewRuns`/`Untracked`/`OwnedWrites`/`StaticEffects`/`FindAX`/`PressAX` 与 `(*Engine).WriteClipboardText`；`kite icon` CLI 与 `internal/iconc`；`ui/bench` 与 `internal/tools/perfprobe`。
  - **修复**：updater helper 安装权限/路径加固与 release workflow 闭环；`Updater.Download` 对 ad-hoc→ad-hoc 包改走 codesign-only；跨线程 `Window.Invalidate` 洪泛合帧（约 400→1 次唤醒）、隐藏/最小化窗口不绘制 + `Show()` 补帧；`Textf` 纯常量参数不再分配静态 `Effect`；`Tester.ClickKey`/`ClickText` 读取坐标前刷新布局；弹层叠层外部点击与窗口失焦关闭规则；`gitsvc` merge 提交 first-parent diff、RepoLens 视觉细节；`kite icon` 圆弧转换跨架构（arm64 FMA 相消）组数确定性。
  - **性能**：CoreText `lineCache` 由 256 条目满即整表 `clear` 改为容量 2048 有界 LRU（并发同 key miss 去重、句柄锁外释放）；distinct=500 9.08 ms/17,497 allocs → 19.8 µs/0 allocs，distinct=1200 21.95 ms/41,991 allocs → 47.0 µs/0 allocs，`PaintSceneTreeScale` 2000 节点 10.31 ms → 4.15 ms。
  - **工程**：`apps/repolens` 非示例真实应用（import 边界门禁 + 真实打包 + Ed25519 自动更新切换/回滚 E2E）；`checkRepoLayout` 目录/计划布局门禁；内部工具归位 `internal/tools/{apidump,docblockwrap,perfprobe}` 与 `update/internal/testapp`；`.plans/archive/` 归档；CI/`release.yml` `setup-go` 改 `go-version: '1.25'` + `check-latest: true`；文档站容器 `KITE_SITE_URL` 透传修复与端到端复验。
- **沿用豁免**：项目负责人 2026-12-24 签字豁免的 `不可验证`/`未执行` 非关键边界继续适用于 `v1.1.1`，写入 Release Notes。

## 实施步骤（全部需在 `main` CI 双绿后推进）

1. **版本与文档收口（本分支）**：`README.md` 当前版本/已发布正式版/go get/边界声明改为 `v1.1.1`（保留 preflight 必需的 ``当前版本：`v1.1.1` `` 字符串）；`AGENTS.md` 发布版本段；`getting-started.md`；`stability.md`（描述、intro、迁移标题与 `v1.1.1` 行、用「`v1.1.1` 版本内容」替换「`main` 未发布增量」、证据矩阵补 v1.1.1 行、新增「`v1.1.1` 发布状态与豁免」）；Plan 归档；本机 `npm run doc:check` 与全量 Go 门禁。
2. **PR 与 CI**：推送分支、开 PR，等 `go` 与 `docs` 双绿。
3. **合并与 main CI**：squash 合并、删远端/本地分支，等合并提交的 `main` CI 双绿（`check-runs` 记录为 tag preflight 必需）。
4. **Tag 与 Release workflow**：在合并提交打 annotated tag `v1.1.1`（message 与 v1.1.0 同风格）推送到 `origin`；观察 `release.yml`（`event=push` tag）：`preflight`（semver/ancestry/README 版本/CI-双绿/Release 状态）→ `dry-run`（Intel 无证书 universal2 `kite build`+`dmg` 校验）应 `success`，`build-signed` 因 `KITE_SIGNED_RELEASE` 未置 `true` 应 `skipped`（预期首次不再因旧 preflight 拒绝）。
5. **GitHub 源码 Release**：`gh release create v1.1.1 --title "Kite v1.1.1" --notes-file ...`（仅源码、`assets=0`、`prerelease=false`、notes 沿用 2026-12-24 豁免）；回读 release/assets/latest/源码归档 HTTP 200。
6. **发布后收尾 PR**：把实际 PR/CI/tag/Release/`release.yml` run 事实与验证证据写入 `.plans/archive/v1-1-1-release.md`（`done`）、`stability.md` 发布状态段与 `website/README.md` 验证记录；`doc:check` 通过、PR 双绿后合并，并记录收尾 CI。

## 证据映射

| 验收项 | 四态 | 证据 / 判据 |
| --- | --- | --- |
| 版本号与 preflight 对账 | 待执行 | `README.md` 含 ``当前版本：`v1.1.1` ``；`checkRepoLayout` 目录/计划归档；全站链接各页 `v1.1.1` 一致 |
| 文档门禁 | 待执行 | `cd website && npm run doc:check` 退出 0（门禁自测、G5/G8 809 不变、代码块实编译、链接与 sitemap） |
| 全量 Go 门禁 | 待执行 | `CGO_ENABLED=0 go build/vet/test ./... -count=1`、`-race ./ui ./update`、四平台交叉构建、gofmt/零 cgo |
| PR 与 main CI | 待执行 | PR CI `go`+`docs` 双绿 → squash 合并 → 合并提交 `main` CI `go`+`docs` 双绿（`check-runs` 回读） |
| Tag 与 `release.yml` | 待执行 | annotated tag `v1.1.1`（`git show`/API peel 回读）；tag run：`preflight`、`dry-run` 成功，`build-signed` skipped |
| 公开源码 Release | 待执行 | `gh release view`：`isDraft=false`、`isPrerelease=false`、`assets=0`、notes 完整；`/releases/latest` 指向 `v1.1.1`；`archive/refs/tags/v1.1.1.tar.gz` HTTP 200 |
| 发布后收尾与记录 | 待执行 | 结果写入 `stability.md`/`website/README.md`/归档 Plan；收尾 PR 双绿 |

## 风险与回滚

- **preflight 拒绝**：`README.md` 版本字符串不匹配或 main CI 未完成会拒绝 tag；本 Plan 先确认 `main` CI 双绿再打 tag；若拒绝，修正后重新打/推 tag 直到 workflow 通过（`v1.1.1` 尚未创建任何资产，允许重试）。
- **重复 tag/Release**：`v1.1.1` 为新版本不存在；先打 tag 再 `gh release create`（0 资产源码 Release），避免已存在资产触发防覆盖拒绝。
- **文档泄漏/漂移**：所有 version 引用与迁移表、状态段、边界声明同步更新；`doc:check` 与 `checkRepoLayout` 兜底。
- **失败清理**：若 tag 已推但 Release 创建失败，不删除已公开 tag；重试 `gh release create` 补齐 notes 与回读。
- **不做**：不修改已发布 `v1.1.0` 及更早 tag/Release；不启用 `KITE_SIGNED_RELEASE`（无 Apple 公证凭据，保持纯源码 Release + 无证书 dry-run）。

## 发布结果补记（2026-12-25）

| 环节 | 状态与回读证据 |
| --- | --- |
| PR #20 与 PR CI | 分支 `chore/v1.1.1-release` 提交 `e5b359b1ba4bdd2c0e3cee240b4888ae38d0254d`（5 文件）；PR #20 CI run [`51746192000`](https://github.com/amuluze/kite/actions/runs/51746192000)：`docs` job `159968305744`（`pass` 39s）与 `go` job `159968306071`（`pass` 1m22s）双绿 |
| Squash 合并与 main CI | squash 合入 `main` 为 `36fdd2b4ed764124dd4d220c94c6fc2aec3af6cc`；合并提交 `main` CI run [`51747107481`](https://github.com/amuluze/kite/actions/runs/51747107481)：`docs` job `159971234008`（`pass` 46s）、`go` job `159971234301`（`pass` 1m39s）双绿后才打 tag；特性分支远端已删除 |
| Annotated tag `v1.1.1` | tag object `c2ebf3afed72b3c00632194edac859874eeec636`；GitHub ref API 回读 `object.type=tag`，tag object API 回读 peel 为 `36fdd2b4ed764124dd4d220c94c6fc2aec3af6cc`（合并提交） |
| 公开正式源码 Release | [Kite v1.1.1](https://github.com/amuluze/kite/releases/tag/v1.1.1)（REST ID `497061828`）：`publishedAt=2026-12-25T07:30:18Z`、`draft=false`、`prerelease=false`、`assets=0`（仅源码归档，`archive/refs/tags/v1.1.1.tar.gz` 实测 HTTP 200）；`/releases/latest` 回读指向 `v1.1.1`；Release Notes 写入变更概要、验证摘要并沿用 2026-12-24 签字豁免 |
| tag 触发 `release.yml` 实跑 | workflow run [`51747405802`](https://github.com/amuluze/kite/actions/runs/51747405802)（`event=push` tag `v1.1.1`）结论 `success`：`preflight` job `159972195055` `success`（6s），`dry-run` job `159972280828` `success`（1m33s，无证书 universal2 `kite build`+`kite dmg`+lipo/codesign/hdiutil 校验），`build-signed` job `159972987897` `skipped`（`KITE_SIGNED_RELEASE` 未启用；首次不再因旧 preflight 拒绝） |
| 发布后收尾记录 | 本补记、`stability.md` 与 `website/README.md` 验证记录更新后复跑 `cd website && npm run doc:check` 通过并在收尾 PR 合并（结果见最终记录） |
