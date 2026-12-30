import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';

import {
  buildAPIFreezeSnapshot,
  canonicalStructFields,
  checkAPIFreeze,
  checkCLIFlagTables,
  checkExperimentalSection,
  checkGoApiSpans,
  checkOptionalComponentManifest,
  checkRepoLayout,
  checkReverseSymbolCoverage,
  checkStructure,
  collectGoDeclarations,
  extractSidebarSlugs,
  optionalCatalogSummary,
  parseCLIFlagSpecs,
  runDocChecks,
} from './check-docs.mjs';
import { buildCatalogBlock, buildComponentPage } from './generate-optional-component-pages.mjs';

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

const GO_DOC_ROOT = `package app // import "github.com/amuluze/kite/app"

type Config struct {
	Title string
	Width, Height int
}
`;

const FIXTURE_FLAG_SPECS = [
  { command: 'build', name: 'dir', default: '.', usage: '工作目录' },
  { command: 'build', name: 'name', default: '', usage: '应用名称' },
  { command: 'build', name: 'hardened-runtime', default: 'auto', usage: '硬化运行时' },
  { command: 'build', name: 'universal', default: 'false', usage: '通用二进制' },
  { command: 'dmg', name: 'fs', default: 'HFS+', usage: '文件系统' },
  { command: 'notarize', name: 'keychain-profile', default: '', usage: '钥匙串配置' },
];

function fixturePackagingText(specs = FIXTURE_FLAG_SPECS) {
  const sections = ['build', 'dmg', 'notarize'].map((cmd) => {
    const rows = specs
      .filter((s) => s.command === cmd)
      .map((s) => `| \`-${s.name}\` | \`${s.default === '' ? '""' : s.default}\` | ${s.usage} |`)
      .join('\n');
    return `### kite ${cmd} 参数\n\n| 参数 | 默认值 | 说明 |\n| --- | --- | --- |\n${rows}\n`;
  });
  return `---\ntitle: 打包\ndescription: 打包\n---\n\n${sections.join('\n')}`;
}

const FIXTURE_INVENTORY = {
  packages: [
    {
      import_path: 'github.com/amuluze/kite/app',
      types: [
        {
          name: 'Config',
          kind: 'struct',
          signature: 'type Config struct',
          struct_body: 'type Config struct {\n\tTitle string\n\tWidth, Height int\n}',
          experimental: false,
        },
      ],
      funcs: [],
      methods: [],
      fields: [
        { type_name: 'Config', field_name: 'Title', decl: 'Title string' },
        { type_name: 'Config', field_name: 'Width', decl: 'Width int' },
        { type_name: 'Config', field_name: 'Height', decl: 'Height int' },
      ],
    },
    {
      import_path: 'github.com/amuluze/kite/ui',
      types: [],
      funcs: [{ name: 'Button', signature: 'func Button[V StringValue](label V) *Node', experimental: false }],
      methods: [],
      fields: [],
    },
  ],
};

const FIXTURE_API_MDX =
  '---\ntitle: API\ndescription: API 参考\n---\n\n' +
  '`type Config struct { Title string; Width, Height int }`\n\n' +
  '`func Button[V StringValue](label V) *Node`\n\n' +
  '## 实验区\n\n无。\n';

