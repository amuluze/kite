# Task Spec：ui/terminal 字符网格视图（ui-terminal）

> 状态: done
> 日期: 2027-01-01
> 结果: 范围 1–5 全部完成并通过门禁，证据见 .plans/archive/ui-terminal.md；改动位于工作区，未提交。

## 目标

在 Kite 新增可选包 `github.com/amuluze/kite/ui/terminal`：只依赖公开 `ui` 与标准库的焦点化、IME 感知字符网格视图。它绘制宿主提供的 `Screen`，把键盘 / 粘贴 / 输入法输入转交给宿主 `Driver`，并把内容框能容纳的网格尺寸请求给宿主；全部导出符号标 `Experimental:`。

## 来源

- 用户 2027-01-01 决策：gax 的 VT 引擎（`internal/term`）与 PTY 宿主（`internal/termhost`）不并入 Kite；只把渲染胶水（网格绘制、Kite 键名映射、IME 表面）上移为 `kite/ui/terminal`，gax 以 `Screen` / `Driver` 适配器接入。
- 约束：`.specs/domain/component-extension.md` UI002–UI009。
- 已验证原型（2027-01-01，gax 临时包，已删除）：对 Kite `390acef` 编译、`kite vet` 通过；Tester 冒烟覆盖输入路由与 resize 协议。

## 范围

1. **字符网格绘制**：`Screen`（只读拉取接口）、`Cell` / `Color` / `Attr` / `Cursor` 词表；同行同样式单元合并、宽窄边界拆分、Inverse、Hidden、光标三形态、下划线 / 删除线、输入法预编辑浮层。
   - 根因：Kite 没有任何网格绘制组件；gax 以约 55 个 `term.*` 符号直接耦合渲染层。
   - 验收：`ui.NewTester` 场景断言同样式连续单元合并为一个等宽文本 Op、宽窄边界拆成两个 Op、光标可见时出现光标色填充矩形、`Hidden` 单元不产生文本 Op。
2. **输入路由**：`Driver`（`WriteKey` / `WriteText` / `Paste` / `SetPreedit` / `Resize`）、规范 `KeyEvent`、默认策略（`Screen.Ended()` 时吞掉普通键、Meta 与 Escape 冒泡；Meta 和弦冒泡、Meta+V 读引擎剪贴板走 `Paste`）、`KeyFilter` 覆写；`Driver == nil` 时按键冒泡。
   - 根因：Kite `ui.KeyEvent` 的键名与修饰语义是框架细节，宿主不应各自重写映射。
   - 验收：Tester 用例覆盖普通键、Shift+方向、Meta+V、Meta+K、`KeyFilter` 覆写、`Ended`、nil `Driver` 七条路径，断言 `Driver` 收到的 `KeyEvent` 与冒泡结果。
3. **IME**：View 自实现 `ui.IMESurface`，caret 位于光标单元；预编辑变化回报 `Driver.SetPreedit`，提交走 `Driver.WriteText` 并清预编辑。
   - 验收：`Engine.SetMarkedText` / `CommitText` 后断言 `FocusedIMEText`、`FocusedCaretRect` 与 `Driver` 调用序列。
4. **Resize 协议**：Draw 内按内容框与 `Metrics` 计算网格，经 `Context.Post` 延后请求；在途合并；同一请求在内容框或屏幕尺寸变化前不重复。
   - 根因：电平触发在驱动不理睬时每帧重发（原型实测重复请求 `[77 16]`）。
   - 验收：Tester 用例断言「首次一次 / 不理睬不重复 / 屏幕尺寸变化再请求一次 / 满足后静默 / 满足后屏幕再变再请求一次」。
5. **文档与门禁**：`Experimental:` GoDoc；`optional-components.json`（`stable:false`）与手写概览页；生成条目页、sidebar、卡片与 `api.mdx` 实验区；`GO_PACKAGES`；「12 个可选包」现行表述改 13；README 目录树与 AGENTS 关键目录；gallery optional 页演示。
   - 验收：`CGO_ENABLED=0 go build/vet/test ./...`、`GOOS=linux` 与 `GOOS=windows` 交叉构建、`go run ./cmd/kite vet ./ui/terminal ./examples/gallery`、`cd website && npm run doc:check` 退出码均为 0；`website/scripts/api-freeze.json` 零差异（全部符号落在实验区）。

## 非目标

- VT 解析 / 屏幕模型、PTY 与进程宿主：留在 gax；Kite 不引入 `creack/pty`（UI003 依赖边界）。
- 鼠标选区 / 复制 / 搜索、滚轮回滚：Kite 核心尚无公开滚轮与拖选契约，按 UI004 先由核心提供。
- 转正进 G8：未经 gallery 与真实应用（gax）验证前保持 `Experimental:`（UI007）。
- Dim / Italic / Blink 的字形级渲染：`MonoSpan` 仅支持 Bold；本任务不扩 K-CANVAS。
- 真实像素对齐验收：Tester 无栅格；真机截图按四态记录，不以源码检查冒充。

## Domain Spec 同步说明

约束落点为 `.specs/domain/component-extension.md`：UI002（可选包不进核心依赖闭包）、UI003（仅依赖公开 `ui` 与标准库）、UI004（不复制引擎状态；滚轮等缺口先补核心契约）、UI005（外观色取 `ui.Theme` token，内容色来自 `Palette`）、UI007（默认 Experimental）、UI009（目录 / 文档 / 门禁同批同步）。无新不变量，不修订 Domain Spec。

## 验证

- 单元 / Tester：`CGO_ENABLED=0 go test -race ./ui/terminal`。
- 静态：`gofmt -l`、`go vet`、`go run ./cmd/kite vet ./ui/terminal ./examples/gallery`。
- 竞态与跨平台：`CGO_ENABLED=0 go test -race ./ui/...`；`GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...`；`GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...`。
- 文档门禁：`cd website && npm run doc:check`。
- 真实表面：`CGO_ENABLED=0 go run ./examples/gallery` 目视 optional 页；gax 接入由 gax 侧任务验证。
