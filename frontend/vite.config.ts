import { svelte } from '@sveltejs/vite-plugin-svelte'
import type { Plugin } from 'vite'
import { defineConfig } from 'vitest/config'

/**
 * Puts all of the app's CSS into a cascade layer. CSS outside a layer always wins
 * over it, so people's own CSS needs neither !important nor long selectors.
 */
const layer: Plugin = {
  name: 'app-css-layer',
  apply: 'build',
  enforce: 'post',
  generateBundle(_, bundle) {
    for (const file of Object.values(bundle)) {
      if (file.type === 'asset' && file.fileName.endsWith('.css')) file.source = `@layer app{${file.source}}`
    }
  },
}

export default defineConfig({
  plugins: [svelte(), layer],
  // Relative links keep working under Home Assistant's changing Ingress path.
  base: './',
  build: { outDir: '../backend/ui/dist', emptyOutDir: true },
  // Otherwise a test that reads app.css gets an empty file.
  test: { css: true },
})
