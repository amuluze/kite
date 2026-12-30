import assert from 'node:assert/strict';
import test from 'node:test';

import { buildCatalogBlock, buildComponentPage } from './generate-optional-component-pages.mjs';

function mediaInventory() {
  return {
    types: [
      { name: 'CarouselItem', kind: 'struct', signature: 'type CarouselItem struct', struct_body: 'type CarouselItem struct {\n\tLabel string\n\tContent func() *ui.Node\n}', doc: 'CarouselItem describes one finite page of a Carousel.' },
      { name: 'CarouselOptions', kind: 'struct', signature: 'type CarouselOptions struct', struct_body: 'type CarouselOptions struct {\n\tItems []CarouselItem\n\tIndex *ui.Signal[int]\n\tOrientation CarouselOrientation\n\tonClick func()\n}', doc: 'CarouselOptions configures a finite Carousel.' },
      { name: 'CarouselOrientation', kind: 'other', signature: 'type CarouselOrientation int', doc: 'CarouselOrientation selects the content axis.' },
    ],
    funcs: [
      {
        name: 'Carousel',
        signature: 'func Carousel(opts CarouselOptions) *ui.Node',
        doc: 'Carousel returns a finite page switcher.',
      },
    ],
    methods: [
      { recv_base: 'CarouselItem', name: 'Empty', signature: 'func (i CarouselItem) Empty() bool', doc: 'Empty reports whether the page has neither label nor content.' },
    ],
    fields: [
      { type_name: 'CarouselOptions', field_name: 'Index', decl: 'Index *ui.Signal[int]', doc: 'Index is an optional selected-page signal.', order: 2 },
      { type_name: 'CarouselOptions', field_name: 'Items', decl: 'Items []CarouselItem', doc: 'Items are the finite pages; an empty list renders no page content.', order: 1 },
      { type_name: 'CarouselOptions', field_name: 'Orientation', decl: 'Orientation CarouselOrientation', doc: 'Orientation selects the content axis.', order: 3 },
      { type_name: 'CarouselItem', field_name: 'Content', decl: 'Content func() *ui.Node', doc: '', order: 2 },
      { type_name: 'CarouselItem', field_name: 'Label', decl: 'Label string', doc: 'Label is shown when Content is nil.', order: 1 },
    ],
  };
}

const mediaPkg = {
  name: 'media',
  overview: 'media',
  title: '媒体与内容（media）',
  description: '媒体组件包',
  stable: true,
  components: [
    { slug: 'carousel', zh: '走马灯', constructors: ['Carousel'], source: 'ui/media/carousel.go' },
    { slug: 'avatar', zh: '头像', constructors: ['Avatar'], source: 'ui/media/avatar.go' },
  ],
};

