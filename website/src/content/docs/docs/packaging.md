---
title: 打包、签名与公证分发
description: 使用 kite build、kite dmg 与 kite notarize 构建 hardened runtime 签名的 universal2 .app、生成 DMG、公证 staple 并接入受保护的 GitHub Release 流水线。
---

Kite 内置纯 Go 打包 CLI `cmd/kite`（`internal/bundle` 实现）。它不向应用引入 cgo 或额外 Go 依赖，所有 `.app` 二进制均以 `CGO_ENABLED=0` 构建，并通过 `os/exec` 以独立 argv 调用系统工具（Go 工具链、`lipo`、`codesign`、`iconutil`、`hdiutil`、`ditto`、`xcrun notarytool`/`stapler`、`spctl`）。

三个子命令各自单一职责：

- `kite build`：编译并组装 `.app`，可合并 `universal2`、写入合并后的 `Info.plist`、调用 `codesign` 签名并自动验签，最后以**同文件系统 rename + 备份回滚**严格原子替换旧 `.app`。
- `kite dmg`：把已存在的 `.app` 与固定指向 `/Applications` 的符号链接打包成 DMG，执行 `hdiutil verify`，可选签名 DMG，再原子发布 `.dmg`。
- `kite notarize`：对 `.app`（先用 `ditto` 打 zip）或 `.dmg` 调用 `notarytool` 提交并在有界超时内等待，确认状态为 `Accepted` 后执行 `stapler staple`/`validate` 和 `spctl` Gatekeeper 评估，**绝不嵌套阻塞外层应用代码、绝不接受明文密码参数**。
- 相关资产工具 `kite icon`（同一 `cmd/kite` 二进制，不打包 `.app`；其参数独立于下方的构建/镜像/公证参数表）：在构建期把 SVG 子集编译成纯 Go `ui.Path` 源码，支持 `-check` 做生成文件一致性 CI 门禁。完整参数与支持边界见 [Icon 组件页](/components/icon/)。
- 反应式静态检查 `kite vet`（同一 `cmd/kite` 二进制，不打包 `.app`）：对给定包模式的非测试 Go 文件执行 `KV101`–`KV105` 检查，详见下方「`kite vet`：反应式静态检查」。

可以先在本仓库直接 `go run ./cmd/kite ...`，或 `go install github.com/amuluze/kite/cmd/kite` 后在任意应用仓库中运行 `kite`。

## `kite build`：构建与签名 .app

```sh
# 本地 ad-hoc 签名（适合本机开发，不需要 Apple 证书）
go run ./cmd/kite build -o dist/Counter.app -name "Kite Counter" \
  -id com.amuluze.kite.counter -version 1.0.0 -build-version 1 \
  -sign - ./examples/counter

# Developer ID 签名（自动开启 hardened runtime 与 timestamp）
kite build -universal \
  -sign "Developer ID Application: Your Org (TEAMID)" \
  -entitlements ./entitlements.plist \
  -info-plist ./custom-info.plist \
  -ldflags "-X github.com/amuluze/kite/app.Version=1.2.3" \
  -o dist/MyApp.app ./examples/counter
```

### kite build 参数

