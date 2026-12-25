# 优先级 3：非示例真实应用（RepoLens）与弹层模型 dogfooding

> 状态: done（2026-12-25 完成 RepoLens 真实 Git 工作台、公开弹层模型、dogfooding 框架缺陷修复、真实签名更新闭环与全部门禁，经用户授权 PR #17 squash 合并至 `main`（提交 `8a9fe10`，合并前 CI 双绿）；已归档至 `.plans/archive/`）
> 分支: `feat/priority-3-repolens-real-app`（基线 `main` `0a89e13`，PR #16 合并后；不授权前不推送/不开 PR）
> 来源: 2026-12-25 深入审计「优先级 3：用一个非示例真实应用打破自产自销」（原文检索自本会话压缩前审计回复 entry `70dbdbb1`）。

## 目标与非目标

目标：
1. 在 `apps/repolens/` 构建一个真实 macOS Git 仓库工作台产品（非玩具示例，区别于 `examples/`）：
   - 几千行真实功能代码（非凑行数样板），只 import 公开 Kite 包（`github.com/amuluze/kite`、`ui`、`update`）与标准库；以**静态 AST import 门禁测试**禁止 `apps/repolens/**` import `github.com/amuluze/kite/internal/...` 或 `cmd/...`。
   - 本地 Git 核心闭环（无需网络/凭据即可用）：打开仓库（原生目录面板 + 拖拽文件夹 + 最近打开列表）→ 分支/标签 Tree（Combobox 过滤当前分支切换）→ 虚拟化多列排序 Table 提交列表（支持作者/文本过滤、分页加载更多、右键 ContextMenu 复制哈希/建分支）→ 详情 Tabs（提交详情、Diff 行级虚拟化查看器按行着色、变更文件树、工作区状态与 diff）。
   - 异步与并发纪律：所有 git 子进程后台执行，`GIT_TERMINAL_PROMPT=0` 禁止凭据交互挂起、`context.WithTimeout` 超时、取消与 generation 丢弃迟到结果、`Async` / `Context.Post` / `ui.Post` 回主线程更新 UI，绝不后台 goroutine 直接 `Signal.Set`（自有框架外代码严格遵守——Tester `OwnedWrites`/`Untracked`/`StaticEffects` 全部零误报作为应用测试断言！）。
   - 真实桌面外壳：应用主菜单（App/File/View/Repository/Help，含快捷键、动态 Checked/Disabled 通过 `MenuHandle` 更新）、`StatusItem`（可选菜单栏状态项）、窗口 frame JSON 持久化（`SaveWindowFrame`/`RestoreWindowFrame`）+ 偏好设置 JSON 原子持久化、`TerminateAfterLastWindowClosed=false` + `OnReopen` 恢复主窗口、设置独立第二窗口（单实例复用与 Focus，含 FormField/RadioGroup/Switch/Slider/Combobox/Progress 与更新区）、原生文件/文件夹对话框。
   - 真实弹层模型：在 `ui` 内部 overlayLayer 上定公开 `(*Node).Dialog` / `(*Node).Popover` / `NewToaster`（全部 `Experimental:`，G8 冻结基线保持 **809** 不变），由本应用真实使用：新建分支 Dialog（表单校验 + FieldError + 嵌套 Combobox/输入）、危险操作确认 Dialog、快捷键/关于 Dialog；仓库信息非模态 Popover；操作结果 Toast（自动消退、手动关闭、栈上限）。
   - 自动更新：通过公开 `update` 包 `Updater`/`UpdaterModel` 接入设置窗口与菜单「检查更新…」；提供配置态与未配置态（缺 AppcastURL/公钥时 UI 明确显示“未配置更新源”而不是启动崩溃）；本机 ad-hoc 真实签名 E2E 测试跑通 `Check`→签名/SHA256/解压/验签→helper 切换 `.app` 重启与失败回滚。
