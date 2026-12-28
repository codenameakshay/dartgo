import { readFileSync } from 'node:fs';
import { defineConfig } from 'vite';
import { fill, projects } from './src/render';

const data = JSON.parse(readFileSync(new URL('./src/data/generated.json', import.meta.url), 'utf8'));

export default defineConfig({
  base: './',
  define: { __PROJECTS__: JSON.stringify(projects(data)) },
  plugins: [{ name: 'fill-page', transformIndexHtml: { order: 'pre', handler: (html) => fill(html, data) } }],
  build: { chunkSizeWarningLimit: 700 },
});
