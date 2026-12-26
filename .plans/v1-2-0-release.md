# v1.2.0 发布（minor：8 个组件转正、第二梯队 Experimental 原语）

> 状态: in_progress（版本与文档收口；待 PR/CI → squash 合并 → main CI 双绿 → tag → Release）
> task-id: v1-2-0-release
> 基线: `main` `665eed6`（PR #22 squash 合并；合并提交 `main` CI run `51885477826` 已 success；工作树干净）
> 授权: 用户指令「继续推进 v1.2.0 发布」。

## 版本定位与范围

- **SemVer**：minor 版本 `v1.2.0`（介于 `v1.1.1` patch 与下一版本之间；首个 minor 为 `v1.1.0`）。既有非 `Experimental:` 导出签名零删除、零修改；8 个原 `Experimental:` 符号转正使其进入 G8 基线（**809 → 817** 仅纯新增）；`OpKind` 尾部追加 `OpTextMono=14`、`ThemeColor` 尾部追加 `ThemeSuccess`/`ThemeWarning`（既有常量值不变）。
- **主要内容**：
  - 转正：`Splitter`/`MinPane`、`RadioGroup`/`RadioDirection`、`FormField`/`FieldHelp`/`FieldError`、`Title`。
  - 新增 `Experimental:` 原语：`.Monospace()`/`MonospaceMeasurer`/`OpTextMono`（含 CoreText 等宽字体）、`ThemeSuccess`/`ThemeWarning`、`DateInput`、`TableColumn.Resizable`/`MinWidth`、`TreeMulti`、`update.UpdatePromptView`/`UpdatePrompt`（含 `Labels`/`StatusText`/`VersionText` 等选项）。
  - RepoLens 真实集成：Diff 等宽+`ThemeSuccess`、设置 `RadioGroup`、日期过滤、可调列宽、`TreeMulti` 批量清理分支、更新弹窗组件。
  - 证据矩阵中的 809 → 817 基线说明随 `v1.2.0` 成为已发布版本事实。
- **沿用豁免**：项目负责人 2026-12-24 签字豁免的 `不可验证`/`未执行` 非关键边界继续适用于 `v1.2.0`，写入 Release Notes；正式分发为源码与 Go module（GitHub Release 无二进制资产）。

## 实施步骤

1. **版本与文档收口（分支 `chore/v1.2.0-release`）**：`README.md`（当前版本/已发布正式版/go get/边界声明与豁免文本改为 `v1.2.0`，保留 preflight 必需的 ``当前版本：`v1.2.0` `` 与 G8 817 说明）；`AGENTS.md` 发布版本段；`getting-started.md`；`stability.md`（description、intro、迁移标题与 `v1.2.0` 行、把「`v1.2.0` 未发布增量」改为「`v1.2.0` 版本内容（2026-12-26 发布）」、新增 `v1.2.0 发布状态与豁免`、豁免范围说明）；`architecture.md` 未发布措辞改已发布；新增活动 Plan。本机 `npm run doc:check`。
2. **PR 与 CI**：推送、开 PR，等 `go` 与 `docs` 双绿。
3. **合并与 main CI**：squash 合并、删除远端/本地分支，等合并提交 `main` CI 双绿（preflight 读取该提交 `check-runs`）。
4. **Tag 与 Release workflow**：在合并提交打 annotated tag `v1.2.0` 推送 `origin`；观察 `release.yml`（`event=push` tag）：`preflight`、`dry-run` 应 `success`，`build-signed` 应 `skipped`（`KITE_SIGNED_RELEASE` 未启用）。
5. **公开源码 Release**：`gh release create v1.2.0 --title "Kite v1.2.0" --notes-file ...`（0 资产、`prerelease=false`、notes 沿用豁免）；回读 release/latest/源码归档 HTTP 200 与 tag peel。
6. **发布后收尾 PR**：把实际 PR/CI/tag/Release/`release.yml` run 事实写入 `.plans/archive/v1-2-0-release.md`（`done`）、`stability.md` 发布状态段与证据矩阵、`website/README.md` 验证记录；`doc:check` 通过，PR CI 双绿后合并并记录收尾 CI。

## 证据映射

| 验收项 | 四态目标 | 证据 / 判据 |
| --- | --- | --- |
| 版本号与 preflight 对账 | 待执行 | `README.md` 含 ``当前版本：`v1.2.0` ``；G8 基线 817；无残留“`v1.2.0` 未发布”字样 |
| 文档门禁 | 待执行 | `cd website && npm run doc:check` 退出 0（门禁自测、G5/G8 817、代码块实编译、链接/sitemap） |
| PR 与 main CI | 待执行 | PR CI `go`+`docs` 双绿 → squash 合并 → 合并提交 `main` CI `go`+`docs` 双绿 |
| Tag 与 `release.yml` | 待执行 | annotated tag `v1.2.0`（peel 至合并提交）；tag run：`preflight`、`dry-run` 成功，`build-signed` skipped |
| 公开源码 Release | 待执行 | `draft=false`、`prerelease=false`、`assets=0`、notes 完整；`/releases/latest` 指向 `v1.2.0`；源码归档 HTTP 200 |
| 发布后收尾记录 | 待执行 | 结果写入 `stability.md`/`website/README.md`/归档 Plan；收尾 PR 双绿合并 |

## 风险与回滚

- **preflight 拒绝**：`README.md` 版本字符串不匹配或 main CI 未完成会拒绝 tag；本 Plan 先确认 `main` CI 双绿再打 tag。若拒绝，修正后重推 tag 直到 workflow 通过（`v1.2.0` 尚未创建任何资产）。
- **重复 tag/Release**：`v1.2.0` 为新版本；先打 tag 观察 dry-run，再 `gh release create`（0 资产源码 Release），避免已存在资产触发防覆盖拒绝。
- **迁移文档准确性**：转正符号签名本身未变（仅去除 `Experimental:` 承诺标记），调用方代码无需改；自定义 `OpKind` switch 需知悉 `OpTextMono=14` 尾部追加；已在迁移表中写明。
- **不做**：不删除/改写 `v1.1.1` 及更早 tag/Release；不开启 `KITE_SIGNED_RELEASE`（缺 Apple 公证凭据，保持纯源码 Release + 无证书 dry-run）。
