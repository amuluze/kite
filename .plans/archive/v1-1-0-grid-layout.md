# v1.1.0 — Grid 等宽网格与 1.0 后纯增量 API 治理首例

> 状态: done（2026-12-25 完成 `ui.Grid` 等宽网格布局、行为测试、组件页/布局指南/生成 API 参考与 G8 冻结基线有意增量更新；用户授权发布 `v1.1.0` 正式版，PR #13 → squash 合并 `42904279` → `main` CI 双绿 → annotated tag `v1.1.0` 与公开源码正式 Release 已完成并回读核验，发布结果见文末补记）
> task-id: v1-1-0-grid-layout
> 基线: `main` `75641c37b6489205d2e9d1cac541c215129b59c7` + 本地 post-1.0 生产硬化工作树（G8 API 冻结基线 808 个非 Experimental 符号已就绪）
> 来源: 实现进度深入分析结论「按真实应用需求扩展能力」与路线图 §3.1 将 Grid 留待需求证明后单独立项的裁决；规范 `DOCUMENT.md`/`TEST.md`/`AGENTS.md`。

## 目标、范围与非目标

**目标**：在 `v1.0.0` API 正式冻结后，以纯增量 minor API 补齐最常用的二维布局缺口：固定列数、等宽列、隐式自动行的 `Grid` 容器；让 G8 冻结基线实际承担一次有意增量更新的治理流程（先变更、再显式更新基线、文档/示例/反向覆盖全同步）。

范围：

1. **WP1 `ui.Grid(columns int)` 布局实现**：`Grid` 构造器（`columns < 1` 构造期 panic）、`Node.gridCols`、`measureContainer`/`placeChildren` 的 Grid 分支；受限宽度按内容区宽等分列（默认铺满可用宽度），无界主轴按最宽子项自然外宽定列宽；行优先填格、行高取该行最高子项外框高度（含 Margin）；`Gap` 同时用于列与行；`Align`/`AlignSelf` 水平对齐（`AlignStretch` 拉伸 Auto 宽子项，显式 `Width`/`Percent`/`FillWidth` 优先）；`Height` 的 `Fill`/`Percent` 相对行内可用高度解析；`Justify*` 在网格额外高度时分配行间距；`Show`/`Each` 布局透明片段参与占格；复用 measure 缓存与脏路径，无新堆分配/定时器。
2. **WP2 行为测试**：新增 `ui/grid_test.go` 覆盖 2×多行/末尾不完整行、等宽与 Gap、`AlignEnd`/`AlignStretch`/`AlignSelf`、`Percent` 宽度与高度、`FillHeight`、`JustifyCenter`/`JustifySpaceBetween`、`Show` 动态重排、纵向 Scroll 内容宽填充、横向 Scroll 无界列宽、`Padding`/单元格 `Margin`、`columns <= 0` panic。
3. **WP3 文档与 API 治理**：新增组件页 `components/grid.md`（frontmatter、源码链接、可编译示例、布局规则、`## API`、相关组件），更新 `layout.md`「Grid 等宽网格」、`astro.config.mjs` sidebar、`components.mdx` 卡片、`README.md` 控件/布局摘要；重新运行 `generate-api-reference.mjs` 更新 `api.mdx` 完整参考（988 条签名、812 导出符号反向覆盖）；以 G8 基线显式记录新增符号（808 → 809 非 Experimental 符号）。
4. **WP4 验证与记录**：Go 全量 `ui` 测试/Grid race/gofmt/build/vet、`website` 完整 `doc:check`；把结果写入本 Plan 与 `website/README.md`。

非目标：跨列/跨行单元格、按列单独设宽、自动 `auto-fit`/响应式列数、Grid 虚拟化（后续需求证明后另立专项）；修改既有 Column/Row/Flow/Stack 默认行为；修改任何已有导出签名（仅追加 `Grid` 一个新函数，`Node.gridCols` 为未导出字段）；伪造任意外部/公证证据；未经授权提交/PR/推送/打 tag/发布 `v1.1.0`。

## 实施摘要

