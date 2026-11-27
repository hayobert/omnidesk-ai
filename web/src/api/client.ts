import { useAuthStore } from '../store/auth'
import type { ApiEnvelope, AuthResult, InvitationPreview, InviteLinkResult, Workspace } from '../types/api'

const API_BASE = (import.meta.env.VITE_API_BASE_URL || '/api/v1').replace(/\/$/, '')

export class ApiError extends Error {
  status: number
  code: string
  traceId?: string
  constructor(message: string, status: number, code = 'API_ERROR', traceId?: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.traceId = traceId
  }
}

let refreshInFlight: Promise<boolean> | null = null

/** Clears the stored session and notifies the app once that re-login is required. */
function handleUnauthorized(): void {
  useAuthStore.getState().clearSession()
  window.dispatchEvent(new CustomEvent('omnidesk:unauthorized'))
}

/**
 * Exchanges the stored refresh token for a new access token; concurrent callers share one request.
 * Any failure (missing token, rejected refresh, network error) clears the session and dispatches
 * `omnidesk:unauthorized` via `handleUnauthorized`, so callers must not dispatch it again.
 *
 * @returns true when the session was refreshed, false when the user must log in again.
 */
export async function refreshAccessToken(): Promise<boolean> {
  const refreshToken = useAuthStore.getState().refreshToken
  if (!refreshToken) {
    handleUnauthorized()
    return false
  }
  if (!refreshInFlight) {
    refreshInFlight = (async () => {
      try {
        const session = await request<AuthResult>('/auth/refresh', {
          method: 'POST', body: JSON.stringify({ refresh_token: refreshToken }),
        }, false)
        useAuthStore.getState().setSession(session)
        return true
      } catch {
        handleUnauthorized()
        return false
      } finally { refreshInFlight = null }
    })()
  }
  return refreshInFlight
}

/**
 * Sends an API request and unwraps the JSON envelope's `data` field.
 *
 * @param path Path appended to `API_BASE`.
 * @param init Standard `fetch` options; headers (including Content-Type for JSON bodies) are merged.
 * @param authenticated Whether to attach the access token and, on a 401, refresh once and retry.
 *   Pass false for public endpoints such as login, register and invitation preview.
 * @param retried Internal flag marking the one allowed 401 retry; callers outside this module
 *   must leave it false. A 401 while `retried` is true goes straight to `handleUnauthorized`.
 * @param responseType Use 'blob' for binary downloads: the raw Blob is returned and the JSON
 *   envelope is not parsed. 'json' (default) parses the envelope and throws on non-OK codes.
 * @throws {ApiError} When the response is not OK or the envelope code is not `OK`.
 *   A failed refresh clears the session and dispatches `omnidesk:unauthorized` (see
 *   `refreshAccessToken`), so this function never dispatches it a second time on that path.
 */
export async function request<T>(path: string, init: RequestInit = {}, authenticated = true, retried = false, responseType: 'json' | 'blob' = 'json'): Promise<T> {
  const token = useAuthStore.getState().accessToken
  const headers = new Headers(init.headers)
  if (!(init.body instanceof FormData) && init.body !== undefined && !headers.has('Content-Type')) headers.set('Content-Type', 'application/json')
  if (authenticated && token) headers.set('Authorization', `Bearer ${token}`)
  const response = await fetch(`${API_BASE}${path}`, { ...init, headers })
  if (response.ok && responseType === 'blob') return await response.blob() as T
  const raw = await response.text()
  let payload: ApiEnvelope<T> | undefined
  try { payload = raw ? JSON.parse(raw) as ApiEnvelope<T> : undefined } catch { /* non-JSON protocol response */ }
  if (response.status === 401 && authenticated && !retried) {
    const refreshed = await refreshAccessToken()
    if (refreshed) return request<T>(path, init, authenticated, true, responseType)
    // refreshAccessToken already cleared the session and dispatched the single event.
    throw new ApiError(payload?.message || `Request failed (${response.status})`, response.status, payload?.code, payload?.traceId)
  }
  if (!response.ok || (payload && payload.code !== 'OK')) {
    if (response.status === 401 && authenticated) handleUnauthorized()
    throw new ApiError(payload?.message || `Request failed (${response.status})`, response.status, payload?.code, payload?.traceId)
  }
  return (payload?.data ?? null) as T
}

