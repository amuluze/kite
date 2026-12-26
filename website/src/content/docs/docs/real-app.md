---
title: 真实应用检验：RepoLens Git 工作台
description: Kite 如何用非示例真实桌面应用 RepoLens 检验公开 API、弹层契约、自动更新与打包链路。
---

Kite 此前只有 Counter 与 Gallery 两个演示程序：它们能展示组件拼盘，却回答不了“拿 Kite 写一款日常会打开的软件会怎样”。2026-12-25 的深度审计把优先级 3 定为**用一个非示例真实应用打破“自产自销”**——要求具备真实菜单与快捷键、窗口状态持久化、异步数据、表格/树视图、设置页与自动更新，并且规模不是玩具拼盘。

RepoLens 就是这个答案：一个面向本地 Git 仓库的桌面工作台，源码在 `apps/repolens/`（区别于 `examples/` 教学示例）。你可以直接用它在 Kite 仓库自身上跑起来：

```sh
# 工作目录：Kite 仓库根目录
CGO_ENABLED=0 go run ./apps/repolens -repo .
```

## 与示例程序的边界纪律

RepoLens 虽然与框架同仓（这样根 CI 的 `CGO_ENABLED=0 go build/test ./...` 每次都会编译并测试它），但按外部下游产品的约束写代码，并由静态 AST 门禁测试 `apps/repolens/import_boundary_test.go` 强制：

- 只允许 import `github.com/amuluze/kite`（根 `kite` 包）、`github.com/amuluze/kite/ui`、`github.com/amuluze/kite/update`、应用自身的 `apps/repolens/...` 子包与 Go 标准库；
- **禁止 import `github.com/amuluze/kite/internal/...` 或 `cmd/...`**（应用代码拿不到 `macos.TextMeasurer`、窗口指针等内部实现，只能用公开 `kite.Window` 暴露的能力）；
- **禁止任何第三方直接依赖**（包括直接 import `purego`），也不新建嵌套 `go.mod` 逃避根测试。

应用规模（2026-12-25 实测统计）：**非测试 Go 代码 5,539 行 + 测试代码 4,100 行 = 9,639 行，62 个 `Test` 函数**。它覆盖 Git 工作台桌面软件的核心链路，而不是为凑行数堆样板。

`apps/repolens` 内部分层：

- `internal/gitsvc/`：纯标准库的 Git 执行与 porcelain 解析层。所有 `git` 子进程 argv 直传（不经 shell）、拒绝以 `-` 开头或含 NUL 的 ref/参数防选项注入、强制 `GIT_TERMINAL_PROMPT=0` 与空 `GIT_ASKPASS` 防凭据弹窗挂死、默认 30s `context` 超时、32 MiB 输出上限；提交记录用 NUL（`\x00`）与记录分隔符（`\x1e`）分隔字段，中文、换行 subject/body 不会解析错位。GitHub 公共仓库元信息用 `net/http` 拉取（失败只影响附加信息，不阻塞本地仓库浏览）。
- `internal/prefs/`：版本宽容的 JSON 偏好存储（未知字段忽略、数值范围 clamp、显式 `false` 正确覆盖默认值），写盘采用同目录 `0600` 临时文件 + `rename` 原子替换 + 进程内互斥锁，损坏 JSON 返回安全默认值加非 nil error 供 UI Toast 提示。
- `internal/updsvc/`：包装公开 `update.Updater` 与 `update.UpdaterModel` 的自动更新服务，提供同步 `Check`/`Download` 与 UI 模型 `StartCheck`/`StartDownload`，并把“未配置 Appcast URL 或公钥”设计成正常产品状态（`Available()=false` + 中文原因说明，而不是应用启动失败）。
- `internal/appui/`：纯 `ui` 视图与响应式 `Model`（不 import 根 `kite` 包，所有原生目录面板、外部浏览器打开、跨窗口主题应用、打开设置窗口都通过 `Hooks` 回调注入）。因此**整个主工作台与设置窗口都能用 `ui.NewTester` 无窗口驱动测试**。
- `main.go`（根 `package main`）：`kite.App`/`kite.Window` 原生装配、主菜单与 `MenuHandle` 原地勾选/禁用、`StatusItem`、主/设置双窗口生命周期、窗口 frame 持久化与自动更新接线。

## 它用到了哪些 Kite 能力

