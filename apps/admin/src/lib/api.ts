import { base } from "$app/paths"
import { error, redirect } from "@sveltejs/kit"
import { createApiClient, isApiError } from "@workspace/api-client"

/** Same-origin API client. Pass SvelteKit's `fetch` inside load functions. */
export function api(fetchFn: typeof fetch = fetch) {
  return createApiClient({ fetch: fetchFn })
}

export const loginPath = `${base}/login`

/** Only allow redirects back into the admin app (prevents open redirects). */
export function safeRedirectTarget(target: string | null): string {
  if (target && target.startsWith(`${base}/`) && !target.startsWith("//")) return target
  return `${base}/`
}

/** Map API errors in load functions: 401 → login, others → SvelteKit error page. */
export function handleLoadError(err: unknown, currentPath: string): never {
  if (isApiError(err)) {
    if (err.status === 401)
      redirect(307, `${loginPath}?redirectTo=${encodeURIComponent(currentPath)}`)
    error(err.status, err.message)
  }
  throw err
}
