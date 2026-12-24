import { useAuthStore } from "@/store/authStore"

export const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080/api"

export class ApiError extends Error {
  status: number
  body: unknown

  constructor(status: number, message: string, body: unknown) {
    super(message)
    this.status = status
    this.body = body
  }
}

interface RequestOptions {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE"
  body?: unknown
  headers?: Record<string, string>
  /** Skip attaching the Authorization header (login/register/refresh calls). */
  skipAuth?: boolean
}

/**
 * Minimal fetch wrapper used by all TanStack Query hooks.
 *
 * Access tokens stay in memory. Refresh tokens use the existing localStorage
 * contract until the backend supports httpOnly cookies.
 */
async function request<TResponse>(
  path: string,
  options: RequestOptions = {},
): Promise<TResponse> {
  const { method = "GET", body, headers = {}, skipAuth = false } = options

  const accessToken = useAuthStore.getState().accessToken

  const finalHeaders: Record<string, string> = {
    "Content-Type": "application/json",
    ...headers,
  }
  const formDataBody = typeof FormData !== "undefined" && body instanceof FormData ? body : undefined
  const isFormData = formDataBody !== undefined
  if (isFormData) delete finalHeaders["Content-Type"]

  if (!skipAuth && accessToken) {
    finalHeaders.Authorization = `Bearer ${accessToken}`
  }

  const requestUrl = `${API_BASE_URL}${path}`
  const requestInit: RequestInit = {
    method,
    headers: finalHeaders,
    body: formDataBody ?? (body !== undefined ? JSON.stringify(body) : undefined),
  }
  let response = await fetch(requestUrl, requestInit)

  if (response.status === 401 && !skipAuth) {
    const refreshedToken = await refreshAccessToken()
    if (refreshedToken) {
      finalHeaders.Authorization = `Bearer ${refreshedToken}`
      response = await fetch(requestUrl, requestInit)
    }
    if (!refreshedToken || response.status === 401) {
      handleUnauthorized()
    }
  }

  if (!response.ok) {
    let parsedBody: unknown = null
    try {
      parsedBody = await response.json()
    } catch {
      // no JSON body — that's fine
    }
    throw new ApiError(
      response.status,
      `Request failed: ${method} ${path} (${response.status})`,
      parsedBody,
    )
  }

  if (response.status === 204) {
    return undefined as TResponse
  }

  return (await response.json()) as TResponse
}

function handleUnauthorized(): void {
  localStorage.removeItem("refreshToken")
  useAuthStore.getState().logout()
}

let refreshInFlight: Promise<string | null> | null = null

async function refreshAccessToken(): Promise<string | null> {
  if (refreshInFlight) return refreshInFlight
  refreshInFlight = (async () => {
    const refreshToken = localStorage.getItem("refreshToken")
    const user = useAuthStore.getState().user
    if (!refreshToken || !user) return null

    try {
      const response = await fetch(`${API_BASE_URL}/auth/refresh`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refresh_token: refreshToken }),
      })
      if (!response.ok) return null
      const data = await response.json() as { access_token?: string; refresh_token?: string }
      if (!data.access_token || !data.refresh_token) return null
      localStorage.setItem("refreshToken", data.refresh_token)
      useAuthStore.getState().setSession(user, data.access_token)
      return data.access_token
    } catch {
      return null
    }
  })()

  try {
    return await refreshInFlight
  } finally {
    refreshInFlight = null
  }
}

export const apiClient = {
  get: <T>(path: string, options?: Omit<RequestOptions, "method" | "body">) =>
    request<T>(path, { ...options, method: "GET" }),

  post: <T>(path: string, body?: unknown, options?: Omit<RequestOptions, "method" | "body">) =>
    request<T>(path, { ...options, method: "POST", body }),

  put: <T>(path: string, body?: unknown, options?: Omit<RequestOptions, "method" | "body">) =>
    request<T>(path, { ...options, method: "PUT", body }),

  patch: <T>(path: string, body?: unknown, options?: Omit<RequestOptions, "method" | "body">) =>
    request<T>(path, { ...options, method: "PATCH", body }),

  delete: <T>(path: string, options?: Omit<RequestOptions, "method" | "body">) =>
    request<T>(path, { ...options, method: "DELETE" }),

  upload: <T>(path: string, formData: FormData) =>
    request<T>(path, { method: "POST", body: formData }),

  download: async (path: string): Promise<Blob> => {
    let token = useAuthStore.getState().accessToken
    const makeRequest = (accessToken: string | null) => fetch(`${API_BASE_URL}${path}`, {
      headers: accessToken ? { Authorization: `Bearer ${accessToken}` } : {},
    })
    let response = await makeRequest(token)
    if (response.status === 401) {
      token = await refreshAccessToken()
      if (token) response = await makeRequest(token)
      if (!token || response.status === 401) handleUnauthorized()
    }
    if (!response.ok) {
      throw new ApiError(response.status, `Request failed: GET ${path} (${response.status})`, null)
    }
    return response.blob()
  },
}
