import { defineVitestConfig } from '@nuxt/test-utils/config'

export default defineVitestConfig({
  test: {
    environment: 'nuxt',
    // @nuxt/test-utils' virtual app entry intermittently fails to resolve its
    // internal imports under parallel workers; run files sequentially.
    fileParallelism: false,
  },
})