2. 顺带给根目录纯 `go build ./...` / `go test ./...` 与 CI 覆盖：新增 `apps/repolens` 测试在 macOS CI 自动运行（Linux/Windows 交叉编译与纯逻辑测试也保持可编译）。
3. 文档与诚实边界：
   - 新增组件文档页 `components/dialog.md`、`components/popover.md`、`components/toast.md`（sidebar、`components.mdx` 卡片、代码块实编译、`## API` 与 go doc 对账、`api.mdx` 实验区自动收录）。
   - 新增应用说明文档（如 `docs/real-app.md` 指南或更新 `architecture.md`/`stability.md`/`README.md`——若新增指南页须登记 sidebar 与 `docs.mdx` 卡片），记录真实应用架构、dogfooding 发现并修复的框架缺陷（overlay 叠层外部点击误关下层弹层、窗口失焦误关模态弹层、`e.focusables()` 不含 overlay 导致 Tab 逃出弹层）、以及仍未解决的外部第三方生态采用边界（仓库内自建真实应用 ≠ 8+ 第三方外部应用采用，文档中如实区分，不夸大成 MyGo 生态水平）。

非目标（本批不做）：
- 不做交互式 rebase 编辑器、不提交/推送用户的真实 git 仓库（测试只在 `t.TempDir()` 自建的临时 git 仓库执行 git 写操作；Fetch 仅对用户显式点击触发且 `GIT_TERMINAL_PROMPT=0`）。
- 不做 Metal/GPU 渲染、不引入 WebView/cgo、不新增 Go module 外部依赖（仅标准库 + `purego` 经 Kite 间接依赖）。
- 不改动 G8 `api-freeze.json` 809 冻结符号；所有新公开 UI 符号一律 `Experimental:`。
- 未获授权前不 push / 不开 PR / 不合并 / 不打 tag。

## 跨切片锁定契约（Wave 1 必须严格按签名交付，Wave 2 只依赖这些签名）

### A. 公开弹层 API（Slice 1 `P3Overlay` 交付于 `ui` 包）
全部导出符号 GoDoc 首行：`// Experimental: not covered by the 1.0 frozen API contract.`

```go
// dialog.go
type DialogCloseReason uint8
const (
    DialogClosedProgrammatic DialogCloseReason = iota
    DialogClosedEscape
    DialogClosedScrim
    DialogClosedOwnerDisposed
)
type DialogOptions struct {
    Title           string // 非空时显示标题栏与（除非 HideCloseButton）关闭按钮
    Width, Height   float64 // Width <=0 默认 440；Height <=0 卡片按内容自然高度
    DisableEscape   bool    // 默认 false：Escape 关闭栈顶 Dialog
    CloseOnScrim    bool    // 默认 false：点击暗色遮罩不关闭（macOS 模态惯例），true 时点击卡片外遮罩关闭
    HideCloseButton bool
    OnClose         func(reason DialogCloseReason) // 每次打开实例关闭时恰好调用一次
}
func (n *Node) Dialog(open *Signal[bool], opts DialogOptions, content func()) *Node

// popover.go
type PopoverPlacement uint8
const (
    PopoverBottom PopoverPlacement = iota
    PopoverTop
    PopoverLeft
    PopoverRight
)
type PopoverCloseReason uint8
const (
    PopoverClosedProgrammatic PopoverCloseReason = iota
    PopoverClosedOutsidePress
    PopoverClosedEscape
    PopoverClosedAnchorGone
)
type PopoverOptions struct {
    Placement          PopoverPlacement
    Width, Height      float64 // Width <=0 默认 260；Height <=0 内容自然高度（或按内容测量值）
    Offset             float64 // 与锚点间距，0 取默认 6
    DisableOutsideClose bool   // 默认 false：点外部关闭
    DisableEscapeClose  bool   // 默认 false：Escape 关闭
    OnClose            func(reason PopoverCloseReason)
}
func (n *Node) Popover(open *Signal[bool], opts PopoverOptions, content func()) *Node

// toast.go
type ToastKind uint8
const (
    ToastInfo ToastKind = iota
    ToastSuccess
    ToastWarning
    ToastError
)
type ToastOptions struct {
    Kind     ToastKind
    Duration time.Duration // 0 默认 4s；<0 常驻不自动消退
}
type Toaster struct{ /* unexported */ }
func NewToaster(host *Node) *Toaster
func (t *Toaster) Push(message string, opts ...ToastOptions) string // 返回唯一 id；UI 线程同步
func (t *Toaster) Dismiss(id string) bool
func (t *Toaster) Clear()
func (t *Toaster) Count() int
func (t *Toaster) Close() // 显式关闭整个 toaster 并清理弹层与计时器（host.owner 释放时也自动清理）
```