- `ui/element.go`：`Node` 新增未导出 `gridCols int`（普通节点保持 0，零行为变化）。
- `ui/widgets.go`：新增 `func Grid(columns int) *Node`；`columns < 1` panic `ui: Grid columns must be >= 1`；返回 `kindBox`、`dir=Vertical`、`gridCols=columns`。
- `ui/layout.go`：新增 `gridColumnWidth`、`gridRowHeight`、`measureGrid`、`placeGridChildren`；在 `measureContainer`（flowWrap 之前、scroll 之后）与 `placeChildren`（flowWrap 之前）接入 Grid 分支；使用 `min`/整数 `range` 等现代 Go 写法。
- `ui/grid_test.go`：7 个行为测试全部通过。
- 文档：新增 `website/src/content/docs/components/grid.md`；更新 `website/src/content/docs/docs/layout.md`、`website/astro.config.mjs`、`website/src/content/docs/components.mdx`、`README.md`；重新生成 `website/src/content/docs/api.mdx` 完整参考区与实验区；`website/scripts/api-freeze.json` 经 `--update-api-freeze` 从 808 更新为 809 个符号（仅新增 `github.com/amuluze/kite/ui|func|Grid`，无删除/签名变更）。

## API 语义（冻结前需评审要点）

- `Grid(columns)` 默认铺满父内容区可用宽度（受限宽度按 `(availW - Gap×(columns-1))/columns` 等分列）；在无界主轴（横向 `Scroll`）列宽取最宽子项自然外宽。若父容器 Auto 宽度下希望固定网格宽，使用 `Width`/`MinWidth`/`MaxWidth`。
- 行高自动（该行最高子项外框 + 上下 Margin）；`Height.Fill`/`Percent` 相对行内可用高度（rowH - 上下 Margin）解析；`Align`/`AlignSelf` 只影响单元格内水平对齐，`Justify*` 只用于网格内容高小于给定高度时的行分布（与 Column 语义一致）。
- 不支持跨列/跨行（无 span API），Grid 不虚拟化；后续 v1.1 内如确需列模板/响应式列数，需在 `Experimental:` 或后续 minor 走同样 G8 基线显式更新流程。

## 验证证据与四态（2026-12-25，macOS 27.2.1 arm64 M1 Pro / Go 1.25.12 / Node 22.22.2）

| 验收项 | 四态 | 实际命令与结果证据 |
| --- | --- | --- |
| Grid 行为测试 | `通过` | `CGO_ENABLED=0 go test ./ui -run '^TestGrid' -count=1 -v`：7 个测试 PASS（列/行/部分行、对齐/拉伸/百分比、行分布/FillHeight/Percent 高度、Show 动态重排、Scroll 宽度、无界 Scroll + Padding/Margin、非正列数 panic） |
| 全量 `ui` 回归 | `通过` | `CGO_ENABLED=0 go test ./ui -run '^TestGrid' -count=1 -v`：`ok 0.582s`（7 个测试全 PASS）；`CGO_ENABLED=0 go test ./ui -count=1 -timeout 120s`：`ok github.com/amuluze/kite/ui 0.819s`；`CGO_ENABLED=0 go test -race ./ui -run '^TestGrid' -count=1`：`ok 1.426s` |
| 静态/构建 | `通过` | `gofmt -l ui/element.go ui/widgets.go ui/layout.go ui/grid_test.go` 无输出；`CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go vet ./ui` 退出 0 |
| API 参考与冻结基线治理 | `通过` | `node scripts/generate-api-reference.mjs` 生成 `api.mdx`（含 `Grid` 签名的完整参考区）；`node scripts/check-docs.mjs --update-api-freeze`：808 → **809** 个非 Experimental 符号；`node scripts/check-docs.mjs`：43 内容页、42 侧边栏、27 组件页、11 指南，988 函数签名、79 结构体、30 CLI 参数，反向覆盖 **812 导出符号（缺失 0、豁免 0）**、冻结基线 809、36 GitHub 链接、178 本地链接 |
| 完整文档门禁（最后编辑后） | `通过` | `cd website && npm run doc:check` 退出 0：门禁自测 19 pass / 0 fail；代码块 97 段 96 编译 + 1 `no-compile`；`astro check` 0 errors；构建 **44 页**（新增 Grid 组件页）；站内链接 3805 个 `href`/`src` 0 缺失；`sitemap.xml` 43 绝对 URL、`robots.txt` 通过 |
| 版本发布/提交 | `未执行`（待授权） | 本轮未改 README/AGENTS 的当前发布版本（仍 `v1.0.0`）与 `stability.md` 迁移表；待用户确认 v1.1.0 发布时再收口版本号、Release Notes、PR/CI/tag/Release |

