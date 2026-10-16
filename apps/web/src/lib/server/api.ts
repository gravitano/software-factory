import { env } from "$env/dynamic/private"
import { createApiClient } from "@workspace/api-client"

import { createTtlCache } from "./cache"

// SSR talks to the API over the internal network, never the public URL.
// Uses the global fetch (not the per-request SvelteKit fetch) because cached
// results are shared across requests.
export const api = createApiClient({ baseUrl: env.API_INTERNAL_URL || "http://localhost:3002" })

// Shared TTL cache for public reads. Wrap API calls per feature, e.g.
//   export const widgets = {
//     get: (id: string) => cache.get(`widgets:get:${id}`, () => api.widgets.get(id)),
//   }
export const cache = createTtlCache({ ttlMs: 30_000, max: 200 })

/** Cache-Control for public pages: CDN may cache 60 s, then serve stale while refreshing. */
export const PUBLIC_CACHE_CONTROL = "public, max-age=0, s-maxage=60, stale-while-revalidate=300"
