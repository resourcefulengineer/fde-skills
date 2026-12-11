// Builds into site/ so the existing Pages workflow (PAGES_DIR=site) deploys it unchanged.
import { defineConfig } from 'astro/config';

export default defineConfig({
  site: 'https://fde-skills.com',
  outDir: './site',
  build: { format: 'directory' },
});