## 风险与回滚 / 幂等语义

- **Grid 语义选择**：默认铺满可用宽度符合块级网格直觉，但在横向 Flex/无界轴会按自然/可用宽度参与 shrink；测试锁定受限与无界路径。若需 CSS 级列模板/span/auto-fit，后续独立设计不夹带隐藏规则。
- **对现有布局零影响**：`gridCols` 默认 0，所有新分支仅在 `>0` 时进入；全量 `ui` 测试回归通过。
- **子进程/无头验证**：Grid 属纯 `ui` 平台无关布局，无原生/窗口依赖；无需附加实机证据。
- **API 冻结治理**：G8 基线有意新增 1 个 `ui.Grid` 符号，`api.mdx` 与组件页同步覆盖；任何后续 API 增删改仍需显式更新基线与文档，无静默漂移。
- **回滚**：纯新增布局路径，可 revert 相关文档/门禁提交回到 v1.0.0 基线（已发布 `v1.1.0` tag/Release 不删除重写）；`api-freeze.json` 可由 `--update-api-freeze` 幂等重建。

## 发布结果补记（2026-12-25）

| 环节 | 状态与回读证据 |
| --- | --- |
| PR #13 与 PR CI | 分支 `feat/v1.1.0-grid-release` 提交 `6e874b00f7e7c81a075cb4925e2b324407adb5e5`（23 文件）；PR #13 CI run [`51622020764`](https://github.com/amuluze/kite/actions/runs/51622020764)：`docs` job `159559957628`（`pass` 52s）与 `go` job `159559957130`（`macos-15-intel`，`pass` 3m9s）双绿 |
| Squash 合并与 main CI | squash 合入 `main` 为 `42904279acc57eecbcf13c8c419787defd4828d9`；合并提交 `main` CI run [`51624374762`](https://github.com/amuluze/kite/actions/runs/51624374762)：`docs` job `159567863555`（`pass` 44s）、`go` job `159567864040`（`pass` 3m10s）双绿后才打 tag；特性分支远端已删除 |
| Annotated tag `v1.1.0` | tag object `9732eadefdd8c07849725cc9616e600cae3fba0b`；GitHub ref API 回读 `object.type=tag`，tag object API 回读 `object.type=commit` 且 peel 为 `42904279acc57eecbcf13c8c419787defd4829`（合并提交） |
| 公开正式源码 Release | [Kite v1.1.0](https://github.com/amuluze/kite/releases/tag/v1.1.0)（REST ID `496359347`）：`publishedAt=2026-12-24T16:33:52Z`、`prerelease=false`、`draft=false`、`assets=0`（仅源码归档；`archive/refs/tags/v1.1.0.tar.gz` 实测 HTTP 200）；`/releases/latest` 回读已从 `v1.0.0` 切换到 `v1.1.0`；Release Notes 写入 Grid/G8/硬化摘要并沿用 2026-12-24 签字豁免 |
| 保留触发的 `release.yml` 实跑结果 | workflow run [`51625790988`](https://github.com/amuluze/kite/actions/runs/51625790988)（`event=push` tag `v1.1.0`）结论 `failure`：`preflight` job `159572589108` 在「Verify tag ancestry CI and non-overwrite」以 `##[error]Release v1.1.0 already exists; refusing to overwrite published release assets` 退出（前序 semver/ancestry/README 当前版本/CI 检查通过）；`dry-run` job `159572690406` 与 `build-signed` job `159572691011` 均 `skipped`，未触碰 secrets、未上传资产、未改动 tag 与 Release |
| 收尾提交与收尾 CI | 本补记与 `website/README.md` 快照更新后复跑 `cd website && npm run doc:check`（退出 0）并在 `main` 提交收尾文档、推送；收尾提交哈希与 `main` 收尾 CI 结果记录于最终回复与 GitHub Actions 回读 |
