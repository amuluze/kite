import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  // 正式部署域名确定后在构建环境设置 KITE_SITE_URL（例如 https://docs.example.com）。
  // base 保持根路径 '/'：容器 nginx 在根路径提供静态文件，站内文档卡片使用绝对 /docs/... 链接。
  site: process.env.KITE_SITE_URL || undefined,
  integrations: [
    starlight({
      title: 'Kite',
      description:
        '纯 Go、无 cgo 的 macOS 原生桌面框架。视图只运行一次，状态用信号绑定；类型化组件与 CoreGraphics/CoreText 原生绘制。',
      favicon: '/favicon.svg',
      logo: {
        src: './src/assets/logo.svg',
        alt: 'Kite',
      },
      locales: {
        root: {
          label: '简体中文',
          lang: 'zh-CN',
        },
      },
      social: [
        {
          icon: 'github',
          label: 'GitHub',
          href: 'https://github.com/amuluze/kite',
        },
      ],
      head: [
        {
          tag: 'link',
          attrs: { rel: 'apple-touch-icon', href: '/apple-touch-icon.png' },
        },
      ],
      sidebar: [
        {
          label: '开始',
          items: [
            { label: '文档总览', slug: 'docs' },
            'docs/getting-started',
            'docs/programming-model',
          ],
        },
        {
          label: '指南',
            items: ['docs/layout', 'docs/styling', 'docs/custom-components', 'docs/input', 'docs/testing', 'docs/performance', 'docs/real-app', 'docs/packaging', 'docs/updating', 'docs/stability'],
        },
        {
          label: '原理',
          items: ['docs/architecture'],
        },
        {
          label: '组件',
          items: [
            { label: '组件目录', slug: 'components' },
            {
              label: '布局',
              items: [
                'components/column',
                'components/row',
                'components/flow',
                'components/grid',
                'components/stack',
                'components/center',
                'components/divider',
                'components/spacer',
                'components/scroll',
                'components/splitter',
              ],
            },
            {
              label: '文本',
              items: ['components/text', 'components/wrap', 'components/rich-text'],
            },
            {
              label: '操作',
              items: [
                'components/button',
                'components/tabs',
                'components/tooltip',
                'components/dialog',
                'components/sheet',
                'components/drawer',
                'components/popover',
                'components/toast',
              ],
            },
            {
              label: '表单',
              items: [
                'components/text-input',
                'components/date-input',
                'components/textarea',
                'components/checkbox',
                'components/switch',
                'components/select',
                'components/combobox',
                'components/radio-group',
                'components/slider',
                'components/progress',
                'components/color-picker',
                'components/form-field',
              ],
            },
            {
              label: '数据',
              items: ['components/table', 'components/tree'],
            },
            {
              label: '绘制与图像',
              items: ['components/icon', 'components/image-view'],
            },
            {
              label: '动态',
              items: ['components/show', 'components/each', 'components/list'],
            },
          ],
        },
        // optional-components-start
        {
          label: '可选组件包',
          items: [
            'components/display',
            'components/feedback',
            'components/overlay',
            'components/inputs',
            'components/navigation',
            'components/media',
            'components/data',
            'components/package-calendar',
            'components/package-chart',
            'components/package-command',
            'components/package-markdown',
            'components/code',
            'components/terminal',
            {
              label: '展示与排版（display）',
              items: [
                'components/label',
                'components/card',
                'components/badge',
                'components/tag',
                'components/kbd',
                'components/item',
                'components/aspect-ratio',
                'components/labeled-divider',
                'components/marker',
                'components/typography',
                'components/expandable-text',
                'components/color-swatch',
                'components/button-group',
                'components/descriptions',
                'components/statistic',
                'components/metric-card',
                'components/icon-hover',
              ],
            },
            {
              label: '反馈（feedback）',
              items: [
                'components/alert',
                'components/empty',
                'components/result',
                'components/skeleton',
                'components/spinner',
                'components/progress-ring',
                'components/indicator',
              ],
            },
            {
              label: '浮层（overlay）',
              items: [
                'components/alert-dialog',
                'components/dropdown-menu',
                'components/popconfirm',
                'components/hover-card',
                'components/tour',
              ],
            },
            {
              label: '高级输入（inputs）',
              items: [
                'components/form',
                'components/input-group',
                'components/input-number',
                'components/input-otp',
                'components/input-tag',
                'components/autocomplete',
                'components/mentions',
                'components/multi-select',
                'components/select-groups',
                'components/single-select',
                'components/rate',
                'components/toggle',
                'components/toggle-group',
                'components/segmented-control',
                'components/split-button',
                'components/slider-marks',
                'components/transfer',
                'components/upload',
                'components/questionnaire',
              ],
            },
            {
              label: '导航（navigation）',
              items: [
                'components/accordion',
                'components/collapsible',
                'components/anchor',
                'components/breadcrumb',
                'components/pagination',
                'components/steps',
                'components/timeline',
                'components/dock',
                'components/sidebar',
                'components/navigation-menu',
                'components/menubar',
                'components/tree-navigation',
                'components/overflow-list',
                'components/editable-tabs',
              ],
            },
            {
              label: '媒体与内容（media）',
              items: [
                'components/avatar',
                'components/avatar-editor',
                'components/attachment',
                'components/carousel',
                'components/image-preview',
                'components/bubble',
                'components/message',
                'components/message-scroller',
                'components/comment',
              ],
            },
            {
              label: '数据交互（data）',
              items: [
                'components/column-resize',
                'components/reorder-list',
                'components/reorder-grid',
              ],
            },
            {
              label: '日历与时间（calendar）',
              items: [
                'components/calendar',
                'components/date-picker',
                'components/time-picker',
              ],
            },
            {
              label: '图表与图形（chart）',
              items: [
                'components/chart',
                'components/chart-area',
                'components/chart-bar',
                'components/chart-downsample',
                'components/graph',
              ],
            },
            {
              label: '命令面板（command）',
              items: [
                'components/command',
              ],
            },
            {
              label: 'Markdown（markdown）',
              items: [
                'components/markdown',
              ],
            },
            {
              label: '代码（code）',
              items: [
                'components/code-diff',
                'components/code-editor',
                'components/code-merge',
              ],
            },
            {
              label: '终端网格（terminal）',
              items: [
                'components/terminal-view',
              ],
            },
          ],
        },
        // optional-components-end
        {
          label: '参考',
          items: [
            { label: 'API 参考', slug: 'api' },
            { label: '案例：Kite Counter', slug: 'showcase' },
          ],
        },
      ],
    }),
  ],
});
