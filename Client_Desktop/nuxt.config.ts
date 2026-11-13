import { cp } from 'node:fs/promises'

const apiBase = (process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:19080/api/v1').replace(/\/+$/, '')

export default defineNuxtConfig({
  compatibilityDate: '2026-06-13',
  typescript: { tsConfig: { compilerOptions: { allowImportingTsExtensions: true } } },
  devtools: { enabled: true },
  modules: ['@nuxt/ui'],
  css: ['~/assets/css/main.css'],
  future: {
    compatibilityVersion: 4,
  },
  app: {
    head: {
      link: [
        { rel: 'icon', type: 'image/x-icon', href: '/favicon.ico' },
      ],
    },
  },
  runtimeConfig: {
    public: {
      apiBase,
    },
  },
  vue: {
    compilerOptions: {
      isCustomElement: (tag: string) => tag === 'altcha-widget',
    },
  },
  vite: {
    server: {
      allowedHosts: ['workflowstest.jlj1102.com.cn'],
    },
  },
  hooks: {
    'build:before': async () => {
      await cp('docs/.vitepress/dist', 'public/docs', { recursive: true, force: true })
      await cp('dev/.vitepress/dist', 'public/dev', { recursive: true, force: true })
    },
  },
})
