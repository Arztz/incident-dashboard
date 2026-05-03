/**
 * Authentication Store
 * Zustand store for managing authentication state with persistence
 */

import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import { authApi, setAuthToken, clearAuthToken, type User } from '@/lib/api'

interface AuthState {
  // State
  user: User | null
  token: string | null
  isLoading: boolean
  isInitialized: boolean
  error: string | null

  // Actions
  login: (email: string, password: string) => Promise<void>
  logout: () => Promise<void>
  fetchUser: () => Promise<void>
  clearError: () => void
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      // Initial state
      user: null,
      token: null,
      isLoading: false,
      isInitialized: false,
      error: null,

      /**
       * Login with email and password
       */
      login: async (email: string, password: string) => {
        set({ isLoading: true, error: null })

        try {
          const response = await authApi.login({ email, password })
          const { user, token } = response

          // Store token in localStorage
          setAuthToken(token)

          set({
            user,
            token,
            isLoading: false,
            error: null,
          })
        } catch (error) {
          const message = error instanceof Error ? error.message : 'Login failed'
          set({
            user: null,
            token: null,
            isLoading: false,
            error: message,
          })
          throw error
        }
      },

      /**
       * Logout and clear all auth state
       * Calls backend logout endpoint then clears local state
       */
      logout: async () => {
        try {
          await authApi.logout()
        } catch {
          // Continue with logout even if backend call fails
        } finally {
          // Clear token from localStorage
          clearAuthToken()

          set({
            user: null,
            token: null,
            error: null,
          })

          // Redirect to login page
          if (typeof window !== 'undefined') {
            window.location.href = '/login'
          }
        }
      },

      /**
       * Fetch current user from backend
       * Used on app load to restore session
       */
      fetchUser: async () => {
        const { token, isInitialized } = get()

        // Skip if already initialized
        if (isInitialized) {
          return
        }

        set({ isLoading: true, error: null })

        try {
          // Check for existing token
          const storedToken = localStorage.getItem('auth_access_token')
          if (!storedToken) {
            set({ isLoading: false, isInitialized: true })
            return
          }

          const user = await authApi.getCurrentUser()
          set({
            user,
            token: storedToken,
            isLoading: false,
            isInitialized: true,
          })
        } catch {
          // Token invalid or expired - clear auth state
          clearAuthToken()
          set({
            user: null,
            token: null,
            isLoading: false,
            isInitialized: true,
          })
        }
      },

      /**
       * Clear any auth errors
       */
      clearError: () => {
        set({ error: null })
      },
    }),
    {
      name: 'auth-storage',
      partialize: (state) => ({
        user: state.user,
        token: state.token,
      }),
    }
  )
)

/**
 * Convenience hook to check if user is authenticated
 */
export const useIsAuthenticated = () => {
  const user = useAuthStore((state) => state.user)
  const token = useAuthStore((state) => state.token)
  const isLoading = useAuthStore((state) => state.isLoading)
  const isInitialized = useAuthStore((state) => state.isInitialized)

  return {
    isAuthenticated: !!user && !!token,
    isLoading: isLoading || !isInitialized,
  }
}

/**
 * Convenience hook to get current user
 */
export const useCurrentUser = () => {
  return useAuthStore((state) => state.user)
}
