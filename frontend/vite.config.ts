import { resolve } from 'node:path';
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';

const rootDir = process.cwd();

export default defineConfig({
  root: rootDir,
  plugins: [react(), tailwindcss()],
  base: './',
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    rollupOptions: {
      input: {
        main: resolve(rootDir, 'index.html'),
        hud: resolve(rootDir, 'hud.html'),
        overlay: resolve(rootDir, 'overlay.html'),
      },
    },
  },
  server: {
    port: 5173,
    strictPort: true,
  },
});