Overlay 底层修复要求（Slice 1）：
- `overlayEntry` 新增 `modal`、`dismissOnOutside`、`dismissOnEscape`、`dismissOnBlur`（后三者在 `mountOverlay` 默认 `true` 保持 Combobox/Tooltip 既有行为）与 `restoreFocus *Node`（`overlayPassthrough` 沿用现有 `inter` 字段）。
- 叠层外部点击规则：按从上到下层序找最上方包含点击点（panel 或 anchor）的非 passthrough 弹层索引 `topHit`：
  - `topHit >= 0`：只关闭 `i > topHit`（位于被点击弹层上方）且 `!modal && dismissOnOutside` 且自身不含点击点的弹层；绝不因点击上层弹层而关闭下方的 Dialog/Popover；点击 Dialog 内空白（非下拉项）会正常关闭 Dialog 内打开的 Combobox 下拉但保留 Dialog。
  - `topHit == -1`（点在全部弹层外部）：自顶向下关闭 `dismissOnOutside` 的项；遇到 `modal && !dismissOnOutside` 则停止，不影响其下方弹层。
- 窗口失焦 `HandleFocusLoss` 改为调用 `dismissOverlaysOnBlur()`：只关闭 `dismissOnBlur` 为 true 的弹层（Dialog 设 `dismissOnBlur=false`），其它清理行为不变；引擎关闭仍无条件清理全部 overlay。
- Escape：`dismissOverlaysForEscape` 只处理 `dismissOnEscape` 为 true 的弹层，仍保持非 passthrough 优先、LIFO（非 passthrough 无命中再处理 passthrough tooltip）。
- 模态点击阻断与 Tab 焦点圈定：Dialog 根 overlay panel 为全窗口尺寸（`position` 返回 `{0,0,winW,winH}`，`modal=true`），利用 `overlayPanel` 的 pointerBlocking 拦截所有背景点击；`e.focusables()` 在存在打开的非 passthrough `modal` 弹层时只遍历最上方 modal panel 子树（否则完全保持原 `e.root` 遍历不变，避免破坏 Combobox 既有 Tab 测试）。`focusables`/`moveFocus` 在 `ui/engine.go` 仅改 `focusables()` 函数体局部。
- 初始与恢复焦点：Dialog 打开时记录 `e.focused` 为 `restoreFocus` 并聚焦卡片内第一个 focusable（无则聚焦卡片根 Focusable 节点）；关闭时若原焦点位于该弹层内且 `restoreFocus` 仍 attached、未 disabled、且当前没有更高层 modal，则恢复焦点。外部把 `open` Set(false) 时关闭 overlay；用户 Escape/scrim/关闭按钮关闭时回写 `open.Set(false)`（幂等，Signal 等值跳过保证不递归）并调用一次 `OnClose`；父 owner 释放时自动关闭（reason 映射 `DialogClosedOwnerDisposed`/`PopoverClosedAnchorGone`），内容内 `OnCleanup` 必须执行，反复开关 20 次后 `e.Diagnostics()` 与初始基线一致（或不超过无残留基线差 0）。
- 配色只使用 `ui.ThemeColor` token（`ThemeSurface`、`ThemeBorder`、`ThemeText`、`ThemeMuted`、`ThemeAccent`、`ThemeError`、`ThemeSurfaceAlt` 等）与遮罩透明黑 `RGBA`；字体/圆角/间距用 `Theme.Metrics` 或现有组件默认值，不散落第二套主色。
- 文档：新建 `website/src/content/docs/components/dialog.md`、`popover.md`、`toast.md`（参照 `combobox.md`/`tooltip.md` 的 frontmatter/源码链接/`## API`/`## 示例`/`## 相关组件` 结构，API 表格字段与 `go doc` 一致、代码块可实编译；三页 `## API` 和导出说明覆盖新符号），同步 `website/astro.config.mjs` 组件 sidebar 与 `website/src/content/docs/components.mdx` LinkCard，运行 `node scripts/generate-api-reference.mjs` 刷新 `api.mdx`；在 checkout 内跑 `cd website && node scripts/check-docs.mjs && node scripts/check-code-blocks.mjs` 通过。G8 `api-freeze.json` 不得改动。

