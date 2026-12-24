import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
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
          items: ['docs/layout', 'docs/styling', 'docs/custom-components', 'docs/input', 'docs/testing', 'docs/packaging'],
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
                'components/stack',
                'components/center',
                'components/divider',
                'components/spacer',
                'components/scroll',
              ],
            },
            {
              label: '文本',
              items: ['components/text', 'components/wrap', 'components/rich-text'],
            },
            {
              label: '操作',
              items: ['components/button', 'components/tabs'],
            },
            {
              label: '表单',
              items: [
                'components/text-input',
                'components/textarea',
                'components/checkbox',
                'components/switch',
                'components/select',
                'components/slider',
                'components/progress',
                'components/color-picker',
              ],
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
