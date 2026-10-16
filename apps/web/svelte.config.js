import adapter from "@sveltejs/adapter-node"
import { vitePreprocess } from "@sveltejs/vite-plugin-svelte"

/** @type {import('@sveltejs/kit').Config} */
const config = {
  preprocess: vitePreprocess(),
  vitePlugin: {
    // Runes mode for our own code; dependencies decide for themselves.
    dynamicCompileOptions: ({ filename }) =>
      filename.includes("node_modules") ? undefined : { runes: true },
  },
  kit: {
    // Precompressed (.br/.gz) static assets: served as-is, no per-request compression.
    adapter: adapter({ precompress: true }),
  },
}

export default config
