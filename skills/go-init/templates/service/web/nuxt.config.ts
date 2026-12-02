export default defineNuxtConfig({
  compatibilityDate: '2026-12-02',
  devtools: { enabled: false },
  ssr: false, // client-only SPA, emitted by `nuxt generate`
  modules: ['@nuxt/ui', '@nuxt/eslint'],
  css: ['~/assets/css/main.css'],
  app: {
    // Go's `//go:embed all:static` still embeds underscore-prefixed dirs, but
    // Nuxt's default '/_nuxt/' produces ugly URLs and some static hosts skip
    // it. '/assets/' keeps chunk URLs clean and stable.
    buildAssetsDir: '/assets/',
  },
  ui: {
    // @nuxt/fonts (auto-enabled by @nuxt/ui) would emit a root-level `_fonts/`
    // directory; the scaffold relies on system fonts, so disable it.
    fonts: false,
  },
  colorMode: {
    preference: 'dark',
    fallback: 'dark',
  },
  nitro: {
    devProxy: {
      // Dev only: proxy the API to the Go server (default APP_ADDR :8080).
      '/api': { target: 'http://localhost:8080', changeOrigin: true },
    },
  },
})