function makeFixture(overrides = {}) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'kite-docs-'));
  const website = path.join(root, 'website');
  const files = {
    'website/astro.config.mjs': `export default defineConfig({
  integrations: [starlight({
    sidebar: [
      { label: '开始', items: ['docs/getting-started', 'docs/packaging'] },
      { label: '组件', items: [{ label: '按钮', slug: 'components/button' }, { label: '目录', slug: 'components' }] },
      { label: '参考', items: [{ label: '文档', slug: 'docs' }, 'api'] },
    ],
  })]}),
`,
    'website/src/content/docs/index.mdx': '---\ntitle: 首页\ndescription: 首页描述\ntemplate: splash\n---\n\n欢迎。\n',
    'website/src/content/docs/docs.mdx':
      '---\ntitle: 文档\ndescription: 总览\n---\n\n<LinkCard href="/docs/getting-started/" />\n<LinkCard href="/docs/packaging/" />\n',
    'website/src/content/docs/components.mdx':
      '---\ntitle: 组件\ndescription: 目录\n---\n\n<LinkCard href="/components/button/" />\n',
    'website/src/content/docs/docs/getting-started.md':
      '---\ntitle: 开始使用\ndescription: 指南\n---\n\n见 [架构](/docs/architecture/) 与 ![图](../../../assets/pic.png)。\n',
    'website/src/content/docs/docs/packaging.md': fixturePackagingText(),
    'website/src/content/docs/api.mdx': FIXTURE_API_MDX,
    'website/src/content/docs/components/button.md':
      '---\ntitle: Button\ndescription: 按钮\n---\n\n' +
      '[源码](https://github.com/amuluze/kite/blob/main/ui/widgets.go)\n\n## 示例\n\n正文。\n\n## API\n\n' +
      '| Button | `func Button[V StringValue](label V) *Node` |\n\n## 相关组件\n\n- 无\n',
    'website/src/assets/pic.png': '',
    'ui/widgets.go': 'package ui\n',
    'website/scripts/api-freeze.json': `${JSON.stringify(buildAPIFreezeSnapshot(FIXTURE_INVENTORY), null, 2)}\n`,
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
    runGoDoc: (pkg) => (pkg === 'github.com/amuluze/kite/app' ? GO_DOC_ROOT : GO_DOC_UI),
    runFlagSpecs: () => JSON.stringify(FIXTURE_FLAG_SPECS),
    runInventory: () => FIXTURE_INVENTORY,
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

test('clean fixture passes structure, Go API, reverse symbol coverage and CLI flag checks', () => {
  const fx = makeFixture();
  try {
    const { errors, stats } = runDocChecks({
      repoRoot: fx.root,
      websiteDir: fx.website,
      runGoDoc: fx.runGoDoc,
      runFlagSpecs: fx.runFlagSpecs,
      runInventory: fx.runInventory,
    });
    assert.deepEqual(errors, []);
    assert.equal(stats.components, 1);
    assert.equal(stats.guides, 2);
    assert.ok(stats.checkedFuncs >= 1);
    assert.equal(stats.cliFlags, FIXTURE_FLAG_SPECS.length);
    assert.ok(stats.checkedSymbols > 0);
    assert.equal(stats.missingSymbols, 0);
    assert.equal(stats.frozenSymbols, buildAPIFreezeSnapshot(FIXTURE_INVENTORY).symbols.length);
  } finally {
    fx.cleanup();
  }
});

test('API freeze baseline gate catches removal, signature change, unrecorded addition and excludes Experimental', () => {
  const inv = {
    packages: [
      {
        import_path: 'example.com/p',
        types: [
          {
            name: 'Config',
            kind: 'struct',
            signature: 'type Config struct',
            struct_body: 'type Config struct {\n\tName string\n}',
            experimental: false,
          },
          {
            name: 'Draft',
            kind: 'struct',
            signature: 'type Draft struct',
            struct_body: 'type Draft struct {\n\tNote string\n}',
            experimental: true,
          },
        ],
        funcs: [
          { name: 'Run', signature: 'func Run(v any) error', experimental: false },
          { name: 'Special', signature: 'func Special()', experimental: true },
        ],
        methods: [{ recv_base: 'Config', name: 'Close', signature: 'func (c *Config) Close() error', experimental: false }],
        fields: [
          { type_name: 'Config', field_name: 'Name', decl: 'Name string' },
          { type_name: 'Draft', field_name: 'Note', decl: 'Note string' },
        ],
      },
    ],
  };
  const clone = (v) => JSON.parse(JSON.stringify(v));
  const baseline = buildAPIFreezeSnapshot(inv);
  assert.deepEqual(checkAPIFreeze(inv, baseline).errors, []);
  assert.ok(!baseline.symbols.some((s) => s.key.includes('Special')));
  assert.ok(!baseline.symbols.some((s) => s.key.includes('Draft')));

  const docOnly = clone(inv);
  docOnly.packages[0].funcs[0].doc = 'updated docs';
  assert.deepEqual(checkAPIFreeze(docOnly, baseline).errors, []);

  const added = clone(inv);
  added.packages[0].funcs.push({ name: 'Extra', signature: 'func Extra()', experimental: false });
  assert.ok(
    checkAPIFreeze(added, baseline).errors.some((e) => e.includes('Extra') && e.includes('新增公开符号')),
  );

  const changed = clone(inv);
  changed.packages[0].funcs[0].signature = 'func Run(v string) error';
  assert.ok(checkAPIFreeze(changed, baseline).errors.some((e) => e.includes('Run') && e.includes('签名变更')));

  const recvChanged = clone(inv);
  recvChanged.packages[0].methods[0].signature = 'func (c Config) Close() error';
  const recvErrors = checkAPIFreeze(recvChanged, baseline).errors;
  assert.ok(recvErrors.some((e) => e.includes('Close') && (e.includes('删除') || e.includes('新增'))));

  const removed = clone(inv);
  removed.packages[0].fields = [];
  assert.ok(checkAPIFreeze(removed, baseline).errors.some((e) => e.includes('Config.Name') && e.includes('删除')));
  assert.ok(checkAPIFreeze(inv, { schema: 999, symbols: [] }).errors.some((e) => e.includes('格式错误')));
});

test('runDocChecks rejects API freeze drift via injected inventory', () => {
  const fx = makeFixture();
  try {
    const drifted = JSON.parse(JSON.stringify(FIXTURE_INVENTORY));
    drifted.packages[0].funcs.push({ name: 'Injected', signature: 'func Injected()', experimental: false });
    const { errors } = runDocChecks({
      repoRoot: fx.root,
      websiteDir: fx.website,
      runGoDoc: fx.runGoDoc,
      runFlagSpecs: fx.runFlagSpecs,
      runInventory: () => drifted,
    });
    assert.ok(errors.some((e) => e.includes('API 冻结基线') && e.includes('Injected')));
  } finally {
    fx.cleanup();
  }
});

test('runDocChecks G5 rejects uncovered symbol injected via inventory or removed from api.mdx', () => {
  const fx = makeFixture({
    files: {
      'website/src/content/docs/api.mdx': FIXTURE_API_MDX.replace('`type Config struct { Title string; Width, Height int }`\n', ''),
    },
  });
  try {
    const { errors, stats } = runDocChecks({
      repoRoot: fx.root,
      websiteDir: fx.website,
      runGoDoc: fx.runGoDoc,
      runFlagSpecs: fx.runFlagSpecs,
      runInventory: fx.runInventory,
    });
    assert.ok(errors.some((e) => e.includes('app.Config')));
    assert.ok(stats.missingSymbols >= 1);
  } finally {
    fx.cleanup();
  }
});

test('reverse coverage is receiver-exact and enforces allowlist reason and non-staleness', () => {
  const inv = {
    packages: [
      {
        import_path: 'example.com/p',
        types: [
          { name: 'A', kind: 'other', signature: 'type A int', experimental: false },
          { name: 'B', kind: 'other', signature: 'type B int', experimental: false },
          { name: 'S', kind: 'struct', signature: 'type S struct', struct_body: 'type S struct {\n\tA int\n\tB string\n}', experimental: false },
        ],
        funcs: [],
        methods: [
          { recv_base: 'A', name: 'Close', signature: 'func (a *A) Close() error', experimental: false },
          { recv_base: 'B', name: 'Close', signature: 'func (b *B) Close()', experimental: false },
        ],
        fields: [
          { type_name: 'S', field_name: 'A' },
          { type_name: 'S', field_name: 'B' },
        ],
      },
    ],
  };
  // Document A.Close but NOT B.Close; S struct documented fully, B type not documented.
  const docs = [{ path: 'api.mdx', text: '`type A`\n`func (a *A) Close() error`\n`type S struct { A int; B string }`\n' }];
  const r = checkReverseSymbolCoverage(inv, docs);
  assert.ok(r.errors.some((e) => e.includes('p.B.Close')));
  assert.ok(!r.errors.some((e) => e.includes('p.A.Close')));
  assert.ok(!r.errors.some((e) => e.includes('字段 example.com.p.S.B')));

  // Allowlisting B.Close + type B with non-empty reasons passes, others zero.
  const okAllow = checkReverseSymbolCoverage(inv, docs, {
    'method:example.com/p.B.Close': 'internal test alias intentionally hidden',
    'type:example.com/p.B': 'alias type documented under A only',
  });
  assert.deepEqual(okAllow.errors, []);
  assert.equal(okAllow.stats.allowlistedSymbols, 2);

  // Empty reason fails, stale symbol key fails, redundant covered key fails.
  const badAllow = checkReverseSymbolCoverage(inv, docs, {
    'method:example.com/p.B.Close': '  ',
    'type:example.com/p.Ghost': 'ghost entry',
    'method:example.com/p.A.Close': 'redundant entry',
  });
  assert.ok(badAllow.errors.some((e) => e.includes('非空理由')));
  assert.ok(badAllow.errors.some((e) => e.includes('不存在的符号')));
  assert.ok(badAllow.errors.some((e) => e.includes('冗余豁免')));
});

test('Experimental section gate and checkGoApiSpans receiver-exact collision check', () => {
  // Two methods named Close on different receiver types; attributing A's signature to B must fail.
  const decls = collectGoDeclarations([
    'package p\nfunc (a *A) Close() error\nfunc (b *B) Close()\n',
  ]);
  assert.ok(checkGoApiSpans([{ path: 'f', text: '`func (b *B) Close() error`' }], decls).errors.length > 0);
  assert.equal(checkGoApiSpans([{ path: 'f', text: '`func (b *B) Close()`' }], decls).errors.length, 0);
  assert.equal(checkGoApiSpans([{ path: 'f', text: '`func (a *A) Close() error`' }], decls).errors.length, 0);

  // Linux stub structs render as single-line `type App struct{}` in go doc.
  const stubDecls = collectGoDeclarations(['package kite\ntype App struct{}\ntype Window struct {}\n']);
  assert.equal(stubDecls.structs.get('App').has(''), true);
  assert.equal(stubDecls.structs.get('Window').has(''), true);
  assert.equal(checkGoApiSpans([{ path: 'f', text: '`type App struct { }` · `type Window struct { }`' }], stubDecls).errors.length, 0);

  const expInv = { packages: [{ import_path: 'p', types: [], funcs: [{ name: 'Special', signature: 'func Special()', experimental: true }], methods: [], fields: [] }] };
  assert.ok(checkExperimentalSection(expInv, '## 其它\n`func Special()`\n').errors.length > 0);
  assert.equal(checkExperimentalSection(expInv, '## 实验区（Experimental API）\n`func Special()`\n## 下一节\n').errors.length, 0);
});

test('CLI flag table gate catches missing, unknown, duplicate and wrong default flags', () => {
  const clean = fixturePackagingText();
  assert.deepEqual(checkCLIFlagTables(clean, FIXTURE_FLAG_SPECS).errors, []);

  const missing = clean.replace(/\| `-dir` \|[^\n]*\n/, '');
  assert.ok(checkCLIFlagTables(missing, FIXTURE_FLAG_SPECS).errors.some((e) => e.includes('缺少 CLI 参数 -dir')));

  const extra = clean.replace('### kite dmg 参数', '| `-ghost-flag` | `x` | 幽灵 |\n\n### kite dmg 参数');
  assert.ok(checkCLIFlagTables(extra, FIXTURE_FLAG_SPECS).errors.some((e) => e.includes('-ghost-flag') && e.includes('未知参数')));

  const badDefault = clean.replace('| `-dir` | `.` |', '| `-dir` | `./` |');
  assert.ok(checkCLIFlagTables(badDefault, FIXTURE_FLAG_SPECS).errors.some((e) => e.includes('-dir') && e.includes('默认值不一致')));

  const dupRow = clean.replace('### kite dmg 参数', '| `-universal` | `false` | 重复 |\n\n### kite dmg 参数');
  assert.ok(checkCLIFlagTables(dupRow, FIXTURE_FLAG_SPECS).errors.some((e) => e.includes('重复')));

  assert.throws(() => parseCLIFlagSpecs('{"not":"an array"}'), /非空 JSON 数组/);
  assert.throws(() => parseCLIFlagSpecs('[{"command":"build","name":"x"}]'), /结构不完整/);
});

test('runDocChecks rejects CLI flag spec drift against packaging.md via injected runFlagSpecs', () => {
  const fx = makeFixture();
  try {
    const drifted = FIXTURE_FLAG_SPECS.map((s) => (s.name === 'dir' ? { ...s, default: '/changed' } : s));
    const { errors } = runDocChecks({
      repoRoot: fx.root,
      websiteDir: fx.website,
      runGoDoc: fx.runGoDoc,
      runFlagSpecs: () => JSON.stringify(drifted),
      runInventory: fx.runInventory,
    });
    assert.ok(errors.some((e) => e.includes('packaging.md(kite build)') && e.includes('-dir')));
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
    assert.ok(errors.some((e) => e.includes('缺少 "## 相关组件" 小节')));
    assert.ok(errors.some((e) => e.includes('缺少页面 API 源码 GitHub 链接')));
  } finally {
    fx.cleanup();
  }
});

test('component page contract rejects missing 示例 and 相关组件 sections separately', () => {
  const fx = makeFixture({
    files: {
      'website/src/content/docs/components/button.md':
        '---\ntitle: Button\ndescription: 按钮\n---\n\n[源码](https://github.com/amuluze/kite/blob/main/ui/widgets.go)\n\n## API\n\n| Button | `func Button[V StringValue](label V) *Node` |\n',
    },
  });
  try {
    const { errors } = checkStructure({ repoRoot: fx.root, websiteDir: fx.website });
    assert.ok(errors.some((e) => e.includes('缺少 "## 示例" 小节')));
    assert.ok(errors.some((e) => e.includes('缺少 "## 相关组件" 小节')));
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
  assert.equal(checkGoApiSpans([{ path: 'f', text: okSpan }], decls).errors.length, 1);
  assert.equal(
    checkGoApiSpans([{ path: 'f', text: '`type Config struct { Title string; Width, Height int }`' }], decls)
      .errors.length,
    0,
  );
});

test('repo layout gate accepts consistent directory maps, README tree and plan lifecycle layout', () => {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'kite-layout-ok-'));
  try {
    const files = {
      'AGENTS.md':
        '# A\n\n## 关键目录\n\n|目录|职责|\n|---|---|\n| `ui/` | UI |\n| `cmd/kite/` | CLI |\n\n## 其他\n\n忽略 `not-a-dir/`。\n',
      'README.md':
        '# R\n\n## 目录\n\n```text\n.\n├── ui/        UI 包\n├── cmd/     命令\n│   └── kite/  CLI\n└── go.mod     模块文件\n```\n\n## 结尾\n\n无。\n',
      '.plans/active.md': '# Active\n\n> 状态: in_progress\n',
      '.plans/archive/old-plan.md': '# Done\n\n> 状态: done（已合并）\n',
      '.plans/archive/dropped-plan.md': '# Dropped\n\n> 状态: dropped\n',
      'go.mod': 'module example\n',
    };
    for (const [rel, body] of Object.entries(files)) {
      const full = path.join(root, rel);
      fs.mkdirSync(path.dirname(full), { recursive: true });
      fs.writeFileSync(full, body);
    }
    fs.mkdirSync(path.join(root, 'cmd', 'kite'), { recursive: true });
    fs.mkdirSync(path.join(root, 'ui'), { recursive: true });

    const { errors, stats } = checkRepoLayout({ repoRoot: root });
    assert.deepEqual(errors, []);
    assert.equal(stats.layoutDirs, 2);
    assert.equal(stats.activePlans, 1);
    assert.equal(stats.archivedPlans, 2);
  } finally {
    fs.rmSync(root, { recursive: true, force: true });
  }
});