### B. Git 与偏好数据层（Slice 2 `P3GitCore`，包目录 `apps/repolens/internal/gitsvc` 与 `.../prefs`）
纯标准库，不 import Kite 任何包（也不 import `internal/`）。所有 `*testing` 写操作用 `t.TempDir()` 自建真实 git 仓库（`git init -b main` 若老 git 不支持 `-b` 则 init 后 `checkout -b`），测试 git config 设本地 user.name/email 避免全局依赖。所有命令 argv 直传 `exec.CommandContext`、加 `-C <root>`、环境加 `GIT_TERMINAL_PROMPT=0`、`LC_ALL=C`（porcelain 输出稳定！注意 commit subject/author 非 ASCII UTF-8 原样保留，`LC_ALL=C` 只影响英文 status 关键字——commit format 自定义字段不受 LC_ALL 影响），绝不拼接 shell 字符串。任何 ref/branch/path 参数若含 NUL 或以 `-` 开头一律先拒绝（防选项注入），路径过滤用 `--` 分隔。子进程 stdout 设 `MaxOutputBytes` 上限保护。

`gitsvc` 锁定签名：
```go
type Commit struct { Hash, ShortHash string; Parents []string; Author, Email string; Date time.Time; Subject, Refs string }
type Branch struct { Name, FullRef, Kind, Target, Upstream, Subject string } // Kind: "local" | "remote" | "tag"
type CommitFile struct { Path, OldPath, Status string; Added, Deleted int } // Status: "A","M","D","R","T"；二进制 Added/Deleted = -1
type CommitDetail struct { Commit Commit; Body string; Files []CommitFile }
type StatusEntry struct { Path, OrigPath, Code string } // Code 为 porcelain XY 两字符码或首字母状态
type WorktreeStatus struct { Branch string; Staged, Unstaged []StatusEntry; Untracked []string; Clean bool }
type TreeEntry struct { Mode, Type, Name, Path, Hash string; Size int64 } // Type: "blob" | "tree"
type DiffLine struct { Kind byte; Text string; OldLine, NewLine int } // Kind: ' '(上下文),'+'(增),'-'(删),'@'(hunk头),'H'(文件头)
type Runner struct { GitPath string; MaxOutputBytes int64; Timeout time.Duration }
func NewRunner() *Runner // 默认 git from LookPath、MaxOutputBytes 32MiB、Timeout 30s
type Repo struct { Root, Name string; Runner *Runner }
func (r *Runner) Open(ctx context.Context, dir string) (*Repo, error) // 解析真实 worktree toplevel
func (rp *Repo) HeadBranch(ctx context.Context) (string, error) // 分支短名，detached 返回 "HEAD"
func (rp *Repo) Branches(ctx context.Context, includeRemote bool) ([]Branch, error)
func (rp *Repo) Commits(ctx context.Context, ref string, limit, skip int, authorFilter string) ([]Commit, error) // limit<=0 默认500，上限10000；ref "" 用 HEAD；用 \x00 分隔字段与 \x1e 分隔记录解析防换行注入
func (rp *Repo) CommitDetail(ctx context.Context, hash string) (CommitDetail, error) // 根提交无父也能返回 Files（git diff-tree --root 或 git show --numstat --format=）
func (rp *Repo) CommitDiff(ctx context.Context, hash, path string, contextLines int) (string, error) // root commit 也正确出 patch
func (rp *Repo) Status(ctx context.Context) (WorktreeStatus, error) // 处理 porcelain -z rename 顺序与 untracked
func (rp *Repo) FileDiff(ctx context.Context, path string, staged bool) (string, error)
func (rp *Repo) Tree(ctx context.Context, ref, dir string) ([]TreeEntry, error) // ref "" 用 HEAD
func (rp *Repo) Checkout(ctx context.Context, branch string) error
func (rp *Repo) CreateBranch(ctx context.Context, name, startPoint string, checkout bool) error
func (rp *Repo) Fetch(ctx context.Context, remote string) error // remote "" 默认 origin，强制 GIT_TERMINAL_PROMPT=0
func (rp *Repo) Remotes(ctx context.Context) (map[string]string, error)
func ParseUnifiedDiff(raw string) []DiffFile // 导出纯函数供 UI/测试用
type DiffFile struct { OldPath, NewPath string; Lines []DiffLine } // 放在 DiffLine 前声明亦可，签名以此为准
func ParseGitHubOwnerRepo(remoteURL string) (owner, repo string, ok bool)
type GitHubRepoInfo struct { FullName, Description, DefaultBranch, HTMLURL string; Stars, OpenIssues int; UpdatedAt time.Time }
func FetchGitHubRepoInfo(ctx context.Context, baseURL, owner, repo string, client *http.Client) (GitHubRepoInfo, error)
```

