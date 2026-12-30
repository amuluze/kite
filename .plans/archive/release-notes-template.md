# 发布说明统一模板固化 Plan

> task-id: release-notes-template
> 状态: done

## 状态

done（2026-12-30 完成：TDD RED/GREEN、2 处破坏性变异捕获、线上 16 版正文兼容 16/16 通过、全量 Go/-race/交叉构建与完整 doc:check 门禁通过）

## 目标

提供单一来源的 Release Notes 模板生成器与发布前校验器 `internal/tools/releasenotes`，同时让 `release.yml` 自动生成的签名发行正文与 Kite 手工源码 Release 共用同一四段格式。

## 统一模板契约

- 顶部：一句话定位段落 + 一行元信息（正式版或预发布候选 · 分发形态 · macOS/Go 要求 · 文档/稳定性链接）。
- 固定 4 个 H2 且严格按序：`## 安装与升级`、`## 主要变化`、`## API 与兼容性`、`## 边界与验证`。
- `安装与升级`：`go get <pkg>@<tag>` 代码块 + 2–3 条升级/迁移要点（大迁移表收在紧随其后的 `<details>`）。
- `主要变化`：1–8 条精炼顶层 bullet（可选 `<details>` 放完整功能明细）。
- `API 与兼容性`：G8/Experimental/签名兼容要点（可选 `<details>` 放完整清单）。
- `边界与验证`：四态 `未执行`/`不可验证` 与沿用豁免摘要（可选 `<details>` 放逐字保留的豁免原文与 CI/基准证据）。
- 页脚：分隔线 + compare/版本树链接 + Assets 说明 + LICENSE 链接。
- 红线：正文无 `# ` H1；可见区不写 `` `/releases/latest` 指向某版本 ``；正文不含 `待填写`/`TODO` 占位；签署豁免与历史四态快照只折入 `<details>` 或加注后续补测结论，绝不删改篡改。

## 实施顺序

1. **RED 测试先行**
   - 新建 `internal/tools/releasenotes/main_test.go`：`run` 参数错误返回码 2、`render` 输出含四个 H2/预填 go get/details/footer；草稿原样 `check` 失败；填实占位后 `check` 退出 0。
   - 负例表驱动覆盖：H1、缺/多/换序 H2、空可见小节、`主要变化` 0 或 9 条 bullet、缺精确 `go get pkg@tag`、`<details>` 不配对或 summary 后无空行、代码围栏奇数、`待填写`/`TODO` 残留、可见区 `` `/releases/latest` 指向 ``、边界区无四态词。
   - 二进制模式样例与 `release.yml` 内嵌 `NOTES` heredoc 渲染样例通过 `check`（binary 模式允许无 `go get` 但要求安装说明非空）。
2. **GREEN 最小实现**
   - 新建 `internal/tools/releasenotes/main.go`（`package main`，仅标准库，`run(args, stdout, stderr) int` 风格与 `updatetool` 一致）。
   - `render` flags：`-tag`（必填）、`-prev`（可选对比基线）、`-pkg`（默认 `github.com/amuluze/kite/app`）、`-repo`（默认 `amuluze/kite`）、`-app`（默认 `Kite`，仅用于 tagline 默认文案）、`-prerelease`（可选，tag 含 `-` 自动识别）、`-binary`（签名二进制模式模板）、`-out`（省略写 stdout，指定写文件且拒绝覆盖非空文件除非 `-force`）。
   - `check` flags：`-tag`（源码模式必填且须严格 `vX.Y.Z` 前缀允许 `-rc` 等后缀）、`-pkg`（默认同 render）、`-binary`（可选）、位置参数 `<notes.md>`（或 `-file`）；错误一次性列出全部问题方便一次改完，返回码 1。
   - 跑 `go test ./internal/tools/releasenotes -count=1` 确认 GREEN。
3. **工作流与契约测试接入**
   - 修改 `.github/workflows/release.yml` `Publish GitHub Release from verified artifacts` 中 `NOTES` heredoc：纯 bash 变量（不在 heredoc 内用反引号或 `$()`），`KIND_LABEL` 在 heredoc 外按 `*-*)` 算出，正文为统一四段与 `<details>` 产物明细。
   - 在 `internal/bundle/release_workflow_test.go` 的 `absent` 分支补断言：生成的 `$NOTES` 文件存在且含四个固定 H2、不含 `--clobber` 等原有检查全部保持。
   - 破坏性变异检查：临时把 validator 的 H2 顺序检查反转或删掉占位检查，确认对应测试失败，再恢复源码复测通过。
4. **文档流程固化**
   - `TEST.md` §2.2：把「GitHub Release 需另行以 gh release create 创建」扩写为 `render` → 填实四段 → `check` 退出 0 → `gh release create --title "Kite <tag>" --notes-file ...`（RC 加 `--prerelease`）→ API 复核的固定步骤；写入豁免/历史快照保留和避免易过期 latest 字样规则。
   - `website/src/content/docs/docs/packaging.md`：说明签名 `release.yml` 自动生成正文与源码 Release 工具共用同一四段模板及 `releasenotes` 用法。
   - `AGENTS.md` 关键目录 `internal/tools/` 与「发布与版本」小节、`README.md` 目录树注释同步 `releasenotes`。