test('repo layout gate rejects missing dirs, unlisted top-level dirs, stale README tree and misplaced plans', () => {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'kite-layout-bad-'));
  try {
    const files = {
      'AGENTS.md':
        '## 关键目录\n\n|目录|职责|\n|---|---|\n| `ui/` | UI |\n| `internal/ghost/` | 不存在 |\n| `website/README.md` | 非目录路径 |\n',
      'README.md':
        '## 目录\n\n```text\n├── ui/       UI 包\n├── gone-dir/ 已删目录\n└── README.md 根说明\n```\n',
      '.plans/finished.md': '> 状态: done\n',
      '.plans/no-status.md': '# 没有状态\n',
      '.plans/open.md': '> 状态: in_progress\n',
      '.plans/archive/open-archive.md': '> 状态: planned\n',
      '.plans/archive/bad-status.md': '> 状态: doing\n',
      '.specs/tasks/finished-task.md': '> 状态: done\n',
      '.specs/tasks/no-status-task.md': '# 无状态任务\n',
      '.specs/tasks/archive/open-task.md': '> 状态: in_progress\n',
    };
    for (const [rel, body] of Object.entries(files)) {
      const full = path.join(root, rel);
      fs.mkdirSync(path.dirname(full), { recursive: true });
      fs.writeFileSync(full, body);
    }
    fs.mkdirSync(path.join(root, 'ui'), { recursive: true });
    fs.mkdirSync(path.join(root, 'roguepkg'), { recursive: true });

    const { errors } = checkRepoLayout({ repoRoot: root });
    assert.ok(errors.some((e) => e.includes('internal/ghost/') && e.includes('不存在')));
    assert.ok(errors.some((e) => e.includes('website/README.md') && e.includes('以 / 结尾')));
    assert.ok(errors.some((e) => e.includes('未覆盖顶层目录 roguepkg/')));
    assert.ok(errors.some((e) => e.includes('README.md 目录树包含不存在') && e.includes('gone-dir/')));
    assert.ok(errors.some((e) => e.includes('README.md 目录树未覆盖顶层目录 roguepkg/')));
    assert.ok(errors.some((e) => e.includes('.plans/finished.md') && e.includes('应移入 .plans/archive/')));
    assert.ok(errors.some((e) => e.includes('.plans/no-status.md') && e.includes('缺少有效')));
    assert.ok(!errors.some((e) => e.includes('.plans/open.md')));
    assert.ok(errors.some((e) => e.includes('.plans/archive/open-archive.md') && e.includes('必须为 done 或 dropped')));
    assert.ok(errors.some((e) => e.includes('.plans/archive/bad-status.md') && e.includes('必须为 done 或 dropped')));
    assert.ok(errors.some((e) => e.includes('.specs/tasks/finished-task.md') && e.includes('应移入 .specs/tasks/archive/')));
    assert.ok(errors.some((e) => e.includes('.specs/tasks/no-status-task.md') && e.includes('缺少有效')));
    assert.ok(errors.some((e) => e.includes('.specs/tasks/archive/open-task.md') && e.includes('必须为 done 或 dropped')));
  } finally {
    fs.rmSync(root, { recursive: true, force: true });
  }
});

