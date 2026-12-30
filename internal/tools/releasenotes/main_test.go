package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func runTool(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func baseValidNotes() string {
	return strings.Join([]string{
		"测试版定位：验证四段模板门禁的正例正文。",
		"",
		"**正式版** · 纯源码分发 · macOS 12+ / Go 1.25+ · [迁移与稳定性矩阵](https://example.com/stability.md)",
		"",
		"## 安装与升级",
		"",
		"```bash",
		"go get github.com/amuluze/kite/app@v1.5.3",
		"```",
		"",
		"- 从 `v1.5.2` 升级无需修改业务代码。",
		"",
		"## 主要变化",
		"",
		"- **特性一**：做了什么改进与收益。",
		"- **特性二**：默认行为与兼容性说明。",
		"",
		"<details>",
		"<summary>展开完整功能与技术明细</summary>",
		"",
		"- 折叠明细里的补充说明。",
		"",
		"</details>",
		"",
		"## API 与兼容性",
		"",
		"- G8 冻结基线 **1769** 不变，0 删除 0 签名变更。",
		"",
		"## 边界与验证",
		"",
		"- `未执行`：外接 60Hz 显示器实测与真人听读。",
		"",
		"---",
		"",
		"[完整提交对比](https://example.com/compare) · [Apache License 2.0](https://example.com/LICENSE)",
		"",
	}, "\n")
}

func TestRunUsageAndFlags(t *testing.T) {
	if code, _, _ := runTool(); code != 2 {
		t.Fatalf("no args exit = %d, want 2", code)
	}
	if code, _, _ := runTool("unknown"); code != 2 {
		t.Fatalf("unknown subcommand exit = %d, want 2", code)
	}
	if code, _, _ := runTool("render"); code != 2 {
		t.Fatalf("render without -tag exit = %d, want 2", code)
	}
	if code, _, _ := runTool("check", "-file", "nonexistent.md"); code != 2 {
		t.Fatalf("check without -tag in source mode exit = %d, want 2", code)
	}
	if code, _, _ := runTool("check", "-tag", "v1.5.3", "does-not-exist.md"); code != 1 {
		t.Fatalf("check missing file exit = %d, want 1", code)
	}
}

func TestRunRenderAndCheckLifecycle(t *testing.T) {
	code, draft, stderr := runTool("render", "-tag", "v1.5.3", "-prev", "v1.5.2")
	if code != 0 {
		t.Fatalf("render failed (%d): %s", code, stderr)
	}
	for _, want := range []string{
		"go get github.com/amuluze/kite/app@v1.5.3",
		"## 安装与升级",
		"## 主要变化",
		"## API 与兼容性",
		"## 边界与验证",
		"compare/v1.5.2...v1.5.3",
	} {
		if !strings.Contains(draft, want) {
			t.Errorf("draft missing %q", want)
		}
	}
	// Raw draft still contains placeholders: check must reject it and write notes file.
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.md")
	if code, _, stderr := runTool("render", "-tag", "v1.5.3", "-out", path); code != 0 {
		t.Fatalf("render -out failed (%d): %s", code, stderr)
	}
	if code, _, stderr := runTool("check", "-tag", "v1.5.3", path); code != 1 {
		t.Fatalf("unfilled draft must fail check with exit 1, got %d stderr=%s", code, stderr)
	}

	// Filling placeholders makes check pass via -file and positional arg.
	filled := strings.ReplaceAll(draft, "待填写", "已核实内容")

	// Use explicit -file path after writing filled content.
	if err := os.WriteFile(path, []byte(filled), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, stderr := runTool("check", "-tag", "v1.5.3", "-file", path); code != 0 {
		t.Fatalf("filled notes failed check (%d): stderr=%s out=%s", code, stderr, out)
	}
	if code, _, stderr := runTool("check", "-tag", "v1.5.3", path); code != 0 {
		t.Fatalf("positional file check failed (%d): %s", code, stderr)
	}
	// render must refuse overwriting an existing non-empty file without -force.
	if code, _, _ := runTool("render", "-tag", "v1.5.3", "-out", path); code == 0 {
		t.Fatal("render -out overwrote existing file without -force")
	}
	if code, _, stderr := runTool("render", "-tag", "v1.5.3", "-force", "-out", path); code != 0 {
		t.Fatalf("render -force failed: %s", stderr)
	}

	// Prerelease tag auto-detection.
	code, rcDraft, stderr := runTool("render", "-tag", "v1.6.0-rc.1")
	if code != 0 || !strings.Contains(rcDraft, "预发布候选") {
		t.Fatalf("prerelease render missing label (code=%d): %s %s", code, rcDraft, stderr)
	}
	rcFilled := strings.ReplaceAll(rcDraft, "待填写", "已核实内容")
	if code, _, stderr := runTool("check", "-tag", "v1.6.0-rc.1", "-file", writeTemp(t, rcFilled)); code != 0 {
		t.Fatalf("prerelease filled notes failed check: %s", stderr)
	}

	// Binary template rendered and checked in -binary mode (no go get required).
	code, binDraft, stderr := runTool("render", "-tag", "v1.5.3", "-binary")
	if code != 0 {
		t.Fatalf("render -binary failed: %s", stderr)
	}
	binFilled := strings.ReplaceAll(binDraft, "待填写", "已核实内容")
	if code, _, stderr := runTool("check", "-binary", "-tag", "v1.5.3", "-file", writeTemp(t, binFilled)); code != 0 {
		t.Fatalf("binary filled notes failed check: %s", stderr)
	}
}

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCheckRejectsInvalidNotes(t *testing.T) {
	base := baseValidNotes()
	tag := "v1.5.3"
	// Swap 主要变化 and API sections to verify strict order checking.
	prefix, afterMain, _ := strings.Cut(base, "## 主要变化")
	mainBlock, afterMainRest, _ := strings.Cut(afterMain, "## API 与兼容性")
	apiBlock, afterTail, _ := strings.Cut(afterMainRest, "## 边界与验证")
	swapped := prefix + "## API 与兼容性" + apiBlock + "## 主要变化" + mainBlock + "## 边界与验证" + afterTail

	noVisibleBullets := strings.Replace(base, "- **特性一**：做了什么改进与收益。\n- **特性二**：默认行为与兼容性说明。\n", "", 1)
	var nineLines []string
	for i := 1; i <= 9; i++ {
		nineLines = append(nineLines, "- 条目")
	}
	nineBullets := strings.Replace(base, "- **特性一**：做了什么改进与收益。\n- **特性二**：默认行为与兼容性说明。", strings.Join(nineLines, "\n"), 1)

	cases := []struct {
		name string
		body string
		want string
	}{
		{"has H1", "# Kite v1.5.3\n\n" + base, "一级标题"},
		{"missing H2", strings.Replace(base, "## API 与兼容性\n\n- G8 冻结基线 **1769** 不变，0 删除 0 签名变更。\n\n", "", 1), "四段二级标题"},
		{"extra H2", strings.Replace(base, "## 边界与验证", "## 额外栏目\n\n- x\n\n## 边界与验证", 1), "四段二级标题"},
		{"swapped H2 order", swapped, "顺序"},
		{"no visible bullets in 主要变化", noVisibleBullets, "主要变化"},
		{"too many bullets in 主要变化", nineBullets, "1–8"},
		{"wrong go get pkg", strings.Replace(base, "go get github.com/amuluze/kite/app@v1.5.3", "go get github.com/amuluze/kite@v1.5.3", 1), "go get"},
		{"placeholder 待填写", strings.Replace(base, "特性一", "待填写特性", 1), "待填写"},
		{"placeholder TODO", strings.Replace(base, "特性一", "TODO 特性", 1), "TODO"},
		{"unclosed details", strings.Replace(base, "\n</details>", "", 1), "details"},
		{"details missing blank after summary", strings.Replace(base, "</summary>\n\n", "</summary>\n", 1), "空行"},
		{"odd code fences", base + "\n```bash\necho hi\n", "代码围栏"},
		{"latest claim in visible", strings.Replace(base, "- 从 `v1.5.2` 升级无需修改业务代码。", "- `/releases/latest` 指向 `v1.5.3`。", 1), "/releases/latest"},
		{"boundary missing four-state words", strings.Replace(base, "- `未执行`：外接 60Hz 显示器实测与真人听读。", "- 一切正常，无其他说明。", 1), "四态"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkNotes(tc.body, checkOptions{Tag: tag, Pkg: "github.com/amuluze/kite/app"})
			if err == nil {
				t.Fatalf("expected checkNotes error containing %q, got nil", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not mention %q", err.Error(), tc.want)
			}
		})
	}

	// Positive nuance cases:
	// (a) stale latest claim inside folded historical <details> is allowed
	inDetailsLatest := strings.Replace(base, "- 折叠明细里的补充说明。", "- 历史快照记录：发布当时 `/releases/latest` 指向 `v1.5.2`。", 1)
	if err := checkNotes(inDetailsLatest, checkOptions{Tag: tag, Pkg: "github.com/amuluze/kite/app"}); err != nil {
		t.Fatalf("historical details latest snapshot must be allowed: %v", err)
	}
	// (b) HTML comments with 待填写 guidance are ignored
	commentNotes := base + "\n<!-- 维护者提示：把 待填写 替换为真实数据 -->\n"
	if err := checkNotes(commentNotes, checkOptions{Tag: tag, Pkg: "github.com/amuluze/kite/app"}); err != nil {
		t.Fatalf("HTML guidance comments must be ignored: %v", err)
	}
	// (c) no <details> at all is allowed when visible text is complete
	noDetails := reMustStripDetails(t, base)
	if err := checkNotes(noDetails, checkOptions{Tag: tag, Pkg: "github.com/amuluze/kite/app"}); err != nil {
		t.Fatalf("notes without <details> must be allowed: %v", err)
	}
}

func reMustStripDetails(t *testing.T, s string) string {
	t.Helper()
	re := regexp.MustCompile(`(?s)<details>.*?</details>\n*`)
	out := re.ReplaceAllString(s, "")
	if strings.Contains(out, "折叠明细") {
		t.Fatal("failed to strip details in test helper")
	}
	return out
}

func TestWorkflowNotesTemplatePassesCheck(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatalf("read release.yml: %v", err)
	}
	re := regexp.MustCompile(`(?m)^ {10}cat > "\$NOTES" <<EOF\n([\s\S]*?)^ {10}EOF`)
	m := re.FindSubmatch(raw)
	if m == nil {
		t.Fatal("could not locate NOTES heredoc in release.yml")
	}
	bodyLines := strings.Split(strings.TrimSuffix(string(m[1]), "\n"), "\n")
	for i, ln := range bodyLines {
		if strings.Contains(ln, "`") || strings.Contains(ln, "$(") {
			t.Errorf("heredoc line %d uses command substitution (backtick or $()): %s", i, ln)
		}
		bodyLines[i] = strings.TrimPrefix(ln, "          ")
	}
	tmpl := strings.Join(bodyLines, "\n") + "\n"
	for _, tag := range []string{"v1.5.3", "v1.6.0-rc.1"} {
		rendered := strings.NewReplacer(
			"${APP_NAME}", "SampleApp",
			"${APP_SLUG}", "SampleApp",
			"${VERSION}", strings.TrimPrefix(tag, "v"),
			"${TAG}", tag,
			"${REPO}", "acme/sample-app",
			"${KIND_LABEL}", map[bool]string{true: "预发布候选", false: "正式版"}[strings.Contains(tag, "-")],
		).Replace(tmpl)
		if err := checkNotes(rendered, checkOptions{Tag: tag, Pkg: "github.com/acme/sample-app", Binary: true}); err != nil {
			t.Fatalf("workflow heredoc notes for %s failed checkNotes: %v\n---\n%s", tag, err, rendered)
		}
	}
}
