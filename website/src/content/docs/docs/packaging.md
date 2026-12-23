---
title: 打包与代码签名
description: 使用 kite build 将纯 Go 可执行文件打包为带 Info.plist 的 macOS .app 并进行 codesign 签名与校验。
---

Kite 仓库内置纯 Go 打包 CLI：`cmd/kite`。它在构建时调用 Go 工具链并强制 `CGO_ENABLED=0`（即使当前 shell 设置了 `CGO_ENABLED=1`），生成标准的 macOS `.app` 目录；可选择调用系统 `codesign` 签名并自动执行 `codesign --verify --strict` 校验。打包工具通过 `os/exec` 调用外部命令，不会给应用引入 cgo 或额外 Go 依赖。

## 基本用法

可以直接用 `go run` 调用仓库内 CLI，也可以先安装：

```sh
# 方式一：在 Kite 仓库中直接运行（package 可写相对 -dir 的包路径）
go run ./cmd/kite build \
  -dir . \
  -o dist/Counter.app \
  -name "Kite Counter" \
  -id com.amuluze.kite.counter \
  -version 1.0.0 \
  -build-version 1 \
  -sign - \
  ./examples/counter

# 方式二：安装 kite 命令后在自己的应用仓库里使用
go install github.com/amuluze/kite/cmd/kite
cd /path/to/myapp
kite build -o MyApp.app -name MyApp -id com.example.myapp -sign -
```

不带 `-sign` 时生成未经过 bundle 签名的 `.app`（Go 链接器在 arm64 上仍会生成可执行文件自身的 ad-hoc 代码签名）。本地开发最常见的是 `-sign -`（ad-hoc 签名），不需要 Apple 开发者账号或钥匙串证书。

## 参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| 位置参数 `[package]` | `.` | 传给 `go build` 的 Go 包路径（在 `-dir` 目录下解析）。 |
| `-dir` | `.` | 构建工作目录；相对 `-o` 与相对 `-icon` 都相对此目录解析。 |
| `-o` | `<可执行名>.app`（位于 `-dir` 下） | 输出 `.app` 路径；省略末尾 `.app` 时自动补上。 |
| `-name` | 包最后一段或目录名 | `CFBundleName` 显示名称；主可执行文件名由它清洗得到（非字母数字、`.`、`_`、`-` 的连续字符替换为 `-`）。 |
| `-id` | `com.kite.<小写名称>` | `CFBundleIdentifier`；须为含点的反向域名样式，仅含字母、数字、`.`、`-`。 |
| `-version` | `0.1.0` | `CFBundleShortVersionString`；1–3 段整数点分。 |
| `-build-version` | `1` | `CFBundleVersion`；1–3 段整数点分。 |
| `-min-macos` | 不写入 | 设置时写入 `LSMinimumSystemVersion`（例如 `12.0`）。 |
| `-icon` | 不设置 | 指向 `.icns` 文件；复制为 `Contents/Resources/AppIcon.icns` 并写入 `CFBundleIconFile`。 |
| `-sign` | 空（不签名 bundle） | 传给 `codesign --force --sign` 的 identity 字符串；填 `-` 表示 ad-hoc 签名。参数作为独立 argv 传递，不经 shell。 |
| `-universal` | `false` | 分别以 `GOOS=darwin GOARCH=arm64` 与 `GOARCH=amd64`、`CGO_ENABLED=0` 构建两份瘦二进制，用系统 `lipo -create` 合并并逐个执行 `lipo <binary> -verify_arch arm64` 与 `lipo <binary> -verify_arch x86_64`（输入文件位于 `-verify_arch` 命令前，兼容 Xcode 16 严格参数顺序）校验后签名；覆盖环境中已有的 `GOARCH`/`CGO_ENABLED`。 |

## 生成的目录结构

```text
MyApp.app/
└── Contents/
    ├── Info.plist
    ├── MacOS/
    │   └── MyApp              # CGO_ENABLED=0 可执行文件（-universal 时为 arm64+x86_64 universal2）
    └── Resources/
        └── AppIcon.icns       # 仅传 -icon 时存在
```

`Info.plist` 固定包含 `CFBundlePackageType = APPL`、`CFBundleSupportedPlatforms = [MacOSX]`、`CFBundleExecutable`、`CFBundleIdentifier`、名称与版本字段，并设置 **`NSHighResolutionCapable = true`**，保证 Retina 屏幕按原生像素密度绘制。所有字符串经过 XML 转义。

## 覆盖保护与失败安全

- 构建、资源写入、签名和签名验证全部在输出目录同级的临时 staging 目录中完成；全部成功后才替换旧的输出 `.app`。如果编译、签名或验证失败，**原来的 `.app` 保持不变**（有伪 `go`/`codesign`/`lipo` 工具失败注入测试覆盖）。当前发布替换动作是 `os.RemoveAll` 后 `os.Rename`：若新包已就绪但 `Rename` 本身发生底层文件系统错误，旧包可能已被删除，严格事务式交换列入后续路线图加固项。
- 若输出路径已存在，打包器会拒绝符号链接、普通文件，以及缺少 `Contents/Info.plist` 的普通目录，避免把同名的普通资料文件夹当作旧 bundle 删除。每次成功重建都会清理旧 bundle 里残留的资源文件。
- 打包成功后在终端会输出最终 `.app` 的绝对路径。

## 验证打包产物

CLI 和 `internal/bundle` 测试会在每次签名后自动执行严格校验。也可以手动检查：

```sh
APP=dist/Counter.app
plutil -lint "$APP/Contents/Info.plist"
codesign --verify --strict --verbose=2 "$APP"
go version -m "$APP/Contents/MacOS/Kite-Counter" | grep CGO_ENABLED
```

打包测试覆盖：端到端构建一个临时 Go module，强制把环境 `CGO_ENABLED=1` 覆盖回 `0`，运行生成的可执行文件核对输出；检查 `go version -m` 含 `CGO_ENABLED=0`、plist 字段与图标复制、二次重建清理陈旧文件；并使用 `-sign -` 生成 ad-hoc 签名 bundle 后通过 `codesign --verify --strict` 并再次运行签名后的二进制。失败注入测试用临时 PATH 中的伪 `go`/`codesign`/`lipo` 脚本确认外部工具确实被调用后失败，并断言旧有效 bundle 二进制哈希不变且 staging 目录被清理。

## 当前边界

- 只能在 **macOS 主机**上构建 `.app`（非 macOS 调用 `bundle.Build` 返回明确错误；非 macOS 构建 CLI 本身可以通过编译检查）。
- 默认生成单一架构二进制（默认主机 `GOARCH`，也可用环境变量 `GOARCH` 交叉编译纯 Go 二进制）；传 `-universal` 时构建 arm64 与 x86_64 两份并用 `lipo` 合并为 universal2，合并发生在 codesign 签名之前，因此签名覆盖全部架构切片。
- ad-hoc 签名适合本机运行，不能通过其他 Mac 的 Gatekeeper 分发检查。使用 `"Developer ID Application: ..."` 身份可完成基础 codesign，但 **hardened runtime / entitlements 自定义参数、Apple 公证（notarytool）与 staple、DMG/安装器制作** 尚未集成；需要这些步骤时可在生成 `.app` 后自行执行 `codesign`、`xcrun notarytool` 与 `stapler`。