test('repo layout gate checks archived Task Specs and hidden git-tracked top-level dirs with local==CI gitignore parity', () => {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'kite-layout-specs-git-'));
  try {
    execFileSync('git', ['init', '-q'], { cwd: root });
    fs.writeFileSync(
      path.join(root, '.gitignore'),
      '.specs/tasks/*\n!/.specs/tasks/archive/\n!/.specs/tasks/archive/**\n',
    );
    fs.mkdirSync(path.join(root, '.specs', 'tasks', 'archive'), { recursive: true });
    fs.mkdirSync(path.join(root, '.hiddenpkg'), { recursive: true });
    fs.mkdirSync(path.join(root, 'ui'), { recursive: true });
    fs.writeFileSync(path.join(root, '.specs', 'tasks', 'local-draft.md'), '# 本地活动草稿\n\n> 状态: in_progress\n');
    fs.writeFileSync(path.join(root, '.specs', 'tasks', 'archive', 'done-task.md'), '> 状态: done\n');
    fs.writeFileSync(path.join(root, '.hiddenpkg', 'doc.md'), '# hidden tracked\n');
    fs.writeFileSync(path.join(root, 'ui', 'ui.go'), 'package ui\n');
    fs.writeFileSync(
      path.join(root, 'AGENTS.md'),
      '## 关键目录\n\n|目录|职责|\n|---|---|\n| `ui/` | UI |\n',
    );
    execFileSync('git', ['add', '.'], { cwd: root });

    const bad = checkRepoLayout({ repoRoot: root });
    assert.ok(bad.errors.some((e) => e.includes('未覆盖顶层目录 .hiddenpkg/')));
    assert.ok(bad.errors.some((e) => e.includes('未覆盖顶层目录 .specs/')));
    assert.ok(!bad.errors.some((e) => e.includes('local-draft.md')));

    fs.writeFileSync(path.join(root, '.specs', 'tasks', 'archive', 'done-task.md'), '> 状态: planned\n');
    const badTask = checkRepoLayout({ repoRoot: root });
    assert.ok(badTask.errors.some((e) => e.includes('.specs/tasks/archive/done-task.md') && e.includes('必须为 done 或 dropped')));

    fs.writeFileSync(path.join(root, '.specs', 'tasks', 'archive', 'done-task.md'), '> 状态: done\n');
    fs.writeFileSync(
      path.join(root, 'AGENTS.md'),
      '## 关键目录\n\n|目录|职责|\n|---|---|\n| `ui/` | UI |\n| `.hiddenpkg/` | 隐藏受管目录 |\n| `.specs/` | 规格目录 |\n',
    );
    const ok = checkRepoLayout({ repoRoot: root });
    assert.deepEqual(ok.errors, []);
    assert.equal(ok.stats.archivedTaskSpecs, 1);
  } finally {
    fs.rmSync(root, { recursive: true, force: true });
  }
});

