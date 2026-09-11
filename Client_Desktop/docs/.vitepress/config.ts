import { defineConfig } from 'vitepress'

const SITE = process.env.SITE_URL || 'https://workflow.jlj1102.com.cn'

export default defineConfig({
  base: '/docs/',
  ignoreDeadLinks: true,

  locales: {
    root: {
      label: '简体中文',
      lang: 'zh-CN',
      themeConfig: {
        nav: [
          { text: '简介', link: '/introduction' },
          { text: 'FAQ', link: '/faq' },
          { text: '开发者', link: `${SITE}/dev` },
        ],
        sidebar: [
          { text: '首页', link: '/' },
          { text: '简介', link: '/introduction' },
          { text: '常见问题', link: '/faq' },
        ],
      },
    },
    en: {
      label: 'English',
      lang: 'en',
      themeConfig: {
        nav: [
          { text: 'Introduction', link: '/en/introduction' },
          { text: 'FAQ', link: '/en/faq' },
          { text: 'Developers', link: `${SITE}/dev` },
        ],
        sidebar: [
          { text: 'Home', link: '/en/' },
          { text: 'Introduction', link: '/en/introduction' },
          { text: 'FAQ', link: '/en/faq' },
        ],
      },
    },
  },
})
