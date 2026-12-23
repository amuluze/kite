import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';

import {
  canonicalStructFields,
  checkGoApiSpans,
  checkStructure,
  collectGoDeclarations,
  extractSidebarSlugs,
  runDocChecks,
} from './check-docs.mjs';

const GO_DOC_UI = `package ui // import "github.com/amuluze/kite/ui"

func Button[V StringValue](label V) *Node
func Style(attrs ...Attr) []Attr
func (n *Node) OnClick(fn func()) *Node
func (n *Node) Fill() *Node
func (n *Node) Width(v any) *Node

type Node struct {
	Kind int
}

type Span struct {
	Text string
	FontSize float64
	OnClick func()
	URL string
	Underline bool
}
`;

const GO_DOC_ROOT = `package kite // import "github.com/amuluze/kite"

type Config struct {
	Title string
	Width, Height int
}
`;

function makeFixture(overrides = {}) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'kite-docs-'));
  const website = path.join(root, 'website');
  const files = {
    'website/astro.config.mjs': `export default defineConfig({
  integrations: [starlight({
    sidebar: [
      { label: '开始', items: ['docs/getting-started'] },
      { label: '组件', items: [{ label: '按钮', slug: 'components/button' }, { label: '目录', slug: 'components' }] },
      { label: '参考', items: [{ label: '文档', slug: 'docs' }] },
    ],
  })]}),
`,
    'website/src/content/docs/index.mdx': '---\ntitle: 首页\ndescription: 首页描述\ntemplate: splash\n---\n\n欢迎。\n',
    'website/src/content/docs/docs.mdx':
      '---\ntitle: 文档\ndescription: 总览\n---\n\n<LinkCard href="/docs/getting-started/" />\n',
    'website/src/content/docs/components.mdx':
      '---\ntitle: 组件\ndescription: 组件目录\n---\n\n<LinkCard href="/components/button/" />\n',
    'website/src/content/docs/docs/getting-started.md':
      '---\ntitle: 开始使用\ndescription: 指南\n---\n\n见 [架构](/docs/architecture/) 与 ![图](../../../assets/pic.png)。\n',
    'website/src/content/docs/components/button.md':
      '---\ntitle: Button\ndescription: 按钮\n---\n\n' +
      '[源码](https://github.com/amuluze/kite/blob/main/ui/widgets.go)\n\n## 示例\n\n正文。\n\n## API\n\n' +
      '| Button | `func Button[V StringValue](label V) *Node` |\n',
    'website/src/assets/pic.png': '',
    'ui/widgets.go': 'package ui\n',
    'README.md': '# Kite\n\n见 [规范](website/README.md)。\n',
    'website/README.md': '# Website\n\n返回 [根说明](../README.md)。\n',
    ...overrides.files,
  };
  for (const [rel, contentText] of Object.entries(files)) {
    const full = path.join(root, rel);
    fs.mkdirSync(path.dirname(full), { recursive: true });
    fs.writeFileSync(full, contentText);
  }
  return {
    root,
    website,
    cleanup: () => fs.rmSync(root, { recursive: true, force: true }),
    runGoDoc: (pkg) => (pkg === 'github.com/amuluze/kite' ? GO_DOC_ROOT : GO_DOC_UI),
  };
}

test('extractSidebarSlugs distinguishes slugs from labels and external links', () => {
  const slugs = extractSidebarSlugs(`
    sidebar: [
      { label: '开始', items: ['docs/a', { label: 'B', slug: 'docs/b' }] },
      { label: '外部', link: 'https://example.com/docs' },
    ],
  `);
  assert.deepEqual(slugs, ['docs/a', 'docs/b']);
});

test('clean fixture passes structure and Go API checks', () => {
  const fx = makeFixture();
  try {
    const { errors, stats } = runDocChecks({
      repoRoot: fx.root,
      websiteDir: fx.website,
      runGoDoc: fx.runGoDoc,
    });
    assert.deepEqual(errors, []);
    assert.equal(stats.components, 1);
    assert.equal(stats.guides, 1);
    assert.ok(stats.checkedFuncs >= 1);
  } finally {
    fx.cleanup();
  }
});

