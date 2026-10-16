// Tiny bounded TTL cache for API responses used by SSR.
// - Identical queries within `ttlMs` share one result (and one in-flight request).
// - Least-recently-used entries are evicted beyond `max`.
// - Failed loads are never cached.

type Entry = { expires: number; value: Promise<unknown> }

export function createTtlCache({ ttlMs = 30_000, max = 200 } = {}) {
  const store = new Map<string, Entry>()

  return {
    get<T>(key: string, load: () => Promise<T>): Promise<T> {
      const now = Date.now()
      const hit = store.get(key)
      if (hit && hit.expires > now) {
        // Re-insert to mark as most recently used (Map keeps insertion order).
        store.delete(key)
        store.set(key, hit)
        return hit.value as Promise<T>
      }

      const value = load()
      store.delete(key)
      store.set(key, { expires: now + ttlMs, value })
      value.catch(() => {
        if (store.get(key)?.value === value) store.delete(key)
      })

      while (store.size > max) {
        const oldest = store.keys().next().value
        if (oldest === undefined) break
        store.delete(oldest)
      }
      return value
    },
    clear() {
      store.clear()
    },
  }
}
