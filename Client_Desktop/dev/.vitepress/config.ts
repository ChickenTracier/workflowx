import { defineConfig } from 'vitepress'

const SITE = process.env.SITE_URL || 'https://workflow.jlj1102.com.cn'

const devSidebarZh = [
  {
    text: '开发者文档',
    items: [
      { text: '总览', link: '/' },
      { text: '这是什么', link: '/what-is-this' },
      { text: '前置要求', link: '/requirements' },
      { text: '安装', link: '/installation' },
      { text: '配置', link: '/configuration' },
      { text: '代码结构', link: '/codebase' },
      { text: '改进指南', link: '/contributing' },
    ],
  },
]

const devSidebarEn = [
  {
    text: 'Developer Docs',
    items: [
      { text: 'Overview', link: '/en/' },
      { text: 'What Is This', link: '/en/what-is-this' },
      { text: 'Requirements', link: '/en/requirements' },
      { text: 'Installation', link: '/en/installation' },
      { text: 'Configuration', link: '/en/configuration' },
      { text: 'Codebase', link: '/en/codebase' },
      { text: 'Contributing', link: '/en/contributing' },
    ],
  },
]

export default defineConfig({
  base: '/dev/',
  ignoreDeadLinks: true,

  locales: {
    root: {
      label: '简体中文',
      lang: 'zh-CN',
      themeConfig: {
        nav: [
          { text: '用户文档', link: `${SITE}/docs/` },
        ],
        sidebar: devSidebarZh,
      },
    },
    en: {
      label: 'English',
      lang: 'en',
      themeConfig: {
        nav: [
          { text: 'User Docs', link: `${SITE}/docs/en/` },
        ],
        sidebar: devSidebarEn,
      },
    },
  },
})