test('rejects missing sidebar files and orphan content pages, exempting draft and index', () => {
  const fx = makeFixture({
    files: {
      'website/astro.config.mjs': `export default { sidebar: [{ label: '指南', items: ['docs/ghost'] }] };`,
      'website/src/content/docs/orphan.md': '---\ntitle: O\ndescription: d\n---\n\n无入口。\n',
      'website/src/content/docs/draft-page.md': '---\ntitle: D\ndescription: d\ndraft: true\n---\n\n草稿。\n',
      'website/src/content/docs/404.md': '---\ntitle: NF\ndescription: d\n---\n\n404。\n',
    },
  });
  try {
    const { errors } = checkStructure({ repoRoot: fx.root, websiteDir: fx.website });
    assert.ok(errors.some((e) => e.includes('"docs/ghost"')));
    assert.ok(errors.some((e) => e.includes('orphan.md') && e.includes('孤立页面')));
    assert.ok(!errors.some((e) => e.includes('draft-page.md: 页面未登记')));
    assert.ok(!errors.some((e) => e.includes('index.mdx: 页面未登记')));
    assert.ok(!errors.some((e) => e.includes('404.md: 页面未登记')));
  } finally {
    fx.cleanup();
  }
});

test('rejects missing overview guide cards and component catalog mismatches in both directions', () => {
  const fx = makeFixture({
    files: {
      'website/src/content/docs/docs.mdx': '---\ntitle: 文档\ndescription: 总览\n---\n\n没有链接。\n',
      'website/src/content/docs/components.mdx':
        '---\ntitle: 组件\ndescription: 目录\n---\n\n<LinkCard href="/components/ghost/" />\n',
    },
  });
  try {
    const { errors } = checkStructure({ repoRoot: fx.root, websiteDir: fx.website });
    assert.ok(errors.some((e) => e.includes('缺少指南入口 /docs/getting-started/')));
    assert.ok(errors.some((e) => e.includes('组件目录缺少卡片入口 /components/button/')));
    assert.ok(errors.some((e) => e.includes('卡片指向不存在的组件页 /components/ghost/')));
  } finally {
    fx.cleanup();
  }
});

test('rejects broken page contracts, bad GitHub source links and missing local links', () => {
  const fx = makeFixture({
    files: {
      'website/src/content/docs/components/button.md':
        '---\ntitle: Button\n---\n\n# 重复标题\n\n## 示例\n\n[本地缺失](missing.md)\n',
      'website/src/content/docs/docs/getting-started.md':
        '---\ntitle: 开始使用\ndescription: 指南\n---\n\n[坏源码](https://github.com/amuluze/kite/blob/main/ui/not-there.go)\n',
    },
  });
  try {
    const { errors } = checkStructure({ repoRoot: fx.root, websiteDir: fx.website });
    assert.ok(errors.some((e) => e.includes('缺少非空 description')));
    assert.ok(errors.some((e) => e.includes('一级标题 #')));
    assert.ok(errors.some((e) => e.includes('not-there.go')));
    assert.ok(errors.some((e) => e.includes('missing.md')));
    assert.ok(errors.some((e) => e.includes('缺少 "## API" 小节')));
    assert.ok(errors.some((e) => e.includes('缺少页面 API 源码 GitHub 链接')));
  } finally {
    fx.cleanup();
  }
});

test('go doc reconciliation catches signature, unknown symbol and struct field drift with fixtures', () => {
  const decls = collectGoDeclarations([GO_DOC_ROOT, GO_DOC_UI]);
  const badDoc = [
    '`func Button[V StringValue](title V) *Node`',
    '`func Ghost() error`',
    '`func (n *Node) Fill() *Node · Width(v string) *Node`',
    '`type Span struct { Text string; FontSize float64; OnClick func(); Underline bool }`',
    '```go\ntype Todo struct { ID int }\n`type GhostInFence struct { X int }`\n```',
  ].join('\n\n');
  const { errors, checkedStructs } = checkGoApiSpans([{ path: 'fixture.mdx', text: badDoc }], decls);
  assert.ok(errors.some((e) => e.includes('Button') && e.includes('title V')));
  assert.ok(errors.some((e) => e.includes('Ghost') && e.includes('不存在')));
  assert.ok(errors.some((e) => e.includes('Width(v string)')));
  assert.ok(errors.some((e) => e.includes('Span 字段与源码不一致') && e.includes('URL')));
  assert.ok(!errors.some((e) => e.includes('Todo')));
  assert.equal(checkedStructs, 1);

  const groupedOk = canonicalStructFields('Width float64; Height float64; URL string');
  assert.equal(groupedOk, canonicalStructFields('Width, Height float64\nURL string'));
  const okSpan = '`type Config struct { Title string; Height, Width int }`';
  // Field order is significant in Go struct layout: swapped order must be reported.
  assert.equal(checkGoApiSpans([{ path: 'f', text: okSpan }], decls).errors.length, 1);
  assert.equal(
    checkGoApiSpans([{ path: 'f', text: '`type Config struct { Title string; Width, Height int }`' }], decls)
      .errors.length,
    0,
  );
});
