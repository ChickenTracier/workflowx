export default defineNuxtConfig({
  compatibilityDate: '2026-06-13',
  devtools: { enabled: true },
  modules: ['@nuxtjs/tailwindcss'],
  future: {
    compatibilityVersion: 4,
  },
  runtimeConfig: {
    public: {
      apiBase: 'https://wfapi.jlj1102.com.cn/api/v1',
    },
  },
  vite: {
    server: {
      allowedHosts: ['workflowstest.jlj1102.com.cn'],
    },
  },
})