5. **全量验证与归档**
   - 用本地 16 个线上新正文文件对编译出的 `releasenotes check` 实跑 16/16 退出码 0（作为兼容实测记录，不入库临时文件）。
   - 跑 gofmt、`CGO_ENABLED=0` build/vet/test、相关 `-race`、linux/windows 交叉构建；Task Spec 与 Plan 改 `done` 后 `mv` 入各自 `archive/`。
   - 最后一次编辑后跑完整 `cd website && npm run doc:check` 确认退出码 0。

## 固化后的日常发布操作手册

### A. 框架纯源码正式版（当前默认路径，`KITE_SIGNED_RELEASE` 未设置）

1. 按仓库发布准备流程更新 `README.md`（含 ``当前版本：`vX.Y.Z` ``）、`getting-started.md`、`AGENTS.md` 与 `stability.md` 版本引用，跑本地全量 Go 门禁与 `npm run doc:check`。
2. 提交推送 `main`，实时等待该提交 SHA 上必需 `go`/`docs` 最新 check-runs 均 `completed/success`。
3. 创建 annotated tag 并推送：`git tag -a <tag> -m "Kite <tag>" && git push origin <tag>`。
4. 实时等待该 tag 的 `release.yml` run：`preflight` 与无证书 universal2 `dry-run` 均 `success`（`build-signed` 按设计 `skipped`）。
5. 用本工具生成四段模板草稿：
   - `CGO_ENABLED=0 go run ./internal/tools/releasenotes render -tag <tag> -prev <上一正式tag> -out /tmp/<tag>-notes.md`
   - 若 `render` 返回码 2：检查 `-tag` 是否为严格 SemVer（形如 `v1.5.3` 或 `v1.6.0-rc.1`）。
6. 编辑草稿文件填实全部 `待填写` 行：
   - `安装与升级`：核对 `go get github.com/amuluze/kite/app@<tag>` 代码块已预填，补 2–3 条升级要点（大迁移表可放入紧随的 `<details>`，无迁移表则删掉该空 `<details>`）。
   - `主要变化`：保留 3–5 条最有价值的要点（允许 1–8 条），详细子项与基准表放进下方 `<details>`。
   - `API 与兼容性`：写明 G8 基线（当前 **1769**）与相对上一版的增删/签名变更、`Experimental:` 数量。
   - `边界与验证`：写清四态 `未执行`/`不可验证` 项与当前 `通过` 项；CI run/job 链接、soak 数据与历史豁免原文放进 `<details>`。
7. 执行发布前硬门禁：
   - `CGO_ENABLED=0 go run ./internal/tools/releasenotes check -tag <tag> -file /tmp/<tag>-notes.md`
   - 退出码非 0 时按 stderr 列出的全部问题一次性修正后重跑，禁止跳过校验直接创建 Release。
8. 创建公开正式 Release 并核验终态：
   - `gh release create <tag> --title "Kite <tag>" --notes-file /tmp/<tag>-notes.md`
   - API 复核 `draft=false`、`prerelease=false`、无二进制上传资产，且 `/releases/latest` 已指向 `<tag>`。
9. 下游全新临时 module 做真实 `go get github.com/amuluze/kite/app@<tag>` E2E 验证，最后回填 `AGENTS.md`/`stability.md`/`website/README.md` 的精确 run/job/Release ID 并跑完整 `doc:check`。

### B. 预发布候选（RC）

- `render -tag v1.6.0-rc.1` 会自动在模板中写入「预发布候选」标签；创建命令必须额外加 `--prerelease`。
- 绝不给 RC 传 `--latest`，绝不让 RC 改变 `/releases/latest` 指向的正式版。

### C. 下游签名二进制应用（复用 `release.yml` 的 `build-signed`）

- `release.yml` 自动创建 Release 时内嵌 `NOTES` 已输出同一四段结构，并自动写入 DMG/ZIP/SHA256SUMS/appcast.json 资产明细与预发布标签。
- 若维护者事先创建了 0 资产的源码 Release，`release.yml` 仍只上传首次验证过的产物、不覆盖维护者已写好并通过 `check` 的正文。

## 证据映射表

| 验收点 | 验证方式 |
| --- | --- |
| 草稿占位被拒绝、填写后通过 | `TestRunRenderAndCheckLifecycle` |
| 所有结构/占位/latest 红线 | `TestCheckRejectsInvalidNotes` 表驱动 |
| `release.yml` 内嵌模板与发布脚本 | `TestWorkflowNotesTemplatePassesCheck` + `internal/bundle` 伪工具实跑 |
| 既有线上 16 版格式兼容 | 编译产物对 16 份线上正文批量 `check` 退出码 0 |
| 文档与目录门禁 | 完整 `npm run doc:check` 退出码 0 |

## 风险与回滚

- **工作流伪测试依赖旧 heredoc 文本**：保留原 `gh release create` 全部参数、`exit 0` 分支与变量名，仅改 `NOTES` 内容，并用既有测试先验证不改调用契约。
- **校验过严误伤合理正文**：规则已先用线上 16 份正文离线跑过 16/16 通过；二值模式对安装方式做适度放宽。
- **heredoc 内 shell 展开副作用**：模板中禁止反引号与 `$(...)`，只引用已定义 `${TAG}`/`${VERSION}`/`${APP_SLUG}`/`${APP_NAME}`/`${REPO}`/`${KIND_LABEL}`。
- **回滚**：新增目录独立，若需撤销仅回退新增工具目录、文档段落与 heredoc 文本，不影响任何已发布 Release。
