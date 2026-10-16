import { isApiError, type Session } from "@workspace/api-client"
import { error, redirect } from "@sveltejs/kit"

import { api, loginPath, safeRedirectTarget } from "$lib/api"

import type { LayoutLoad } from "./$types"

// SPA mode (see https://svelte.dev/docs/kit/single-page-apps):
// render on the client only; adapter-static serves the fallback page.
export const ssr = false
export const prerender = false

export const load: LayoutLoad = async ({ fetch, url, untrack }) => {
  // Untracked: re-check the session on invalidateAll(), not on every navigation.
  const { pathname, search } = untrack(() => ({ pathname: url.pathname, search: url.search }))
  const onLogin = pathname === loginPath

  let session: Session | null = null
  try {
    session = await api(fetch).auth.session()
  } catch (err) {
    if (!isApiError(err) || err.status !== 401) {
      error(isApiError(err) ? err.status : 503, "Admin API is unavailable. Please try again.")
    }
  }

  if (!session && !onLogin) {
    redirect(307, `${loginPath}?redirectTo=${encodeURIComponent(pathname + search)}`)
  }
  if (session && onLogin) {
    redirect(307, safeRedirectTarget(untrack(() => url.searchParams.get("redirectTo"))))
  }

  return { session }
}
