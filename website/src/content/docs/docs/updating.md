---
title: 自动更新
description: 显式 opt-in 的纯 Go update 包：Ed25519 签名 JSON appcast、防降级、下载与代码签名校验、崩溃自动回滚替换与可选 UpdaterModel。
---

Kite 的自动更新能力由显式导入的独立包 `github.com/amuluze/kite/update` 提供：不使用 Sparkle.framework、不引入 cgo、不捆绑动态 XPC 服务，也**不进入 `ui` 核心包的依赖闭包**（有自动化测试断言 `go list -deps github.com/amuluze/kite/ui` 不含 `update`）。不使用 `update` 的应用二进制与核心依赖闭包完全不受影响。

## 整体流程与安全边界

更新分为三个显式步骤，由应用自行决定何时调用、如何展示 UI，框架**绝不偷偷重启用户未保存的应用**：

1. **`Check(ctx)`**：通过 HTTPS 拉取静态 JSON manifest（不解析 XML RSS），严格解码 JSON、验证 Ed25519 签名与 `key_id`、检查 `min_os`、用严格 SemVer 2.0.0 拒绝低于（`ErrDowngrade`）或等于（`ErrUpToDate`）当前版本的版本。
2. **`Download(ctx, release, progress)`**：再次验证 `release` 的签名（防止绕过 `Check` 在内存中伪造 `Release`），将匹配当前架构的 artifact 下载到缓存目录 `UserCacheDir()/kite-updates/<bundleid>/staging-*`（目录权限 `0700`、文件 `0600`），边下边算 SHA-256 并用 `LimitReader(size+1)` 限长，核对字节数与 hash 后解压 ZIP（或只读挂载 DMG 拷贝 `.app`），执行 `codesign --verify --deep --strict`、与当前进程完全一致的 `TeamIdentifier` 比对（ad-hoc 本地包只接受同为 ad-hoc 有效签名包）以及离线票据 `xcrun stapler validate` 或 `spctl -a -t exec` 验证（仅 TeamID 正式签名包；ad-hoc 目标更新自 ad-hoc 包时按设计跳过 stapler/spctl，与 helper 侧策略一致，只做 codesign 深度验签与身份匹配）。任一步失败或 `ctx` 取消都会清理 `.part` 与 staging 目录，不留下可安装状态。
3. **`InstallAndRelaunch()`**：要求调用前已成功 `Download`，且当前进程可执行文件解析符号链接后位于真实 `<App>.app/Contents/MacOS/` 内（`go run`、`go test` 二进制或符号链接逃逸返回 `ErrNotAppBundle`；非 macOS 返回 `ErrUnsupportedPlatform`）。通过后启动脱离会话的纯 Go helper 进程并立即返回；随后应用正常调用 `app.Quit()` 走 `NSApplication terminate:`（尊重 `OnShouldClose`——若用户取消退出，helper 等 PID 超时后自动放弃，不覆盖任何文件）。

安全硬约束：

- **HTTPS 强制**：`Config.AppcastURL`、重定向目标、manifest 中所有 artifact `url` 与 `notes_url` 都要求 `https`（公开 `Config` 没有任何 `Insecure` 或自定义 `RoundTripper` 逃逸开关；测试注入钩子仅包内未导出）。私钥永远不进入应用二进制；应用只内置 32 字节 `ed25519.PublicKey`。
- **`mandatory` 只影响 UI 提示策略**：`mandatory: true` 绝不绕过签名验证、下载长度/hash 校验、Team ID 校验，也不剥夺 `context` 取消权。
- **防降级**：严格 SemVer 2.0.0 比较（`1.0.0-rc.1 < 1.0.0-rc.2 < 1.0.0`），预发布版也可正常比较；`CurrentVersion` 默认取 `-ldflags "-X github.com/amuluze/kite/app.Version=..."` 之外的 `debug.ReadBuildInfo` 主 module 版本，若非 semver 需显式在 `Config.CurrentVersion` 指定。

## 快速接入示例

