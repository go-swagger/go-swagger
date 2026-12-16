import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { playgroundConfig } from '@go-openapi/playground/vite';

// The presets live in ../presets, outside the app root. The entry is about 530 kB, CodeMirror with
// three languages and the merge view, and loads once per visit: the chunk-size warning is raised past it.
export default defineConfig(playgroundConfig({
  port: 5175,
  fsAllow: ['..'],
  chunkSizeWarningLimit: 600,
  plugins: [svelte()],
}));