位置参数 `[package]` 默认是 `.`，作为最后一个参数传给 `go build`；传入多于一个位置参数时 CLI 退出码为 `2`。

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-build-version` | `""` | `CFBundleVersion` 构建号；`""` 时默认写 `1`（1–3 段整数点分）。 |
| `-dir` | `.` | 构建工作目录；相对 `-o`、`-icon`、`-entitlements`、`-info-plist` 都相对此目录解析。 |
| `-document-types` | `""` | `CFBundleDocumentTypes` 配置：可直接传非空 JSON 数组字符串，或传 JSON 文件路径（相对 `-dir` 解析）。 |
| `-entitlements` | `""` | XML entitlements `.plist` 路径；预检必须为合法 `<plist><dict>`，通过后传给 `codesign --entitlements`。 |
| `-hardened-runtime` | `auto` | 三态布尔：支持裸写 `-hardened-runtime`、`-hardened-runtime=true` 或 `-hardened-runtime=false`。`auto` 表示仅 `-sign` 以 `Developer ID Application:` 开头时为 true，其余为 false；开启时传 `--options runtime`。 |
| `-icon` | `""` | `.icns` 图标路径，复制为 `Contents/Resources/AppIcon.icns` 并写 `CFBundleIconFile=AppIcon.icns`。 |
| `-id` | `""` | `CFBundleIdentifier`；`""` 时默认 `com.kite.<清洗后小写名称>`，须为含点的反向域名样式。 |
| `-info-plist` | `""` | 自定义 XML `Info.plist`（须为 `<plist><dict>`）；与显式参数按优先级合并（见下文规则）。 |
| `-ldflags` | `""` | 原样透传给 `go build` 的链接参数，以单个 `-ldflags=<值>` argv 传递（支持空格分隔多个 `-X`，不经 shell）。 |
| `-lsui-element` | `false` | 为 true 时写入 `LSUIElement=true`（菜单栏状态项/后台 agent 应用不显示 Dock 图标与菜单栏标准应用菜单）。 |
| `-min-macos` | `12.0` | `LSMinimumSystemVersion`；默认写入 `12.0`（Go 1.25 工具链下限），显式传入低于 `12.0` 的值会在预检直接报错。 |
| `-name` | `""` | `CFBundleName`；`""` 时取包最后一段或 `-dir` 目录名。主可执行文件名由它清洗得到（非字母数字、`.`、`_`、`-` 的连续段替换为 `-`）。 |
| `-o` | `""` | 输出 `.app` 路径（省略末尾 `.app` 时自动补上；相对路径相对 `-dir`）；`""` 时默认 `<可执行名>.app`（位于 `-dir` 下）。 |
| `-sign` | `""` | `codesign` identity；`""` 表示不签名 bundle（arm64 链接器仍可能产生 Mach-O ad-hoc 标记），`-` 表示 ad-hoc 签名。 |
| `-timestamp` | `auto` | 三态布尔，规则同 `-hardened-runtime`。`auto` 表示仅 `-sign` 非空且非 `-`（非 ad-hoc 身份）时加 `--timestamp`，未签名或 ad-hoc `-` 不加。 |
| `-tags` | `""` | 原样透传给 `go build` 的构建标签（`-tags=<值>`，多个标签用英文逗号分隔，例如 `-tags desktop`）；未传时不附加该参数。 |
| `-universal` | `false` | 分别以 `GOARCH=arm64` 与 `GOARCH=amd64`、`CGO_ENABLED=0` 编译，用 `lipo -create` 合并并对 `<binary> -verify_arch arm64` / `x86_64` 逐个校验后再签名。 |
| `-version` | `""` | `CFBundleShortVersionString`；`""` 时默认 `0.1.0`（仅接受 1–3 段整数点分；tag 含预发布后缀时请去掉后缀传入，例如 `0.8.0`）。 |

### Info.plist 合并优先级

自定义 `-info-plist` 通过纯 Go XML 解析保留类型（`string`、布尔、整数、实数、数组、嵌套 `dict`）。合并规则固定：

- **显式 CLI 参数与受保护核心键优先**：`CFBundleExecutable`、`CFBundleIdentifier`、`CFBundlePackageType`（`APPL`）、`CFBundleName`、`CFBundleShortVersionString`、`CFBundleVersion`、`LSMinimumSystemVersion`、`CFBundleSupportedPlatforms`（`MacOSX`）、`NSHighResolutionCapable`（`true`）始终取本次解析后的配置，自定义 plist 中冲突的值不会生效。
- **条件覆盖键**：传了 `-icon` 才覆盖 `CFBundleIconFile`（不传则保留自定义 plist 值）；`-lsui-element` 为 true 才写入 `LSUIElement=true`；传了 `-document-types` 才覆盖 `CFBundleDocumentTypes`。
- **其他自定义键原样保留**：例如 `NSHumanReadableCopyright`、`CFBundleURLTypes`、`LSApplicationCategoryType`、各类隐私用途说明 `NS*UsageDescription` 均按原始类型保留。

### 图标、签名校验与严格原子替换

- **图标双重校验**：`-icon` 先校验 `icns` magic（`icns` 4 字节头）、头部声明长度与文件大小完全一致、每个 chunk 长度边界合法，再在编译前调用系统 `iconutil -c iconset` 实转一次以确认内部图标数据有效——仅改扩展名的文本文件或损坏的 PNG 会被提前拒绝。
- **codesign 参数与顺序**：`codesign --force [--options runtime] [--timestamp] [--entitlements <file>] --sign <identity> <bundle>`（按该顺序、独立 argv 传递），签名后自动执行 `codesign --verify --deep --strict <bundle>`（DMG 验签用 `--strict`）。ad-hoc `-` 与自定义 `-entitlements` 组合在当前 macOS 可通过 codesign，但仅适合本机调试，不能通过其他 Mac 的 Gatekeeper。
- **严格原子替换**：编译、图标/Info.plist 写入、签名与验签全部在输出 `.app` 同级目录下的 `.kite-bundle-*` staging 目录中完成。替换前再次复核目标必须是带 `Contents/Info.plist` 标记的非符号链接目录：
  - 目标不存在：`rename(staging, target)`。
  - 目标已存在：先 `rename(target, backup)` 到同级 `.kite-backup-*` 目录 → 再 `rename(staging, target)`。第二步失败立即 `rename(backup, target)` 回滚旧包；若回滚本身也失败，**绝不删除备份目录**，并在错误中输出备份绝对路径供人工恢复。成功后清理备份与 staging。任何编译/签名/重命名失败都不会破坏原有可用 bundle。

### 应用版本注入与解析

`app` 包导出可链接期覆盖变量 `Version`（`var Version = ""`）与 `func ResolveVersion() string`。解析优先级为：

1. `Version` 非空：返回 `strings.TrimSpace(Version)`（通过 `-ldflags "-X github.com/amuluze/kite/app.Version=1.2.3"` 或 `-ldflags` 同时传 `-X main.version=...` 注入）。
2. `Version` 为空时读取 `debug.ReadBuildInfo().Main.Version`：非空且非 `(devel)` 时返回该 Go module 版本（`go install module@tag` 构建时有效）。
3. 其余情况（本地 `go run`/`go build` 开发构建）返回 `"dev"`。

`kite build -ldflags` 不替你自动注入 `app.Version`，由调用方显式指定以避免覆盖用户自己的 `-X main.version=...` 约定。

## `kite dmg`：生成 DMG

```sh
kite dmg -o dist/MyApp-universal2.dmg -volname "MyApp" \
  -fs HFS+ -sign "Developer ID Application: Your Org (TEAMID)" \
  dist/MyApp.app
