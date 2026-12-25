# lineCache LRU 修复、容器复验与 CI Go 补丁版本对齐 Plan

> 状态: done（2026-12-25 完成 LRU 修复与基准对比、CI Go 补丁对齐与容器验证；按用户本轮指令未提交未推送）
> task-id: linecache-lru-ci-container
> 最后更新: 2026-12-25
> 来源: 用户指令「先按建议起点推进：修 lineCache 抖动、容器复验和 CI 补丁版本对齐」。
> 分支: `perf/linecache-ci-container-hygiene`（基线 `main` `be9bb0f`）；未获提交/推送授权前保持本地未提交。

## 目标与范围

1. **修复 CoreText `lineCache` 抖动**：现状 `internal/macos/text.go` 的 `maxLineCache = 256` 且满时 `clear(lineCache)` 整表清空；超过 256 个不同文本（如 500 行 Diff、大表格）每帧反复淘汰自己，导致 `PaintScene` 非线性跳变（历史 P2 数据：2000 节点/500 唯一串 10.52 ms、46,161 allocs，而 500 节点/125 唯一串仅 1.19 ms、7,142 allocs）。改为基于 `container/list` 的 O(1) 有界 LRU 缓存，容量调至 1024，命中移到 MRU，满时只淘汰最久未用单项并在锁外 `cfRelease`。纯内部实现，公开 API 与 G8（809）零改动。
2. **确定性测试与基准**：
   - 纯 Go 泛型 LRU 容器单元测试（命中顺序、单条淘汰、锁外回收回调、容量上限、`reset` 释放全部缓存句柄），无 darwin 依赖可跨平台运行。
   - 原生 `lineFor` 行为回归测试（500 个唯一文本串两轮查询指针一致不淘汰、`maxLineCache` 内 LRU 命中保护不被误淘汰）与 `-race` 并发测试。
   - 新增 `BenchmarkLineCacheDistinctWorkingSet`（`distinct=200/500/1200`），修复前后在安静机器严格串行采集 `-count=5` 中位数对比；同时复测 `BenchmarkPaintSceneTreeScale`。
   - 同步 `docs/performance.md`：写清根因（整表清空 + 256 上限导致旧基准 2000 节点档抖动）、带日期修复前后对比表与四态。
3. **文档站容器复验**：本机 Docker 守护进程在线，运行 `docker compose build` + `docker compose up -d --wait`，验证 healthy、`/`、指南/组件/API 路由 200，`/sitemap.xml`（含绝对 URL 且 XML 正确）、`/robots.txt`、`404` 状态码与 `/_astro/` 长缓存头；测完 `docker compose down` 并清理验证容器/镜像（不碰用户其他 Docker 资源）。修正 `website/README.md` 第 49 行 `oven/bun:1` 与实际 `Dockerfile` `oven/bun:1.4.2` 不一致处并写带日期验证记录。
4. **CI Go 补丁版本对齐**：`.github/workflows/ci.yml`（`go` 与 `docs`）和 `.github/workflows/release.yml` 的 `actions/setup-go@v7` 从 `go-version-file: go.mod` 改为 `go-version: '1.25'` + `check-latest: true`（解析最新 Go 1.25.x 补丁版，消除 CI 实跑 1.25.0 的落后问题），`go.mod` 保持 `go 1.25.0` 不抬高下游最低版本；同步 `TEST.md` §2.2、`AGENTS.md` CI 描述。YAML 语法校验通过。

## 非目标

- 不改 `TextMeasurer` 接口或公开 API；不加 GPU/Metal 管线；不引入 `macos-latest` 阻塞合并的 arm64 CI job（留给后续单独评估）；不切 `v1.1.1` tag；不在未获授权时提交或推送。

## 实施顺序与验收证据

1. 写新基准文件并在修复前安静机器串行跑修复前基线（`-count=5`）。
2. 写 LRU 容器与 `lineFor` 回归测试，先跑出 RED（编译缺失/行为失败）证据，再实现 `lruCache` 与 `text.go` 集成，调整 `scene_primitives_test.go` 对缓存长度的读取方式。
3. 跑 `internal/macos` 全量测试与 `-race`、Linux 交叉编译/测试确认无 darwin 依赖污染；在代码全部完成后安静机器串行跑修复后基准。
4. Docker 容器构建/启动/HTTP 契约测试与彻底清理；CI workflow YAML 解析校验。
5. 更新 `docs/performance.md`、`TEST.md`、`AGENTS.md`、`website/README.md`，跑全量 Go 门禁与 `npm run doc:check`，Plan 置 `done` 归档到 `.plans/archive/` 后复跑 `check-docs.mjs`。

## 风险与回滚

- `lineFor` 缓存句柄所有权：缓存持有 `ctLineCreate` 的 create 引用，命中返回不 `retain` 不释放；只有被 LRU 淘汰或 `reset` 的条目在锁外 `cfRelease`。并发 miss 同一 key 时后插入者使用已有项并释放自己多建的句柄，防泄漏防野指针。
- 测试间全局缓存隔离：测试用独立前缀 key 并限制只读长度/存在性断言；原 `scene_primitives_test.go` 颜色无关复用测试改为只断言指针相等且缓存条目不增长（在未满或键已存在时均成立）。
- Docker 验证隔离：用独立 compose project（`-p kite-verify-default` / `-p kite-verify-domain`）与临时镜像 tag 加临时 override 文件，结束时 `down` 并删除临时镜像与临时文件，本机原有 `kite-website:local` 镜像与其他容器保持不动。

## 实际验证证据（四态，2026-12-25）

- `通过` — LRU 行为回归 RED→GREEN：`TestLineFor500DistinctStringsStaysWarm` 修复前 `500/500` 指针重建失败，修复后 0 重建通过；`lru_test.go`（淘汰顺序、容量边界、并发同 key 去重与 `built==released` 零泄漏不变量）与 `TestLineForConcurrentLRUAccessAndEviction` 在 `-race` 下通过；全量 `go test ./internal/macos` 通过。
- `通过` — 安静机器严格串行 `-count=5` 性能对比：distinct=500 9,081,627 ns → 19,846 ns（约 458×，allocs 17,497→0）；distinct=1200 21,950,906 ns → 47,032 ns（约 467×，allocs 41,991→0）；`PaintSceneTreeScale` nodes=2000 10,306,588 ns → 4,151,330 ns（allocs 46,161→28,517）；200 串小工作集仍为 0 allocs（5,761→7,448 ns 链表维护常数代价）。已写入 `docs/performance.md`。
- `通过` — CI Go 补丁版本对齐：`ci.yml`（go/docs）与 `release.yml` 的 `setup-go` 改为 `go-version: '1.25'` + `check-latest: true`，`go.mod` 保持 `go 1.25.0`；PyYAML 解析通过；文档说明已同步。远端 GitHub Actions 运行 `未执行`（未授权推送）。
- `通过`（运行层与构建参数契约）+ `失败`（本机网络下原版纯在线 `RUN bun install`）— 容器复验：两种 `KITE_SITE_URL` 模式容器内 `npm run build` 均成功，`docker compose up -d --no-build --wait` 均 `healthy`；全部抽查路由 200、404 正常、`/_astro/` 缓存头正确、默认与自定义域名 sitemap 55 条 `<loc>` 及 `robots.txt` 精确匹配。纯在线 `RUN bun install` 因本机访问 Cloudflare SJC body 流停滞与 `auth.docker.io` 超时未能完成，已如实记录于 `website/README.md` 验证记录。