/**
 * Minimal fetch for endpoints outside the JSON API (for example `/readyz`).
 * Returns the raw Response: no auth header is attached and no envelope is parsed,
 * so a non-OK response is reported by `response.ok` rather than thrown as ApiError.
 */
export function getRaw(path: string): Promise<Response> {
  const base = import.meta.env.VITE_API_BASE_URL || '/api/v1'
  const origin = /^https?:\/\//i.test(base) ? new URL(base).origin : window.location.origin
  return fetch(`${origin}${path}`)
}

export async function uploadFile<T>(path: string, file: File): Promise<T> {
  const form = new FormData()
  form.append('file', file)
  return request<T>(path, { method: 'POST', body: form })
}

export async function fetchBlob(path: string): Promise<Blob> {
  return request<Blob>(path, {}, true, false, 'blob')
}

export async function downloadFile(path: string, filename: string): Promise<void> {
  const blob = await fetchBlob(path)
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = filename
  document.body.appendChild(anchor)
  anchor.click()
  anchor.remove()
  URL.revokeObjectURL(url)
}

export const api = {
  getRaw,
  get: <T,>(path: string) => request<T>(path),
  post: <T,>(path: string, body?: unknown) => request<T>(path, { method: 'POST', body: body === undefined ? undefined : JSON.stringify(body) }),
  put: <T,>(path: string, body?: unknown) => request<T>(path, { method: 'PUT', body: body === undefined ? undefined : JSON.stringify(body) }),
  patch: <T,>(path: string, body?: unknown) => request<T>(path, { method: 'PATCH', body: body === undefined ? undefined : JSON.stringify(body) }),
  delete: <T,>(path: string) => request<T>(path, { method: 'DELETE' }),

  // Multi-workspace invitations and workspace switching.
  getWorkspaces: () => request<Workspace[]>('/auth/workspaces'),
  switchTenant: (tenantID: string) => request<AuthResult>('/auth/switch-tenant', {
    method: 'POST', body: JSON.stringify({ tenant_id: tenantID }),
  }),
  createInviteLink: (roleIDs: string[]) => request<InviteLinkResult>('/members/invite-links', {
    method: 'POST', body: JSON.stringify({ role_ids: roleIDs }),
  }),
  previewInvitation: (token: string) => request<InvitationPreview>(
    `/invitations/preview?token=${encodeURIComponent(token)}`, {}, false,
  ),
  redeemInvitation: (body: { token: string; email: string; display_name: string; password: string }) => request<AuthResult>(
    '/invitations/redeem', { method: 'POST', body: JSON.stringify(body) }, false,
  ),
  bindInvitation: (token: string) => request<AuthResult>('/invitations/bind', {
    method: 'POST', body: JSON.stringify({ token }),
  }),
  getMe: () => request<Pick<AuthResult, 'user' | 'tenant'>>('/auth/me'),
  updateProfile: (body: { display_name?: string; avatar?: string }) =>
    request<{ updated: boolean }>('/auth/profile', { method: 'PATCH', body: JSON.stringify(body) }),
  changePassword: (body: { current_password: string; new_password: string }) =>
    request<{ changed: boolean }>('/auth/password', { method: 'POST', body: JSON.stringify(body) }),
  renameWorkspace: (name: string) =>
    request<{ id: string; name: string; slug: string }>('/settings/workspace', { method: 'PATCH', body: JSON.stringify({ name }) }),

  login: <T,>(body: unknown) => request<T>('/auth/login', { method: 'POST', body: JSON.stringify(body) }, false),
  register: <T,>(body: unknown) => request<T>('/auth/register', { method: 'POST', body: JSON.stringify(body) }, false),
  logout: <T,>(refreshToken: string) => request<T>('/auth/logout', { method: 'POST', body: JSON.stringify({ refresh_token: refreshToken }) }, false),
}

export function unwrapItems<T>(value: unknown): T[] {
  if (Array.isArray(value)) return value as T[]
  if (value && typeof value === 'object') {
    const obj = value as { items?: unknown; data?: unknown }
    if (Array.isArray(obj.items)) return obj.items as T[]
    if (Array.isArray(obj.data)) return obj.data as T[]
  }
  return []
}