```

`kite dmg` 要求至少一个位置参数 `<App.app> [more App.app ...]`，缺少位置参数时退出码为 `2`。底层函数为 `internal/bundle.CreateDMG`。

### kite dmg 参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-dir` | `.` | 工作目录；相对 `-o` 和相对 `.app` 路径均相对此目录解析。 |
| `-format` | `UDZO` | `hdiutil create -format` 镜像格式代码（4 位大写字母或数字，默认压缩 `UDZO`）。 |
| `-fs` | `HFS+` | DMG 文件系统：默认 `HFS+`（跨 macOS 版本兼容性最好），也可选 `APFS`；其余值在预检拒绝。 |
| `-o` | `""` | 输出 `.dmg` 路径（省略 `.dmg` 自动补上）；`""` 默认取第一个 App 名的 `<AppName>.dmg`（位于 `-dir` 下）。 |
| `-sign` | `""` | 可选 DMG `codesign` 签名身份；`""` 表示不签名 DMG 镜像本身。签名后自动运行 `codesign --verify --strict`。 |
| `-timestamp` | `auto` | 三态 DMG 时间戳参数：`auto` 下非空且非 `-` 的签名身份默认加 `--timestamp`，ad-hoc `-` 不加。 |
| `-volname` | `""` | DMG 卷名；`""` 默认取第一个 App 去掉 `.app` 的名称。拒绝 `/`、`\`、控制换行符、以 `-` 开头及超过 255 字符的名称。 |

**安全与失败语义**：

- 每个输入 `.app` 必须是存在、非符号链接且包含 `Contents/Info.plist` 的 bundle；同名多个 `.app` 会冲突被拒绝。名为 `Applications.app`（或与 `Applications` 同名的 `.app`）会与 DMG 根目录的 `/Applications` 链接冲突，同样拒绝。
- staging 源目录由打包器自己新建，里面固定创建指向 `/Applications` 的符号链接并复核 `readlink` 结果等于 `/Applications`——绝不使用用户传入的任意链接目标。
- `-o` 若已存在，只允许是**普通 `.dmg` 文件**；拒绝覆盖目录或符号链接，也拒绝把 DMG 写到源 `.app` 内部（防止递归自包含）。
- 所有写入与 `hdiutil create` 都在同级 `.kite-dmg-*` staging 目录中完成，随后运行 `hdiutil verify`，可选 `codesign`，全部通过后用同文件系统 `os.Rename` 原子替换已有普通 `.dmg` 文件。任一步失败旧 `.dmg` 原封不动，staging 自动清理。
- 说明：当前 macOS 上 `hdiutil create` 在 stderr 输出一条 `hdiutil create` 语法弃用提示（推荐未来改用 `diskutil image ...`），属于系统工具的非阻断警告，命令退出码为 `0` 时正常继续。

## `kite notarize`：公证、staple 与 Gatekeeper 评估

```sh
# 方式 A：使用预先创建的钥匙串 profile（推荐用 notarytool store-credentials 创建，密码不进脚本）
kite notarize -keychain-profile my-notary-profile -timeout 30m dist/MyApp-universal2.dmg

# 方式 B：App Store Connect API Key（CI 非交互推荐）
kite notarize --key AuthKey.p8 --key-id KEY1234567 --issuer 69a6de7e-xxxx-xxxx-xxxx-xxxxxxxxxxxx dist/MyApp.dmg
```

Go `flag` 解析器同时接受单横线 `-key` 与双横线 `--key` 两种写法。位置参数要求**恰好 1 个** `<App.app|file.dmg>`，缺失或多余位置参数退出码为 `2`。

### kite notarize 参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-dir` | `.` | 工作目录；相对目标路径与相对 `-key` 私钥文件路径都相对此目录解析。 |
| `-issuer` | `""` | App Store Connect Issuer ID（UUID）；API Key 模式三件套之一。 |
| `-key` | `""` | App Store Connect API `.p8` 私钥文件路径（仅把文件路径传给 `notarytool --key`，私钥文件内容绝不打印或放入 argv）。须同时给 `-key-id` 与 `-issuer`。 |
| `-key-id` | `""` | App Store Connect API Key ID；与 `-key`、`-issuer` 一起使用。 |
| `-keychain-profile` | `""` | `notarytool` 钥匙串 profile 名称（CI 可用 `xcrun notarytool store-credentials` 在临时 keychain 中预建）。与 `-key`/`-key-id`/`-issuer` 互斥。 |
| `-timeout` | `30m0s` | `notarytool wait` 有界等待时长（Go duration 值，如 `30m`、`1h`、`90s`；必须为不小于 1 秒的整秒数，且 `notarytool` 参数会格式化为整数+单一 `s`/`m`/`h` 后缀）。 |