发布者推荐把稳定版 `appcast.json` 放在**该应用自身代码所在仓库**的 GitHub 原生固定地址 `https://github.com/<owner>/<app-repo>/releases/latest/download/appcast.json`（GitHub 只在新发布非预发布 Release 时原子切换该地址，不需要覆盖任何已发布资产；测试预发布 RC 时钉住具体版本 Release 的 `appcast.json` URL）。注意 `github.com/amuluze/kite` 是 Kite 框架库仓库，默认只发源码 Release、不托管下游应用的更新清单。

以下两段代码都纳入文档代码块编译门禁实编译：

```go
func checkAndFetchUpdate(ctx context.Context, pub ed25519.PublicKey) (update.Release, error) {
	u, err := update.New(update.Config{
		PublicKey:      pub,
		AppcastURL:     "https://github.com/example/myapp/releases/latest/download/appcast.json", // 替换为应用自身仓库地址
		CurrentVersion: "1.1.0",
		KeyID:          "myapp-release-1", // 与发布者 manifest 的 key_id 一致
	})
	if err != nil {
		return update.Release{}, err
	}
	rel, err := u.Check(ctx)
	if err != nil {
		if errors.Is(err, update.ErrUpToDate) {
			return update.Release{}, nil // 已是最新：应用自行决定静默或提示
		}
		return update.Release{}, err
	}
	// 下载并验证包（后台 goroutine 调用，progress 回调可投递回 UI 线程刷新 Signal）：
	if err := u.Download(ctx, rel, nil); err != nil {
		return update.Release{}, err
	}
	return rel, nil
}
```

需要重启更新时，在确认用户已保存工作后依次调用 `u.InstallAndRelaunch()` 与 `app.Quit()`。若要直接用信号驱动自己的界面而不写状态机，可用可选 `UpdaterModel`（不强加任何弹窗皮肤）：

```go
func buildUpdaterStatusPanel(u *update.Updater) (*update.UpdaterModel, *ui.Node, error) {
	m, err := update.NewUpdaterModel(u)
	if err != nil {
		return nil, nil, err
	}
	// 在视图挂载后触发：m.StartCheck(context.Background()) / m.StartDownload(context.Background())
	panel := ui.Column().Gap(8).Children(func() {
		ui.Textf("Update state: %s", m.State)
		ui.Textf("Progress: %.0f%%", m.Progress.Get()*100)
		ui.Textf("Version: %s", m.Version)
		ui.Button("Check for updates").OnClick(func() {
			m.StartCheck(context.Background())
		})
	})
	return m, panel, nil
}
```

`UpdaterModel` 的 `State` 取值 `Idle`/`Checking`/`Available`/`Downloading`/`Verifying`/`Ready`/`Error`；后台 goroutine 的 Signal 写入一律通过 `ui.Post` 投递回 UI 线程，`Cancel()` 取消当前任务并忽略迟到回调。

## JSON manifest 格式与 Ed25519 规范

Manifest 顶层字段（固定结构，未知字段会被 `Check` 拒绝，JSON 后多余内容也会拒绝）：

| 字段 | JSON 类型 | 说明 |
| --- | --- | --- |
| `version` | string | 严格 SemVer 2.0.0 版本（允许前缀 `v`，签名编码时去掉 `v` 归一） |
| `min_os` | string | 最低 macOS 版本（如 `"12.0"`），高于宿主机版本时拒绝 |
| `notes_url` | string | 版本说明 HTTPS URL（非空时必须是合法 `https`） |
| `mandatory` | bool | 是否强制提示策略（不影响任何校验与取消） |
| `published_at` | string | RFC3339 时间戳，canonical 编码时统一转为 UTC `YYYY-MM-DDTHH:MM:SSZ` |
| `artifacts` | array | artifact 列表，至少 1 项，不允许重复 `(os, arch)` |
| `key_id` | string | 非空密钥标识，绑定进签名，可与客户端 `Config.KeyID` 匹配 |
| `signature` | string | standard base64（带 `=` 填充）编码的 64 字节 Ed25519 签名 |