`prefs` 锁定签名：
```go
type Prefs struct {
    ThemeMode string // "system" | "light" | "dark"
    ShowRemoteBranches bool
    AutoFetchOnOpen bool
    AutoCheckUpdates bool
    MaxCommits int // 50..5000 默认 500
    DiffContextLines int // 0..50 默认 3
    DiffFontSize float64 // 10..20 默认 12
    SidebarRatio, ListRatio float64 // 0.05..0.9 默认 0.24 / 0.42
    AuthorFilter string
    LastRepoPath string
    RecentRepos []string // 最新在前，去重，最多10个绝对干净路径
    AppcastURL string // 默认 ""
    UpdaterPublicKeyHex string // 默认 ""
}
func Default() Prefs
func Load(path string) (Prefs, error) // 文件不存在返回 Default(), nil；解析/读取失败返回 Default() 与非 nil error（调用方用默认值启动并 toast 提示）；成功返回 Normalized 后值
func Save(path string, p Prefs) error // 0700 目录 + 同目录 0600 临时文件 + rename 原子替换，进程内互斥锁防并发写撕裂
func (p Prefs) Normalized() Prefs
func AddRecent(list []string, repoPath string, max int) []string
func ConfigDir(appName string) (string, error)
```

### C. 自动更新服务、App 图标与打包资产（Slice 3 `P3UpdateAssets`，`updsvc`、`appicons`、`assets/icons`）
`package updsvc` 只 import 标准库 + `github.com/amuluze/kite/update`（UI model 另可引 `ui` 仅测试或不用）：
```go
type Config struct {
    AppcastURL, PublicKeyHex, CurrentVersion, BundleID, CacheDir string
    RequestTimeout time.Duration
}
type Service struct { /* unexported */ }
func New(cfg Config) (*Service, error) // AppcastURL 或 PublicKeyHex 为空 => 返回非 nil Service，Available()=false 且 nil error（未配置是正常产品态）；PublicKeyHex 非空但非法 hex/非32字节 => error
func (s *Service) Available() bool
func (s *Service) UnavailableReason() string
func (s *Service) Updater() *update.Updater // 不可用时 nil
func (s *Service) Model() *update.UpdaterModel // 不可用时 nil
func (s *Service) StartCheck(ctx context.Context) bool
func (s *Service) StartDownload(ctx context.Context) bool
func (s *Service) Cancel()
func (s *Service) Check(ctx context.Context) (update.Release, error) // 同步直调 Updater.Check，不可用时返回明确错误
func (s *Service) Download(ctx context.Context, rel update.Release, progress func(float64)) error // 同步直调 Updater.Download
func (s *Service) StagedAppPath() (string, bool) // 包装 u.DownloadedRelease() 的 staged 路径
func (s *Service) InstallAndRelaunch() error // 不可用时返回错误
func StatusText(st update.State, version string) string
func CanCheck(st update.State) bool // Idle/Available/Error 为 true（未配置状态由 UI 叠加 Available 判断）
func CanDownload(st update.State) bool // 仅 Available
func CanInstall(st update.State) bool // 仅 Ready
func ProgressPercent(p float64) int // clamp 0..100 四舍五入/截断均可（文档写明）
```