test('repo layout gate excludes git-ignored local directories like clean CI checkouts', () => {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'kite-layout-git-'));
  try {
    execFileSync('git', ['init', '-q'], { cwd: root });
    fs.writeFileSync(path.join(root, '.gitignore'), 'local-skills/\n');
    fs.mkdirSync(path.join(root, 'ui'), { recursive: true });
    fs.writeFileSync(path.join(root, 'ui', 'widgets.go'), 'package ui\n');
    fs.mkdirSync(path.join(root, 'local-skills'), { recursive: true });
    fs.writeFileSync(path.join(root, 'local-skills', 'skill.md'), '# local only\n');
    execFileSync('git', ['add', '.gitignore', 'ui'], { cwd: root });

    fs.writeFileSync(
      path.join(root, 'AGENTS.md'),
      '## 关键目录\n\n|目录|职责|\n|---|---|\n| `ui/` | UI |\n| `local-skills/` | 本地技能 |\n',
    );
    fs.writeFileSync(path.join(root, 'README.md'), '## 目录\n\n```text\n├── ui/            UI 包\n└── local-skills/  本地技能\n```\n');

    const bad = checkRepoLayout({ repoRoot: root });
    assert.ok(bad.errors.some((e) => e.includes('local-skills/') && e.includes('git 跟踪集内')));
    assert.ok(bad.errors.some((e) => e.includes('README.md') && e.includes('local-skills/')));
    assert.ok(!bad.errors.some((e) => e.includes('未覆盖顶层目录')));

    // Once removed from maps, git-ignored on-disk local-skills/ must NOT be flagged as an uncovered top-level dir.
    fs.writeFileSync(path.join(root, 'AGENTS.md'), '## 关键目录\n\n|目录|职责|\n|---|---|\n| `ui/` | UI |\n');
    fs.writeFileSync(path.join(root, 'README.md'), '## 目录\n\n```text\n├── ui/            UI 包\n```\n');
    assert.deepEqual(checkRepoLayout({ repoRoot: root }).errors, []);
  } finally {
    fs.rmSync(root, { recursive: true, force: true });
  }
});

