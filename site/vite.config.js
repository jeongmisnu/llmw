import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import { resolve } from 'node:path';

// Every page is its own HTML file, so each menu item is a real page
// (features.html, start.html, server.html) that GitHub Pages serves as is.
const pages = ['index', 'features', 'start', 'translate', 'server', 'updates', 'qa', 'experiments'];

export default defineConfig({
  base: './',
  plugins: [react()],
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    rollupOptions: {
      input: Object.fromEntries(pages.map((p) => [p, resolve(import.meta.dirname, `${p}.html`)])),
    },
  },
});