`appicons` 与图标资产：
- 在 `apps/repolens/assets/icons/` 放至少 4 个原创简洁单色 SVG（如 branch/fork、commit-dot、folder-open、gear/refresh 等，`viewBox="0 0 24 24"`，只用 `kite icon` 支持的 path/形状子集，**无纯描边**、用实心填充几何路径设计图标，确保能被 P2 `kite icon` 编译）。
- 用真实 `kite icon` 工具生成 `apps/repolens/internal/appicons/icons_gen.go`（package `appicons`，`prefix Icon`，例如导出 `IconBranch()`、`IconCommit()`、`IconFolderOpen()`、`IconRefresh()` 等，生成源码内含导出函数——先用工具看实际导出函数命名并在交付说明中列出确切函数名清单供 Wave 2 UI 直接调用！）。
- 写测试（`apps/repolens/internal/appicons/icons_test.go`）：调用 `ui.Path` 返回非空 commands（通过 `ui.Icon(appicons.Icon...())` + `ui.NewTester` 断言 Scene 有 `OpPath`），并用真实 `go run ./cmd/kite icon ... -check`（`cmd.Dir` 定位仓库根 go.mod）验证提交产物与 SVG 一致（仓库根定位：从测试 cwd 向上找 `go.mod`）。
- 另在 `apps/repolens/packaging/`（或同包纯 Go 函数 `updsvc` 之外的 `apps/repolens/internal/appbundle/`）提供纯 Go 生成 `AppIcon.icns` 的测试期能力（`image/png` 绘制原创分支图形 iconset → `iconutil -c icns`，供 darwin 打包 E2E 测试在 `t.TempDir()` 生成真实 icns，无需把大二进制 icns 提交进仓库）。

真实更新闭环 E2E（darwin，包 `updsvc`）：
- 测试目标目录放 `apps/repolens/internal/updsvc/testapp/main.go`：一个极小真实可执行程序（import `github.com/amuluze/kite/update` 让 `init()` 处理 helper 与 marker 握手）。支持测试参数模式：默认正常启动时打印当前编译版本（`var buildVersion = "1.0.0"` 可 `-ldflags -X main.buildVersion=...` 注入）并最多驻留短时可由环境/参数控制；另支持 `--fixture-manifest <manifest.json>` + `--fixture-dir <dir>` 模式，在进程内安装临时 `http.DefaultTransport` RoundTripper 从本地 fixture 文件提供 `https://updates.example.test/...` 的 appcast/zip 响应，然后调用公开 `updsvc.New`/`Check`/`Download` + `updsvc.InstallAndRelaunch()`（或打印一行就绪后退出由 helper 完成切换，遵循 `update` helper 退出码与握手协议）。
- E2E 测试（`TestRealUpdaterDownloadInstallAndRollbackE2E`）：
  1. `t.TempDir()` 构建 v1 `1.0.0` 二进制并组装 `.app`（合法 `Info.plist` 含 `CFBundleIdentifier`、`CFBundleExecutable`、`CFBundleVersion`/`CFBundleShortVersionString`），`codesign --force --deep --sign -` ad-hoc 签名并 `codesign --verify --deep --strict` 通过；构建 v2 `1.1.0` 与 v3（启动即非零退出的坏版本 `1.2.0`）`.app` 并用 `archive/zip` 打成合法 zip（含目录项与权限）。
  2. 用 `update.SignManifest` + `EncodeManifestJSON` 构造真实 Ed25519 签名 `appcast.json`（字段 `MinOS`、`PublishedAt`、`KeyID`、`Artifacts` 满足校验；Arch 用 `selectArtifactFor` 接受值，先读源码确认）。
  3. 在子进程环境用 `http.DefaultTransport` 本地拦截 HTTPS 响应（或父进程先做 `Check`/`Download` 验证真实验签解压与 codesign 校验，再用子进程完成安装切换）触发真实安装：helper 换包 → 自动重启更新后 `.app` → marker 握手确认启动 → 验证目标 `.app` 二进制输出 `1.1.0` 且 `codesign --verify` 仍通过；再对坏版本 `1.2.0`（启动非零退出）验证自动回滚到 `1.1.0`。
  - 若 `InstallAndRelaunch` 依赖 PID 退出时序导致 CI 偶发慢，参考 `update/install_live_darwin_test.go` 的参数/超时环境变量与等待策略，保证单次运行总时长 < 45s、无残留后台子进程（测试 `t.Cleanup` 全部 kill/wait 回收），在 checkout 内连跑 `-count=2` 验证稳定。

