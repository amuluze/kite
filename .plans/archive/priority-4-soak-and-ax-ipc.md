# 优先级 4 收口：2 小时实机 soak、跨进程系统 AX 客户端验证与公证边界复核

> 状态: done
> task-id: priority-4-soak-and-ax-ipc
> 基线: `main` `985d0ad`（G8 **921**、公开导出 **922**、1 个 `Experimental:` 符号 `(*Node).Typeahead`；最新正式 tag 仍为 `v1.4.0`，不打新 tag）

## 范围与可执行性界定（依据当日真实环境核查）

优先级 4 原包含：真人 VoiceOver 听读、2 小时连续实机 soak（RSS/footprint/CPU/唤醒曲线与滚动泵/隐藏定时器零残留）、Apple 公证与正式签名更新闭环（外加 `go-arm64` 排队噪音说明，无需代码改动）。

1. **跨进程系统 AX 客户端验证（可代码完成，本轮已发现真缺陷并修复）**：
   - 本机 `AXIsProcessTrusted() == true`（宿主具备辅助功能权限），可通过 HIServices `AXUIElement`/`AXObserver` C API 从外部客户端进程走 Mach AX IPC 查询 Kite 应用（VoiceOver 底层同一接口）。
   - 试点发现三个 selector 级测试看不到的真实缺陷：
     - **通知字符串名写错**：`axNotif*` 硬编码成了 `NSAccessibilityValueChangedNotification` 等**符号名**，而 AppKit C 全局常量的真实字符串值是 `"AXValueChanged"`、`"AXTitleChanged"`、`"AXLayoutChanged"`、`"AXFocusedUIElementChanged"`（读 AppKit C 全局已核实）——`NSAccessibilityPostNotification` 收到符号名字符串后外部 `AXObserver` 收不到标准通知。修复：`defaultAXPostNotification` 在 `axPostOnce` 里通过 `frameworkConst(libAppKit, ...)` 读取四个 AppKit C 全局 `NSString` 原样传入 `NSAccessibilityPostNotification`（`axNotif*` 常量同步为真实 `"AX..."` 值）。
     - **系统 `AXFocusedUIElement` 只报到根 `KiteView` 组**：AppKit 把窗口焦点视为 `KiteView` 视图本身，内部 `AXTab`/`AXButton` 收不到焦点。修复：`KiteView` 新增 `accessibilityFocusedUIElement` 返回当前 `Engine.Focused()` 对应的池元素（`axElemKey{node: target, pos: -1}`）。
     - **`AXFocused` 属性读取不回显**：AppKit AX server 经 `-accessibilityAttributeValue:` 读属性，`NSAccessibilityElement` 基类对 `AXFocused` 不映射到我们覆写的 `accessibilityFocused`（即使方法返回 true 系统读仍 false）；且 `AXTab` 子项共享组 `nodeRef` 导致同组所有 tab 都报告 focused。修复：`KiteAXElement` 覆写 `accessibilityAttributeValue:` 显式处理 `AXFocused`（其余委托 `SendSuper`）；`isFocusedFn` 按精确池槽位 `pos:-1` 匹配避免 `AXTab` 全部报 focused。焦点变更通知按 Apple `NSAccessibility.h` 契约把新焦点元素传给 `NSAccessibilityPostNotification`（AppKit 自动投递给 NSApp 观察者）。
   - 永久测试：`internal/macos/ax_system_client_ipc_test.go` `TestAXSystemClientIPC`（外部 `AXUIElementCreateApplication` 读树、`AXTabGroup`/`AXTab`、`AXParent`、`AXPress` 更新选中与值、行按压、系统 hit test、`AXFocused` 设置与回读、`AXObserver` 跨进程 `AXValueChanged` 与 `AXFocusedUIElementChanged`）。`AXIsProcessTrusted()==false`（如 CI 无授权 runner）诚实 `t.Skip`；本机真实权限下 `通过`。
   - **真人 VoiceOver 听读仍 `未执行`**：跨进程 AX 客户端验证不是真人听语音播报，文档四态绝不混淆。