每个 artifact 对象字段：`os`（仅允许 `"darwin"`）、`arch`（`"universal2"`、`"arm64"` 或 `"amd64"`）、`url`（HTTPS 下载地址）、`size`（正整数字节数）、`sha256`（64 位小写 hex，必须小写）。客户端选择 artifact 时优先精确匹配 `runtime.GOARCH`（如 `arm64`），其次回退 `universal2`，找不到返回 `ErrUnsupportedArtifact`。

### Canonical 字节编码规则

签名消息是确定性行编码（**UTF-8 字节序、LF `\n` 换行、每行末尾含 `\n`、禁止 CR**，不是 JSON 序列化），避免跨语言 JSON 格式化歧义：

```text
line 0: kite-update-v1
line 1: <version，去掉可选前导 v>
line 2: <key_id>
line 3: <min_os>
line 4: <1 表示 mandatory=true，否则 0>
line 5: <published_at 归一化为 UTC RFC3339>
line 6: <notes_url>
line 7: <artifact 数量 N 的十进制 ASCII>
随后对按 (os, arch) 以 UTF-8 字节升序排序后的每个 artifact 依次写 4 行：
    <arch>\n<size 十进制 ASCII>\n<sha256 小写 hex>\n<url>\n
```

所有文本字段不允许出现任何控制字符（`< 0x20` 或 `0x7f`），保证逐行位置可唯一解码；签名**绑定全部 envelope 元数据与完整排序后的 artifact 集合**，因此攻击者无法增删 artifact、调换 URL、改大小/hash 或改 `mandatory`/`key_id` 而不破坏签名。

### 跨语言测试向量

下面的向量由独立 Python RFC 8032 参考数学实现计算，并由 Go `crypto/ed25519` 验证通过；测试内硬编码断言 `CanonicalBytes`、SHA-256 与 `SignManifest` 逐字节一致：

- **Ed25519 seed（hex）**：`9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60`（RFC 8032 测试种子 1）
- **公钥（hex）**：`d75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a`
- **公钥（base64）**：`11qYAYKxCrfVS/7TyWQHOg7hcvPapiMlrwIaaPcHURo=`
- **输入 manifest JSON**（`artifacts` 故意乱序给出，canonical 编码会排序）：

```json
{"version":"1.0.0-rc.2","min_os":"12.0","notes_url":"https://github.com/amuluze/kite/releases/tag/v1.0.0-rc.2","mandatory":false,"published_at":"2026-12-25T08:00:00Z","artifacts":[{"os":"darwin","arch":"universal2","url":"https://github.com/amuluze/kite/releases/download/v1.0.0-rc.2/Kite.app.zip","size":14680064,"sha256":"e7c5af33e42fc2144d8ca4b300a05b2bbe8b97975a85385cd28ddd7f819affa2"},{"os":"darwin","arch":"arm64","url":"https://github.com/amuluze/kite/releases/download/v1.0.0-rc.2/Kite-arm64.app.zip","size":7340032,"sha256":"19d574aab311714afd84cd43a9886c730d29f10c6111b8c062f2308cf3296374"}],"key_id":"kite-release-2026"}
```

- **Canonical 消息原文**（最后一行以 `\n` 结尾，共 24 行）：

```text
kite-update-v1
1.0.0-rc.2
kite-release-2026
12.0
0
2026-12-25T08:00:00Z
https://github.com/amuluze/kite/releases/tag/v1.0.0-rc.2
2
arm64
7340032
19d574aab311714afd84cd43a9886c730d29f10c6111b8c062f2308cf3296374
https://github.com/amuluze/kite/releases/download/v1.0.0-rc.2/Kite-arm64.app.zip
universal2
14680064
e7c5af33e42fc2144d8ca4b300a05b2bbe8b97975a85385cd28ddd7f819affa2
https://github.com/amuluze/kite/releases/download/v1.0.0-rc.2/Kite.app.zip
```