## 验证与证据纪律
- 每个 checkout 内只改本切片文件集（严格不相交），跑绿后在该 checkout 内用 git 提交（仅本地 checkout 分支，禁止 push）供主进程 `ovnfs land` 合并。
- 主进程合并所有 Wave 1 切片后做 Wave 2（UI 主工作台/设置窗口/菜单/快捷键/原生气生命周期/Tester 集成测试/原生打包与冒烟/文档），再统一全量验证。
- 所有报告指标按 `TEST.md` 四态（`通过`/`失败`/`未执行`/`不可验证`），不编造未跑过的命令结果。

## 实施摘要与交付（2026-12-25）

- **并行切分与汇合**：Wave 1 三个独立 ovnfs checkout 并行交付 `gitsvc`+`prefs`、`updsvc`+`appicons`+`appbundle`+零 shim 真实更新 E2E、`Dialog`/`Popover`/`Toaster` 弹层与 3 个组件页；Wave 2 两个并行 checkout 交付 `appui` 应用模型与三栏视图（20 个 `-race` 测试）和原生外壳 `main.go`/菜单/StatusItem/多窗口持久化（原生主线程 smoke、真实 `kite build` 打包与 import 门禁测试）。所有 checkout 均已 land 并清理（`ovnfs ls` 无残留）。
- **RepoLens 规模**：`apps/repolens` 非测试 Go 代码 **5,539 行**、测试代码 **4,100 行**（共 **9,639 行**），**62 个 `Test` 函数**；AST import 门禁 `TestImportBoundary` 强制只 import 公开 `kite`/`ui`/`update` 与自身包和标准库（零第三方直接依赖、零 `kite/internal`）。菜单结构 App/File/Edit（7 个内建 Action 保留）/Repository/View/Window/Help，`MenuHandle` 按 generation 取最新句柄同步 Checked/Disabled；支持 `SaveWindowFrame`/`RestoreWindowFrame` 与原子 JSON 偏好持久化、最近仓库 LRU、独立设置第二窗口单实例复用、`OnReopen` 恢复。
- **dogfooding 修复的 9 个框架缺陷/缺口**（详见 `docs/real-app.md` 完整表）：
  1. `update` 公开 `Updater.Download` 对 ad-hoc 包强制 stapler/spctl 必败 → `macVerifier` 在双方均验证 ad-hoc 时走 codesign-only，TeamID 仍强制票据/Gatekeeper（无 shim E2E 通过）；
  2. overlay 叠层点击上层弹层会误关下层 Dialog/Popover → `topHit` 分层外部点击规则；
  3. 窗口失焦误关模态表单 Dialog → `dismissOnBlur` 按弹层配置区分；
  4. `e.focusables()` 不含 `overlayLayer` 导致 Tab 只能切背景 → 模态打开时只遍历最上层模态面板子树 + 打开/关闭焦点保存恢复；
  5. 缺公开应用弹层 → 新增 `Experimental:` 的 `(*Node).Dialog`、`(*Node).Popover`、`ui.NewToaster`（G8 保持 809）；
  6. `Tester.FindKey`/`FindText` 找不到 overlay 控件 → 支持最上层优先遍历 overlay（`package ui_test` 外部包测试验证）；
  7. 无公开非文本控件写剪贴板 API → 新增 `Experimental:` 的 `(*Engine).WriteClipboardText`；
  8. `ClickKey`/`ClickText` 在 `ensureLayout` 前读旧 `abs` 坐标导致点击偏移（RED `clicks=11` 误点相邻按钮 → GREEN `20`）→ 点击前先 `DrainPosted`+`ensureLayout`；
  9. 视觉/诊断联动：Tree 内部 `ver` 派生信号在 `ExpandAll`/`CollapseAll` 调用时支持 `derivedWriteScope()` 豁免（用于初始展开）；`App.Quit` GoDoc 与 `Tester.WaitFor` 虚拟预算说明补齐。