| 产品能力 | 消费的 Kite 公开接口 | 重点检验的契约 |
| --- | --- | --- |
| 打开本地仓库（原生目录面板、拖拽文件夹、最近仓库列表） | `Window.OpenFile`、`Node.OnDropFiles`、`OnClick` | 原生同步目录面板在主线程嵌套 runloop 下正常返回；拖拽路径安全校验 |
| 分支/标签侧边树 + 可过滤分支下拉 | `ui.Tree`/`ui.TreeMulti`、`ui.Combobox` | 大量节点树渲染与选中键；`TreeMulti` 多选集合与外部 signal 同步（普通/Cmd/Shift）；过滤输入半截文字不应误切提交历史 ref |
| 本地分支批量清理 | `ui.TreeMulti` + 嵌套 `(*Node).Dialog` 确认 + `gitsvc.DeleteBranch` | 当前分支从可选列表排除；`git branch -d` 拒绝未合并分支并在 Toast 汇总部分失败；确认弹窗关闭/返回与后台刷新分支 |
| 提交历史多列表格 | `ui.Table`（内嵌虚拟化 `List`，可调列宽） | 列排序不改动源切片、选中键绑定、表头边界拖拽与 `MinWidth` 夹取、作者/日期过滤分页与加载更多 |
| 提交日期过滤 | `ui.DateInput`（已纳入 G8 稳定基线）+ `gitsvc.Commits(..., since)` | 严格 `YYYY-MM-DD` 内联校验；非法输入不触发加载，合法/清空即时刷新；与作者过滤组合并随偏好恢复 |
| 提交详情、Diff 与工作区状态 | `ui.Tabs`、`ui.Async`、`ui.Loading`/`ui.Errored`、`ui.List` 行级渲染、`.Monospace()`（`OpTextMono`） | 切换提交/文件时旧异步结果自动取消与丢弃；根提交、rename、二进制文件解析；Diff 行等宽显示并按类型着色（新增行使用 `ThemeSuccess` 语义色） |
| 新建分支与确认弹窗 | `ui.FormField`/`FieldError`/`Title` + `(*Node).Dialog` | 表单异步校验失败留在弹窗内并显示错误；模态焦点圈定、Tab 不逃出、关闭后焦点归还输入框 |
| 仓库信息浮层与操作通知 | `(*Node).Popover`、`ui.NewToaster` | 非模态点外部/Escape 关闭、锚点移除自动清理；Toast 自动消退、栈上限与虚拟时钟测试 |
| 主菜单与多窗口设置 | `App.SetMenu`/`MenuHandle`、`kite.DefaultMainMenu()`、`Window` 多实例、`ui.RadioGroup`（设置页主题模式） | 保留内建 `MenuAction`（Cmd+Z/C/V/A 等在输入框可用）；设置窗口单实例复用与 `OnReopen` 恢复；`RadioGroup` 横向单选绑定 `ThemeModeSig` 并持久化 |
| 窗口与偏好持久化 | `Window.SaveWindowFrame`/`RestoreWindowFrame` + 原子 JSON | 显示器变化/离屏回退（由根包既有测试覆盖）与应用偏好重启后恢复 |
| 自动更新 | `update.New`、`update.UpdaterModel`、`update.UpdatePromptView`（已纳入 G8 稳定基线）与 `updsvc` | 未配置态清晰展示；Ed25519 签名 appcast、SHA256、解压后 codesign 验证、helper 切换与失败回滚；更新 Dialog 使用 `UpdatePromptView` 的中文 Labels/StatusText/VersionText 与状态驱动按钮 |

### 弹层模型为何先经实验区验证再转正

优先级 1 时 Kite 建了内部窗口级 `overlayLayer` 供 `Combobox` 下拉与 `Tooltip` 气泡使用，但没有公开应用级弹窗。直接照抄一个固定参数的 `Dialog` 塞进冻结符号基线风险很高——弹层的焦点圈定、Escape 分层、外部点击规则与 owner 生命周期一旦定型就是长期契约。因此弹层与 `Table`/`Tree`/`Combobox` 先以 `Experimental:` 公开，经本应用 dogfooding 修掉叠层/失焦/焦点圈定缺陷后，已随 `v1.3.0` 全部转正并纳入 G8 冻结基线（817 → 866）。

公开形态采用**链在锚点节点上的方法 + Options struct**（而非在布局树里插入占高度的假节点）：

