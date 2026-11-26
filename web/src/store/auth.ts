import { create } from 'zustand'
import { createJSONStorage, persist } from 'zustand/middleware'
import type { AuthResult, AuthUser, Tenant } from '../types/api'

type AuthState = {
  accessToken: string | null
  refreshToken: string | null
  user: AuthUser | null
  tenant: Tenant | null
  setSession: (session: AuthResult) => void
  setIdentity: (user: AuthUser, tenant: Tenant) => void
  clearSession: () => void
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      accessToken: null,
      refreshToken: null,
      user: null,
      tenant: null,
      setSession: (session) => set({
        accessToken: session.access_token,
        refreshToken: session.refresh_token,
        user: session.user,
        tenant: session.tenant,
      }),
      setIdentity: (user, tenant) => set({ user, tenant }),
      clearSession: () => set({ accessToken: null, refreshToken: null, user: null, tenant: null }),
    }),
    { name: 'omnidesk-auth', storage: createJSONStorage(() => sessionStorage) },
  ),
)
