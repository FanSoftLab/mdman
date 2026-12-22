import { defineConfig, type Plugin } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import path from 'path';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));

// Second line of defence behind the HTML sanitizer: even if markup from a
// document slips through, it cannot run scripts or send data anywhere.
// Added to builds only; the Vite dev server needs inline scripts.
const CSP = [
  "default-src 'self'",
  "script-src 'self'",
  "style-src 'self' 'unsafe-inline'", // CodeMirror, KaTeX and Mermaid
  "img-src 'self' data: blob: https: http:", // documents may embed remote images
  "font-src 'self' data:",
  "connect-src 'self' ws://localhost:*", // the socket is used by `wails dev`
  "worker-src 'self' blob:",
  "object-src 'none'",
  "frame-src 'none'",
  "base-uri 'none'",
  "form-action 'none'",
].join('; ');

function contentSecurityPolicy(): Plugin {
  return {
    name: 'content-security-policy',
    apply: 'build',
    transformIndexHtml: () => [
      { tag: 'meta', attrs: { 'http-equiv': 'Content-Security-Policy', content: CSP }, injectTo: 'head-prepend' },
    ],
  };
}

export default defineConfig({
  root: __dirname,
  base: './',
  publicDir: 'static',
  plugins: [svelte(), contentSecurityPolicy()],
  resolve: {
    alias: {
      $lib: path.resolve(__dirname, 'src/lib'),
      // The browser builds of these need `document`, which a web worker lacks;
      // without this the markdown worker crashes on start.
      'decode-named-character-reference': path.resolve(__dirname, 'node_modules/decode-named-character-reference/index.js'),
      'hast-util-from-html-isomorphic': path.resolve(__dirname, 'node_modules/hast-util-from-html-isomorphic/index.js'),
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    sourcemap: false,
    minify: 'esbuild',
  },
  server: {
    port: 5173,
    strictPort: true,
  },
});
