// Command releasenotes is a pure-Go helper for Kite's release process: it renders
// and validates the unified four-section GitHub Release Notes template.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

const (
	sectionInstall  = "安装与升级"
	sectionFeatures = "主要变化"
	sectionAPI      = "API 与兼容性"
	sectionBounds   = "边界与验证"
)

var orderedHeadings = []string{sectionInstall, sectionFeatures, sectionAPI, sectionBounds}

var (
	detailsBlockRe = regexp.MustCompile(`(?s)<details>\n<summary>[^\n<>]+</summary>\n\n.*?\n\n</details>`)
	htmlCommentRe  = regexp.MustCompile(`(?s)<!--.*?-->`)
	h1Re           = regexp.MustCompile(`(?m)^#\s+`)
	h2Re           = regexp.MustCompile(`(?m)^## (.+)$`)
	latestClaimRe  = regexp.MustCompile("/releases/latest[^\\n]{0,10}指向")
	semverTagRe    = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z]+(\.[0-9A-Za-z]+)*)?$`)
)

type checkOptions struct {
	Tag    string
	Pkg    string
	Binary bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: releasenotes <render|check> [flags]")
		return 2
	}
	var code int
	switch args[0] {
	case "render":
		code = runRender(args[1:], stdout, stderr)
	case "check":
		code = runCheck(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown releasenotes subcommand %q (want render or check)\n", args[0])
		return 2
	}
	return code
}

func runRender(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	fs.SetOutput(stderr)
	tag := fs.String("tag", "", "release tag, e.g. v1.5.3 or v1.6.0-rc.1 (required)")
	prev := fs.String("prev", "", "previous release tag for compare link (optional)")
	pkg := fs.String("pkg", "github.com/amuluze/kite/app", "Go package path used in go get command")
	repo := fs.String("repo", "amuluze/kite", "GitHub owner/repo used in links")
	prerelease := fs.Bool("prerelease", false, "mark release as prerelease candidate (auto-detected when tag contains '-')")
	binary := fs.Bool("binary", false, "render template for signed binary artifacts (DMG/ZIP)")
	outPath := fs.String("out", "", "write to file instead of stdout")
	force := fs.Bool("force", false, "overwrite existing non-empty -out file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *tag == "" || !semverTagRe.MatchString(*tag) {
		fmt.Fprintln(stderr, "render requires -tag with strict semver like v1.5.3 or v1.6.0-rc.1")
		return 2
	}
	body := renderTemplate(renderOptions{
		Tag: *tag, Prev: *prev, Pkg: *pkg, Repo: *repo,
		Prerelease: *prerelease || strings.Contains(*tag, "-"), Binary: *binary,
	})
	if *outPath == "" {
		fmt.Fprint(stdout, body)
		return 0
	}
	if !*force {
		if info, err := os.Stat(*outPath); err == nil && info.Size() > 0 {
			fmt.Fprintf(stderr, "releasenotes render failed: refusing to overwrite non-empty file %s without -force\n", *outPath)
			return 1
		}
	}
	if err := os.WriteFile(*outPath, []byte(body), 0o644); err != nil {
		fmt.Fprintf(stderr, "releasenotes render failed: %v\n", err)
		return 1
	}
	return 0
}

type renderOptions struct {
	Tag        string
	Prev       string
	Pkg        string
	Repo       string
	Prerelease bool
	Binary     bool
}

func renderTemplate(o renderOptions) string {
	status := "**正式版**"
	kindLabel := "正式版"
	preNote := ""
	if o.Prerelease {
		status = "**预发布候选（RC）**"
		kindLabel = "预发布候选"
		preNote = " · 预发布不占用 latest 正式通道"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s %s 发布说明（在此写 1–2 句版本定位与最重要变化的摘要）。\n\n", kindLabel, o.Tag)
	fmt.Fprintf(&b, "%s%s · 源码分发 · macOS 12+ / Go 1.25+ · [文档指南](https://github.com/%s/tree/%s/website/src/content/docs) · [迁移与稳定性矩阵](https://github.com/%s/blob/%s/website/src/content/docs/docs/stability.md)\n\n", status, preNote, o.Repo, o.Tag, o.Repo, o.Tag)

	b.WriteString("## " + sectionInstall + "\n\n")
	if o.Binary {
		b.WriteString("在下方 **Assets** 下载 DMG 安装包或 ZIP（自动更新包）；具体产物名见本版发布说明。\n\n")
	}
	b.WriteString("```bash\n")
	fmt.Fprintf(&b, "go get %s@%s\n", o.Pkg, o.Tag)
	b.WriteString("```\n\n")
	b.WriteString("- 待填写从上一版本升级的兼容性说明（是否需要改 import 或业务代码）。\n\n")
	b.WriteString("<details>\n<summary>展开完整迁移对照与行为变更明细</summary>\n\n")
	b.WriteString("（可选：如有破坏性/默认行为变化，在此保留完整迁移对照表或原文细节；无则删除本 details 块。）\n\n")
	b.WriteString("</details>\n\n")

	b.WriteString("## " + sectionFeatures + "\n\n")
	b.WriteString("- **要点一**：待填写第一条主要变化（一句话说清价值与默认是否生效）。\n")
	b.WriteString("- **要点二**：待填写第二条主要变化。\n")
	b.WriteString("- **要点三**：待填写第三条主要变化。\n\n")
	b.WriteString("<details>\n<summary>展开完整功能与技术明细</summary>\n\n")
	b.WriteString("待填写完整功能清单、实测基准表格或子模块明细（详细内容与上方摘要一一对应）。\n\n")
	b.WriteString("</details>\n\n")

	b.WriteString("## " + sectionAPI + "\n\n")
	b.WriteString("- 待填写 G8 基线数字与增减（新增/删除/既有签名变更）、`Experimental:` 数量与破坏性变更说明。\n\n")

	b.WriteString("## " + sectionBounds + "\n\n")
	b.WriteString("- `未执行`：待填写未执行验证项（如无新增项，如实写沿用边界）。\n")
	b.WriteString("- `不可验证`：待填写因证书/硬件/人工矩阵导致的不可验证边界。\n\n")
	b.WriteString("<details>\n<summary>展开完整验证数据、CI 证据与逐项豁免原文</summary>\n\n")
	b.WriteString("待填写 CI run 链接、Release workflow run、本地 go/doc:check 门禁结果与四态/豁免原文。\n\n")
	b.WriteString("</details>\n\n---\n\n")
	if o.Prev != "" {
		fmt.Fprintf(&b, "[完整提交对比 %s...%s](https://github.com/%s/compare/%s...%s)", o.Prev, o.Tag, o.Repo, o.Prev, o.Tag)
	} else {
		fmt.Fprintf(&b, "[查看 %s 源码与提交](https://github.com/%s/tree/%s)", o.Tag, o.Repo, o.Tag)
	}
	b.WriteString(" · 源码归档见下方 **Assets → Source code (zip / tar.gz)** · ")
	fmt.Fprintf(&b, "[Apache License 2.0](https://github.com/%s/blob/%s/LICENSE)\n", o.Repo, o.Tag)
	return b.String()
}

func runCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	tag := fs.String("tag", "", "release tag that go get must reference (required unless -binary)")
	pkg := fs.String("pkg", "github.com/amuluze/kite/app", "expected Go package path in go get")
	binary := fs.Bool("binary", false, "validate binary artifact release notes (go get not mandatory)")
	file := fs.String("file", "", "path to Release Notes Markdown file (or pass as positional argument)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *file == "" {
		if fs.NArg() == 1 {
			*file = fs.Arg(0)
		} else {
			fmt.Fprintln(stderr, "check requires a notes file via -file or one positional argument")
			return 2
		}
	}
	if !*binary && *tag == "" {
		fmt.Fprintln(stderr, "check requires -tag in source mode")
		return 2
	}
	data, err := os.ReadFile(*file)
	if err != nil {
		fmt.Fprintf(stderr, "releasenotes check failed: %v\n", err)
		return 1
	}
	if err := checkNotes(string(data), checkOptions{Tag: *tag, Pkg: *pkg, Binary: *binary}); err != nil {
		fmt.Fprintf(stderr, "releasenotes check failed:\n%v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "releasenotes check ok: %s\n", *file)
	return 0
}

func checkNotes(body string, opts checkOptions) error {
	var problems []string
	if strings.TrimSpace(body) == "" {
		return errors.New("notes body is empty")
	}
	clean := htmlCommentRe.ReplaceAllString(body, "")

	// 1. Code fences and details well-formedness on raw body.
	fenceCount := 0
	for _, ln := range strings.Split(clean, "\n") {
		if strings.HasPrefix(strings.TrimSpace(ln), "```") {
			fenceCount++
		}
	}
	if fenceCount%2 != 0 {
		problems = append(problems, "Markdown 代码围栏（```）数量为奇数，未正确闭合")
	}

	dOpen := strings.Count(body, "<details>")
	dClose := strings.Count(body, "</details>")
	sOpen := strings.Count(body, "<summary>")
	matches := detailsBlockRe.FindAllString(body, -1)
	if dOpen != dClose || dOpen != sOpen || len(matches) != dOpen {
		problems = append(problems, fmt.Sprintf("details 块结构不配对或缺少空行（要求 <details>\\n<summary>…</summary>\\n\\n…\\n\\n</details>）：<details>=%d </details>=%d <summary>=%d 合规块=%d", dOpen, dClose, sOpen, len(matches)))
	} else {
		for _, m := range matches {
			inner := strings.TrimPrefix(m, "<details>\n")
			if strings.Contains(inner, "<details") || strings.Contains(m, "</details>\n\n</details>") {
				problems = append(problems, "不支持嵌套 <details> 块")
				break
			}
		}
	}

	// 2. Strip details to check visible skeleton.
	visible := detailsBlockRe.ReplaceAllString(clean, "")
	if strings.Contains(visible, "<details") || strings.Contains(visible, "</details>") {
		problems = append(problems, "存在未闭合或嵌套的 <details> 残留，无法解析可见正文")
	}
	if h1Re.MatchString(visible) {
		problems = append(problems, "正文不得包含一级标题（# 开头）：标题由 GitHub Release title 呈现")
	}

	// Parse exact H2 headings outside code fences.
	var h2s []string
	inFence := false
	lines := strings.Split(visible, "\n")
	for _, ln := range lines {
		if strings.HasPrefix(strings.TrimSpace(ln), "```") {
			inFence = !inFence
			continue
		}
		if !inFence && strings.HasPrefix(ln, "## ") {
			h2s = append(h2s, strings.TrimSpace(strings.TrimPrefix(ln, "## ")))
		}
	}
	headingsMatch := len(h2s) == len(orderedHeadings)
	if headingsMatch {
		for i := range orderedHeadings {
			if h2s[i] != orderedHeadings[i] {
				headingsMatch = false
			}
		}
	}
	if !headingsMatch {
		problems = append(problems, fmt.Sprintf("四段二级标题必须严格按顺序且仅有 %q，当前为 %q", orderedHeadings, h2s))
		return errors.New(strings.Join(problems, "\n- "))
	}
	// Heading order fine: split by exact H2 lines.
	sections := make([]string, len(orderedHeadings))
	cur := -1
	for _, ln := range lines {
		if strings.HasPrefix(ln, "## ") && !strings.HasPrefix(ln, "### ") {
			cur++
			continue
		}
		if cur >= 0 {
			sections[cur] += ln + "\n"
		}
	}

	for i, s := range sections {
		if strings.TrimSpace(strings.Trim(s, "-")) == "" {
			problems = append(problems, fmt.Sprintf("栏目 `## %s` 在 <details> 外缺少可见正文内容", orderedHeadings[i]))
		}
	}

	// Install section: go get exact package@tag (unless -binary).
	install := sections[0]
	if !opts.Binary {
		wantGet := "go get " + opts.Pkg + "@" + opts.Tag
		if !strings.Contains(install, wantGet) {
			problems = append(problems, fmt.Sprintf("`## 安装与升级` 可见区必须包含 `%s`（当前缺少或不匹配）", wantGet))
		}
	}

	// Features: 1-8 top-level bullets outside code fences.
	bulletCount := 0
	inFence = false
	for _, ln := range strings.Split(sections[1], "\n") {
		if strings.HasPrefix(strings.TrimSpace(ln), "```") {
			inFence = !inFence
			continue
		}
		if !inFence && strings.HasPrefix(ln, "- ") {
			bulletCount++
		}
	}
	if bulletCount < 1 || bulletCount > 8 {
		problems = append(problems, fmt.Sprintf("`## 主要变化` 可见区顶层 bullet 数量应为 1–8 条，当前为 %d", bulletCount))
	}

	// Placeholders on clean (outside HTML comments).
	for _, tok := range []string{"待填写", "TODO", "TBD"} {
		if strings.Contains(clean, tok) {
			problems = append(problems, fmt.Sprintf("正文仍残留占位标记 %q，发布前必须填实", tok))
		}
	}

	// Stale latest target claim only checked in visible area.
	if latestClaimRe.MatchString(visible) {
		problems = append(problems, "可见正文不得写死「`/releases/latest` 指向某版本」字样（新版本发布后易过期误导；历史快照请放 `<details>` 内）")
	}

	// Four-state vocabulary in bounds section (whole section incl. details).
	boundsWhole := sections[3]
	if dCount := strings.Count(clean, "## "+sectionBounds); dCount == 1 {
		// sections[3] is visible-only; also check raw text after last heading for four-state words.
		idx := strings.LastIndex(clean, "## "+sectionBounds)
		boundsWhole = clean[idx:]
	}
	if !strings.Contains(boundsWhole, "未执行") && !strings.Contains(boundsWhole, "不可验证") && !strings.Contains(boundsWhole, "通过") {
		problems = append(problems, "`## 边界与验证` 必须包含四态词汇（`未执行`、`不可验证` 或 `通过`）的如实披露")
	}

	if len(problems) > 0 {
		return errors.New("- " + strings.Join(problems, "\n- "))
	}
	return nil
}
