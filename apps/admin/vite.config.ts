import { sveltekit } from "@sveltejs/kit/vite"
import tailwindcss from "@tailwindcss/vite"
import { defineConfig } from "vite"

export default defineConfig({
  plugins: [tailwindcss(), sveltekit()],
  server: {
    port: 3001,
    strictPort: true,
    // Same-origin in dev too: browser → Vite → API. Open http://localhost:3001/admin
    proxy: { "/api": "http://localhost:3002" },
  },
})
