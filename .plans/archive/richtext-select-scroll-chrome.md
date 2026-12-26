# 第二批：RichText 拖选复制与滚动容器原生手感

> 状态: done
> task-id: richtext-select-scroll-chrome
> 基线: `main` `26d32fac6fa1b46bed0dbf66b6f52fb418afc6e0`（G8 冻结基线 **916**，第一批 `TableMulti`/`CopyText` 仍为 `Experimental:`）

## 目标与范围

用户指定第二批（不打 tag、不发布 `v1.5.0`）：在合入 `main` 前完成 `RichText` 拖选/复制与滚动容器原生手感（平滑 `ScrollTo` + 闲置滚动条自动隐藏 + Reduce Motion 感知），全部走 `ui` `NewTester` + 手动虚拟时钟确定性验证。不实现橡皮筋回弹、不做鼠标滚轮物理惯性、不做 `RichText` 行内图片（README「当前边界」同步收窄已交付的边界说明）。

### 1. `RichText` 拖选与复制（复用 `.Selectable()` 链式入口）
- `(*Node).Selectable(on ...bool)` 扩展接受 `kindRichText`（对 `Text`/`Wrap` 既有行为与 Tab 链位置不变）；`RichText` 开 `.Selectable()` 后：
  - **索引与映射**：在 `richItem`/`richRun` 上记录精确源 rune 索引（`richParagraphs` 遍历 span 文本时累计全局 rune 游标 `srcPos`，跳过 `\n` 时游标 +1，因此软换行丢弃的行尾空格与段落换行符都保留在源 rune 序列里；`makeRichLine` 写 `run.srcStart = items[i].srcIdx`，省略号 run 写 `srcStart: -1` 不参与命中/高亮）。抽公共行几何函数供 `richPlacedRuns` 与 `richSelectionLines` 共用（避免 x/y 对齐逻辑两份）。
  - **鼠标**：可命中条件 `interactive()` 纳入 `(kindRichText && textSelectable)`；光标命中非链接区为 `CursorIBeam`、链接区仍为 `CursorPointingHand`。单击开始选择并 `setFocused(hit)`（无链接 RichText 的 `focusable()` 仍不含 RichText，不进 Tab 链；有链接 RichText 保持既有 Tab 链进组行为）。单击无拖拽链接仍在 `mouseUp` 触发 `OnClick`/`URL`；从链接上拖出非空文本选区（或拖离链接再回来但有非空选区）则不触发链接点击并取消链接按压高亮。Shift+Click 扩选、双击选词（`wordSpanAtRunes`）、三连击全选与静态 `Text` 一致；拖拽期间用现有 `e.roSelDrag` 跟踪（索引计算抽小助手按 `kindRichText` 分派）。
  - **绘制**：`paintRichText` 在 `OpClip` 之后、字形绘制之前输出半透明 `Accent.WithAlpha(0.25)` 高亮矩形（按每行每个可见非省略 run 与选区 `[a,b)` 的交集计算 x1/x2，忽略跨行省略号 run）；有非空文本选区或 `linkFocusIdx < 0`（非链接处点击后）不画链接焦点框。
  - **键盘**：`HandleKey` `case kindRichText` 先调 `richSelectKey`：支持 `Cmd/Ctrl+A`（全选源文本 `0..len(runes)`，与 `Wrap` `MaxLines` 省略时全选行为一致）、`Cmd/Ctrl+C`（复制源 rune 切片 `string(runes[a:b])`，保留换行符与软换行空格，非选中点触发链接逻辑）、`Escape`（清空选区；无链接时取消焦点）；`Left`/`Right`/`Home`/`End`（含 Shift）在「按住 Shift / 已有非空选区 / 节点无链接」时扩展或收拢文本选区，其余情况返回 `false` 继续走原有链接导航（有链接、无选区、无 Shift 的纯键盘用户完全不受影响）。`MenuActionCopy` 在焦点为可选 `RichText`/`Text`/`Wrap` 且选区非空时也复制其文本选区（并优先于数据容器行复制）；`focusedDataCopyList` 同步避让有非空文本选区的可选 `RichText`。
  - **生命周期**：`SetSpans` 重置 `roSelA/roSelB = 0` 并清 `roSelDrag`（若指向本节点）；`.Selectable(false)` 沿用已有清理逻辑（`roSelA/B` 归零、`roSelDrag` 清除、若是 `e.focused` 则取消焦点）。