function makeOptionalManifestFixture() {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'kite-optional-manifest-'));
  const website = path.join(root, 'website');
  const packages = [
    {
      name: 'display',
      overview: 'display',
      title: '展示',
      description: '展示组件包',
      stable: true,
      components: [
        { slug: 'label', zh: '标签', constructors: ['Label'], source: 'ui/display/badge.go' },
      ],
    },
  ];
  const files = {
    'website/scripts/optional-components.json': JSON.stringify({ packages }, null, 2),
    'website/astro.config.mjs':
      "export default { sidebar: ['components/display', 'components/label'] };\n",
    'website/src/content/docs/components.mdx':
      `## 可选组件包 · Optional Packages\n\n${optionalCatalogSummary(packages)}\n\n<LinkCard href="/components/display/" />\n<LinkCard href="/components/label/" />\n\n查看跨组件的节点方法\n`,
    'website/src/content/docs/components/display.md':
      '---\ntitle: 展示\ndescription: 展示\n---\n\n## API\n',
    'website/src/content/docs/components/label.md':
      '---\ntitle: Label\ndescription: Label\n---\n\n[源码](https://github.com/amuluze/kite/blob/main/ui/display/badge.go)\n\n## API\n\n| `Label` | `func Label[V any](text V) any` |\n',
    'ui/display/badge.go': 'package display\n\nfunc Label[V any](text V) any { return nil }\n',
  };
  for (const [rel, body] of Object.entries(files)) {
    const full = path.join(root, rel);
    fs.mkdirSync(path.dirname(full), { recursive: true });
    fs.writeFileSync(full, body);
  }
  return {
    root,
    website,
    cleanup: () => fs.rmSync(root, { recursive: true, force: true }),
  };
}

