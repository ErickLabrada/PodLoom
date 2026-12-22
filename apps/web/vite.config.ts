import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    // readability.test.ts reads the stylesheet; Vitest empties CSS otherwise.
    css: { include: [/index\.css/] },
    restoreMocks: true,
    unstubGlobals: true,
  },
})