test('generated component page titles, source links, examples and API follow the Viva-style reference contract', () => {
  const page = buildComponentPage(mediaPkg, mediaPkg.components[0], mediaInventory());
  assert.match(page, /^title: "Carousel 走马灯"$/m);
  assert.match(page, /\[页面 API 源码（ui\/media\/carousel\.go）\]\(https:\/\/github\.com\/amuluze\/kite\/blob\/main\/ui\/media\/carousel\.go\)/);
  assert.ok(page.indexOf('页面 API 源码') < page.indexOf('## 示例'));
  assert.match(page, /^## 示例$/m);
  assert.ok(page.includes('media.Carousel(media.CarouselOptions{})'));
  assert.match(page, /^## API$/m);
  assert.ok(page.includes('| `Carousel` | `func Carousel(opts CarouselOptions) *ui.Node` | Carousel returns a finite page switcher. |'));
  assert.ok(page.includes('### `CarouselOptions`'));
  assert.ok(page.includes('| `Items` | `[]CarouselItem` | Items are the finite pages; an empty list renders no page content. |'));
  assert.ok(page.indexOf('`Items`') < page.indexOf('`Index`'), 'field table must keep declaration order');
  assert.ok(page.includes('### `CarouselItem`'), 'referenced local field types must be documented');
  assert.ok(page.includes('| `Label` | `string` | Label is shown when Content is nil. |'));
  assert.ok(page.includes('### `CarouselOrientation`'));
  assert.ok(page.includes('| `CarouselOrientation` | `type CarouselOrientation int` | CarouselOrientation selects the content axis. |'));
  assert.ok(page.includes('| `Empty` | `func (i CarouselItem) Empty() bool` | Empty reports whether the page has neither label nor content. |'));
  assert.ok(page.includes('[Avatar 头像](/components/avatar/)'));
  assert.ok(!page.includes('[Carousel 走马灯](/components/carousel/)'));
});

test('constructor examples synthesize signal variables and non-node calls', () => {
  const inventory = {
    types: [{ name: 'SelectOptions', kind: 'struct', signature: 'type SelectOptions struct', struct_body: 'type SelectOptions struct {\n\tDisabled bool\n}', doc: '' }],
    funcs: [
      {
        name: 'SingleSelect',
        signature: 'func SingleSelect(options []string, selected *ui.Signal[string], opts SelectOptions) *ui.Node',
        doc: 'SingleSelect renders a select.',
      },
      {
        name: 'Downsample',
        signature: 'func Downsample(values []float64, target int) []float64',
        doc: 'Downsample reduces points.',
      },
    ],
    methods: [],
    fields: [],
    packages: [],
  };
  const pkg = {
    name: 'inputs',
    overview: 'inputs',
    title: '高级输入（inputs）',
    description: '输入组件包',
    stable: true,
    components: [
      { slug: 'single-select', zh: '单选', constructors: ['SingleSelect'], source: 'ui/inputs/select.go' },
      { slug: 'downsample', zh: '降采样', constructors: ['Downsample'], source: 'ui/inputs/downsample.go' },
    ],
  };
  const selectPage = buildComponentPage(pkg, pkg.components[0], inventory);
  assert.ok(selectPage.includes('selected := ui.NewSignal("")'));
  assert.ok(selectPage.includes('inputs.SingleSelect([]string{}, selected, inputs.SelectOptions{})'));
  const plainPage = buildComponentPage(pkg, pkg.components[1], inventory);
  assert.ok(plainPage.includes('_ = inputs.Downsample([]float64{}, 0)'));
  assert.ok(!plainPage.includes('ui.Column().Children'));
});

test('multi-constructor pages emit one example block per constructor and catalog cards carry Chinese names', () => {
  const inventory = {
    types: [],
    funcs: [
      { name: 'Calendar', signature: 'func Calendar(value *ui.Signal[time.Time], opts ...CalendarOptions) *ui.Node', doc: 'Calendar renders a month.' },
      { name: 'CalendarString', signature: 'func CalendarString(value *ui.Signal[string], opts ...CalendarOptions) *ui.Node', doc: 'CalendarString renders a month from a string signal.' },
    ],
    methods: [],
    fields: [],
  };
  const pkg = {
    name: 'calendar',
    overview: 'package-calendar',
    title: '日历与时间（calendar）',
    description: '日历组件包',
    stable: true,
    components: [
      { slug: 'calendar', zh: '日历', constructors: ['Calendar', 'CalendarString'], source: 'ui/calendar/calendar.go' },
    ],
  };
  const page = buildComponentPage(pkg, pkg.components[0], inventory);
  assert.ok(page.includes('### `Calendar`'));
  assert.ok(page.includes('### `CalendarString`'));
  assert.ok(page.includes('value := ui.NewSignal(time.Time{})'));
  assert.ok(page.includes('calendar.Calendar(value)'));
  assert.ok(page.includes('value := ui.NewSignal("")'));
  assert.ok(page.includes('calendar.CalendarString(value)'));
  assert.equal((page.match(/```go\n/g) || []).length, 2);

  const catalog = buildCatalogBlock({ packages: [pkg] });
  assert.ok(catalog.includes('title="Calendar 日历"'));
  assert.ok(catalog.includes('href="/components/calendar/"'));
});

test('manifest example overrides replace the synthesized constructor snippet', () => {
  const inventory = mediaInventory();
  const comp = {
    ...mediaPkg.components[0],
    example: 'import "github.com/amuluze/kite/ui/media"\n\n_ = media.Carousel(media.CarouselOptions{})',
  };
  const page = buildComponentPage(mediaPkg, comp, inventory);
  assert.ok(page.includes('以下为可编译的使用示例'));
  assert.ok(page.includes('_ = media.Carousel(media.CarouselOptions{})'));
  assert.ok(!page.includes('以下为可直接编译的最小构造示例'));
  assert.ok(!page.includes('ui.Column().Children(func() {'));
  assert.ok(page.includes('### `CarouselOptions`'), 'API tables must still follow the override example');
});
