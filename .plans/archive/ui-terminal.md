# Plan：ui/terminal 字符网格视图（ui-terminal）

> 状态: done
> 日期: 2027-01-01
> Task Spec: .specs/tasks/archive/ui-terminal.md
> 结果: 代码、测试、gallery 演示、文档站登记与全部门禁已完成；改动位于工作区，未提交（提交与推送待用户决定）。

## 实施顺序

1. Go 包 `ui/terminal`（`doc.go` / `cell.go` / `keys.go` / `palette.go` / `view.go`）与测试（`keys_test.go` / `palette_test.go` / `view_test.go`）。检查：`CGO_ENABLED=0 go test -race ./ui/terminal`、`go run ./cmd/kite vet ./ui/terminal`。
2. gallery 演示：`examples/gallery/terminal_demo.go` 静态 `Screen`，接入 `optional.go`。检查：`CGO_ENABLED=0 go test ./examples/gallery`、`CGO_ENABLED=0 go build ./...`。
3. 文档站：`scripts/optional-components.json` + 手写概览页 `components/terminal.md` → `generate-optional-component-pages.mjs` → `generate-api-reference.mjs` → `GO_PACKAGES` → 现行计数表述（`README.md` / `AGENTS.md` / `DOCUMENT.md` / `website/README.md` / `docs/stability.md` / `docs/architecture.md`）。检查：`cd website && node scripts/check-docs.mjs`。
4. 全量门禁：`CGO_ENABLED=0 go build/vet/test ./...`、`GOOS=linux` / `GOOS=windows` 交叉构建、`cd website && npm run doc:check`、`git diff --stat website/scripts/api-freeze.json` 为空。
5. 收口：Plan / Task Spec 改 `done` 并归档；稳定结论回写 README、AGENTS 与文档站。

## 证据映射

| 验收（Spec 范围） | 证据类型 | 命令 / 路径 | 通过判据 |
|---|---|---|---|
| 1 网格绘制 | unit | `go test ./ui/terminal -run Draw` | 合并 / 拆分 / 光标 / Hidden / Inverse / 下划线断言通过 |
| 2 输入路由 | unit | `go test ./ui/terminal -run 'Key|Paste|Bubble|Ended|Filter'` | 七条路径断言通过 |
| 3 IME | unit | `go test ./ui/terminal -run IME` | caret / 预编辑回报 / 提交断言通过 |
| 4 Resize | unit | `go test ./ui/terminal -run Resize` | 五段协议断言通过 |
| 5 门禁 | static | 实施顺序 3–4 命令 | 全部退出码 0；G8 基线零差异 |
| gallery 目视 | manual | `CGO_ENABLED=0 go run ./examples/gallery` | 四态记录；未执行写原因 |

## 风险与回滚 / 幂等

- 并发改动：Kite 工作区存在他人未提交的 `internal/macos/scene_span*` 改动；全量测试若仅该包失败，归因于该改动并如实记录，不修改其文件。
- G8 基线：任何漏标 `Experimental:` 的导出符号都会触发「新增公开符号未记录」；处理方式是补标记，不更新基线。
- 生成文件漂移：条目页、sidebar、`components.mdx`、`api.mdx` 只经生成器改写；重跑生成器幂等。
- 回滚：删除 `ui/terminal/` 与 gallery 演示、恢复清单登记并重跑生成器；核心 `ui` 零改动。

## 实施中的偏差

- 首版把 `Experimental:` 放在 GoDoc 末段，apidump 只认首行前缀，32 个符号全部被当作非实验导出；改为首行 `Experimental:` 后 `nonExp` 为空。
- 首版 AX 值用 `func() string`，gallery 诊断为「零响应式依赖的静态 Effect」；改为 `SetScreen` 时写入 `*ui.Signal[string]`，构造期用初值而非 `Set`（视图构建期 `Set` 亦被诊断）。
- 首版 resize 为电平触发，驱动不理睬时每次重绘重复请求；改为在途合并 + 内容框或屏幕尺寸变化才重发，并用五段用例钉住。
- `generate-api-reference.mjs` 对全实验包原本会输出空的 `### 包` 标题；补一行指向实验区的说明（生成器小改，`doc:check` 自测 32/32 通过）。
- 现行「`main` API 面」原记 7 个 `Experimental:`，实测主干在 `v1.5.3` 后已有 10 个 `ui` 实验符号；按 apidump 实测刷新为 1851 导出 / 42 实验（10 + 32）/ 基线 1769。

## 验证记录

环境：2027-01-01，macOS arm64，Go 1.26.0，Node 22.22.2。

| 命令 | 工作目录 | 结果 | 摘要 |
|---|---|---|---|
| `gofmt -l ui/terminal examples/gallery` | `.` | 通过 | 输出为空 |
| `CGO_ENABLED=0 go vet ./ui/terminal ./examples/gallery` | `.` | 通过 | 退出码 0 |
| `CGO_ENABLED=0 go test -race -count=1 ./ui/terminal` | `.` | 通过 | `ok` 1.4s；键路由七条路径、粘贴读引擎剪贴板、`KeyFilter` 覆写、`Ended`、IME 预编辑 / 提交 / caret、resize 五段协议、`Metrics` 变化、绘制合并 / 宽窄拆分 / Hidden / Inverse / 真彩背景 / 下划线 / 字重、条形与下划线光标、块光标不遮字、AX 可见文本、键名映射表、调色板与 256 色公式、度量缺省 |
| 破坏性检查：把 `lastWide = wide` 改为恒 `false` | `.` | 通过（测试如预期失败） | `TestViewDrawMergesRunsSplitsWideAndPaintsCursor` 报 `["abc" "中x" …]`；恢复后全绿 |
| `go run ./cmd/kite vet ./ui/terminal ./examples/gallery` | `.` | 通过 | `kite vet: ok` |
| `CGO_ENABLED=0 go test -race -count=1 ./ui/...` | `.` | 通过 | 全部 `ok` |
| `CGO_ENABLED=0 go build ./...`、`go vet ./...` | `.` | 通过 | 退出码 0 |
| `GOOS=linux` / `GOOS=windows` `GOARCH=amd64 CGO_ENABLED=0 go build ./...` | `.` | 通过 | 退出码 0 |
| `CGO_ENABLED=0 go test -count=1 ./...` | `.` | 通过 | 全部包 `ok`（57s）；`examples/gallery` Tester 诊断用例确认 optional 页无静态 Effect / 构建期写入诊断 |
| `node --test scripts/*.test.mjs` | `website/` | 通过 | 32 pass / 0 fail（子代理执行） |
| `node scripts/check-docs.mjs` | `website/` | 通过 | 159 内容页、141 组件页、13 指南；1342 签名 / 222 struct；反向覆盖 1851（缺失 0）；基线 1769 |
| `node scripts/check-code-blocks.mjs` | `website/` | 通过 | 235 段，编译 234，no-compile 1（子代理执行） |
| `npm run doc:check` | `website/` | 通过 | astro check 0 errors；160 页构建；32926 链接 0 缺失；sitemap / robots 通过（子代理执行） |
| `git diff --stat -- website/scripts/api-freeze.json` | `.` | 通过 | 为空（G8 基线零差异） |
| `CGO_ENABLED=0 go run ./examples/gallery` 真机目视 optional 页 | `.` | 未执行 | 本会话无窗口截图工具；Tester 场景已断言文本 Op 与光标矩形，像素对齐、真彩与预编辑浮层外观待人工目视 |

gax 接入证据见 gax 仓库 `.docs/batches.md` §3.3.3（2027-01-01 行）。