**凭据安全规则**：

- 只支持 `keychain-profile` 或完整的 `key`/`key-id`/`issuer` 三件套，二者互斥；少传任意一项 API Key 字段或两者同时传都会报错退出（退出码 `1`）。没有任何合法凭据时也直接报错。
- **故意不提供 `--password` / `-password` flag**：把 app-specific password 写在命令行参数里会暴露在 `ps` 进程列表和 CI 日志中；传入 `-password` 会作为未定义参数被 `flag` 拒绝并以退出码 `2` 结束。交互式本机创建 profile 请使用 `xcrun notarytool store-credentials`（它会走安全提示）。

**执行顺序与可恢复超时**：

1. 预检目标路径：`.app` 必须是含 `Contents/Info.plist` 的非符号链接目录；`.dmg` 必须是普通文件。目标不合法时在任何外部工具调用前退出。
2. `.dmg` 直接作为提交归档；`.app` 先用 `ditto -c -k --keepParent <App.app> <临时zip>` 打成 zip 包再提交，但后续 staple/validate/spctl 仍作用于原 `.app`（临时 zip 用后清理）。
3. 执行 `xcrun notarytool submit <archive> <凭据> --output-format json --no-progress`，解析返回 JSON 的 `id`（submission UUID）。
4. 执行 `xcrun notarytool wait <id> <凭据> --timeout <时长>`（外层 Go context 额外加 2 分钟进程退出余量），随后查询 `xcrun notarytool info <id> <凭据> --output-format json --no-progress` 以 JSON `status` 为准。
5. **只有 `status` 为 `Accepted`**（忽略大小写比较）才依次执行 `xcrun stapler staple <target>` → `xcrun stapler validate <target>` → Gatekeeper `spctl`：`.app` 运行 `spctl -a -t exec -vv <App.app>`，`.dmg` 运行 `spctl -a -t open --context context:primary-signature -vv <file.dmg>`。任何一步失败立即短路，后续工具不再执行。
6. 一旦拿到 submission ID，无论后续成功还是失败都会返回 `SubmissionID`；CLI 在 stderr 输出 `notary submission id: <uuid>`，并在超时时提示使用 `notarytool info`/`wait` **续查同一 submission**，而不是重复上传归档。成功时 stdout 输出 `<submissionID>\tAccepted`。

## `kite vet`：反应式静态检查

```sh
kite vet ./internal/ui ./apps/repolens
```

`kite vet <package-pattern> [more patterns...]` 对指定包的非测试 Go 文件做 Kite 反应式代码静态检查（标准库 `go/ast` + `go/types`，不引入新依赖；退出码 `0` 干净 / `1` 发现问题 / `2` 用法或加载错误）：

| 规则 | 检查内容 | 建议做法 |
| --- | --- | --- |
| `KV101` | 进程级 `ui.Post(...)` | 使用目标窗口的 `Engine.Post` 或 `Context.Post` 并检查返回值 |
| `KV102` | 未检查 `Engine.Post` / `Context.Post` 返回值 | 引擎关闭时返回 `false`，应据返回值退出投递泵 |
| `KV103` | 后台 goroutine 或 `time.AfterFunc` 中调用 `Signal.Set`/`Update` | 通过目标 `Engine.Post` 回到 UI 线程 |
| `KV104` | `Draw`/`DrawOver` 回调中调用 `Signal.Set`/`Update` | 用 `Peek` 读取并在 `Effect` 或外部事件中更新后 `Repaint` |
| `KV105` | 跨 goroutine 传递或捕获 `*ui.Node` / `*ui.Engine` | 只传纯 Go 数据与 `Engine.Post` 回调 |

## 在 CI 中分发：`.github/workflows/release.yml`