- **Canonical 消息 SHA-256（hex）**：`d006863f1fc6c9be16a93236967e3534b9b592f0a46217494c6a814d816044a2`
- **Ed25519 签名（base64）**：`oOM6GgiCMaYfo/Z8oFj8xs/4ajKVjnSEIhqbCxfD8Le2663iAUfIXqHSJh2CiGBD+ZDnsoAcRZfqkFGmvRK1Aw==`

## 纯 Go 安装替换与自动回滚机制

`InstallAndRelaunch` 生成 `0600` JSON job 文件并复制当前可执行文件到缓存目录作为独立 helper 二进制（避免 helper 映像位于被重命名的 `.app` 内），通过隐藏子命令 `__kite_updater_helper`（由 `update` 包 `init()` 截获，在应用 `main()` 运行前退出）启动，会话首进程（`Setsid`）使其独立于原应用会话存活。helper 不信任输入 JSON 中的路径与签名声明，流程与防线如下：

0. **入口与 job 文件校验**：helper 先校验 `--job` 路径绝对干净、`job.json` 是非符号链接普通文件且权限严格 `0600`、属主为当前 euid、所在目录非符号链接且权限 `0700` 属主为当前 euid；随后检查 `PID > 1`、`Token` 合法、备份路径必须是目标同目录的 `.old-<nonce>`、`ResultPath` 与 `MarkerPath` 必须直接位于 job 目录内（防止伪造 JSON 把结果文件写到任意路径覆盖用户文件）、`ExecRel` 为干净的 `Contents/MacOS/` 内相对路径且不含 `..`、`TargetApp` 与 `SourceApp` 均为解析符号链接后等于自身且含 `Contents/Info.plist` 的真实 `.app` 目录。基础路径权限校验未通过前不写 `result.json`，直接非零退出。
1. **等原 PID 退出**：轮询等待原进程 PID 退出（默认上限 60s）；超时未退出则写 `result.json`（`aborted_timeout`）并退出码 `2`，目标 `.app` 与备份都不触碰。因此只要 `app.Quit()` 被 `OnShouldClose` 取消，旧包绝不被覆盖。
2. **同卷暂存**：把 staged `.app` 复制到目标 `.app` 同一父目录下的 `.kite-new-<nonce>.app`（权限收紧为 `0700`），保证随后的 `os.Rename` 在同一文件系统上，不受用户重定向缓存目录跨卷影响。
3. **切换前独立复核签名与身份（防止绕过下载期校验与 TOCTOU）**：在动旧包之前，从**磁盘上现有目标 `TargetApp`** 读取真实签名身份（TeamID 或 ad-hoc，不取信 job JSON 自报身份），比对暂存新包与旧包的 `CFBundleIdentifier` 非空且完全一致，并对 `.kite-new-<nonce>.app` 实跑 `codesign --verify --deep --strict`、TeamID/ad-hoc 严格匹配及 `stapler validate`/`spctl`（ad-hoc 目标只走 codesign 深度校验）。任一项不通过即写 `aborted_verify` 退出码 `4` 并清理 `.kite-new-*` 暂存目录，**绝不触碰原 `TargetApp`**。
4. **原子切换**：`Rename(target, ".old-<nonce>")` 备份旧包 → `Rename(.kite-new-<nonce>, target)` 切入新包；第二步失败立即把 `.old-<nonce>` rename 回原位。
5. **启动存活握手**：启动新可执行文件（从 staged 包 `CFBundleExecutable` 定位），传入 `KITE_UPDATER_MARKER_FILE` 与随机 `KITE_UPDATER_LAUNCH_TOKEN`。新进程的 `update.init()` 在最早阶段写入 token 标记文件。helper 在 grace 期内（默认 5s）同时检查：子进程未提前退出（非零退出或信号崩溃都算失败）**且** token 标记文件内容与本次 nonce 完全一致。
6. **成功或自动回滚**：确认健康后 helper 才删除 `.old-<nonce>` 备份并写 `result.json`（`status: "ok"`）退出。若新进程提前非零退出、被 `SIGKILL` 崩溃或超时无标记，helper 杀掉新进程，将失败包移到 `.failed-<nonce>` 暂存名 → `Rename(.old-<nonce>, target)` 恢复旧包 → 删除失败包暂存 → 重新启动旧版本并写 `result.json`（`status: "rolled_back"`）。**任何失败路径都不会先删除备份**；若恢复备份本身失败，会在 `result.json` 和 stderr 中保留备份绝对路径。启动确认只证明新进程进入 `init` 并存活过 grace 窗口（默认 5s），不替代应用自身更长时间的业务健康检查。