- **像素级视觉目检发现并修复的 6 个产品层问题**：merge 提交 `git show` 默认合并 diff 为空显示 0 文件 → `gitsvc` 对 merge 采用 first-parent diff（附 `merge_test.go`）；Table 窄列哈希/日期截断 → 3 列合理权重；父提交按钮全宽拉伸 → 横向 Row 紧凑左对齐；分支树默认收起 → 初始 `ExpandAll()`；Popover 固定宽内边距溢出边框 → `FillWidth`+`Wrap`。重渲染确认浅色工作台、暗色 Diff、Dialog、Popover+Toast 均达到产品视觉质量。临时渲染测试文件已删除（`TestImportBoundary` 复验通过）。

## 验证证据与四态（2026-12-25 · macOS 27.2.1 arm64 / Apple M1 Pro / Go 1.25.12 / Node 22.22.2）

| 检查项 | 四态 | 证据 |
| --- | --- | --- |
| gofmt 与零 cgo | `通过` | 全仓 `.go` `gofmt -l` 无输出；源码无 `import "C"` |
| 构建与 vet | `通过` | `CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go vet ./...` 退出 0 |
| 全量 Go 测试（含 RepoLens 主线程原生冒烟、真实 `kite build` 打包、import 门禁、merge/零 shim 更新 E2E） | `通过` | `CGO_ENABLED=0 go test ./... -count=1` 全部 ok（`apps/repolens` 3.436s、`appui` 9.916s、`updsvc` 9.834s、`internal/macos` 11.126s、`update` 6.120s、`ui` 0.403s 等） |
| 竞态检测 | `通过` | `CGO_ENABLED=0 go test -race ./ui ./apps/repolens/internal/appui ./update -count=1` 全部 ok（另 `appui` 子任务曾 `-count=3 -race` 连过；`apps/repolens/...` 并行包负载 `-count=3` 连过） |
| 四平台交叉构建（含 `apps/repolens`） | `通过` | `darwin/amd64`、`darwin/arm64`、`linux/amd64`、`windows/amd64` `CGO_ENABLED=0 go build ./...` 全部退出 0 |
| `kite icon` 图标生成一致性与 `iconutil` icns | `通过` | `appicons` `-check` 测试、`appbundle` `WriteAppIconICNS` round-trip 测试通过 |
| 真实签名自动更新切换与回滚 E2E（零 PATH shim） | `通过` | `updsvc` E2E：Ed25519 签名 appcast + SHA256 + codesign 验签 + helper 换包重启活过 5s grace（`status=ok 1.1.0`）；坏版本 `1.2.0` grace 内 `exit 7` → `status=rolled_back` 回 `1.0.0` 并由 helper 拉起旧进程，`codesign` 全程通过；`-count=2` 两轮共约 13.7s |
| 完整文档门禁 | `通过` | `cd website && npm run doc:check` 退出码 0（`DOC_CHECK_EXIT=0`）：55 内容页、54 sidebar 项、37 组件页、13 指南；1062 签名、87 结构体、30 CLI 参数；878 导出符号 0 缺失 0 豁免；G8 冻结基线 **809 零 diff**；代码块 120 段中 119 实编译 + 1 既有 `no-compile`；`astro check` 0 errors；构建 56 页，5555 链接/锚点 0 缺失；sitemap 55 URL 通过 |
| 浏览器实机检查（新文档站页面） | `通过` | 无头 Chromium 对 `/docs/real-app/`、`/components/dialog/`、`/components/popover/`、`/components/toast/` × 1280/390px × 明/暗共 16 组：H1 与侧边栏新条目齐全、无横向溢出、0 JS 错误；默认预设排版截图目检正常 |
| RepoLens 界面 CoreGraphics 位图人工看图 | `通过` | 浅色概览/暗色 Diff/浅色 Dialog/Popover+Toast 多轮渲染并逐张查看，6 个视觉问题修复后复验通过（临时文件已删） |
| 外部第三方仓库独立采用 / 人工主力使用 soak / Developer ID 公证更新链 | `未执行` 或 `不可验证` | 已在 `docs/real-app.md` 四态表逐项声明；缺 App Store Connect 公证凭据与干净机 Gatekeeper 环境 |
| 推送 / PR / 合并 | `未执行`（未授权） | 本轮用户指令为“继续按优先级 3 推进”；最终改动保留在本地分支 `feat/priority-3-repolens-real-app` 未提交工作树 |
