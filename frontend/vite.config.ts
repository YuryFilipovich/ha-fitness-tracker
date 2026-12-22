import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [svelte()],
  // Relative links keep working under Home Assistant's changing Ingress path.
  base: './',
  build: { outDir: '../backend/ui/dist', emptyOutDir: true },
})