## Release CI 生成 `appcast.json`

`internal/tools/updatetool` 是纯 Go 小工具（只用标准库与 `update` 包），供发布流水线或手动签名使用：

```sh
# 一次性生成 Ed25519 密钥对（私钥文件强制 0600，公钥 32 字节）
go run ./internal/tools/updatetool keygen -key-out ed25519.key -pub-out ed25519.pub

# 校验私钥文件权限（必须 0600）与公私钥配对 + Ed25519 签名往返自测
go run ./internal/tools/updatetool selftest -private ed25519.key -public ed25519.pub

# 为本地已签名公证并打包好的 .app.zip 生成带签名 appcast.json（实算 size 与 sha256）
go run ./internal/tools/updatetool manifest \
  -version 1.0.0 -min-os 12.0 \
  -notes-url https://github.com/amuluze/kite/releases/tag/v1.0.0 \
  -key-id kite-release-2026 \
  -private ed25519.key \
  -artifact "darwin:universal2:/path/to/Kite.app.zip:https://github.com/amuluze/kite/releases/download/v1.0.0/Kite.app.zip" \
  -out appcast.json
```

私钥输入只接受文件路径（或 hex/base64 编码文本文件），拒绝符号链接与非 `0600` 权限的私钥文件，不接受把私钥字符串直接作为 `-key` 参数传上命令行；`updatetool` 也没有接收明文密码的参数。

在 GitHub 仓库 **Settings → Environments → `release`** 中配置以下 Environment secrets（`release.yml` 的 `build-signed` 会在「Validate release signing secrets」步骤检查非空）：

| Secret 名称 | 内容（base64 编码） |
| --- | --- |
| `UPDATE_ED25519_PRIVATE_KEY` | 64 字节 Ed25519 私钥的 base64（`updatetool keygen` 生成的 `ed25519.key` 原始字节经 base64 编码） |
| `UPDATE_ED25519_PUBLIC_KEY` | 32 字节 Ed25519 公钥的 base64（`ed25519.pub` 原始字节经 base64 编码），用于 CI 自测配对 |

`release.yml` 在 `$WORK_DIR` 内把私钥写入 `0600` 临时文件、先运行 `updatetool selftest` 校验公私钥配对，再对 stapled 后的 `.app.zip` 生成签名 `appcast.json` 并**立即删除私钥文件**；随后 `$WORK_DIR` 仍由 `trap` 兜底删除并由下一步核验。`appcast.json` 加入 `SHA256SUMS` 并随产物一起发布：Release 不存在时用 `gh release create` 创建；Release 已存在但没有任何上传资产（0 资产的纯源码 Release）时用 `gh release upload` 首次上传（无 `--clobber`，不改写既有 Release Notes）；Release 一旦已有任何资产则拒绝发布，绝不覆盖已发布资产。上述步骤只有在仓库 Variable `KITE_SIGNED_RELEASE=true` 且配置了 `release` Environment secrets 时才在 tag push 时执行。