- `(*Node).Dialog(open *Signal[bool], opts DialogOptions, content func()) *Node`：由布尔 `Signal` 声明式驱动；每次 `open` 打开时内容闭包在新的子 `owner` 里**只运行一次**，关闭时释放该 owner（content 内的 `OnCleanup` 一定执行）；支持 `Title`、宽/自适应高、`DisableEscape`、`CloseOnScrim`（默认点击遮罩不关，符合 macOS 模态习惯）、`HideCloseButton` 与一次性 `OnClose(reason)` 回调。完整契约见 [Dialog 组件页](/components/dialog/)。
- `(*Node).Popover(open *Signal[bool], opts PopoverOptions, content func()) *Node`：非模态锚点浮层，支持 Bottom/Top/Left/Right 方向与窗口边界约束、外部点击/Escape 关闭规则、锚点消失自动关闭；见 [Popover 组件页](/components/popover/)。
- `ui.NewToaster(host *Node)`：右下角非模态通知栈，支持 `ToastInfo`/`ToastSuccess`/`ToastWarning`/`ToastError`、默认 4s 自动消退（`Duration < 0` 常驻）、最多 5 条栈上限、`Dismiss`/`Clear`/`Count`；最后一条消失后卸载 overlay，空闲窗口没有常驻空弹层或计时器；见 [Toast 组件页](/components/toast/)。

## Dogfooding 抓到并修掉的框架缺陷与缺口

这些不是看代码“猜”出来的问题，而是在写弹层和跑真实自动更新链路时直接撞到、并由 RED 测试证明后修复的：

| # | 发现的问题（根因） | 修复 | 回归证据 |
| --- | --- | --- | --- |
| 1 | **`Updater.Download` 对 ad-hoc 包永远验签失败**：P0 修了 helper 切换前的 ad-hoc codesign-only 策略，却漏了下载解压后的 `macVerifier.VerifyBundle`——它已明确允许 `cur.adHoc` 更新自 `id.adHoc`，第 3 步却仍固定跑 `stapler`（ad-hoc 必 exit 65）与 `spctl`（必拒绝） | `update/verify.go` 在双方均为已验证 ad-hoc 身份时跳过 stapler/spctl，TeamID 包仍强制票据/Gatekeeper 评估 | `update/verify_test.go` 单测与 `verify_adhoc_darwin_test.go` 真实 codesign 测试；`updsvc` E2E **零 PATH shim** 全程走通 |
| 2 | **弹层叠弹层外部点击误关下层弹窗**：原 `onPointerDownOverlays` 对每个不在自己 panel/anchor 内的弹层都关闭——在 Dialog 里打开 `Combobox` 下拉，点一下下拉选项就会把背后的 Dialog 一起关掉 | 改为按层序找最上方包含点击点的弹层 `topHit`：点中弹层时只关闭比它更上层的浮动弹层；点在全部弹层外时自顶向下关闭，遇到不允许 scrim 关闭的 modal 屏障即停止 | `ui/dialog_test.go`：Dialog 内真实 Combobox 点选下拉项后下拉关闭而 Dialog 保留 |
| 3 | **窗口切后台会悄悄关掉正在填表单的模态 Dialog**：原 `HandleFocusLoss` 无条件 `dismissAllOverlays` | `overlayEntry` 区分 `dismissOnBlur`，窗口失焦只关闭该标志为 true 的浮层；Dialog 默认保留表单状态，`Combobox`/`Tooltip`/`Popover` 保持失焦收起 | 测试：Dialog 开着调 `Engine.HandleFocusLoss()` 仍保持打开，`Combobox` 下拉照常收起 |
| 4 | **Tab 永远切不进任何弹层**：`Engine.focusables()` 只遍历 `e.root`，而 `overlayLayer` 刻意不挂在 `root.children` 下——弹层打开时 Tab/Shift+Tab 只在背景页面控件间循环 | 有打开的模态弹层时 `focusables()` 只收集最上方模态面板子树的 focusable；Dialog 打开时记录并聚焦卡内首个控件，关闭后在原节点仍有效时恢复焦点 | 测试：Dialog 内 Tab/Shift+Tab 循环不逃逸，Escape 关闭后焦点回到打开前的输入框；既有 Combobox Tab 行为不变 |
| 5 | **应用没有公开非阻塞应用内弹窗/浮层/通知 API** | 新增 `(*Node).Dialog`、`(*Node).Popover`、`ui.NewToaster`（全部 `Experimental:`，不进 G8 冻结基线） | `ui/dialog_test.go`/`popover_test.go`/`toast_test.go` 覆盖关闭路径、LIFO Escape、20 次开关 `Diagnostics()` 与 warm 基线完全一致、虚拟时钟消退与零诊断误报 |
| 6 | **外部包用 Tester 点不到弹窗里的按钮**：`Tester.FindKey`/`FindText` 只遍历 `e.root`（`Texts` 读 Scene 能看到字，却 `ClickKey` 找不到节点） | `FindKey`/`FindText` 改为先按最上层到最下层遍历 `overlayLayer` 再遍历 `e.root`，签名不变 | `package ui_test` 外部测试 `ui/tester_overlay_test.go` 直接 `ClickKey` 点击 Dialog/Popover/Toast 按钮；`ui` 全量测试无回归 |
| 7 | **`Engine` 只有 `SetClipboard` 没有公开写剪贴板入口**：应用做“复制 commit 哈希”无法写 NSPasteboard（框架原来只在文本控件快捷键内部写剪贴板） | 新增 `(*Engine).WriteClipboardText(text string) bool`（引入时标 `Experimental:`，现已纳入 `main` 的 G8 稳定基线） | `ui/clipboard_write_test.go` 覆盖 nil Engine、无后端与写入后端三种路径 |
| 8 | **`ClickKey`/`ClickText` 使用未刷新的旧布局坐标**：点击前先读了 `n.abs` 算中心，`ensureLayout()` 却在随后 `HandleMouseDown` 内才执行——在 `List` 行或刚改宽的按钮上，signal 改完未 Pump 就点，会按旧位置点到隔壁控件 | `ClickKey`/`ClickText` 在查找与读取 `n.abs` 前先 `DrainPosted()` + `ensureLayout()`（签名不变） | RED 实测：按钮 A 从 40 加宽到 220 后未 Pump 调 `ClickKey("btn-b")` 得到 `clicks=11`（误点了 A），修复后正确得到 `20`；`ui/tester_fresh_bounds_test.go` |

