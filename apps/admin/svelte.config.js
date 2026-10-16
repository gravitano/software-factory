import adapter from "@sveltejs/adapter-static"
import { vitePreprocess } from "@sveltejs/vite-plugin-svelte"

/** @type {import('@sveltejs/kit').Config} */
const config = {
  preprocess: vitePreprocess(),
  vitePlugin: {
    dynamicCompileOptions: ({ filename }) =>
      filename.includes("node_modules") ? undefined : { runes: true },
  },
  kit: {
    // Static SPA: no server process. Caddy serves build/ at /admin and falls
    // back to /admin/index.html for client-side routes.
    adapter: adapter({ fallback: "index.html", precompress: true }),
    paths: { base: "/admin" },
  },
}

export default config
