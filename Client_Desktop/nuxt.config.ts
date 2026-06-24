export default defineNuxtConfig({
  compatibilityDate: '2026-06-13',
  devtools: { enabled: true },
  modules: ['@nuxtjs/tailwindcss'],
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
      apiBase: 'https://wfapi.jlj1102.com.cn/api/v1',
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
})
