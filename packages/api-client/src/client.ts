import type { ErrorResponse, Session, SignInRequest, SignUpRequest } from "./types"

export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = "ApiError"
    this.status = status
  }
}

export function isApiError(error: unknown): error is ApiError {
  return error instanceof ApiError
}

export type ApiClientOptions = {
  /** Origin prefix, e.g. "http://api:3002". Empty string = same origin. */
  baseUrl?: string
  /** Pass SvelteKit's `fetch` in load functions. */
  fetch?: typeof globalThis.fetch
  /** Extra headers for every request (e.g. forwarded cookies on the server). */
  headers?: Record<string, string>
}

type Query = Record<string, string | number | boolean | undefined>

function toQueryString(query?: Query): string {
  if (!query) return ""
  const params = new URLSearchParams()
  for (const [key, value] of Object.entries(query)) {
    if (value === undefined || value === "") continue
    params.set(key, String(value))
  }
  const qs = params.toString()
  return qs ? `?${qs}` : ""
}

async function readError(response: Response): Promise<ApiError> {
  let message = response.statusText || `Request failed with status ${response.status}`
  try {
    const body = (await response.json()) as Partial<ErrorResponse>
    if (typeof body.error === "string") message = body.error
  } catch {
    // Non-JSON error body (e.g. proxy error page) — keep status text.
  }
  return new ApiError(response.status, message)
}

export function createApiClient(options: ApiClientOptions = {}) {
  const baseUrl = (options.baseUrl ?? "").replace(/\/$/, "")
  const fetchFn = options.fetch ?? globalThis.fetch

  async function request<T>(
    method: string,
    path: string,
    init: { query?: Query; body?: unknown } = {},
  ): Promise<T> {
    const headers: Record<string, string> = { accept: "application/json", ...options.headers }
    if (init.body !== undefined) headers["content-type"] = "application/json"

    let response: Response
    try {
      response = await fetchFn(`${baseUrl}${path}${toQueryString(init.query)}`, {
        method,
        headers,
        credentials: "same-origin",
        body: init.body === undefined ? undefined : JSON.stringify(init.body),
      })
    } catch (cause) {
      // Network failure (API down, DNS, connection refused)
      throw new ApiError(503, cause instanceof Error ? cause.message : "Network error")
    }

    if (!response.ok) throw await readError(response)
    if (response.status === 204) return undefined as T
    return (await response.json()) as T
  }

  return {
    auth: {
      signIn: (body: SignInRequest) => request<Session>("POST", "/api/auth/sign-in", { body }),
      signUp: (body: SignUpRequest) => request<Session>("POST", "/api/auth/sign-up", { body }),
      signOut: () => request<void>("POST", "/api/auth/sign-out"),
      session: () => request<Session>("GET", "/api/auth/session"),
    },
  }
}

export type ApiClient = ReturnType<typeof createApiClient>