上表第 5、7 行中的 `Experimental:` 标注反映了修复落地当时的状态：第 5 行的 `Dialog`/`Popover`/`NewToaster` 已自 `v1.3.0` 起纳入 G8 稳定基线，第 7 行的 `WriteClipboardText` 在 `v1.4.0` 之后的 `main` 也已纳入 G8 稳定基线。

后续 dogfooding 增量：分支清理弹窗的多选 `TreeMulti`（`rl-cleanup-tree`）新增右键菜单「复制选中分支名」（`Action: ui.MenuActionCopy`），直接复用框架新增的数据容器行选区复制（选中的可见分支标签按顺序以 `\n` 拼接写剪贴板，`CanPerformMenuAction` 自动管理可用态），由 `view_test.go` 的 `TestCleanupBranchesMultiSelectConfirmAndDelete` 做无窗口集成验证。该接入同时暴露了 `Engine.ContextMenuAt` 原先只搜 `e.root`、漏搜 `overlayLayer` 的问题（导致 `Dialog` 内的 `.ContextMenu` 查不到）——已在 `ui` 中修复为先搜浮层再回退页面树，并补 `ui` 与 RepoLens 双层回归测试。

提交列表多选哈希复制 dogfooding（G8 转正前验证）：提交列表从单选 `Table` 升级为 `TableMulti`（绑定新增的 `SelectedHashesSig`）并配置 `.CopyText(func(c gitsvc.Commit) string { return c.Hash })`。框架层 `Cmd/Ctrl+C` 与 `MenuActionCopy` 按 `CopyText` 把多个选中提交的完整哈希按当前显示顺序以 `\n` 拼接写入剪贴板；产品层保留「复制完整哈希」按钮与右键菜单的自定义 `OnClick: m.copySelectedHash` 以保留 Toast 通知（单选提示 `已复制提交哈希` 不变，多选提示 `已复制 N 个提交哈希`）。`SelectedHashSig`（详情面板主预览哈希与「从此提交新建分支」锚点）与 `SelectedHashesSig` 通过两条 `ui.Watch`（untracked 回调）双向同步：外部写主哈希同步单选、多选取可见首项做主预览（子集包含守卫避免把多选塌缩成单选），初始同步放到 `ctx.Post` 异步执行以避开视图构建期写信号诊断。`TestRepoLensCommitMultiSelectCopyDogfooding` 与既有列宽拖拽/详情/诊断测试共同验证后，`TableMulti` 与 `CopyText` 已纳入 `main` 的 G8 稳定基线（G8 921）。