test('optional component manifest gate validates pages, sidebar, cards, API and source links', () => {
  const fx = makeOptionalManifestFixture();
  try {
    const result = checkOptionalComponentManifest({ repoRoot: fx.root, websiteDir: fx.website });
    assert.deepEqual(result.errors, []);
    assert.equal(result.stats.optionalPackages, 1);
    assert.equal(result.stats.optionalComponents, 1);

    const manifestPath = path.join(fx.website, 'scripts/optional-components.json');
    const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
    delete manifest.packages[0].components[0].zh;
    fs.writeFileSync(manifestPath, JSON.stringify(manifest, null, 2));
    const missingZh = checkOptionalComponentManifest({ repoRoot: fx.root, websiteDir: fx.website });
    assert.ok(missingZh.errors.some((e) => e.includes('缺少 slug/zh/constructors/source')));
    manifest.packages[0].components[0].zh = '标签';
    fs.writeFileSync(manifestPath, JSON.stringify(manifest, null, 2));

    fs.writeFileSync(
      path.join(fx.website, 'src/content/docs/components/label.md'),
      '---\ntitle: Label\ndescription: Label\n---\n\n## API\n',
    );
    fs.writeFileSync(
      path.join(fx.root, 'ui/display/badge.go'),
      'package display\n\nfunc Other() {}\n',
    );
    fs.writeFileSync(path.join(fx.website, 'astro.config.mjs'), "export default { sidebar: ['components/display'] };\n");
    fs.writeFileSync(
      path.join(fx.website, 'src/content/docs/components.mdx'),
      `## 可选组件包 · Optional Packages\n\n以下组件已纳入 G8 稳定面，其余导出符号保持 \`Experimental:\`。\n\n<LinkCard href="/components/display/" />\n`,
    );
    const broken = checkOptionalComponentManifest({ repoRoot: fx.root, websiteDir: fx.website });
    assert.ok(broken.errors.some((e) => e.includes('Label') && e.includes('未在 ui/display/badge.go 中导出')));
    assert.ok(broken.errors.some((e) => e.includes('缺少源码链接')));
    assert.ok(broken.errors.some((e) => e.includes('API 未覆盖构造器 Label')));
    assert.ok(broken.errors.some((e) => e.includes('组件页 components/label 未登记到 sidebar')));
    assert.ok(broken.errors.some((e) => e.includes('组件页 components/label 缺少 components.mdx 卡片')));
    assert.ok(broken.errors.some((e) => e.includes('stable 状态不一致')));
  } finally {
    fx.cleanup();
  }
});