### 2. 滚动容器原生手感（`Scroll` / `HorizontalScroll`）
- **闲置滚动条自动隐藏（默认开启）**：
  - 状态放在懒分配 `n.scrollFx *scrollChromeState`（`hidden bool`、`hideCancel func()`、`autoHideOff bool`）；初始 `hidden == false`（挂载即绘制滚动条，兼容既有测试），且**初始不创建任何定时器**。
  - 新增 `(*Node).ScrollbarAutoHide(on ...bool) *Node`（`Experimental:`）：默认 `true` 自动隐藏，传 `false` 固定常显；传 `false` 时立即取消隐藏计时器并恢复显示。
  - 触发活跃 `scrollbarActivity(n, hold)` 时机：滚轮滚动（`HandleScrollDeltaPhase` 命中目标 `s` 时）、滚动条拖拽/轨道点击（`beginScrollbarDrag`/`updateScrollbarDrag`）、`ScrollTo`/`ScrollToX`/`ScrollToIndex`/`ScrollToBottom` 及平滑滚动启动；普通 `hold` 取 `scrollbarIdleDelay = 800ms`，平滑滚动启动取 `duration + scrollbarIdleDelay`（避免动画期间逐帧重建定时器）。活跃即 `hidden = false`、取消旧计时器并按 `hold` 用现有 `e.scheduleUIDelay` 重排；计时器到点时若 `e.scrollDrag == n`（仍在拖拽滚动条）则顺延 `scrollbarIdleDelay` 而非隐藏，否则置 `hidden = true` 并标脏重绘。隐藏状态下 `paintScrollbars` 不画该轴、`beginScrollbarDrag` 不命中该轴轨道/滑块（避免点中看不见的轨道跳变）。
- **平滑程序化滚动**：
  - 新增 `(*Node).ScrollToSmooth(offset float64) *Node` 与 `(*Node).ScrollToXSmooth(offset float64) *Node`（`Experimental:`）。既有 `ScrollTo`/`ScrollToX` 保持**立即到位**语义不变（G8 方法行为兼容）。
  - `ScrollToSmooth` 支持 `kindScroll`（垂直）；`ScrollToXSmooth` 支持横向 `kindScroll`/`kindTabs`（不覆盖 `TextArea`，避免与 caret reveal 交织）。调用前 `e.ensureLayout()` 保证 `scrollMax`/`scrollXMax` 新鲜，目标值 clamp 到 `[0, max]`，默认时长 `smoothScrollDuration = 220ms`，曲线 `easeOutCubic`；从当前显示位置开始（中途重定向平滑续接、不排队、不跳变）。`Scroll` 纵向启动时设 `scrollFollow = false`（贴底位移除）、`textRevealCaret = false`，并调用 `e.markProgrammaticScroll()` 抑制触控板惯性尾覆盖（同 `ScrollTo`）。
  - **帧泵与虚拟时钟**：Engine 上懒建 `smoothCtl`（活动节点切片 + `timer` + `clockFrame` 标志，复刻 `transitionController` 的泵模式）：`e.clock != nil`（手动时钟）走 `e.queueClockFrame`（每帧按 `e.now()` 计算进度，单次 `Advance` 跨过总时长直接收敛到终点且不再排下一帧）；实时模式用单次 `time.AfterFunc(16ms)` + `e.Post` 推进直至无活动动画后**彻底停掉定时器**（验证 `timer == nil`、`clockFrame == false`、活动节点 0）。每步调用 `markNodeLayout(n, false)` 而非重测尺寸。横向目标同时只允许一个轴平滑（新调用取消同节点其它轴动画避免交叉拉扯）。
  - **中断与收敛语义**：
    - `e.ReduceMotion()` 为 true 时调用 `ScrollToSmooth`/`ScrollToXSmooth`：立即设为目标值、启动/补齐隐藏计时、**不启动任何定时器/帧回调**。
    - 动画途中调用 `SetReduceMotion(true)`：立即把所有在飞动画对齐到各自 `to` 终点并停止帧泵/定时器（在 `SetReduceMotion` 的 `enabled` 分支挂钩）。
    - 用户在容器上滚轮滚动（`HandleScrollDeltaPhase` 命中轴 `s`）或拖动滚动条（`beginScrollbarDrag`/`updateScrollbarDrag`）或调用 `ScrollTo`/`ScrollToX`/`ScrollToIndex`/`ScrollToBottom`：立即取消该节点的平滑动画，由最新用户输入接管。
    - 节点 `detached`、脱离树或 `Engine.Close()`：清理其活动动画并停掉帧泵/定时器（`Engine.Close` 在 `post.go` 于 `stopTransitionsOnClose()` 旁调用 `e.stopSmoothScrollOnClose()`）。

