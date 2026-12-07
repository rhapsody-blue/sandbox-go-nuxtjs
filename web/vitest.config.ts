import { defineVitestConfig } from '@nuxt/test-utils/config'

// Tests run in the Nuxt environment (happy-dom), so auto-imports, components,
// and mockNuxtImport work as in the app.
export default defineVitestConfig({
  test: {
    environment: 'nuxt',
    environmentOptions: { nuxt: { domEnvironment: 'happy-dom' } },
    include: ['test/**/*.test.ts'],
  },
})
