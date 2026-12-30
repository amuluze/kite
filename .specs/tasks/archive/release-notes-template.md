# 发布说明统一模板固化到发布流程

> task-id: release-notes-template
> 状态: done

## 目标

把已在线上 16 个 GitHub Release 落地的「四段式精简摘要 + `<details>` 完整明细」发布说明结构固化为仓库内可执行、可测试、发布前可门禁的单一来源流程，防止未来正式版/RC 回到长篇平铺或格式漂移。

## 范围

1. 新增内部纯 Go CLI `internal/tools/releasenotes`（仅标准库，`render` 生成模板草稿，`check` 校验最终正文），公开 API/G8 保持 **1769** 不变。
2. `check` 强制统一结构契约：正文无 H1、H2 严格按 `安装与升级`/`主要变化`/`API 与兼容性`/`边界与验证` 顺序且仅这 4 个；各节在 `<details>` 外有可见内容；`安装与升级` 源码模式含精确 `go get <pkg>@<tag>`；`主要变化` 可见顶层 bullet 1–8 条；无 `待填写`/`TODO` 占位；`<details>`/`<summary>`/代码围栏配对且含空行；可见区不写死 `` `/releases/latest` 指向 `` 字样；`边界与验证` 含四态词汇。
3. 更新 `.github/workflows/release.yml` 签名发布步骤的 `NOTES` heredoc 为同一四段格式（纯 bash、不在 heredoc 内使用反引号），`gh release create` 参数、资产与防覆盖逻辑不变。
4. 同步 `TEST.md`、`packaging.md`、`AGENTS.md`、`README.md` 中的发布流程与目录说明，归档 Task Spec 与 Plan。

## 非目标

- 不改任何公开 API、G8 基线、组件行为、git tag 或 GitHub Release 资产。
- 不在 CI 新增必需 job、不改分支保护配置；不自动重写已发布 Release（既有线上整理已完成）。
- 不强制要求正文必须有 `<details>`（允许简洁无折叠正文，但存在时必须配对规范）。

## 验收判据

- `internal/tools/releasenotes` 单测覆盖 `render` 草稿未经填写时 `check` 失败、填写后通过，以及全部拒绝分支（H1、H2 增删换序、占位残留、缺 `go get` tag、`<details>` 无空行/不配对、代码围栏奇数、可见区写死 latest 指向、缺四态词）。
- `release.yml` 内嵌 `NOTES` heredoc 渲染样例经 `check -binary` 通过；既有 `internal/bundle` 工作流伪工具契约测试全绿。
- 规则对当前线上 16 个 Release 正文形态 100% 兼容（抽样在测试中固化验证）。
- `CGO_ENABLED=0 go build/vet/test` 相关包与全量通过、跨平台 `go build ./...` 通过、`website` 完整 `npm run doc:check` 退出码 0。

## Domain Spec 同步说明

- 不触碰 `.specs/domain/component-extension.md`：本任务仅涉及 `internal/tools` 内部发布辅助工具与发布流程文档，无公开包分层、扩展契约或 G8 变化。

## 验证命令

- `CGO_ENABLED=0 go test ./internal/tools/releasenotes ./internal/bundle -count=1`
- `CGO_ENABLED=0 go build ./... && CGO_ENABLED=0 go vet ./...`
- `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...`
- `cd website && npm run doc:check`

## 完成记录（2026-12-30）

- 新增 `internal/tools/releasenotes/main.go`（`render`/`check` 子命令，纯标准库）与 `main_test.go`（5 个测试函数，14 个表驱动拒绝子用例）；`release.yml` 签名发布 `NOTES` heredoc 改为统一四段模板（无反引号与 `$()`），`internal/bundle/release_workflow_test.go` 补生成 NOTES 文件四段断言。
- TDD 证据：先跑出 `undefined: run/checkNotes` RED 编译失败，实现后 GREEN；2 处破坏性变异（绕过 `待填写` 检查、反转 H2 名称顺序比对）均被对应测试如期捕获失败后恢复。
- 兼容实测：编译出的 `releasenotes check` 对当前线上 16 个 Release 的整理版正文实跑 `ok=16 fail=0`。
- 全量门禁：gofmt 干净、`CGO_ENABLED=0 go build/vet ./...` 通过、全量 `go test ./... -count=1` 退出码 0、`-race ./internal/tools/releasenotes ./internal/bundle` 退出码 0、linux/windows 交叉构建与 `go vet ./app` 通过。公开 API/G8 保持 **1769** 零变更。
