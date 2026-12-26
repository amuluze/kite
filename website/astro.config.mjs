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
