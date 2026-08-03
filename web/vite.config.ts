import { cp } from 'node:fs/promises'
import path from 'node:path'

import { defineConfig, type Plugin } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

const backend = process.env.LIGHTMAP_BACKEND ?? 'http://localhost:8080'

const EXCALIDRAW_FONTS = 'node_modules/@excalidraw/excalidraw/dist/prod/fonts'

/**
 * Excalidraw fetches its handwriting fonts at export time from
 * window.EXCALIDRAW_ASSET_PATH, which defaults to a CDN. The server runs on a
 * private network, so they ship inside the binary next to the bundle instead.
 */
function copyExcalidrawFonts(outDir: string): Plugin {
  return {
    name: 'lightmap:excalidraw-fonts',
    apply: 'build',
    async closeBundle() {
      await cp(
        path.resolve(__dirname, EXCALIDRAW_FONTS),
        path.resolve(__dirname, outDir, 'fonts'),
        { recursive: true },
      )
    },
  }
}

// The build writes straight into the Go embed directory: `go build` reads
// whatever is there, so the frontend build has to run first.
const outDir = '../internal/ui/dist'

export default defineConfig({
  plugins: [react(), tailwindcss(), copyExcalidrawFonts(outDir)],
  resolve: {
    alias: { '@': path.resolve(__dirname, './src') },
  },
  build: {
    outDir,
    emptyOutDir: true,
  },
  server: {
    port: 5173,
    proxy: {
      '/api': { target: backend, changeOrigin: true },
      '/mcp': { target: backend, changeOrigin: true },
    },
  },
})