## 自动更新真实闭环证据

优先级 3 没有用 mock verifier 或假路径冒充自动更新。在 `apps/repolens/internal/updsvc/live_e2e_darwin_test.go`（随 macOS `go test` 自动运行）中：

- 每次测试用 `crypto/ed25519` 生成新密钥对，用公开 `update.SignManifest` 与 `EncodeManifestJSON` 生成真实签名的 `appcast.json`；
- 构建 v1 `1.0.0`、v2 `1.1.0` 与坏版本 `1.2.0`（`-ldflags -X main.buildVersion=...` 烙入不同版本号）并组装 `.app`（合法 `Info.plist` 与一致的 `CFBundleIdentifier`），用真实 `codesign --force --deep --sign -` 签名并预检 `codesign --verify --deep --strict`；v2 打成 ZIP；
- 通过测试期 `http.DefaultTransport` RoundTripper 从本地 fixture 文件响应 `https://updates.example.test/...`（**不访问外网**，URL 仍走 `Updater` 的真实 HTTPS 强制校验；不使用任何 `spctl`/`stapler`/`codesign` PATH shim）；
- 由位于 `<Target.app>/Contents/MacOS/` 内的真实子进程调用公开 `updsvc`/`update` 接口执行 `Check` → `Download`（Ed25519 验签、SHA256、大小限制、ZIP 解压、默认 `macVerifier` codesign 验证）→ `InstallAndRelaunch()` 后退出自身进程。

实测结果（在 Apple Silicon 本机 `-count=2` 连跑两轮全部通过，两轮总耗时约 13.7s）：

- **正常更新**：`result.json` 为 `status=ok version=1.1.0`；更新后磁盘上的 `.app` 可执行文件 `-print-version` 输出 `1.1.0` 且 `codesign --verify --deep --strict` 通过；helper 自动拉起的新进程活过默认 5s grace 窗口（PID 存活验证）且 `<installDir>` 下无 `.old-*`/`.kite-new-*`/`.failed-*` 残留。启动握手 marker 文件是由 `update` 包的 `init()` 在任何 `main()` 代码之前写入的，伪造不了；
- **坏版本回滚**：更新到 `1.2.0`（编译期烙入 `launchAction=fail`）后，`result.json` 为 `status=rolled_back`，原因是新进程在 grace 期内以退出码 `7` 提前退出；helper 恢复 `.old-*` 备份并用旧版本二进制重新启动（日志依次记录 `1.2.0 fail` 启动与随后 `1.0.0` 旧进程被重新拉起），最终目标 `.app` 执行 `-print-version` 回到 `1.0.0`、`codesign --verify` 通过。

所有测试的 `CacheDir` 均指向 `t.TempDir()`，不会往用户 `~/Library/Caches` 写更新缓存；测试结束后检查无残留子进程。

## 诚实边界：这证明了什么，还没证明什么

| 命题 | 四态 | 说明 |
| --- | --- | --- |
| 用公开 `kite`/`ui`/`update` API 构建数千行级真实 Git 工作台并由 CI 自动编译测试 | `通过` | `apps/repolens` 由 AST import 门禁强制只用公开 API 与标准库 |
| RepoLens UI 在无窗口 `Tester` 下的真实 git 仓库端到端交互与零误报诊断 | `通过` | 覆盖打开仓库、分支/作者过滤、提交选择/Diff、新建分支 Dialog、确认弹窗、Popover/Toast 与设置持久化（详见 `.plans` 与 CI 运行） |
| 原生主线程真实 NSWindow 下的 RepoLens 构建、Scene 生成与窗口 frame 持久化 | `通过` | 根 `apps/repolens` 原生冒烟测试通过子进程初始主线程机制自动执行（非手工人肉操作） |
| `kite build` 为 RepoLens 打出带真实 icns 的 `.app` 并通过 codesign 校验与启动检查 | `通过` | 用 `appbundle` 纯 Go 绘制生成 iconset 并经 `iconutil` 转 `.icns` 的真实打包链路 |
| ad-hoc 签名包的自动下载、验签、helper 换包重启与坏版本自动回滚 | `通过` | 见上一节真实子进程闭环 |
| 打破“自产自销”的**外部独立生态采用**（对标 MyGo 的多个第三方应用、Viva 的生产终端应用） | `未执行` | RepoLens 是仓库内自建的真实产品面，仍不等同于外部独立用户或第三方仓库采用；公开 star/fork/外部使用者并未因此增加 |
| Developer ID 正式签名 + 云端公证 staple/spctl 链路上的 RepoLens 更新 | `不可验证` | 当前无 App Store Connect 公证凭据与远端 `release` Environment secrets（与 1.0 豁免矩阵一致）；ad-hoc codesign-only 链路与 TeamID 校验单测已覆盖 |
| 人肉把 RepoLens 当主力 Git 工具连续使用数周 / 2 小时以上 soak | `未执行` | 自动化测试与短时实测不等价于长期日常使用 soak |