2. **2 小时连续实机 soak（本轮真实跑满 2h 后回填证据）**：
   - 新增工具 `internal/tools/soakprobe`（`main_darwin.go` + `main_other.go` 跨平台桩 + `rt_darwin.go`）：单二进制父子自举，父进程用 `caffeinate -dimsu` 防休眠并收集子进程报告与 `SOAK_TICK` 心跳；子进程在真实 `NSWindow` 中先 30s 热身（周期性 `ScrollToSmooth` 交替滚动 + `ScrollbarAutoHide` 显示隐藏 + 信号文本绑定更新），再 5s 静置让最后一个平滑泵与约 800ms 隐藏定时器全部收敛，随后 **2h 纯空闲**（`NSRunLoop` ≤1s slice 驱动），每 30s 采样一次 `proc_pid_rusage` 物理 footprint/RSS、`getrusage` CPU 增量、`OnPaint`/`OnWake` 增量与 `Diagnostics().ActiveTransitions`，结束对比 `Diagnostics`（Owners/Computations/Cleanups/MountedNodes 不变）并做最终绘制 ping 验证窗口未僵死。
   - 已通过 35s 校准 pilot（空闲 24s / 12 窗：footprint 中位增长 +0.08MB、CPU 中位 1.2ms/2s、paints 0/0、诊断计数不变、final ping 通过）证明判据可测。
   - 验收判据（跑满 ≥ 2h 空闲、无提前退出后）：footprint 首尾各 10 分钟中位增长 ≤ 32MB、空闲 CPU 中位 ≤ 150ms/30s 窗口（且 p95/max 一并记录）、空闲 paints 中位 = 0、`ActiveTransitions` 全程 0、`Diagnostics` 稳定、最终 ping 绘制成功。全部满足才写 `通过` 并同步 `stability.md` 与 `README.md` 对应行，否则如实写 `失败` 或保持 `未执行`。

3. **Apple 公证与正式签名自动更新闭环（仍缺外部凭据，保持 `不可验证`/`未执行`）**：
   - 2026-12-26 复核：`security find-identity -v -p codesigning` 在所有用户钥匙串与 System.keychain 均为 **0 valid identities**（此前记录的 Developer ID Application 身份当前钥匙串已不可用）；无 notarytool `com.apple.gke.notary.tool` 钥匙串项、无 `~/.appstoreconnect/private_keys` / `AuthKey_*.p8`；GitHub `release` Environment API 返回 404，`gh secret list` 为空。
   - 不生成伪证书冒充 Apple 公证、不改 `KITE_SIGNED_RELEASE`、不打 tag。在 `packaging.md` 补充可复现的**凭据齐备后本机公证 + staple/spctl + 真实签名包 HTTPS 更新闭环演练 Runbook**，并在 `stability.md`/`README.md` 更新当日复核证据（状态保持 `不可验证`/`未执行`）。

## G8 与发布约束

- 只改内部桥（`internal/macos`）与非导出测试/工具，不新增公开导出符号；G8 保持 **921**，总导出 **922**，`Experimental:` 仍为 **1**（`(*Node).Typeahead`）。`api-freeze.json` 不动。

## 收尾门禁与合并

- 等 `soakprobe-1` 真实完成 2h 并拿到 `soak-summary.json` / `soak-samples.csv` 后回填结果 → 跑全量 Go 门禁（build/vet/test、race 三包、三平台交叉构建、gofmt）与完整 `npm run doc:check` → 更新 `website/README.md` 验证快照 → 归档 Plan（活动 0、归档 36）→ 分支 PR → 必需 `go`/`docs` CI 绿 → squash 合入 `main` → 删分支并确认合并提交 `go`/`docs` `completed/success`。不打 tag。