test('optional catalog summary and component page generator stay consistent across stable and experimental mixes', () => {
  const allStable = [
    { name: 'display', overview: 'display', title: '展示', description: '展示组件', stable: true, components: [] },
    { name: 'code', overview: 'code', title: '代码', description: '代码组件', stable: true, components: [] },
  ];
  assert.match(optionalCatalogSummary(allStable), /均已纳入 G8 稳定面，无 `Experimental:` 导出符号/);
  assert.doesNotMatch(optionalCatalogSummary(allStable), /其余导出符号保持/);

  const mixed = [{ name: 'display', stable: true }, { name: 'code', stable: false }];
  assert.match(optionalCatalogSummary(mixed), /`ui\/display` 已纳入 G8 稳定面，`ui\/code` 的导出符号在稳定化前标 `Experimental:`/);

  const catalogBlock = buildCatalogBlock({ packages: allStable });
  assert.ok(catalogBlock.includes(optionalCatalogSummary(allStable)));

  const pkg = {
    name: 'code',
    overview: 'code',
    title: '代码',
    stable: true,
    components: [
      { slug: 'code-editor', constructors: ['CodeEditor'] },
      { slug: 'code-diff', constructors: ['CodeDiff'] },
    ],
  };
  const page = buildComponentPage(
    pkg,
    pkg.components[0],
    { funcs: [{ name: 'CodeEditor', signature: 'func CodeEditor(v string) *ui.Node', doc: '构造编辑器。' }] },
  );
  assert.match(page, /^## 示例$/m);
  assert.match(page, /^## API$/m);
  assert.match(page, /^## 相关组件$/m);
  assert.ok(page.includes('](/components/code-diff/)'));
  assert.ok(!page.includes('](/components/code-editor/)'));
});

test('optional component manifest gate ignores absent manifest for minimal fixtures', () => {
  const fx = makeOptionalManifestFixture();
  try {
    fs.rmSync(path.join(fx.website, 'scripts/optional-components.json'));
    const result = checkOptionalComponentManifest({ repoRoot: fx.root, websiteDir: fx.website });
    assert.deepEqual(result.errors, []);
    assert.equal(result.stats.optionalComponents, 0);
  } finally {
    fx.cleanup();
  }
});

test('runDocChecks surfaces layout gate errors in end-to-end checks', () => {
  const fx = makeFixture({
    files: { '.plans/stray-done.md': '# 已完成\n\n> 状态: done\n' },
  });
  try {
    const { errors } = runDocChecks({
      repoRoot: fx.root,
      websiteDir: fx.website,
      runGoDoc: fx.runGoDoc,
      runFlagSpecs: fx.runFlagSpecs,
      runInventory: fx.runInventory,
    });
    assert.ok(errors.some((e) => e.includes('.plans/stray-done.md') && e.includes('.plans/archive/')));
  } finally {
    fx.cleanup();
  }
});