仓库新增 [release.yml](https://github.com/amuluze/kite/blob/main/.github/workflows/release.yml) 流水线（与 `ci.yml` 并存）：

- **触发方式**：仅 `push` tag `v*` 与手动 `workflow_dispatch`（输入 `dry_run`，默认 `true`）。**没有 `pull_request` 触发器**，fork PR 永远无法运行发布 job。
- **三个 job 与权限隔离**：
  - 顶层 `permissions` 默认 `contents: read`。
  - `preflight`（`ubuntu-latest`，`contents: read`）：在 `push` tag 事件下校验严格 semver（支持 `v0.8.0` 与 `v0.8.0-alpha.1` 这类预发布 semver，拒绝 `vlatest`）、tag commit 是 `origin/main` 的祖先、`README.md` 中 ``当前版本：`tag` `` 与 tag 完全一致（job `env` 设 `README_VERSION_CHECK: "0"` 可关闭此项以适配下游应用 README 格式）、该 commit 上 `go` 与 `docs` 两个必需 CI check 的最新状态均为 `completed` + `success`。同名 GitHub Release **已存在但 `assets` 为 0**（预先建好的纯源码 Release）时**允许继续**，以便后续首次上传二进制资产；只有已存在且含任意资产时才失败退出，防止覆盖已发布产物。手动 `workflow_dispatch` 跳过 tag 检查，只跑 dry-run。
  - `dry-run`（`macos-15-intel`，`contents: read`）：跑 `internal/bundle` 与 `cmd/kite` 的契约测试，并按 tag（非 tag 触发用 `0.0.0`）派生的 `SHORT_VERSION` 与 job `env` 的 `APP_SLUG`/`APP_PACKAGE`/`APP_BUNDLE_ID` 真实构建 ad-hoc universal2 `.app` 和未签名 DMG，自动定位 `Contents/MacOS/` 下可执行文件执行 `lipo -verify_arch`，再执行 `codesign --verify --deep --strict`、`hdiutil verify` 和 `SHA256SUMS`。**不导入证书、不创建公开 Release**，用于验证打包流水线本身可用。
  - `build-signed`（`macos-15-intel`，`needs: [preflight, dry-run]`，`if: github.event_name == 'push' && startsWith(github.ref, 'refs/tags/v') && vars.KITE_SIGNED_RELEASE == 'true'`）：绑定 GitHub Environment `release`（建议在仓库 Settings → Environments → `release` 配置必需维护者审批与 tag 保护规则）并拥有 `contents: write` 权限；**必须同时满足** `push` tag、通过前两道门禁且仓库 Actions Variable `KITE_SIGNED_RELEASE` 设为字符串 `true` 才运行。未开启该 Variable 的纯源码框架仓在 tag push 时只跑 preflight + 无证书 dry-run，`build-signed` 记为 `skipped`，整个 workflow 以 `success` 正常结束而不会因缺 secrets 报错。

**仓库 Variable 与 `release` Environment secrets**：

要启用签名公证二进制分发，先在 GitHub 仓库 **Settings → Secrets and variables → Actions → Variables** 新增 Repository variable `KITE_SIGNED_RELEASE=true`（框架仓 `amuluze/kite` 保持默认不发二进制），再在 **Settings → Environments → `release`** 配置以下 secrets：

| 配置项 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `KITE_SIGNED_RELEASE` | Repository Variable（非 secret） | 启用二进制发布时必填 `true` | 字符串 `true` 才触发 tag push 的 `build-signed`；未设或非 `true` 时 tag push 只做无证书构建验证 |

**`release` Environment secrets 列表**：

| Secret 名 | 必填 | 说明 |
| --- | --- | --- |
| `APPLE_CERT_P12_BASE64` | 是 | Developer ID Application 证书的 `.p12` 导出文件经 base64 编码后的字符串（macOS 可用 `base64 -i cert.p12` 生成）。 |
| `APPLE_CERT_P12_PASSWORD` | 是 | 导出 `.p12` 时的密码（通过 `security import ... -P` 传给 `security` 参数，不经 shell 命令字符串拼接、脚本首行 `set +x` 关闭 trace）。 |
| `NOTARY_KEY_P8_BASE64` | 是 | App Store Connect API Key `.p8` 文件的 base64 内容，写入临时 `0700` 目录下 `0600` 权限文件后传给 `notarytool --key`。 |
| `NOTARY_KEY_ID` | 是 | App Store Connect API Key ID。 |
| `NOTARY_ISSUER` | 是 | App Store Connect Issuer UUID。 |
| `DEVELOPER_ID_APPLICATION` | 否 | 显式指定 `codesign` identity 全称（如 `Developer ID Application: Example Org (ABCDE12345)`）；留空时脚本从临时 keychain 的 `security find-identity` 自动提取 `Developer ID Application: ...` 项。 |
| `ENTITLEMENTS_PLIST_BASE64` | 否 | 可选自定义 entitlements XML plist 的 base64 内容；非空时解码到临时文件并给 `kite build` 传 `-entitlements`。 |

**签名与发布步骤中的安全机制**：

- 临时 keychain 建在 `$RUNNER_TEMP/kite-release`（权限 `0700`）内，密码由每次运行的 `openssl rand -hex 32` 随机生成且从不打印；解码的 `.p12`、`.p8`、entitlements 也放在该私有目录内。导入证书后执行 `security set-key-partition-list -S apple-tool:,apple:` 避免非交互 codesign 弹出钥匙串授权框。
- 清理使用 shell `trap cleanup EXIT` 兜底：无论构建、签名、公证还是 `spctl` 哪一步失败退出，都会 `security delete-keychain` 删除临时 keychain 并 `rm -rf` 整个临时目录。紧随其后的 `Assert temporary keychain removed` 步骤带 `if: always()`，再次断言临时目录已不存在且 keychain 不在 user 搜索列表中。
- 公证完成后脚本还会对 `.app` 运行 `stapler staple`/`validate`（向 Apple 服务器拉取该已签发票据，不重复上传），产出 `.dmg` 与 `.zip` 两种安装包，并用 `go version -m` 生成 `sbom.txt`、用 `shasum -a 256` 生成 `SHA256SUMS`。
- `Publish GitHub Release from verified artifacts` 独立步骤在成功后才运行（`if: success()`），发布前再次核对资产数量且**绝不带 `--clobber`**：① Release 不存在时调用 `gh release create` 创建并附带产物与自动生成的 Release Notes（含 `-` 的 tag 自动加 `--prerelease`）；② Release 已存在但 `assets` 为 0（先建源码 Release 再推 tag 的常见流程）时调用 `gh release upload` 首次上传产物，**保留维护者原有 Release Notes 不覆盖**；③ Release 已含任意资产时立即报错退出。上传文件为 `<APP_SLUG>-<version>-universal2.dmg`、`<APP_SLUG>-<version>-universal2.zip`、`appcast.json`、`SHA256SUMS`、`sbom.txt`。步骤中自动生成的 `NOTES` 正文与纯源码 Release 共用同一套**统一四段模板**（固定 `## 安装与升级` / `## 主要变化` / `## API 与兼容性` / `## 边界与验证` 四段，详细产物与迁移清单放在 `<details>` 内，不写死 `/releases/latest` 指向某版本）。

- **Release Notes 模板工具（`internal/tools/releasenotes`）**：纯源码框架 Release（`KITE_SIGNED_RELEASE` 未设置时由维护者在 tag 的 `preflight`/`dry-run` 通过后手工创建）统一使用 `internal/tools/releasenotes` 生成与校验，完整流程见 `TEST.md` §2.2：
  - 生成草稿：`CGO_ENABLED=0 go run ./internal/tools/releasenotes render -tag v1.5.3 -prev v1.5.2 -out /tmp/release-notes.md`（RC 自动标预发布；加 `-binary` 可生成签名二进制模板）。
  - 填实所有 `待填写` 项后运行发布前校验：`CGO_ENABLED=0 go run ./internal/tools/releasenotes check -tag v1.5.3 -file /tmp/release-notes.md`；退出码非 0 时禁止执行 `gh release create`。
  - 校验规则由 `internal/tools/releasenotes/main_test.go` 在常规 `go test ./...` 中自动执行（含对本 workflow 内嵌 `NOTES` heredoc 的四段模板校验）。

- 无 Apple 证书时，`.github/workflows/release.yml` 的安全性由 `internal/bundle/release_workflow_test.go` 在常规 `ci.yml` 的 `go test ./...` 中守护：测试静态断言权限与 secrets 隔离、无 `--clobber`/`--password`，并提取上述实际 bash 步骤脚本在伪工具环境中实跑，覆盖成功与注入失败时临时 keychain 和 `.p12` 都被清理、输出不含秘密内容、appcast 产物 URL/大小/SHA-256 与下游 `APP_SLUG` 和仓库归属一致，以及 preflight/publish 在 Release 不存在、0 资产源码 Release、已有资产 Release 三种状态下的分支与拒绝覆盖行为；`dry-run` 步骤脚本也在临时目录下以伪 `go`/`lipo` 等工具实跑核对参数派生与可执行文件查找。
- 手动 dry-run 触发方式（需已登录有权限的 `gh` 并获授权）：`gh workflow run release.yml --ref main -f dry_run=true`。正式分发 tag 需先确认 `main` 对应提交 CI 全绿（开启 README 检查时 `README.md` 版本已对齐）。

`build-signed` 还会把 stapled 后的 `.app` 打成 `<APP_SLUG>-<VERSION>-universal2.zip`（纯 Go `update` 包的下载安装包格式），并在 `$WORK_DIR` 内用 `internal/tools/updatetool` 对 Ed25519 更新密钥做配对自测（`UPDATE_ED25519_PRIVATE_KEY` / `UPDATE_ED25519_PUBLIC_KEY` 两个 Environment secret，均为 base64 编码原始密钥字节；同样先检查非空、只经 `env:` 与 `0600` 文件传递、签名后立即删除文件并受 `trap` 清理保护），生成 `appcast.json` 并计入 `SHA256SUMS`，最后经 `gh release create`（新建 Release）或 `gh release upload`（0 资产既有源码 Release 首次上传）发布。应用侧接入见 [自动更新](/docs/updating/)。

### 下游应用仓库复用 `release.yml` 的约定

`release.yml` 默认打包的是本仓示例 `./examples/counter`（便于框架自测更新链路），**框架仓自身以 Go module 源码 tag 分发，不提供 Kite 框架的 `appcast.json`**。下游桌面应用复制该 workflow 到**应用自己的仓库**后，按以下清单修改 `build-signed`（以及对应 `dry-run`）job 的 `env` 与仓库配置：

- `APP_PACKAGE`：应用 `main` 包路径（如 `.` 或 `./cmd/myapp`）。
- `APP_NAME`：应用显示名（用作 `CFBundleName` 与 DMG 卷名）。
- `APP_SLUG`：产物文件名前缀（如 `MyApp` → `MyApp-1.2.3-universal2.dmg` / `.zip`，决定 `appcast.json` 里的下载文件名）。脚本会在 `Contents/MacOS/` 下自动查找可执行文件做 `lipo` 和 SBOM，无需与 `APP_NAME` 的去空格形式一致。
- `APP_BUNDLE_ID`：应用 Bundle ID（如 `com.example.myapp`）。ad-hoc 与正式包、安装更新前后的 `CFBundleIdentifier` 必须保持一致，否则 updater 复核会拒绝替换。
- `README_VERSION_CHECK`：默认 `"1"` 要求 README 含 ``当前版本：`vX.Y.Z` ``；应用 README 无此格式时设为 `"0"`。同时 preflight 默认检查名为 `go` 和 `docs` 的 CI check-runs，应用仓库需有同名 CI job 或同步修改 preflight 的检查名。
- 在应用仓库创建 Environment `release`、填入上表 secrets，并把应用内嵌的 Ed25519 公钥与该 Environment 的 `UPDATE_ED25519_PUBLIC_KEY` 配对；最后设仓库 Variable `KITE_SIGNED_RELEASE=true`。

配置完成后，`appcast.json` 的 artifact URL 与固定更新地址会自动落在**应用仓库自己的 Releases**（`https://github.com/<应用owner>/<应用repo>/releases/...`），与 Kite 框架仓解耦。

## 验证方式与当前边界

本机手动检查打包与 DMG 产物：

```sh
plutil -lint dist/MyApp.app/Contents/Info.plist
codesign --verify --deep --strict --verbose=2 dist/MyApp.app
codesign -d --entitlements :- dist/MyApp.app
go version -m dist/MyApp.app/Contents/MacOS/* | grep CGO_ENABLED
lipo dist/MyApp.app/Contents/MacOS/* -verify_arch arm64
lipo dist/MyApp.app/Contents/MacOS/* -verify_arch x86_64
hdiutil verify dist/MyApp-universal2.dmg
```

## 凭据齐备后的本机公证与签名更新闭环 Runbook

当前仓库本机在 2026-12-26 复核时没有可用的 `Developer ID Application` 签名身份与公证凭据（见下方测试矩阵），因此以下步骤在本机仍标 `不可验证`/`未执行`。在具备 **有效 Developer ID Application 证书私钥 + App Store Connect API Key（`.p8` + key-id + issuer）** 的机器上，可按以下命令顺序做不碰框架仓正式 Release 的真实闭环演练（建议把示例产物上传到**独立演练仓库**的预发布 tag 下以获取 HTTPS 资产 URL，`update` 强制要求 `https`）：

```bash
set -euo pipefail
IDENTITY="Developer ID Application: Example Org (ABCDE12345)"   # security find-identity -v -p codesigning 实际全称
PROFILE="kite-rehearsal-notary"                                 # notarytool store-credentials 创建的钥匙串 profile
# 0. 一次性把 App Store Connect API Key 存入钥匙串 profile（交互式安全提示，密码绝不进命令行参数）：
# xcrun notarytool store-credentials "$PROFILE" --key AuthKey_XXXX.p8 --key-id KEY1234567 --issuer 69a6de7e-xxxx-xxxx-xxxx-xxxxxxxxxxxx
security find-identity -v -p codesigning | grep -F "$IDENTITY"
xcrun notarytool history --keychain-profile "$PROFILE" >/dev/null   # 先确认 profile 可调用公证 API

# 1. 构建两版 TeamID 与 BundleID 完全相同的签名 universal2 应用：旧版 0.9.9（内置演练公钥与 AppcastURL）与新版 0.9.10
#    应用代码通过 update.Config{PublicKey, AppcastURL: "https://github.com/<owner>/<rehearsal-repo>/releases/download/<tag>/appcast.json", CurrentVersion: app.Version, ...}
#    主动 Check/Download/InstallAndRelaunch（演练 app 内将 main.embeddedPubHex 解码为 ed25519.PublicKey 传入 PublicKey）；
#    kite build 的 -hardened-runtime 与 -timestamp 对 Developer ID 默认为 auto 开启。
go run ./internal/tools/updatetool keygen -key-out upd.key -pub-out upd.pub   # 一次性演练密钥对（私钥保持 0600）
go run ./internal/tools/updatetool selftest -private upd.key -public upd.pub
PUB_HEX=$(xxd -p -c 64 upd.pub)
for VER in 0.9.9 0.9.10; do
  go run ./cmd/kite build -universal -sign "$IDENTITY" -hardened-runtime -timestamp \
    -id com.example.update-rehearsal -name UpdateRehearsal -version "$VER" \
    -ldflags "-X github.com/amuluze/kite/app.Version=${VER} -X main.embeddedPubHex=${PUB_HEX}" \
    -o "dist/${VER}/UpdateRehearsal.app" ./apps/repolens   # 换成实际消费 update 的演练 app 包路径
  go run ./cmd/kite dmg -sign "$IDENTITY" -o "dist/UpdateRehearsal-${VER}.dmg" "dist/${VER}/UpdateRehearsal.app"
  go run ./cmd/kite notarize -keychain-profile "$PROFILE" -timeout 30m "dist/UpdateRehearsal-${VER}.dmg"
  xcrun stapler validate "dist/UpdateRehearsal-${VER}.dmg"
  spctl -a -t open --context context:primary-signature -v "dist/UpdateRehearsal-${VER}.dmg"
  codesign --verify --deep --strict --verbose=2 "dist/${VER}/UpdateRehearsal.app"
done

# 2. 生成 zip（保留 codesign 元数据的 ditto zip）并用 Ed25519 生成 appcast.json（HTTPS URL 必须与演练 Release 资产地址一致）
mkdir -p dist/zip
ditto -c -k --keepParent "dist/0.9.10/UpdateRehearsal.app" "dist/zip/UpdateRehearsal-0.9.10.app.zip"
go run ./internal/tools/updatetool manifest -version 0.9.10 -min-os 12.0 \
  -notes-url "https://github.com/<owner>/<rehearsal-repo>/releases/tag/v0.9.10-rehearsal" \
  -key-id rehearsal-key -private upd.key \
  -artifact "darwin:universal2:dist/zip/UpdateRehearsal-0.9.10.app.zip:https://github.com/<owner>/<rehearsal-repo>/releases/download/v0.9.10-rehearsal/UpdateRehearsal-0.9.10.app.zip" \
  -out dist/appcast.json

# 3. 发布到演练仓库预发布 tag（应用自身钉住 AppcastURL 到该显式 tag URL，不用 latest），并把 0.9.9 安装到 /Applications 后实跑更新：
# gh release create v0.9.10-rehearsal --prerelease --title "rehearsal 0.9.10" dist/zip/UpdateRehearsal-0.9.10.app.zip dist/appcast.json
# cp -R dist/0.9.9/UpdateRehearsal.app /Applications/UpdateRehearsal.app && open /Applications/UpdateRehearsal.app
# 在应用内触发 Check/Download/InstallAndRelaunch，确认：HTTPS 下载与 Ed25519 验签通过、codesign/TeamID/BundleID 校验通过、
# helper 同卷切换成功并重启为 0.9.10；再在干净测试用户下注入非零退出/损坏包验证自动回滚与 quarantine 首次启动放行。
```

测试覆盖矩阵（遵循 `TEST.md` 四态，详细证据见仓库 `.plans/archive/v0-8-0-distribution-release.md`）：

- **已通过自动化测试覆盖**：Info.plist 合并优先级与类型保留、非法 entitlements 拒绝、默认 `LSMinimumSystemVersion=12.0` 与 `<12.0` 拒绝、`icns` magic/长度与 `iconutil` 双重校验、原子替换三次 rename（移动旧包/发布新包/回滚）逐级失败注入、DMG 伪工具顺序与失败保留旧镜像、真实 `hdiutil` 生成/校验/只读挂载并在挂载卷内运行可执行文件、公证凭据互斥与伪 `notarytool`/`stapler`/`spctl` 顺序和短路、超时 submission ID 传递、临时 keychain 脚本清理与秘密零泄漏契约、CLI 参数与 `packaging.md` 门禁对账。
- **不可验证（当前环境不具备条件）**：真实 `Developer ID Application` 证书签名后的 Apple 公证服务提交、真实 `stapler staple` 票据下载、在带 quarantine 属性的干净 macOS 用户或虚拟机上双击 DMG 后 Gatekeeper 直接放行，以及在 Intel Mac 与 Apple Silicon（含 Rosetta）上分别实跑正式分发产物。**2026-12-26 复核**：本机所有用户钥匙串与 `/Library/Keychains/System.keychain` 的 `security find-identity -v -p codesigning` 均返回 **0 valid identities**（先前钥匙串中的 Developer ID Application 身份当前已不可用），`security find-generic-password -s com.apple.gke.notary.tool` 无记录，无 `AuthKey_*.p8` 或 `~/.appstoreconnect/private_keys`，GitHub `release` Environment API 返回 404。这些步骤需要有效的 Apple Developer Program 证书与公证凭据（以及受保护的 `release` Environment secrets），无凭据环境绝不能写成已通过（凭据到位后的逐步演练命令见上文 Runbook）。源码 `go test` 与 dry-run 通过不代表公证产物已通过 Gatekeeper。
- **非目标**：Windows 安装包/签名、Mac App Store 沙盒打包上传、像素级自定义 DMG 背景布局与 `.DS_Store` 定位（不依赖 Python/`osascript`）。自动更新已由显式 opt-in 的独立包 `github.com/amuluze/kite/update` 提供（不进 `ui` 依赖闭包，`kite build` 不默认捆绑），详见 [自动更新](/docs/updating/)。
