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

export async function refreshAccessToken(): Promise<boolean> {
  const refreshToken = useAuthStore.getState().refreshToken
  if (!refreshToken) return false
  if (!refreshInFlight) {
    refreshInFlight = (async () => {
      try {
        const session = await request<import('../types/api').AuthResult>('/auth/refresh', {
          method: 'POST', body: JSON.stringify({ refresh_token: refreshToken }),
        }, false)
        useAuthStore.getState().setSession(session)
        return true
      } catch {
        useAuthStore.getState().clearSession()
        return false
      } finally { refreshInFlight = null }
    })()
  }
  return refreshInFlight
}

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
    window.dispatchEvent(new CustomEvent('omnidesk:unauthorized'))
  }
  if (!response.ok || (payload && payload.code !== 'OK')) {
    if (response.status === 401 && authenticated) {
      useAuthStore.getState().clearSession()
      window.dispatchEvent(new CustomEvent('omnidesk:unauthorized'))
    }
    throw new ApiError(payload?.message || `Request failed (${response.status})`, response.status, payload?.code, payload?.traceId)
  }
  return (payload?.data ?? null) as T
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