### 3. G8 与文档同步
- G8 基线保持 **916** 不变：新增 4 个公开符号（`ScrollbarAutoHide`、`ScrollToSmooth`、`ScrollToXSmooth` —— 共 **3 个方法**，`Selectable` 为已有方法只扩类型范围）均标 `Experimental:`，自动进 `api.mdx` 实验区；`apidump` 导出总数由 918 变 **921**，G5 反向覆盖仍要求 0 缺失。
- 同步 `README.md`「当前边界」滚动/RichText 描述、`rich-text` 对应文档页（查找 `richtext.md`）、`scroll.md`/`list` 相关指南、`input.md` 或 `custom-components.md`（如有滚动条/动画说明小节，以实际文件为准）、`architecture.md`/`stability.md`/`AGENTS.md` 增量说明与 `website/README.md` 验证快照；重生成 `api.mdx`；完成后 Plan 置 `done` 归档至 `.plans/archive/`。

## 非目标

- 不做橡皮筋回弹、惯性物理曲线或 `CVDisplayLink`；不改 `ScrollTo`/`ScrollToIndex` 的即时语义；不改 `TextArea` 滚动条与键盘光标；不做 `RichText` 行内图片或跨控件连续选区（选区只在单个 `RichText` 内）。

## 实施步骤（TDD）

1. 先写 `ui/rich_select_test.go` 与 `ui/scroll_motion_test.go`（用 `tt.SetClock`/`Advance`），跑测试确认 RED。
2. `ui/rich_text.go`：给 `richItem`/`richRun` 加源索引、抽行几何函数、`SetSpans` 重置选区、`paintRichText` 挂选择绘制与焦点环条件；新建 `ui/rich_select.go`；改 `ui/static_select.go` 的 `Selectable`、`ui/element.go` 的 `interactive`/`focusable`（确认仅链接 RichText 进 Tab）、`ui/cursor.go`、`ui/clipboard.go` 的避让、`ui/engine.go` 的鼠标按下/移动/抬起与 `HandleKey` 分派、`ui/menu_action.go` 的 `MenuActionCopy` 分支。
3. 新建 `ui/scroll_motion.go`；接入 `ui/scrollbar.go`（可见性过滤、拖拽活跃、轨道/滑块命中过滤）、`ui/element.go`（`ScrollTo`/`ScrollToX`/`ScrollToBottom` 取消平滑）、`ui/list.go`（`ScrollToIndex` 取消平滑）、`ui/engine.go`（`HandleScrollDeltaPhase` 活跃/取消、`SetReduceMotion` 立即对齐）、`ui/post.go`（`Close` 清理平滑泵）。
4. 定向与全量 `ui` 测试转 GREEN，做分隔/中断/ReduceMotion 关键断言的破坏性自检；接入 2 小时之外的自动化边界（虚拟时钟前进不 sleep）。
5. 重生成 `api.mdx`、同步文档与 `website/README.md` 快照，跑全量 Go 门禁与完整 `npm run doc:check`；Plan 归档后复跑 `check:docs`，提交分支、开 PR、走必需 CI 合入 `main`（用户已明确授权走完整流程合入 `main`）。

## 证据映射

| 验收 | 证据类型 | 命令 | 通过判据 |
| --- | --- | --- | --- |
| RichText 跨 Span 拖选、链接点击共存、省略号/换行映射、键盘与 Tab 行为 | unit | `CGO_ENABLED=0 go test ./ui -run 'RichSelect|RichText' -count=1` | 全部通过 |
| 平滑滚动插值/重定向/ReduceMotion/中断/关闭清理与滚动条闲置隐藏 | unit | `CGO_ENABLED=0 go test ./ui -run 'SmoothScroll|Scrollbar' -count=1` | 全部通过，收敛后计时器/帧回调为 0 |
| 既有 `ui`/根包测试不回归 | unit | `CGO_ENABLED=0 go test ./... -count=1` 与 `-race` 指定三包 | 全包 `ok` |
| G8 916 不变、G5 921 缺失 0、文档/锚点 | static | `cd website && npm run doc:check` | 退出码 0 |
| PR 必需 CI 与合并后 main CI | live（CI） | GitHub Actions `go`/`docs` | 均 `completed/success` |

## 风险与回滚

- `richItem.srcIdx` 与软换行修剪空格：`srcIdx` 在生成 `richItem` 时一次性赋值、裁剪只切 slice 不重编号，可天然保留源偏移；省略号 run `srcStart = -1` 必须排除。
- 链接按压与拖选共用鼠标状态：只在 `textSelectable` 开启时走新分支，`textSelectable == false` 的旧 `RichText` 路径逐字保留。
- 平滑帧泵与手动时钟：`Advance(d)` 单步大跨度必须直接收敛到 `to` 并清泵状态（进度按 `now - start` 算，不靠累加步数），避免虚拟时钟多步剩余帧悬挂。
- 回滚：纯增量 PR，revert 即回退，无持久化数据或 API 签名破坏。