:::note 正式版固定 Appcast URL 与预发布 RC
对于**配置了 `release` Environment secrets 且开启 `KITE_SIGNED_RELEASE=true` 并上传了 `appcast.json` 的应用仓库**，`https://github.com/<应用owner>/<应用repo>/releases/latest/download/appcast.json` 指向该应用最新的**非预发布** Release 资产，天然原子切换且不覆盖旧 Release。若某次正式 Release 只含源码归档（未上传 `appcast.json`，例如未开启二进制分发的源码发布），或固定地址指向的历史 Release 尚无 `appcast.json`，该 URL 会返回 404，客户端 `Check` 以 HTTP 状态错误干净返回、不崩溃。预发布演练或发布前测试应在旧版应用中钉住指向目标版本 Release 的显式 `AppcastURL`（`releases/latest` 不会解析预发布 Release）。Kite 框架仓库 `amuluze/kite` 当前各正式 Release 均为纯源码发布（`assets=0`），不要把它的 `releases/latest/download/appcast.json` 配进应用。
:::

## 可选更新弹窗内容

`update.UpdatePromptView(model, opts)` 只依赖 `UpdaterModel` 已导出的 Signal 字段，生成更新弹窗的完整内容节点：状态行、可选版本行（`CurrentVersion` 提供当前版本，`Version` 为目标版本）、进度条与百分比、错误提示，以及检查/下载/安装/取消/打开设置动作行。按钮随 `State` 用响应式 `Show` 分支启停（`Idle`/`Available`/`Error` 可检查、`Available` 可下载、`Ready` 可安装）；`OnInstall` 为空时隐藏安装按钮，`OnOpenSettings` 为空时隐藏设置按钮；`model == nil` 时显示 `UnavailableText`。`update.UpdatePrompt(host, open, model, opts)` 直接通过 `host.Dialog(open, ...)` 挂载该内容。

文案可用 `UpdatePromptLabels`（按钮与状态名）、`StatusText`（状态行）与 `VersionText(current, target string) string`（版本行，返回空串则隐藏）覆盖；`KeyPrefix` 默认 `update-prompt`。`OnInstall` 返回非空错误时会显示在内容中。示例：

```go
func buildUpdatePrompt(u *update.Updater) (*update.UpdaterModel, *ui.Node, error) {
	m, err := update.NewUpdaterModel(u)
	if err != nil {
		return nil, nil, err
	}
	content := update.UpdatePromptView(m, update.UpdatePromptOptions{
		CurrentVersion: func() string { return "1.0.0" },
		OnInstall:      func() error { return u.InstallAndRelaunch() },
		Labels: update.UpdatePromptLabels{
			Check:    "检查更新",
			Download: "下载更新",
			Install:  "重启并安装",
			Cancel:   "取消",
		},
	})
	return m, content, nil
}
```

## 主要导出符号速查

| 符号 | 说明 |
| --- | --- |
| `update.New(Config)` | 校验 32 字节公钥与 HTTPS AppcastURL、初始化 Updater |
| `update.CanonicalBytes` / `SignManifest` / `VerifyManifest` | canonical 字节编码与 Ed25519 base64 签名/验证 |
| `update.Config` | `PublicKey`、`AppcastURL`、`CurrentVersion`、`KeyID`、`MaxArtifactBytes`、`RequestTimeout`、`CacheDir`、`BundleID` |
| `update.Release`（即 Manifest） | 已通过 `Check` 校验的版本描述与签名 |
| `(*Updater).Check` / `Download` / `DownloadedRelease` / `InstallAndRelaunch` | 查询新版本、下载校验、查询已就绪包、启动 helper 替换 |
| `update.NewUpdaterModel` | 返回带 `State`/`Progress`/`Version`/`ErrorMessage` Signal 字段的可选模型 |
| `update.UpdatePromptView` / `UpdatePrompt` | 基于 `UpdaterModel` 生成更新弹窗内容节点，或挂载为 `host.Dialog`（配置 `UpdatePromptOptions`、文案 `UpdatePromptLabels`；均已纳入 G8 稳定基线，随 `v1.4.0` 正式生效） |

全部 `update` 导出函数、方法、类型与字段的精确签名与 `go doc` 对账见 [API 参考完整导出符号参考](/api/#完整导出符号参考)。
