import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

import { iconWeights } from './vite.icons.ts';
import { themes } from './vite.themes.ts';

const backend = 'http://127.0.0.1:7575';

const serverPaths = ['/api', '/static', '/login', '/logout', '/ping', '/manifest.webmanifest', '/sw.js'];

export default defineConfig(({ command }) => ({
  plugins: [react(), themes('themes.css'), iconWeights()],

  base: command === 'build' ? './' : '/',

  build: {
    outDir: '../internal/server/assets/app',
    assetsDir: 'assets',
    emptyOutDir: true,
    target: 'es2022',
    sourcemap: false,
    manifest: 'manifest.json',
    assetsInlineLimit: 0,
    rolldownOptions: {
      output: {
        entryFileNames: 'assets/[name].js',
        chunkFileNames: 'assets/[name].js',
        assetFileNames: 'assets/[name][extname]',
      },
    },
  },

  server: {
    port: 5173,
    strictPort: true,
    proxy: Object.fromEntries(serverPaths.map((path) => [path, { target: backend, changeOrigin: false }])),
    fs: { allow: ['..'] },
  },

  test: {
    include: ['src/**/*.test.ts', 'vite.*.test.ts'],
  },
}));
