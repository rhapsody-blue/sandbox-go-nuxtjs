import tailwindcss from '@tailwindcss/vite'

// Client-only SPA. During development Nitro proxies /api to the Go API, so the
// browser talks to a single origin and the API needs no CORS.
export default defineNuxtConfig({
  compatibilityDate: '2026-12-01',
  ssr: false,
  devtools: { enabled: false },
  telemetry: false,
  // Generates .nuxt/eslint.config.mjs (Vue, TypeScript, auto-import globals) for eslint.config.mjs.
  modules: ['@nuxt/eslint'],
  css: ['~/assets/css/main.css'],
  components: [{ path: '~/components', pathPrefix: false }],
  app: {
    head: {
      title: 'Task Manager',
      htmlAttrs: { lang: 'en' },
      link: [{ rel: 'icon', type: 'image/svg+xml', href: '/icon.svg' }],
    },
  },
  vite: {
    plugins: [tailwindcss()],
  },
  nitro: {
    devProxy: {
      '/api': {
        target: process.env.API_PROXY_TARGET ?? 'http://localhost:8080/api',
        changeOrigin: true,
      },
    },
  },
})
