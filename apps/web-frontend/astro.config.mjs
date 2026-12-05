import { defineConfig } from 'astro/config';
import cloudflare from '@astrojs/cloudflare';
import tailwind from '@astrojs/tailwind';

export default defineConfig({
  // Use Server-Side Rendering (SSR) mode to build pages dynamically at the edge
  output: 'server',
  adapter: cloudflare({
    // Enable Cloudflare runtime bindings (KV, D1, R2)
    runtime: { mode: 'local' }
  }),
  integrations: [tailwind()]
});