Dogfooding 同时暴露了部分 API 边界（其中语义色与等宽字体已在后续版本以增量方式补齐，其余未扩项如实保留）：
- 原「无独立 Success 语义色 token、`ToastSuccess` 暂用 `ThemeAccent`」：已由 `v1.2.0` 尾部追加 `ThemeSuccess`/`ThemeWarning` 常量补齐（不改冻结 `Theme` struct 字段）；`ToastSuccess`/`ToastWarning` 色条自 `v1.3.0` 起亦已对齐这两个令牌；
- 原「`Text`/`TextMeasurer` 无等宽公开选项」：已由 `.Monospace()` 与可选扩展接口 `MonospaceMeasurer` 补齐（不改冻结 `TextMeasurer` 接口，并已于 `v1.4.0` 从实验区转正纳入 G8）；`Text` 本身仍按单行绘制（多行正文用 `ui.Wrap`，长路径用 `HorizontalScroll`）；
- `Config` 无“创建时即隐藏窗口”字段（原生隐藏冒烟测试用 `NewWindow` 后立即 `Hide()`）；
- `App.Quit()` 在 NSApplication runloop 尚未运行时会走 AppKit `terminate:` 直接结束进程而**不返回调用点**（后续 Go defer/打印不执行，GoDoc 已补充警告）；
- `Tester.WaitFor` 的 `timeout` 是虚拟时钟预算且循环不 sleep——等真实 git 子进程时几百次迭代几毫秒墙钟就耗尽预算（已在 `Tester` GoDoc 与 [测试指南](/docs/testing/) 写明，真实 I/O 测试用墙钟 deadline + `Pump()` 轮询）。

## 像素级视觉目检（CoreGraphics 位图渲染 + 人工看图）

自动化测试全绿之外，主进程还用生产 `macos.PaintScene` 把 RepoLens 在真实 CoreText 度量下渲染成 1280×800 PNG（浅色工作台概览、暗色 Diff、新建分支 Dialog、仓库信息 Popover + Toast）并逐张看图，额外抓到并修掉了 6 个纯断言测不出来的产品问题：

1. **merge 提交显示“0 个文件、+0/-0”且 Diff 空白**：`git show` 默认合并 diff 对无冲突 merge 输出为空；`gitsvc.CommitDetail` 与 `CommitDiff` 改为对有父提交的 merge 以第一父提交为基线做 `git diff`（根提交保留 `--root`），新增 `merge_test.go` 验证 `--no-ff` merge 的文件与新增行正确出现。
2. **提交表格窄列被截断**：中栏 4 列挤在约 400px 宽度下，短哈希只显示两字符、日期显示 `2026…`；调整为 3 列（提交说明 / 作者 / 短哈希）并按列内边距预算配权重，复验 7 位短哈希完整显示。
3. **父提交按钮被拉成全宽灰条**：包一层横向 `Row` 后按钮恢复自然文字宽度并左对齐。
4. **分支树默认全收起**：初始构建后调用 `Tree.ExpandAll()` 让本地分支与标签直接可见；顺带修掉 `Tree.ExpandAll`/`CollapseAll` 在视图构建期写内部版本计数信号触发 `OwnedWrites` 误报的问题（内建簿记写入走 `derivedWriteScope()` 豁免）。
5. **仓库信息 Popover 文字画出右边框**：内层 `Column` 固定 336 宽加内边距超出面板可用宽，改为 `FillWidth()` 由面板统一内边距，长提示用 `Wrap` 自动换行；复验文字全部收在圆角边框内。
6. **新建分支 Dialog 与 Toast 渲染质量确认**：暗色半透明遮罩正确压暗下层页面且不关闭表单，卡片居中圆角、标题栏关闭按钮聚焦环、表单字段标签与主按钮配色均符合主题 token；Toast 右下角逐条渲染、不拦截页面其它区域点击。
