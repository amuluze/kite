---
title: 稳定性承诺与迁移
description: v1.4.0 的 API 冻结承诺、从 v0.1 的迁移一览、1.0 后 semver 规则与全量实机证据矩阵。
---

## 1.0 API 冻结承诺

自 `v1.0.0-rc.1` 起，Kite 进入 API 冻结候选阶段，`v1.0.0` 正式冻结：承诺稳定面在 `v1.0.0-rc.1` 之后**不再修改导出签名**，除非出现安全或数据损坏缺陷且无法通过内部修复解决。允许进入 1.0 版本的改动仅限缺陷修复、性能改进与纯增量 API；`v1.0.0` 相对 `v1.0.0-rc.1` 无任何导出签名或行为变化（仅版本与文档收口）。`v1.1.0` 为 1.0 后首个 minor：仅纯增量新增 `ui.Grid(columns int)`（G8 冻结基线由 808 有意更新为 809 个非 Experimental 符号），并加入 G8 公开 API 冻结基线门禁与 post-1.0 生产硬化（原生 smoke 扩展、本机真实 Developer ID 硬签/DMG 验证记录），不改任何既有导出签名或默认行为。`v1.1.1` 为 patch 版本：仅含向后兼容的缺陷修复、性能优化、文档修正与 `Experimental:` 增量（`Table`/`Tree`/`Combobox`/`FormField`/`Splitter`/`RadioGroup`/`Tooltip`/`Title`、`(*Node).Dialog`/`(*Node).Popover`/`ui.NewToaster`、Tester 诊断、`(*Engine).WriteClipboardText`、`kite icon`），非 `Experimental:` 导出签名与 G8 冻结基线 809 个符号保持不变。`v1.2.0` 为第二个 minor：转正 `Splitter`/`RadioGroup`/`FormField`/`Title` 共 8 个原 `Experimental:` 符号并使 G8 冻结基线有意由 809 更新为 **817**（既有 809 个非 Experimental 符号零删除/零修改），尾部追加 `OpTextMono=14` 与 `ThemeSuccess`/`ThemeWarning` 常量，并新增一批 `Experimental:` 原语（等宽字体、`DateInput`、Table 列宽拖拽、`TreeMulti`、`UpdatePromptView`），详见下文「`v1.2.0` 版本内容」。`v1.3.0` 为第三个 minor：将 `Table`/`Tree`（含 `TreeMulti`）/`Combobox`/`Tooltip` 与 `Dialog`/`Popover`/`Toaster` 弹层体系转正，使 G8 冻结基线由 817 纯增量增为 **866**（新增 49 项、0 删除/0 签名变更），并将 `ToastSuccess`/`ToastWarning` 色条对齐 `ThemeSuccess`/`ThemeWarning`，详见下文「v1.3.0 版本内容」。`v1.4.0` 为第四个 minor：将 `DateInput`、`.Monospace()`/`MonospaceMeasurer` 与 `update.UpdatePrompt*` 转正，使 G8 冻结基线由 866 纯增量增为 **901**（新增 35 项、0 删除/0 签名变更），常规 UI 组件与更新提示组件全部脱离实验区，详见下文「v1.4.0 版本内容」。`v1.4.0` tag 之后的 `main` 又将最后一批实验辅助接口（`Tester` 诊断、`WriteClipboardText`、`CachedPath`、`EncodeManifestJSON`、`FormModalHandle.Engine`）收敛契约后全部转正，`main` 工作树的 G8 基线已显式更新为 **916**（覆盖当前全部 916 个公开导出符号，`main` 公开包已无 `Experimental:` 符号；尚未打新 tag），详见下文「`v1.4.0` 之后未发布增量」。

承诺稳定的 API 面（GoDoc 首行标有 `Experimental:` 的符号、`internal/` 内部包除外）：

| 包 | 承诺稳定面 |
| --- | --- |
| `github.com/amuluze/kite`（根） | `Config`、`App`、`Window`、`Menu`/`MenuItem`/`MenuHandle`、`Dialog` 与 `AlertOptions`/`FileDialogOptions`/`FormModalOptions` 相关类型、`ThemeMode`、窗口生命周期与打包公开接口 |
| `github.com/amuluze/kite/ui` | `Signal`/`Memo`/`Effect`/`NewEffect`/`Bind`/`Watch`/`Context`/`OnCleanup`、布局与 `Style`/`Theme`/`Metrics`、稳定组件构造器及核心链式方法、`Tester`、`Scene` 与 `Op` 结构、`OpKind` 既有数值、`TextMeasurer` |
| `Scene` 布局 | `Op` 通用字段与载荷表索引布局已在 v0.6 定稿；既有 `Op` 字段顺序/类型不变，新 `OpKind` 只允许在常量末尾追加，严禁重排 `OpRect=0..OpUnclip=5` 与 `OpPath=6..OpPopTransform=13` |

- **实验区**：若 GoDoc 首行标有 `Experimental:` 的符号（当前 `main` 有 `TableMulti` 与 `CopyText` 两个实验接口，机制同时供后续新能力使用）会自动单列在 [API 参考 · 实验区](/api/#实验区experimental-api)，不纳入稳定承诺，仍可在后续 minor 版本调整。
- **完整符号表**：所有公开导出函数、精确到接收者类型的方法、类型与 struct 导出字段（不含 `internal/`）都由 `apidump` 清单驱动生成并与 `go doc` 自动对账，见 [完整导出符号参考](/api/#完整导出符号参考)。任何文档漏写公开符号都会使 `doc:check` 反向覆盖门禁失败。
- **`update` 包状态**：`update` 是 `v1.0.0` 新增的显式 opt-in 独立包。本机已用真实编译多版本 `.app` 完成更新成功、非零退出回滚、崩溃回滚、PID 退出超时保护测试；正式 Developer ID + 公证签名包的 `rc.1 → v1.0.0`（或 `rc.2`）端到端更新演练需在具备 App Store Connect 公证凭据后执行，当前标 `未执行`，不冒充通过。

## 1.0 之后 semver 规则（v1.0.0 正式版起）

遵循语义化版本 SemVer 2.0.0（Go module 路径在 v1 下保持 `github.com/amuluze/kite`）：

- **Patch（`v1.x.Z`）**：向后兼容的缺陷修复、性能优化、文档修正与内部实现调整。不新增破坏性导出变更、不修改既有 `Op` 字段语义与 `OpKind` 数值、不改变稳定组件默认交互契约（纯视觉对齐 bug 修复除外并写入 Release Notes）。
- **Minor（`v1.Y.0`）**：只增不改。可以新增包/类型/函数/方法、追加 struct 末尾字段（新增字段需考虑位置初始化字面量风险：Kite 所有公开 struct 均推荐字段名字面量，新增字段会在 Release Notes 注明）、追加 `OpKind` 枚举常量值、给已有非可选参数函数新增顶层可选包装函数。不得重排 `OpKind` 数值、不得改方法参数个数或类型、不得把可选配置改成必填。
- **弃用（Deprecation）**：任何计划移除或替换的稳定导出符号，必须至少提前**一个 minor 版本**在 GoDoc 首行段落以标准 `Deprecated: ...` 标记写明弃用原因与替代 API，并同步 `api.mdx` 与迁移指南给出可编译的替代路径示例；移除或改签名只能发生在下一个 major 版本（如 `v2.0.0`）。
- **不纳入承诺的范围**：`internal/` 下所有包、`Experimental:` 标注符号、非文档承诺的私有协议细节（如 updater helper 的 `job.json` 文件字段布局——它只在单次 helper 调用内传递，不是跨版本持久格式）。

## 从 v0.1 到 v1.4.0 迁移一览

如果你在 v0.1–v1.3.0 任一次预览版、候选版或正式版上构建应用，升级到 `v1.4.0` 时请对照下表逐项检查（完整逐项细节也见各版本 [GitHub Releases](https://github.com/amuluze/kite/releases)）：

| 版本 | 主要行为与破坏性变化 | 迁移做法 |
| --- | --- | --- |
| v0.1.0 | 视图只运行一次，清理统一走 `owner`/`OnCleanup`；样式 `any` 属性非法值在构造期 fail-fast；主题与辅助功能、明暗一致 | 动态分支使用 `Show`/`Each`；不在视图外裸调依赖 active owner 的 `OnCleanup`；用 `Signal`/`Memo` 驱动属性而非重建视图 |
| v0.2.0 | 控件默认圆角/字号/间距/默认高度改读 `Theme.Metrics`；顶层 `Padding`/`Gap`/`MinWidth` 等变为泛型函数 | 把函数值赋给具体 `func(float64) Attr` 变量时显式实例化 `ui.Padding[float64]`；自定义 `Theme{}` 字面量若依赖默认 Metrics 请复制 `ui.DefaultTheme` 再改字段（或在 v0.2+ 依赖自动回退默认 Metrics） |
| v0.3.0 | 自定义组件处理器与 `Base` 无外观行为组件加入；节点自定义 AX Role 与值接口统一 | 自定义外观优先组合 `Base`/`BaseStyle`；链式与顶层 `Attr` 行为对齐 |
| v0.4.0 | `Context`、`Watch`/`Selector`/`Set`/`DynamicOn`、`Store`/`Reconcile`、`Async`/`Loading`/`Errored` 引入 | 后台异步结果通过窗口 `Context.Post` 或 `ui.Post` 回 UI 线程；`Async` 数据源切换自动取消旧请求 |
| v0.5.0 | 虚拟 `List` 默认只绘制可视行；`TextArea` 软换行；字符索引坐标单位严格区分（grapheme vs UTF-16 vs 字节） | 不要把 IME UTF-16 `CharacterIndex` 当 Go byte 下标或 rune 下标用；用 `ui` 提供的索引换算接口 |
| v0.6.0 | `Scene` 新增 `OpPath`..`OpPopTransform`（6..13）与新载荷切片，`Op` 尾部追加 `Ref`/`Value`/`LetterSpacing`；新增 `Canvas`/`Draw`/`Path` | 外部自定义后端 switch `OpKind` 时新增 case；不要把 `Path` 局部坐标画到屏幕 `(0,0)`（v0.7 已修复内置 `Icon` 路径平移问题） |
| v0.7.0 | `NewApp` 默认安装标准主菜单（`DefaultMainMenu`）；移除硬编码 Cmd+Q 退出；`MenuItem` 尾部追加 `Key`/`Selector`；窗口/sheet/`FormModal`/`Transition` 加入 | 若想保留无主菜单启动调用 `app.SetDefaultMenu(false)` 或在 `Config.DefaultMenu` 传 `false`；自定义 `OnShouldClose` 现在也会影响 Cmd+Q Quit；`Config`/`MenuItem` 用字段名字面量初始化 |
| v0.8.0 | `LSMinimumSystemVersion` 默认写入 `12.0` 且拒绝 `<12.0`；`codesign` 验签升级为 `--deep --strict`；hardened runtime/timestamp/entitlements/DMG/notarize 加入；`.icns` 严格校验；严格 rename 原子替换 | 旧 `.app` 若依赖 macOS `<12.0` 需自行调整代码并知悉新下限（CLI 拒绝 `<12.0`）；真 `.icns` 图标文件；`bundle.Options` 用字段名构造 |
| v1.0.0-rc.1 | 新增独立 `update` 包（不自动改既有应用行为，未 import `update` 零影响）；文档反向覆盖、代码块编译、AST `import "C"` 门禁上线；`ui.Engine.Diagnostics` 与 `kite.NativeResourceStats` 诊断计数只读快照加入；`Experimental:` 符号单列实验区 | 正常升级 `go get github.com/amuluze/kite@v1.0.0-rc.1` 即可；需要使用自动更新时按 [自动更新](/docs/updating/) 接入公钥与 appcast |
| v1.0.0 | 相对 `v1.0.0-rc.1` 无破坏性导出 API 变化；将 rc.1 的 API 冻结候选转为正式稳定承诺（仅版本/文档收口，无新增签名） | 正常升级 `go get github.com/amuluze/kite@v1.0.0` 即可；rc.1 用户无需改代码 |
| v1.1.0 | 新增 `ui.Grid(columns int)` 固定列数等宽网格容器（隐式自动行、Gap、Align/Justify、Fill/Percent 高度，纯增量 API）；新增 G8 公开 API 冻结基线门禁（`website/scripts/api-freeze.json`，809 个非 Experimental 符号）；post-1.0 生产硬化（原生主线程 smoke 扩展与本机真实 Developer ID 硬签/DMG 验证记录） | 无需迁移：既有 Column/Row/Flow/Stack 默认行为不变；按需采用 [Grid 组件页](/components/grid/)，后续导出符号变更需按 G8 显式更新基线并通过 `doc:check` |
| v1.1.1 | patch 版本：新增一批 `Experimental:` 组件与弹层（`Table`/`Tree`/`Combobox`/`FormField`/`Splitter`/`RadioGroup`/`Tooltip`/`Title`、`(*Node).Dialog`/`(*Node).Popover`/`ui.NewToaster`）、Tester 诊断与 `(*Engine).WriteClipboardText`、`kite icon` CLI；修复 updater ad-hoc 下载验签与安装权限加固、跨线程 `Invalidate` 洪泛合帧与隐藏窗口补帧、`Textf` 静态 Effect、`Tester.ClickKey` 旧布局坐标与 CoreText `lineCache` 超过 256 唯一串的性能悬崖；新增非示例应用 RepoLens | 无需迁移：非 `Experimental:` 导出签名与 G8 冻结基线 809 均不变；既有稳定组件默认行为不变（`Textf` 纯常量参数不再分配静态 Effect 属内部优化）；`Experimental:` 符号仍可在后续 minor 调整，采用前请知悉 [API 参考 · 实验区](/api/#实验区experimental-api) |
| v1.2.0 | minor：8 个原 `Experimental:` 组件符号转正（`Splitter`/`MinPane`、`RadioGroup`/`RadioDirection`、`FormField`/`FieldHelp`/`FieldError`、`Title`），G8 非 Experimental 冻结基线由 809 增为 817（仅新增转正符号、无删除/签名变更）；`OpKind` 尾部追加 `OpTextMono=14`（等宽文本）、`ThemeColor` 尾部追加 `ThemeSuccess`/`ThemeWarning`；新增 `Experimental:` 原语：`.Monospace()`/`MonospaceMeasurer`、`DateInput`、`TableColumn.Resizable`/`MinWidth`、`TreeMulti`、`update.UpdatePromptView`/`UpdatePrompt`；RepoLens 接入上述能力 | 无需迁移：既有稳定导出签名与默认行为不变（8 个转正符号签名不变，仅脱离实验区承诺），`go get github.com/amuluze/kite@v1.2.0` 升级即可；自写 `OpKind` 分发/后端或处理 Scene 文本 Op 的代码如需识别等宽文本应处理尾部追加的 `OpTextMono`（macOS 内置后端已支持）；`Experimental:` 符号仍可在后续版本调整，采用前见 [API 参考 · 实验区](/api/#实验区experimental-api) |
| v1.3.0 | minor：`Table`/`TableColumn`/`TableSort`、`Tree`/`TreeMulti`/`ExpandAll`/`CollapseAll`、`Combobox`、`Tooltip`/`TooltipDelay` 与 `Dialog`/`Popover`/`NewToaster`（含对应 Options、原因/方向/类型枚举及 `Toaster` 方法）从 `Experimental:` 转正，G8 冻结基线由 817 增为 **866**（49 个新增项含 23 个 struct 字段，既有 817 项 0 删除/0 签名变更）；`ToastSuccess`/`ToastWarning` 色条对齐到 `ThemeSuccess`/`ThemeWarning` | 函数签名无需改动：`go get github.com/amuluze/kite@v1.3.0` 升级即可，上述组件签名与交互契约不变并纳入 1.x semver 保护；仅 Toast 成功/警告色条默认颜色由强调色/正文色变为语义绿/琥珀色（随明暗主题解析），若对色条色值有截图硬编码断言需同步更新 |
| v1.4.0 | minor：`DateInput`/`DateInputOptions`、`.Monospace()`/`MonospaceMeasurer`（`OpTextMono` 值保持 `14` 不变）与 `update.UpdatePromptView`/`UpdatePrompt`（含 `UpdatePromptOptions`/`UpdatePromptLabels`）从 `Experimental:` 转正，G8 冻结基线由 866 增为 **901**（35 个新增项含 27 个 struct 字段，既有 866 项 0 删除/0 签名变更）；常规 UI 组件与更新提示组件全部脱离实验区 | 无需迁移：`go get github.com/amuluze/kite@v1.4.0` 升级即可，签名、默认值与行为均不变并纳入 1.x semver 保护；`MonospaceMeasurer` 为可选扩展接口，既有 `TextMeasurer` 实现无需补方法；自写 Scene 消费/后端若尚未处理 `OpTextMono` 应识别该稳定枚举值（macOS 内置后端已支持） |

## v1.1.1 版本内容（2026-12-25 发布）

`v1.1.1` 为 `v1.1.0` 之后的 patch 版本（[Kite v1.1.1](https://github.com/amuluze/kite/releases/tag/v1.1.1)）：

- **组件与弹层 `Experimental:` 增量**：`Table`、`Tree`、`Combobox`、`FormField`、`Splitter`、`RadioGroup`、`Tooltip`、`Title`，以及 `(*Node).Dialog`、`(*Node).Popover`、`ui.NewToaster`（含对应 `Options` struct）等——全部在 GoDoc 首行标注 `Experimental:`，单列在 [API 参考 · 实验区](/api/)，**不进入 G8 稳定基线**。
- **测试与诊断 `Experimental:` 增量**：`Tester` 的 `Remakes`/`ViewRuns`/`Untracked`/`OwnedWrites`/`StaticEffects`/`FindAX`/`PressAX`（及 `Remake` 类型）与 `(*Engine).WriteClipboardText` 同样标注 `Experimental:`。
- **行为与正确性修复**：跨线程 `Window.Invalidate` 洪泛合帧与隐藏/最小化窗口不绘制、`Show()` 补帧；`update` 包 ad-hoc→ad-hoc 包 `Download` 改走 codesign-only（TeamID 包仍严格 stapler/spctl）；`Textf` 对纯常量参数不再创建静态 `Effect`；`Tester.ClickKey`/`ClickText` 读取坐标前刷新布局；弹层叠层外部点击与窗口失焦关闭规则；`gitsvc` merge 提交 first-parent diff；`kite icon` 圆弧转换跨架构段数确定性。
- **性能修复**：CoreText `lineCache` 由 256 条目满即整表清空改为容量 2048 的有界 LRU（并发同 key miss 去重、句柄锁外释放），500/1200 唯一字符串工作集从毫秒级重建降到约 20–47 µs 且零分配；`PaintSceneTreeScale` 2000 节点 10.31 ms → 4.15 ms（详见 [性能基线与生命周期指标](/docs/performance/)）。
- **工程与验证**：新增非示例真实应用 `apps/repolens`（本地 Git 工作台，含真实 `kite build` 打包与 Ed25519 自动更新切换/回滚 E2E）；新增 `checkRepoLayout` 目录与 `.plans` 布局门禁；CI/release `setup-go` 对齐 Go 1.25 最新补丁版；文档站容器构建 `KITE_SITE_URL` 透传修复与端到端复验。
- **稳定面未变**：非 `Experimental:` 导出签名未发生删除或修改，G8 公开 API 冻结基线保持 **809** 个符号不变（`v1.1.0` 有意从 808 增为 809 仅因 `ui.Grid`）。`Experimental:` 符号仍可能在后续 minor 发布前微调，生产依赖稳定面请钉正式 tag 并避免依赖实验区。

## v1.2.0 版本内容（2026-12-26 发布）

`v1.2.0` 为 `v1.1.1` 之后的 minor 版本（[Kite v1.2.0](https://github.com/amuluze/kite/releases/tag/v1.2.0)），相对 `v1.1.1` 只有纯新增与 8 个实验符号转正，无既有稳定符号删除或签名变更：

- **Experimental → Stable 转正（G8 809 → 817）**：`Splitter`/`(*Node).MinPane`、`RadioGroup`/`(*Node).RadioDirection`、`FormField`/`(*Node).FieldHelp`/`(*Node).FieldError` 与 `Title` 共 8 个符号移除 GoDoc 首行 `Experimental:` 并纳入稳定面（函数/方法签名本身不变）；`website/scripts/api-freeze.json` 经 `--update-api-freeze` 显式新增这 8 项（无删除/签名变更），`api.mdx` 已重生成。`Combobox`/`Table`/`Tree`/`Tooltip`、`Dialog`/`Popover`/`Toaster`、`Tester` 诊断与本轮新原语仍保留 `Experimental:`。
- **新增 `Experimental:` 原语**：等宽文本（`(*Node).Monospace(on ...bool)`、可选扩展接口 `MonospaceMeasurer`、`Scene` 尾部追加 `OpTextMono=14` 与 CoreText `monospacedSystemFontOfSize:weight:`）；`ThemeColor` 尾部追加 `ThemeSuccess`/`ThemeWarning`（不新增 `Theme` 字段，按背景明暗解析）；`DateInput`（`YYYY-MM-DD` 校验/范围/内联错误/Up-Down 按天步进）；`TableColumn.Resizable`/`MinWidth`（表头右边界拖拽调宽）；`TreeMulti`（多选树）；`update.UpdatePromptView`/`update.UpdatePrompt`（`UpdaterModel` 轻量更新弹窗内容与挂载辅助，支持 `Labels`/`StatusText`/`VersionText` 覆盖）。
- **RepoLens 真实消费**：Diff 行等宽 + `ThemeSuccess`；设置页主题改用 `RadioGroup`；提交日期过滤改用 `DateInput`（`gitsvc.Commits` `--since` 支持）；提交表启用可调列宽；`TreeMulti` 批量删除本地分支（确认 `Dialog`）；更新弹窗改用 `update.UpdatePromptView`。
- **兼容边界**：既有非 `Experimental:` 导出签名零删除/零修改，除上述 8 个显式转正符号外 G8 其余 809 项不变，相对 `v1.1.1` 为向后兼容 minor。`Experimental:` 符号仍可能在后续版本微调；生产依赖稳定面请钉正式 tag 并避免依赖实验区。

## v1.3.0 版本内容（2026-12-26 发布）

`v1.3.0` 为 `v1.2.0` 之后的第三个 minor 版本（[Kite v1.3.0](https://github.com/amuluze/kite/releases/tag/v1.3.0)），相对 `v1.2.0` 为纯增量转正与一处转正前视觉语义对齐，无既有非 `Experimental:` 稳定签名删除或修改：

- **Experimental → Stable 转正（G8 817 → 866）**：
  - Table：`Table`、`TableColumn`（含全部 7 个导出字段，含 `Resizable`/`MinWidth`）与 `(*Node).TableSort`；
  - Tree：`Tree`、`TreeMulti`、`(*Node).ExpandAll`、`(*Node).CollapseAll`；
  - Combobox：`Combobox`；
  - 弹层与提示体系：`(*Node).Dialog`/`DialogOptions`/`DialogCloseReason`、`(*Node).Popover`/`PopoverOptions`/`PopoverPlacement`/`PopoverCloseReason`、`NewToaster`/`Toaster`（含 `Push`/`Dismiss`/`Clear`/`Count`/`Close`）/`ToastOptions`/`ToastKind`、`(*Node).Tooltip`/`(*Node).TooltipDelay`。
  - 以上共新增 **49 个 G8 冻结项**（9 个类型、5 个函数、12 个方法、23 个 struct 导出字段），既有 817 项 **0 删除、0 签名变更**；关联的 `DialogClosed*`、`Popover*`/`PopoverClosed*`、`Toast*` 常量组 GoDoc 同步去掉 `Experimental:`。`api.mdx` 完整参考区与实验区已重生成，7 张对应组件页与速查表已更新。
- **转正前视觉语义对齐（`Toast`）**：`ToastSuccess` 左侧色条由 `ThemeAccent` 改为 `ThemeSuccess`，`ToastWarning` 由 `ThemeText` 改为 `ThemeWarning`（均使用 v1.2.0 已引入的语义令牌，按明暗主题解析）；自动消退时长、5 条上限、关闭/卸载与计时器契约均不变。该视觉对齐发生在这些常量脱离 `Experimental:` 之前。
- **仍保留 `Experimental:` 的范围**：`DateInput`/`DateInputOptions`、`.Monospace()`/`MonospaceMeasurer`、`Tester` 诊断族（`Remake`/`Remakes`/`ViewRuns`/`Untracked`/`OwnedWrites`/`StaticEffects`/`FindAX`/`PressAX`）、`(*Engine).WriteClipboardText`、`(*Canvas).CachedPath`、`update.UpdatePromptView`/`UpdatePrompt`/`UpdatePromptOptions`/`UpdatePromptLabels`、`EncodeManifestJSON` 与根包 `(*FormModalHandle).Engine`。
- **兼容与迁移**：相对 `v1.2.0` 的 G8 817 为纯增量扩充，无既有稳定签名删除或修改。从 `v1.2.0` 升级的调用方无需改函数签名代码：`go get github.com/amuluze/kite@v1.3.0` 即可；若自定义封装曾按「实验区可变」处理上述组件，现改为受 1.x semver 保护。在 `v1.3.0` 之前依赖 `main` 的消费方需注意本版同时包含 `Toast` 色条对齐。

## v1.4.0 版本内容（2026-12-26 发布）

`v1.4.0` 为 `v1.3.0` 之后的第四个 minor 版本（[Kite v1.4.0](https://github.com/amuluze/kite/releases/tag/v1.4.0)），相对 `v1.3.0` 为纯增量转正，无既有非 `Experimental:` 稳定签名删除或修改，无默认值或行为变化：

- **Experimental → Stable 转正（G8 866 → 901）**：
  - DateInput：`DateInput`、`DateInputOptions`（含 5 个导出字段 `Placeholder`/`Min`/`Max`/`Required`/`InvalidMessage`）；
  - Monospace：`(*Node).Monospace`、`MonospaceMeasurer`（可选度量扩展接口，冻结的 `TextMeasurer` 接口签名不变，自定义度量器不实现该接口时自动回退确定性启发式）；`OpTextMono`（常量值保持尾部追加的 `14` 不变）GoDoc 同步去掉 `Experimental:` 尾注，自写 Scene 消费/后端需继续识别该稳定枚举值；
  - UpdatePrompt：`update.UpdatePromptView`、`update.UpdatePrompt`、`update.UpdatePromptOptions`（10 个导出字段）、`update.UpdatePromptLabels`（12 个导出字段）。
  - 以上共新增 **35 个 G8 冻结项**（4 个类型、3 个函数、1 个方法、27 个 struct 导出字段），既有 866 项 **0 删除、0 签名变更**；`api.mdx` 完整参考区与实验区已重生成，相关组件页、指南与 `components.mdx` 卡片已同步。
- **剩余实验区范围**：本次后**常规 UI 组件构造器与更新提示组件已无一处于 `Experimental:`**；仅剩面向白盒测试与底层/便捷辅助的接口：`Tester` 诊断族（`Remake`/`Remakes`/`ViewRuns`/`Untracked`/`OwnedWrites`/`StaticEffects`/`FindAX`/`PressAX`）、`(*Engine).WriteClipboardText`、`(*Canvas).CachedPath`（缓存键与淘汰语义）、`update.EncodeManifestJSON`（便捷序列化包装）与根包 `(*FormModalHandle).Engine`（子窗口引擎白盒句柄）。
- **兼容与迁移**：相对 `v1.3.0` 的 G8 866 为纯增量扩充，既有稳定签名零删除/零修改，行为与默认值不变，调用方无需改代码：`go get github.com/amuluze/kite@v1.4.0` 即可，这三族自 `v1.4.0` 起受 1.x semver 保护（在 `v1.3.0` tag 中仍为 `Experimental:`）。

## `v1.4.0` 之后未发布增量（截至 2026-12-26，`main`）

`v1.4.0` tag（G8 基线 **901**）之后，最后一批 `Experimental:` 辅助接口已在 `main` 上完成契约收敛与转正，但**尚未打新 tag 发布**（当前最新已发布正式 tag 仍为 `v1.4.0`；`main` 的 `website/scripts/api-freeze.json` 已显式更新）：

- **Experimental → Stable 转正（`main` G8 901 → 916）**（共新增 **15 个冻结项**：1 个类型、3 个 struct 字段、1 个函数、10 个方法；既有 901 项 **0 删除、0 签名变更**，导出签名零修改）：
  - **Tester 诊断族（11 项）**：`Remake`（含 `Kind`/`Initial`/`Nodes` 字段）、`(*Tester).Remakes`、`ViewRuns`、`Untracked`、`OwnedWrites`、`StaticEffects`、`FindAX`、`PressAX`。转正前在 GoDoc 收敛并明确：nil `*Tester` 上 `Remakes`/`Untracked`/`OwnedWrites`/`StaticEffects` 返回 `nil`、`ViewRuns` 返回 `0`、`FindAX` 返回非 nil 空切片、`PressAX` 返回 `false`；诊断字符串为人类可读文本，调用方应断言条数或子串而非解析精确文件行号。这些边界均有 `ui/tester_diag_test.go` 测试覆盖。
  - **剪贴板（1 项）**：`(*Engine).WriteClipboardText(text string) bool`（nil `Engine` 或未挂载剪贴板返回 `false`，否则写入并返回 `true`）。
  - **几何路径缓存（1 项）**：`(*Canvas).CachedPath(key, build)`。消除原 `Experimental:` 的键/淘汰歧义后冻结**可观察复用语义**：缓存按所属节点隔离、按 `key` 存最新结果，仅在同 key 首次使用或内容 `Rect`（原点/尺寸）变化时重调 `build`（同 key 重算覆盖旧项），`build == nil` 返回 `Path{}`，未挂节点时直接调用 `build()` 不缓存；**不承诺内部对未使用 key 的淘汰策略或数量上限**（调用方须用有界语义 key），内部内存管理策略保持为实现自由。
  - **更新清单序列化（1 项）**：`update.EncodeManifestJSON(m Manifest) ([]byte, error)`：两空格缩进 JSON + 末尾换行（含 `Signature` 字段，用于落盘/传输 `appcast.json`）；GoDoc 明确其不是签名输入（签名与验签输入由 `CanonicalBytes`/`SignManifest`/`VerifyManifest` 决定）。
  - **表单模态子引擎句柄（1 项）**：`(*FormModalHandle).Engine() *ui.Engine`（nil/零值句柄返回 `nil`，弹窗关闭/结束时子引擎自动关闭；常规业务状态应通过 `FormModalOptions.View` 的信号绑定）。
- **实验区清零（该批次时点）与机制保留**：在该批收口合入 `main`（提交 `2d287ec`）时，公开包 `kite`/`ui`/`update` 曾无任何 GoDoc 首行 `Experimental:` 标注，`apidump` 统计的 916 个公开导出符号 100% 进入 G8。此后 `main` 又新增了标 `Experimental:` 的 `TableMulti` 与 `(*Node).CopyText` 两个实验接口（当前总导出 918，G8 保持 **916** 不变），用于在正式纳入 G8 前验证多选与行复制契约。`api.mdx` 保留 `## 实验区（Experimental API）` 小节与原有锚点 `#实验区experimental-api`（避免既有深链失效），当无任何 `Experimental:` 符号时生成脚本输出说明段落而不渲染空表；未来新能力仍可用 `Experimental:` 标注演进，成熟后再纳入 G8。
- **兼容与迁移**：相对 `v1.4.0` tag 的 G8 901 为纯增量扩充（仅移除 `Experimental:` 注释并收紧文字说明，无函数签名、默认值或运行时行为变化）。注意这些辅助接口在 **`v1.4.0` tag 中仍是 `Experimental:`**（G8 901）：只有依赖 `v1.4.0` 之后 `main`（或下一正式 minor 发布后的 tag）才获得对它们的 G8 稳定承诺。若 `main` 上新增任何 `Experimental:` 符号，G8 仍自动排除并列入实验区。
- **同批新增实验接口与非破坏性修复（`main`，G8 保持 916 不变）**：新增 `TableMulti`（多选虚拟表格，复用 `Table` 表头/列宽/排序/虚拟化）与 `(*Node).CopyText`（覆盖 `List`/`Table`/`Tree` 行复制文本格式），两者均标 `Experimental:`；既有 `List`/`Table`/`Tree` 增加数据容器行选区复制（非文本焦点下的 `Cmd/Ctrl+C` 与 `MenuActionCopy`）以及多选容器 `Cmd/Ctrl+A`/`MenuActionSelectAll` 全选支持（向后兼容增量行为，不抢文本输入与静态文本选区的复制；文本控件既有菜单命令语义不变）。同时修复 `Engine.ContextMenuAt` 原先只搜索 `e.root` 导致 `Dialog`/`Popover` 内 `.ContextMenu` 无法命中的缺陷（现先搜 `overlayLayer` 再回退 `e.root`，签名不变），并已在 RepoLens 分支清理 `TreeMulti` 右键菜单「复制选中分支名」落地验证。

### `RichText` 拖选与滚动手感第二批（`main`，未打 tag）

第一批合入后，第二批已在 `main` 落地（同样未打新 tag；最新正式 tag 仍为 `v1.4.0`）：

- **既有 G8 方法 `(*Node).Selectable` 的行为扩展（签名零变更，G8 仍为 916）**：`Selectable` 原先只作用于 `Text`/`Wrap`，`main` 起同样支持 `RichText` 跨 Span 只读拖选复制（`Cmd/Ctrl+A`、`Cmd/Ctrl+C`、`MenuActionCopy`、Shift 扩展、双击选词/三击全选、源文本 `\n` 与空格精确保留）。`Selectable` 的函数签名未改变，因此 G8 冻结基线项无变化（G8 比对只看签名与集合，不枚举组件接收新 `kind` 的兼容行为增量）。相对 `v1.4.0` tag 的语义差异仅在「向 RichText 调用 `.Selectable()`」这一原先忽略的新用法上：原先非 RichText 的 `Text`/`Wrap` 调用逐字不变，未调用 `.Selectable()` 的 RichText 链接/点击行为也完全不变。与链接共存契约：未拖出非空选区的链接点击照常触发；拖出非空选区不触发链接；含链接时 Tab 组焦点保留、无文本选区且无 Shift 时方向键切链接、有选区或按 Shift 时方向键调选区。新增行为由 `ui/rich_select_test.go` 与既有 `rich_link_test.go`/`rich_link_keyboard_test.go` 共同覆盖。
- **3 个新导出滚动方法标 `Experimental:` 单列（G8 保持 916，导出总数 918 → 921）**：
  - `(*Node).ScrollbarAutoHide(on ...bool) *Node`：`Scroll`/`HorizontalScroll` 叠加滚动条**默认闲置自动隐藏**（挂载初始态可见且不建定时器；首次滚动活动后约 800ms 无新输入即隐藏，拖拽滑块期间保持可见；隐藏时轨道不拦截鼠标）。传 `false` 固定常显并取消挂起隐藏定时器。
  - `(*Node).ScrollToSmooth(offset float64) *Node` 与 `(*Node).ScrollToXSmooth(offset float64) *Node`：约 220ms `easeOutCubic` 平滑滚动（后者限横向 `Scroll`/`Tabs`），与立即到位的 `ScrollTo`/`ScrollToX` 并存不破坏其即时语义；支持中途重定向从当前屏幕位置平滑续接、`markProgrammaticScroll` 触控板惯性尾抑制、`ReduceMotion` 开启时立即到位零定时器（`SetReduceMotion(true)` 中途开启立即对齐终点并停泵）、滚轮/滚动条拖拽/即时 `ScrollTo` 中断平滑动画，收敛/取消后帧定时器与帧回调清零（`Engine.Close` 亦清理）。
  - G8 冻结基线 `website/scripts/api-freeze.json` 保持 **916** 未改动；三个新方法因 `Experimental:` 单列在 [API 参考 · 实验区](/api/#实验区experimental-api)，G5 反向覆盖要求全部 **921** 个导出符号 0 缺失。源码对应 `ui/scroll_motion_test.go` 覆盖虚拟时钟插值/重定向、真实时钟泵收敛停表、Reduce Motion 两条路径、滚轮反向中断、关闭清理与滚动条隐藏/重显/拖拽保持/固定常显。
- **仍未实现的边界（如实记录）**：橡皮筋回弹、鼠标滚轮物理惯性自绘曲线、`CVDisplayLink` 锁相、`RichText` 行内图片与跨控件连续选区仍未实现；本批没有改动 `RichText` 的 `Span` 结构或 `TextMeasurer` 接口。

## 本版验证与全量实机证据矩阵（`TEST.md` §8.1 四态）

> 2026-12-26 未发布 `main` 增量矩阵补充：RichText `.Selectable()` 拖选与滚动容器原生手感批次为 `通过`（`CGO_ENABLED=0 go build/vet/test ./... -count=1`、`-race` 三包、三平台交叉构建、`gofmt` 全通过；虚拟与真实时钟平滑泵收敛/中断/ReduceMotion 清零验证通过；`Scrollbar` 隐藏检查与 `SetReduceMotion` 对齐破坏性变异自检如期失败；`npm run doc:check` 完整通过：自测 23/23、G5 反向覆盖 921 缺失 0、G8 基线 916 不变、代码块 127 段中 126 实编译 + 1 `no-compile`、`astro check` 0 errors、57 页构建、5782 链接与锚点 0 缺失、sitemap/robots 通过）。原生窗口肉眼平滑观感与鼠标拖动手感人工验收未单独执行，标 `未执行`。

验证环境基线：开发机 macOS 27.2.1 arm64（Apple M1 Pro）、Go 1.25.12、Node 22.22.2、Bun 1.4.2；当前 CI 必需 `go` job 在 GitHub 托管 `macos-15-intel`（原生 x86_64 macOS 15）执行，非阻断 `go-arm64` 在 `macos-latest`（arm64）执行，`docs` job 在 `ubuntu-latest` 执行。日期：2026-12-24（v1.0.0） / 2026-12-25（v1.1.0 增量、v1.1.1 patch） / 2026-12-26（v1.2.0 minor 与 CI 覆盖调整，后续重跑以 `.plans/archive/v1-1-0-grid-layout.md`、`.plans/archive/post-1-0-production-hardening.md`、`.plans/archive/v1-0-0-final.md`、`.plans/archive/v1-1-1-release.md`、`.plans/archive/v1-2-0-release.md` 与 CI run 为准）。

| 矩阵项 | 状态 | 证据、命令与路径 / 阻塞原因 |
| --- | --- | --- |
| v1.1.1 生命周期一致性（跨线程 `Invalidate` 合帧、隐藏窗口不绘制补帧、空闲 0 绘制 0 唤醒） | `通过` | `internal/macos/lifecycle_conformance_test.go` 主线程子进程测试（修复前 400 次跨线程 `Invalidate` → 400 次 `OnWake`，修复后约 1 次唤醒 2 次绘制）；`perfprobe` 8 个独立子进程实测空闲 1s 0 绘制 0 唤醒、CPU 增量中位 1.49 ms/s |
| v1.1.1 CoreText `lineCache` LRU 修复与基准 | `通过` | RED→GREEN：`TestLineFor500DistinctStringsStaysWarm` 修复前 500/500 CTLine 指针重建 → 修后 0；`lru_test.go` 与 `-race` 并发测试；安静机器串行 `-count=5`：distinct=500 9.08 ms/17,497 allocs → 19.8 µs/0 allocs、distinct=1200 21.95 ms/41,991 allocs → 47.0 µs/0 allocs、`PaintSceneTreeScale` 2000 节点 10.31 ms → 4.15 ms（见 [性能基线](/docs/performance/)） |
| v1.1.1 真实应用 RepoLens 与自动更新闭环 | `通过` | `apps/repolens` import 边界门禁、真实 `kite build` 打包与主线程 NSWindow 冒烟；`updsvc` E2E 用真实 Ed25519 签名 appcast + SHA256 + codesign 完成 `1.0.0 → 1.1.0` 切换（helper 重启活过 5s grace、`codesign --verify --deep --strict` 通过）与坏版本 `1.2.0` 自动回滚到 `1.0.0`（零 PATH shim） |
| v1.1.1 文档站容器验证（默认回退与显式 `KITE_SITE_URL` 两模式） | `通过`（运行层与参数契约）；原版纯在线 `RUN bun install` `失败`（本机网络） | 容器内 `node:22` 真实 `npm run build` + `nginx:1.27-alpine` 运行层，`docker compose up --no-build --wait` 均 `healthy`，路由 200/404、`/_astro/` 缓存头、sitemap 55 `<loc>` 与 robots 精确匹配；纯在线安装因本机到 Cloudflare SJC body 流停滞与 `auth.docker.io` 超时未完成，详见 `website/README.md` 验证记录 |
| v1.1.1 目录布局与文档门禁（`checkRepoLayout`） | `通过` | 门禁自测 23 pass / 0 fail（正例、6 类反例、`runDocChecks` 集成反例、`.gitignore` 本地忽略目录反例）；真实仓库发现旧 `AGENTS.md` 路径 RED 后修复转绿；目录地图 15 项、目录树 24 项 |
| v1.2.0 正式发布（PR #23 → squash 合并 → main CI 双绿 → tag/Release） | `通过` | PR #23（分支 `chore/v1.2.0-release`，提交 `1a7879276d8c2646263e38957c272bac29d92b8f`）CI run [`51886089413`](https://github.com/amuluze/kite/actions/runs/51886089413)（`docs` job `160416490090` 45s、`go` job `160416489806` 2m54s）双绿后合并为 `25293fc5d3a51767a91aaefc84fff12cd2e21521`；`main` CI run [`51886440355`](https://github.com/amuluze/kite/actions/runs/51886440355) 首轮 `go` 在既有概率停车测试 `TestNewAppRejectsBackgroundOSThread` 偶发失败后原地重跑 `go`（job `160418626934` 3m27s）与 `docs`（job `160418628608` 41s）双绿，check-runs 最新均 `success` 后发布 annotated tag `v1.2.0`（tag object `50b261189ec0f3ea3e2f799423e3489ceb1e8269`，API peel 至合并提交）与公开源码正式 Release [Kite v1.2.0](https://github.com/amuluze/kite/releases/tag/v1.2.0)（REST ID `497979304`，`publishedAt=2026-12-26T02:59:56Z`、`draft=false`、`prerelease=false`、`assets=0`，`/releases/latest` 指向 `v1.2.0`，源码归档 HTTP 200）；tag 触发 Release workflow run [`51887147373`](https://github.com/amuluze/kite/actions/runs/51887147373) 全绿：`preflight` 7s、`dry-run` 1m18s，`build-signed` 按设计 skipped |
| v1.2.0 准备：Experimental 转正与 G8 基线（809 → 817） | `通过` | `ui/{splitter,radio,formfield}.go` 移除 8 个符号 GoDoc `Experimental:`；`api-freeze.json` 恰新增 8 项（FormField/RadioGroup/Splitter/Title/FieldError/FieldHelp/MinPane/RadioDirection、0 删除 0 变更）；G8 与 G5 门禁通过、`api.mdx` 重生成 |
| v1.3.0 正式发布（PR #28 → squash 合并 → main CI 必需双绿 → tag/Release/release.yml） | `通过` | PR #28（分支 `chore/v1.3.0-release`，提交 `6668cbc3edbd701bdc3f8eee9930289e259baf56`）CI run [`51892723392`](https://github.com/amuluze/kite/actions/runs/51892723392)（`docs` 50s、`go` 3m10s）双绿后 squash 合并为 `2843e6d90209d721765a1c21cb75170c9eaa29e2`；`main` CI run [`51893101599`](https://github.com/amuluze/kite/actions/runs/51893101599)（`docs` 37s、`go` 4m48s，单轮）最新 `go`/`docs` check-runs 均 `completed/success` 后发布 annotated tag `v1.3.0`（tag object `ae35b657319dcc5aca8c5ad6f0ef1fc1c1f272a3`，API peel 至 `2843e6d`）与公开源码正式 Release [Kite v1.3.0](https://github.com/amuluze/kite/releases/tag/v1.3.0)（REST ID `498021025`，`publishedAt=2026-12-26T04:01:43Z`、`draft=false`、`prerelease=false`、`assets=0`，`/releases/latest` 指向 `v1.3.0`，源码归档 HTTP 200）；tag 触发 Release workflow run [`51893633052`](https://github.com/amuluze/kite/actions/runs/51893633052) 结论 `success`：`preflight` 6s、`dry-run` 2m4s，`build-signed` 按设计 `skipped` |
| v1.3.0 准备：Table/Tree/Combobox 与弹层转正（G8 817 → 866）与 Toast 语义色条 | `通过` | `ui/{table,tree,combobox,dialog,popover,toast,tooltip}.go` 移除目标符号 `Experimental:`；`api-freeze.json` 恰新增 49 项（9 类型 + 5 函数 + 12 方法 + 23 字段），既有 817 项 0 删除 0 变更；`ui/toast_test.go` `TestToastKindSemanticTokens` 先 RED（`toastKindToken(1)=ThemeAccent`，want `ThemeSuccess`）后 GREEN；本地 `CGO_ENABLED=0 go build/vet/test ./...`、`-race ./ui ./update ./apps/repolens/internal/appui`、三平台交叉构建与 `website/` 完整 `npm run doc:check` 全部退出 0（详见 `website/README.md` 验证记录） |
| v1.4.0 版本内容：DateInput、Monospace 与 UpdatePrompt 转正（G8 866 → 901） | `通过` | `ui/{dateinput,style,text,paint}.go` 与 `update/prompt.go` 移除目标符号及 `OpTextMono` 的 `Experimental:` 注释（共 8 处类型/函数/方法注释段 + 1 处常量尾注）；`api-freeze.json` 由 866 恰新增 35 项（4 类型 + 3 函数 + 1 方法 + 27 字段），既有 866 项 0 删除 0 变更；`api.mdx` 生成对账与 G5/G8 门禁通过；本地 `CGO_ENABLED=0 go build/vet/test ./... -count=1`、`-race ./ui ./update ./apps/repolens/internal/appui`、三平台交叉构建与完整 `npm run doc:check` 全部退出 0（详见 `website/README.md` 验证记录） |
| v1.4.0 正式发布（PR #31 → squash 合并 → main CI 必需双绿 → tag/Release/release.yml） | `通过` | PR #31（分支 `chore/v1.4.0-release`，提交 `db631265f8eaab652b1390d7dc7daf2e2b052186`）CI run [`51906630587`](https://github.com/amuluze/kite/actions/runs/51906630587)（`docs` 51s、`go` 4m49s）双绿后 squash 合并为 `b0f06434dc3ceeee66ba6bfeedc80a43e9b43eb8`；`main` CI run [`51907176164`](https://github.com/amuluze/kite/actions/runs/51907176164)（`docs` 44s、`go` 5m06s，单轮）最新 `go`/`docs` check-runs 均 `completed/success` 后发布 annotated tag `v1.4.0`（tag object `f409023eec9dab154ffb02454a2a209204ef9721`，API peel 至 `b0f0643`）与公开源码正式 Release [Kite v1.4.0](https://github.com/amuluze/kite/releases/tag/v1.4.0)（REST ID `498108061`，`publishedAt=2026-12-26T06:16:18Z`、`draft=false`、`prerelease=false`、`assets=0`，`/releases/latest` 指向 `v1.4.0`，源码归档 HTTP 200）；tag 触发 Release workflow run [`51907762886`](https://github.com/amuluze/kite/actions/runs/51907762886) 结论 `success`：`preflight` 7s、`dry-run` 1m32s，`build-signed` 按设计 `skipped` |
| `v1.4.0` 之后（`main`）：剩余辅助接口全部转正（G8 901 → 916，Experimental 清零） | `通过` | 12 处 GoDoc 移除 `Experimental:` 并按收敛结论补充边界契约；`api-freeze.json` 由 901 恰新增 15 项（1 类型 + 3 字段 + 1 函数 + 10 方法），既有 901 项 0 删除 0 变更；`apidump` 916 个公开导出符号与 G8 916 完全相等（0 个未冻结导出）；`generate-api-reference.mjs` 支持 0 实验区时输出说明并保留 `#实验区experimental-api` 锚点，生成 `api.mdx` 通过 G5/G8 与链接锚点扫描；本地 `CGO_ENABLED=0 go build/vet/test ./... -count=1`、`-race ./ui ./update ./apps/repolens/internal/appui`、三平台交叉构建与完整 `npm run doc:check` 全部退出 0（详见 `website/README.md` 验证记录） |
| `v1.4.0` 之后（`main`）：数据控件包（`TableMulti`/`CopyText` 实验区新增 + 数据选区复制 + `ContextMenuAt` 浮层修复） | `通过` | `TableMulti` 与 `CopyText` 标 `Experimental:`（`apidump` 总导出 918，G8 冻结基线保持 **916** 不变，既有 916 项 0 删除 0 变更）；`ui/table_multi_test.go`、`ui/data_copy_test.go` 覆盖多选手势/键盘/排序映射/外部信号、TSV/label/自定义复制、让位规则、右键不改选区与 Dialog 浮层内 `ContextMenuAt`；破坏性自检（改错 `\t`/`\n` 分隔符）确认测试变红后恢复通过；RepoLens `TestCleanupBranchesMultiSelectConfirmAndDelete` 集成验证 `rl-cleanup-tree` 菜单复制（全量门禁与文档构建证据见归档计划 `.plans/archive/data-table-multi-copy.md`） |
| v1.2.0 准备：等宽字体与 ThemeSuccess/ThemeWarning | `通过` | `ui/monospace_test.go` + `internal/macos/text_mono_test.go`：等宽下 ASCII 单字宽一致、`OpTextMono` 发射与 Text/Wrap/TextInput/TextArea 布局/省略号/光标同源、`Texts()` 可读；CoreText `MeasureMonospace` 一致；Default/Dark 主题下 Success/Warning 颜色解析测试 |
| v1.2.0 准备：DateInput | `通过` | `ui/dateinput_test.go`：格式/闰日/范围/Required 校验、内联错误、Up/Down ±1 天夹取、外部同步、诊断零误报 |
| v1.2.0 准备：Table 可调列宽（Resizable/MinWidth） | `通过` | `ui/table_resize_test.go`：表头边界拖拽同步表头/单元格、相邻列补偿、MinWidth 夹取、非 Resizable/末列/排序/选中/滚动保持与诊断零误报 |
| v1.2.0 准备：TreeMulti 多选树 | `通过` | `ui/tree_multi_test.go`：普通/Cmd/Shift 选择、外部 `[]K` 同步、折叠裁剪不改外部值、键盘/展开收起/循环保护/泄漏回归 |
| v1.2.0 准备：update.UpdatePrompt 弹窗组件 | `通过` | `update/prompt_test.go`：各状态文案/按钮启禁、版本/进度/错误、OnInstall 失败显示、OnOpenSettings、Cancel、nil model、自定义文案/前缀、Dialog 开关与诊断零误报 |
| v1.2.0 准备：RepoLens 真实集成 | `通过` | `CGO_ENABLED=0 go test ./apps/repolens/... -count=1` 全部通过（gitsvc 日期过滤与 `DeleteBranch`、prefs `since_date`、appui Diff 等宽+`ThemeSuccess`/设置 `RadioGroup`/`DateInput` 日期过滤/表头拖拽列宽/`TreeMulti` 批量删除分支/`UpdatePromptView` 中文 `VersionText` 与诊断零误报；真实 git 临时仓库与 Tester 交互） |
| v1.1.0 `ui.Grid` 等宽网格布局与回归 | `通过` | `ui/grid_test.go` 7 个行为测试（列/行/部分行、Align/AlignSelf/Stretch、Percent/FillHeight、Justify 行分布、Show 动态占格、Scroll/无界 Scroll + Padding/Margin、非正列数 panic）；`CGO_ENABLED=0 go test ./ui -count=1` 与 `-race ./ui -run '^TestGrid'` 通过 |
| G8 公开 API 冻结基线门禁（808 → 809 有意增加 `ui.Grid`） | `通过` | `website/scripts/check-docs.mjs` 新增 `buildAPIFreezeSnapshot`/`checkAPIFreeze`/`--update-api-freeze` 与 2 个反例自测（门禁自测 19 pass / 0 fail）；反向覆盖 812 导出符号（缺失 0、豁免 0）、冻结基线 809 个非 Experimental 符号；`api.mdx` 由生成脚本更新为 988 条签名 |
| v1.1.1 正式发布（PR #20 → squash 合并 → main CI 双绿 → tag/Release） | `通过` | PR #20（分支 `chore/v1.1.1-release`，提交 `e5b359b1ba4bdd2c0e3cee240b4888ae38d0254d`）CI run [`51746192000`](https://github.com/amuluze/kite/actions/runs/51746192000) 双绿后合并为 `36fdd2b4ed764124dd4d220c94c6fc2aec3af6cc`；main CI run [`51747107481`](https://github.com/amuluze/kite/actions/runs/51747107481)（`docs` job `159971234008`、`go` job `159971234301`）双绿后发布 annotated tag `v1.1.1`（tag object `c2ebf3afed72b3c00632194edac859874eeec636`，API peel 至合并提交）与公开源码正式 Release [Kite v1.1.1](https://github.com/amuluze/kite/releases/tag/v1.1.1)（REST ID `497061828`，`publishedAt=2026-12-25T07:30:18Z`、`draft=false`、`prerelease=false`、`assets=0`，`/releases/latest` 指向 `v1.1.1`，源码归档 HTTP 200）；tag 触发 Release workflow run [`51747405802`](https://github.com/amuluze/kite/actions/runs/51747405802) 首次全绿：`preflight` 6s、`dry-run`（无证书 universal2 `kite build`+`kite dmg`+`lipo`/`codesign`/`hdiutil` 校验）1m33s，`build-signed` 按设计 skipped |
| v1.1.0 正式发布（PR #13 → squash 合并 → main CI 双绿 → tag/Release） | `通过` | PR #13 CI run [`51622020764`](https://github.com/amuluze/kite/actions/runs/51622020764) 双绿后合并为 `42904279acc57eecbcf13c8c419787defd4828d9`；main CI run [`51624374762`](https://github.com/amuluze/kite/actions/runs/51624374762) 双绿后发布 annotated tag `v1.1.0` 与公开源码正式 Release [Kite v1.1.0](https://github.com/amuluze/kite/releases/tag/v1.1.0)（REST ID `496359347`，`prerelease=false`、`assets=0`，`/releases/latest` 指向 `v1.1.0`）；tag 触发 Release workflow run [`51625790988`](https://github.com/amuluze/kite/actions/runs/51625790988) 防覆盖 preflight 按设计拒绝改写（`dry-run`/`build-signed` skipped） |
| 纯 Go 无 cgo 构建、vet、gofmt、AST `import "C"` 扫描、非 macOS 桩交叉 build | `通过` | `TestNoCgoImportsAST` 扫描全仓 >50 个 `.go` 文件 AST import；CI `go` job 同时保留 grep 与 AST 步骤；`CGO_ENABLED=0 go build/vet ./...` 与 darwin/arm64、linux/amd64、windows/amd64 交叉构建 |
| 并发 race（`./ui`、`./update` 与 RepoLens `appui`） | `通过`（本机实测） | 本机 arm64 已实测 `CGO_ENABLED=0 go test -race ./ui ./update ./apps/repolens/internal/appui` 通过；CI `go` 与 `go-arm64` job 竞态步骤已配置执行该命令（覆盖跨线程 git/更新投递回 UI 队列） |
| Ed25519 签名 canonical 编码与跨语言测试向量 | `通过` | 固定 RFC 8032 seed 由独立 Python 参考数学实现生成向量，Go 测试断言 canonical hex、消息 SHA-256 与确定性签名逐字节相等，见 [跨语言测试向量](/docs/updating/#跨语言测试向量) |
| 防降级/HTTPS/坏签名/`mandatory` 不绕签名/凭据与私钥权限 | `通过` | `update` 包单测（`ErrDowngrade`、`ErrUpToDate`、`ErrInvalidSignature`、`ErrInsecureURL`、`ErrKeyIDMismatch`、`ErrMinOSNotMet` 等）与 `updatetool` 0600 权限拒绝测试 |
| 下载流式 size/hash 核对、中断取消清理、ZIP/DMG 安全提取 | `通过` | `TestDownloadStreamsHashSizeProgressAndVerifies`、超限拒绝、慢流 `ctx` 取消无残留 `.part`、zip-slip/绝对路径/逃逸 symlink 拒绝；真实 `hdiutil` DMG 挂载用例 |
| 代码签名校验与 Team ID 比对 | `通过`（ad-hoc 本机链路与伪命令契约） | 本机真实 `codesign --force --deep --sign -` 构建签名包通过 `codesign --verify --deep --strict`，改一字节后签名验证失败；伪 `codesign`/`stapler`/`spctl` 测试证明 Team ID 不符先短路、票据验证不过不安装 |
| 本机 ad-hoc 更新成功、非零退出回滚、SIGKILL 崩溃回滚、原 PID 未退出超时保护 | `通过` | 真实编译多版本 `updatetestapp` 写入 `.app` 并 ad-hoc codesign：helper 实跑完成切换、存活 token 确认、故障包退出码 1 与 `SIGKILL` 崩溃后自动恢复 `.old-<nonce>` 备份并重启旧版（`install_live_darwin_test.go`）；旧 PID 超时未退出时目标 `version.txt` 不变 |
| 非 `.app`（`go run`/`go test`）与 symlink 逃逸拒绝更新 | `通过` | `InstallAndRelaunch` 返回 `ErrNotAppBundle`；`EvalSymlinks` 后不在 `<App>.app/Contents/MacOS` 一律拒绝 |
| Release CI 签名 `appcast.json` 与私钥隔离脚本契约 | `通过`（伪外部工具 + 真实 `updatetool`） | 提取 `release.yml` 实际 bash 块执行成功/注入失败路径：私钥 0600 临时文件删除、日志零密钥泄漏、`updatetool selftest` 配对通过、`appcast.json` 公钥验签及 size/sha256 与 zip 一致、已有资产 Release 拒绝覆盖（另补 0 资产源码 Release 首次 `upload` 与自定义 `APP_SLUG`/下游仓 URL 契约测试） |
| 文档反向符号覆盖（含接收者精确匹配） | `通过` | 798+ 导出符号（含新增诊断与 `update` 符号）在 `api.mdx`/组件页覆盖；allowlist 初始为空；同方法名不同接收者碰撞自测覆盖 |
| 文档 Go 代码块批量编译与 `examples/` Tester 测试 | `通过` | 全部非 `no-compile` 代码块在临时 module 实编译退出 0；`no-compile` 块均有原因并计入清单；`examples/counter` 与 `examples/gallery` 全部 `Tester` 测试通过 |
| 泄漏基线（`Show`/`Each` 500 轮、`Effect`/`OnCleanup` 销毁、原生菜单/窗口/图片缓存回归） | `通过`（确定性缩放循环） | `ui` `Diagnostics` 500 轮后 `Owners`/`Cleanups`/`MountedNodes` 与基线完全相等、`Engine.Close` 后清零；原生主线程 smoke：100 次菜单重建 tag 数 `2→2`、清空归 0，200 次真实 `NSWindow` 开关后 `windowStates`/`viewStates`/打开窗口列表全部回基线，图片缓存注入 160 张保持 64 上限 |
| 本机预览桌面/移动、亮/暗、Pagefind 搜索与 sitemap/robots | `通过` | 本地 `astro preview` + omp 托管 Chromium 实际操作页面控件：`html[data-theme]` 经主题 `<select>` 切 `dark` 并跨页保持、切回 `light`；`390×844` 移动视口菜单按钮可见；Pagefind 搜索弹窗输入 `UpdaterModel` 返回 2 条真实结果（API 参考与自动更新页）；截图 `/tmp/v100rc1-desktop-home.png`、`/tmp/v100rc1-dark-stability.png`、`/tmp/v100rc1-mobile-updating.png`、`/tmp/v100rc1-search-pagefind.png`（其中 `dark-stability` 与 `mobile-updating` 两张已用图像读取目检版式无误，另两张同批次截图留存于上述路径）。`sitemap.xml`/`robots.txt` 静态端点由 `check-sitemap.mjs` 校验通过，`KITE_SITE_URL` 注入域名已验证 |
| 本机 Developer ID 硬签 universal2 app + 签名 DMG（hardened runtime/timestamp/Team ID） | `通过` | 2026-12-24 实测 `kite build -universal -sign "Developer ID Application: wang jialong (4DWWF6YZRP)" -hardened-runtime -timestamp ...` 与 `kite dmg -sign ...`：`codesign --verify --deep --strict` 通过、`lipo -verify_arch arm64` 与 `x86_64` 通过、DMG `codesign --verify --strict` 与 `hdiutil verify` 通过、`TeamIdentifier=4DWWF6YZRP`、Runtime 12.0.0；`spctl -a -t exec` 报 `source=Unnotarized Developer ID`、`stapler validate` 无票据（预期，缺公证凭据） |
| 干净 macOS 12 与最新 macOS 带 quarantine DMG Gatekeeper 双击放行、离线公证 staple、Developer ID Team ID 不变更新 | `不可验证` | 阻塞条件：2026-12-24 复核本机 `security find-identity -v -p codesigning` 现有 1 个有效 `Developer ID Application: wang jialong (4DWWF6YZRP)`，但未发现 notarytool keychain profile 或 `~/.appstoreconnect/private_keys`，GitHub `release` Environment secrets 只读 API 返回 404，且无干净 macOS 12 机器。上项已通过本机硬签/验签，但 Apple 云端公证、staple 票据、Gatekeeper 放行与干净机实跑仍不可验证。未冒充通过；v0.8.0 公证产物声明按路线图同样为 `不可验证` |
| Intel 真机或 Rosetta 2 运行正式 universal2 签名包 | `不可验证`（实跑）；`通过`（交叉编译与本机签名产物架构） | `macos-15-intel` CI 原生 x86_64 测试与交叉编译 darwin/arm64 通过；2026-12-24 本机已产出 Developer ID 签名 universal2 app/DMG 且 `lipo -verify_arch arm64/x86_64` 通过，但未在 Intel 真机/Rosetta 2 实跑 |
| 至少两种输入法（含第三方/日/韩输入法、Emoji 面板）候选窗/重写/取消上屏/密码框人工矩阵 | `未执行`（人工项） | 需要人工在桌面会话切换具体输入法操作并截图记录；自动化已覆盖的 `replacementRange`/marked text/候选窗 `firstRectForCharacterRange` 非退化矩形见既有测试（不替代第三方输入法人工矩阵） |
| VoiceOver 逐控件朗读与自定义 AX 动作人工核验 | `未执行`（人工辅助功能权限项） | 需开启 VoiceOver 与辅助功能权限人工听读；`AXNode` 快照与 `posinset/setsize`/密码框属性有既有单测，不冒充 VoiceOver 朗读通过 |
| 外接多显示器拔插 frame 恢复、睡眠唤醒后 Retina 跨屏移动、真人跨应用剪贴板粘贴 | `未执行`（物理硬件/人工项） | 单显示器/虚拟机无热插拔外接显示器条件，睡眠唤醒与人工跨应用操作需人工执行；frame 恢复越界回退逻辑已有纯函数单测 |
| 2 小时连续实机运行与 Activity Monitor/footprint 曲线 | `未执行` | 2 小时连续桌面 soak 未在本轮实现会话内运行；上述 500 轮作用域循环与 200 次原生窗口开关 + 缓存上限是已通过的确定性替代证据，但不等价于 2 小时 soak |
| 正式签名旧版在干净账户内更新到 rc（含断网续下/取消）及发布后 `rc.1 → v1.0.0`（或 `rc.2`）正式端到端演练与故障包注入 | `未执行` | `v1.0.0-rc.1` 已发布；仍需 App Store Connect 公证凭据产出正式签名公证包并完成端到端更新/故障注入演练；本机 ad-hoc 链路故障注入回滚已 `通过` |

### 发布前人工 Checklist（发布人执行并记录日期/机器/结果）

下列项目是把最终 `v1.0.0` 标记为全证据达标前必须由发布人补齐或明确签字豁免的步骤（对应路线图 §3.8 退出条件）：

1. 确认本机 `Developer ID Application` 证书（2026-12-24 已有 1 个有效身份）并配置 App Store Connect API Key（本机未发现 notarytool keychain profile 或 `~/.appstoreconnect/private_keys`）与 GitHub `release` Environment 的公证/Ed25519 secrets（`UPDATE_ED25519_PRIVATE_KEY`/`UPDATE_ED25519_PUBLIC_KEY`）；手动触发 `release.yml` `workflow_dispatch` dry-run 确认绿。
2. 在 macOS 12 机器与最新 macOS（含 Intel 真机或 Apple Silicon Rosetta 2）下载测试 DMG（浏览器下载带 `com.apple.quarantine`）→ 双击 Gatekeeper 放行 → `xcrun stapler validate` 离线票据验证 → `spctl -a -t exec -vv` 通过 → 确认 arm64 与 x86_64 切片均实际运行。
3. 使用简体中文拼音 + 至少一种第三方（搜狗/鼠须管）+ 日文或韩文输入法之一 + Emoji 面板，逐项记录中英文切换、候选窗滚动/多行/缩放跟随、`replacementRange`、取消上屏、密码框不走 IME、焦点切换无残留 marked text（截图+日志存路径）。
4. 开启 VoiceOver（并授予辅助功能权限）逐项核验标签/值/选中/禁用/角色朗读、自定义 `Press`/`SetValue`/`Increment`/`Decrement`、虚拟列表位置朗读、动态 `Show` 通知、密码框不泄露明文。
5. 插拔外接显示器验证 `SaveWindowFrame`/`RestoreWindowFrame` 回退与恢复；合盖/睡眠唤醒后跨 Retina 与非 Retina 屏移动窗口与明暗切换；跨 Safari/备忘录/Terminal 双向复制粘贴文本与图片。
6. 运行 2 小时连续压力脚本（反复开关窗口 500 次 + `Show`/`Each` 切换 + `Async` 取消循环），记录活动监视器/`footprint` 首尾内存数值与 `Engine.Diagnostics`/`kite.NativeResourceStats` 基线对比。
7. 发布后使用旧正式签名包在干净测试账户内从固定 appcast URL 更新到 `v1.0.0`（或预发布 `v1.0.0-rc.2`），并人为注入损坏包（错误签名、错 size、启动即崩溃包）验证拒绝与自动回滚，确认 `codesign TeamIdentifier` 前后一致。
8. 未完成或未通过的非关键边界豁免项已由项目负责人于 2026-12-24 签字确认并逐条写入正式 `v1.0.0` Release Notes；任一必需项状态为 `失败` 时禁止发布 `v1.0.0`。

## v1.4.0 发布状态与豁免

- **已完成本地收口**：版本/文档更新为 `v1.4.0`；迁移表追加 `v1.4.0` 行并移除“未发布”标注；G8 冻结基线为 **901** 个非 Experimental 符号（由 866 显式新增 35 个转正项，0 删除/0 签名变更），相对 `v1.3.0` 为向后兼容 minor。
- **发布结果（2026-12-26）**：PR #31（分支 `chore/v1.4.0-release`，提交 `db631265f8eaab652b1390d7dc7daf2e2b052186`）CI run [`51906630587`](https://github.com/amuluze/kite/actions/runs/51906630587) `go`/`docs` 双绿后 squash 合并为 `b0f06434dc3ceeee66ba6bfeedc80a43e9b43eb8`；该合并提交 `main` CI run [`51907176164`](https://github.com/amuluze/kite/actions/runs/51907176164)（`go` job `160483854656` 5m06s、`docs` job `160483854336` 44s，单轮无重跑）最新 `go`/`docs` check-runs 均 `completed/success` 后发布 annotated tag `v1.4.0`（tag object `f409023eec9dab154ffb02454a2a209204ef9721`，API peel 至合并提交）与公开源码正式 Release [Kite v1.4.0](https://github.com/amuluze/kite/releases/tag/v1.4.0)（REST ID `498108061`，`publishedAt=2026-12-26T06:16:18Z`、`draft=false`、`prerelease=false`、`assets=0`，`/releases/latest` 指向 `v1.4.0`，源码归档 HTTP 200）；tag 触发 Release workflow run [`51907762886`](https://github.com/amuluze/kite/actions/runs/51907762886) 全绿：`preflight` job `160485741434` 7s、`dry-run` job `160485816693` 1m32s（无证书 universal2 `kite build`+`kite dmg`+lipo/codesign/hdiutil 校验），`build-signed` job `160486363019` 按设计 `skipped`（`KITE_SIGNED_RELEASE` 未启用）。
- **沿用豁免**：项目负责人 2026-12-24 签字豁免的 `不可验证`/`未执行` 非关键边界继续适用于 `v1.4.0`（未新增豁免范围、四态不变，已写入 `v1.4.0` Release Notes）。

## v1.3.0 发布状态与豁免

- **已完成本地收口**：版本/文档更新为 `v1.3.0`；迁移表追加 `v1.3.0` 行并移除“未发布”标注；G8 冻结基线为 **866** 个非 Experimental 符号（由 817 显式新增 49 个转正项，0 删除/0 签名变更），相对 `v1.2.0` 为向后兼容 minor。
- **发布结果（2026-12-26）**：PR #28（分支 `chore/v1.3.0-release`，提交 `6668cbc3edbd701bdc3f8eee9930289e259baf56`）CI run [`51892723392`](https://github.com/amuluze/kite/actions/runs/51892723392) `go`/`docs` 双绿后 squash 合并为 `2843e6d90209d721765a1c21cb75170c9eaa29e2`；该合并提交 `main` CI run [`51893101599`](https://github.com/amuluze/kite/actions/runs/51893101599)（`go` job `160438893086` 4m48s、`docs` job `160438893181` 37s，单轮无重跑）最新 `go`/`docs` check-runs 均 `completed/success` 后发布 annotated tag `v1.3.0`（tag object `ae35b657319dcc5aca8c5ad6f0ef1fc1c1f272a3`，API peel 至合并提交）与公开源码正式 Release [Kite v1.3.0](https://github.com/amuluze/kite/releases/tag/v1.3.0)（REST ID `498021025`，`publishedAt=2026-12-26T04:01:43Z`、`draft=false`、`prerelease=false`、`assets=0`，`/releases/latest` 指向 `v1.3.0`，源码归档 HTTP 200）；tag 触发 Release workflow run [`51893633052`](https://github.com/amuluze/kite/actions/runs/51893633052) 全绿：`preflight` job `160440611569` 6s、`dry-run` job `160440671859` 2m4s（无证书 universal2 `kite build`+`kite dmg`+lipo/codesign/hdiutil 校验），`build-signed` job `160441410821` 按设计 `skipped`（`KITE_SIGNED_RELEASE` 未启用）。
- **沿用豁免**：项目负责人 2026-12-24 签字豁免的 `不可验证`/`未执行` 非关键边界继续适用于 `v1.3.0`（未新增豁免范围、四态不变，已写入 `v1.3.0` Release Notes）。

## v1.2.0 发布状态与豁免

- **已完成本地收口**：版本/文档更新为 `v1.2.0`；迁移表追加 `v1.2.0` 行并移除“未发布”标注；G8 冻结基线为 **817** 个非 Experimental 符号（由 809 显式新增 8 个转正符号，无删除/签名变更），相对 `v1.1.1` 为向后兼容 minor。
- **发布结果（2026-12-26）**：PR #23（分支 `chore/v1.2.0-release`，提交 `1a7879276d8c2646263e38957c272bac29d92b8f`）CI run [`51886089413`](https://github.com/amuluze/kite/actions/runs/51886089413) `go`/`docs` 双绿后 squash 合并为 `25293fc5d3a51767a91aaefc84fff12cd2e21521`；该合并提交 `main` CI run [`51886440355`](https://github.com/amuluze/kite/actions/runs/51886440355)（首轮 `go` 在既有 `TestNewAppRejectsBackgroundOSThread` 偶发失败后原地重跑，`go` job `160418626934` 3m27s / `docs` job `160418628608` 41s）双绿且最新 check-runs 为 `success` 后发布 annotated tag `v1.2.0`（tag object `50b261189ec0f3ea3e2f799423e3489ceb1e8269`，API peel 至合并提交）与公开源码正式 Release [Kite v1.2.0](https://github.com/amuluze/kite/releases/tag/v1.2.0)（REST ID `497979304`，`publishedAt=2026-12-26T02:59:56Z`、`draft=false`、`prerelease=false`、`assets=0`，`/releases/latest` 指向 `v1.2.0`，源码归档 HTTP 200）；tag 触发的 Release workflow run [`51887147373`](https://github.com/amuluze/kite/actions/runs/51887147373) 结论 `success`：`preflight` 成功（7s）、`dry-run` 成功（1m18s，无证书 universal2 app+DMG 构建与 `lipo`/`codesign`/`hdiutil` 校验）、`build-signed` 按设计 skipped（`KITE_SIGNED_RELEASE` 未启用）。项目负责人 2026-12-24 签字豁免的 `不可验证`/`未执行` 非关键边界继续适用于 `v1.2.0`（未新增豁免范围、四态不变，已写入 `v1.2.0` Release Notes）。
- **沿用豁免**：项目负责人 2026-12-24 签字豁免的 `不可验证`/`未执行` 非关键边界继续适用于 `v1.2.0`（未新增豁免范围、四态不变，已写入 `v1.2.0` Release Notes）。

## v1.1.1 发布状态与豁免

- **已完成本地收口**：版本/文档更新为 `v1.1.1`；迁移表追加 `v1.1.1` 行并移除“未发布”标注；G8 冻结基线保持 809 个非 Experimental 符号不变（无稳定导出签名增删改），相对 `v1.1.0` 为向后兼容 patch。
- **发布结果（2026-12-25）**：PR #20（分支 `chore/v1.1.1-release`，提交 `e5b359b1ba4bdd2c0e3cee240b4888ae38d0254d`）CI run [`51746192000`](https://github.com/amuluze/kite/actions/runs/51746192000) 双绿后 squash 合并为 `36fdd2b4ed764124dd4d220c94c6fc2aec3af6cc`；该合并提交 `main` CI run [`51747107481`](https://github.com/amuluze/kite/actions/runs/51747107481)（`docs` job `159971234008` 46s、`go` job `159971234301` 1m39s）双绿后发布 annotated tag `v1.1.1`（tag object `c2ebf3afed72b3c00632194edac859874eeec636`，API peel 至合并提交）与公开源码正式 Release [Kite v1.1.1](https://github.com/amuluze/kite/releases/tag/v1.1.1)（REST ID `497061828`，`publishedAt=2026-12-25T07:30:18Z`、`draft=false`、`prerelease=false`、`assets=0`，`/releases/latest` 指向 `v1.1.1`，源码归档 HTTP 200）；tag 触发的 Release workflow run [`51747405802`](https://github.com/amuluze/kite/actions/runs/51747405802) 首次全绿：`preflight` 成功（6s，验证 semver/ancestry/README 当前版本/CI 双绿/非覆盖）、`dry-run` 成功（1m33s，无证书 universal2 app+DMG 构建与 `lipo`/`codesign`/`hdiutil` 校验）、`build-signed` 按设计 skipped（框架源码 Release 未启用 `KITE_SIGNED_RELEASE`）。项目负责人 2026-12-24 签字豁免的 `不可验证`/`未执行` 非关键边界继续适用于 `v1.1.1`（未新增豁免范围、四态不变，已写入 `v1.1.1` Release Notes）。
- **沿用豁免**：项目负责人 2026-12-24 签字豁免的 `不可验证`/`未执行` 非关键边界继续适用于 `v1.1.1`（未新增豁免范围、四态不变，已写入 `v1.1.1` Release Notes）。

## v1.1.0 发布状态与豁免

- **已完成本地收口**：版本/示例/文档更新为 `v1.1.0`；新增 `ui.Grid` 与组件页/布局指南，`api.mdx` 重新生成，G8 冻结基线有意从 808 更新为 809 个非 Experimental 符号（仅新增 `ui.Grid`）；迁移表追加 `v1.1.0` 行，相对 `v1.0.0` 无破坏性导出签名变化。
- **发布结果（2026-12-24/25）**：PR #13（分支 `feat/v1.1.0-grid-release`，提交 `6e874b00f7e7c81a075cb4925e2b324407adb5e5`）CI run [`51622020764`](https://github.com/amuluze/kite/actions/runs/51622020764) `go`（job `159559957130`）/`docs`（job `159559957628`）双绿后 squash 合并为 `42904279acc57eecbcf13c8c419787defd4828d9`；该合并提交 `main` CI run [`51624374762`](https://github.com/amuluze/kite/actions/runs/51624374762) `docs`（job `159567863555`）/`go`（job `159567864040`）双绿后发布 annotated tag `v1.1.0`（tag object `9732eadefdd8c07849725cc9616e600cae3fba0b`，API peel 至合并提交）与公开源码正式 Release [Kite v1.1.0](https://github.com/amuluze/kite/releases/tag/v1.1.0)（REST ID `496359347`，`prerelease=false`、`draft=false`、`assets=0`，`/releases/latest` 指向 `v1.1.0`，源码归档 HTTP 200）；tag 触发的 Release workflow run [`51625790988`](https://github.com/amuluze/kite/actions/runs/51625790988) 在 `preflight` 按设计以「Release v1.1.0 already exists; refusing to overwrite published release assets」拒绝改写（`dry-run`/`build-signed` 均 `skipped`，未触碰 secrets、未上传资产）。项目负责人 2026-12-24 签字豁免的 `不可验证`/`未执行` 非关键边界继续适用于 `v1.1.0`（未新增豁免范围、四态不变，已写入 `v1.1.0` Release Notes）。

## v1.0.0 发布状态与豁免

- **已完成本地收口**：版本/示例/文档更新为 `v1.0.0`；迁移表追加 `v1.0.0` 行（相对 `v1.0.0-rc.1` 无导出签名变化）；`v1.0.0` API 冻结承诺与 1.0 后 semver 规则转正；证据矩阵与阻塞条件刷新。
- **已签字豁免（2026-12-24，项目负责人）**：正式 Developer ID 公证签名产物与 Gatekeeper/干净 macOS 12/最新 macOS/Rosetta 2 实机（缺 App Store Connect 公证凭据与 `release` Environment secrets）、人工 IME/VoiceOver/多屏/2 小时 soak 矩阵、`rc.1 → v1.0.0` 正式签名更新与故障包注入演练；豁免不改变四态，已逐条写入 `v1.0.0` Release Notes，后续具备凭据/环境时补测。
- **发布结果（2026-12-24）**：PR #12（分支 `feat/v1.0.0-final`，提交 `d853746626d4ae9d3bd1b88801b784bd47b7fc34`）CI run [`51611672452`](https://github.com/amuluze/kite/actions/runs/51611672452) `go`（job `159525224820`）/`docs`（job `159525225371`）双绿后 squash 合并为 `794845cbddff7ac8567714dcf469e4ca47b76d53`；该合并提交的 `main` CI run [`51613262928`](https://github.com/amuluze/kite/actions/runs/51613262928) `docs`（job `159530560180`）/`go`（job `159530560612`）双绿后发布 annotated tag `v1.0.0`（tag object `37007956e1e43ad533e67a320b931d79e69b18a7`，API peel 至合并提交）与公开源码正式 Release [Kite v1.0.0](https://github.com/amuluze/kite/releases/tag/v1.0.0)（ID `496287886`，`prerelease=false`、`draft=false`、`assets=0`，`/releases/latest` 指向 `v1.0.0`，源码归档 `HTTP 200`）；tag 触发的 Release workflow run [`51614823227`](https://github.com/amuluze/kite/actions/runs/51614823227) 在 `preflight` 按设计以「Release v1.0.0 already exists; refusing to overwrite published release assets」拒绝改写已存在的 Release（`dry-run`/`build-signed` 均 `skipped`，未触碰 secrets、未上传资产）。任一必需项为 `失败` 时禁止发布 `v1.0.0`。

## 用户豁免与当前边界声明位置

截至 `v1.0.0`、`v1.1.0`、`v1.1.1`、`v1.2.0`、`v1.3.0` 与 `v1.4.0`，上述未验证的人工/证书/硬件矩阵项属于 `不可验证` 或 `未执行`（**没有任何必需项处于 `失败` 状态**）。项目负责人已于 2026-12-24 明确签字豁免上述全部非关键边界，豁免不改变四态并已逐条写入正式 `v1.0.0`、`v1.1.0`、`v1.1.1`、`v1.2.0`、`v1.3.0` 与 `v1.4.0` Release Notes；仓库根 `README.md` 的「当前边界」一节原样列出这些边界声明，绝不藏进脚注或把未执行写成通过。
