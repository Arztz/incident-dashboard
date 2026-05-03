import { create } from 'zustand';
import type { User, AuthState, AuthTokens } from '@/types';

// =============================================
// Auth Store
// =============================================

interface AuthStore extends AuthState {
  tokens: AuthTokens | null;
  setUser: (user: User | null) => void;
  setTokens: (tokens: AuthTokens | null) => void;
  logout: () => void;
  isTokenExpired: () => boolean;
}

export const useAuthStore = create<AuthStore>()(
  (set, get) => ({
    user: null,
    tokens: null,
    isAuthenticated: false,
    isLoading: false,
    
    setUser: (user) =>
      set({
        user,
        isAuthenticated: !!user,
      }),
    
    setTokens: (tokens) => set({ tokens }),
    
    logout: () =>
      set({
        user: null,
        tokens: null,
        isAuthenticated: false,
      }),
    
    isTokenExpired: () => {
      const { tokens } = get();
      if (!tokens) return true;
      return Date.now() >= tokens.expiresAt;
    },
  })
);

// =============================================
// Toast Interface
// =============================================

export interface Toast {
  id: string;
  type: 'success' | 'error' | 'warning' | 'info';
  title?: string;
  message: string;
  duration?: number;
}

// =============================================
// UI Store (includes Theme - no persist for SSR compatibility)
// =============================================

type Theme = 'light' | 'dark' | 'system';

interface UIStore {
  // Sidebar
  sidebarCollapsed: boolean;
  toggleSidebar: () => void;
  setSidebarCollapsed: (collapsed: boolean) => void;
  
  // Toasts
  toasts: Toast[];
  addToast: (toast: Omit<Toast, 'id'>) => void;
  removeToast: (id: string) => void;
  
  // Theme
  theme: Theme;
  resolvedTheme: 'light' | 'dark';
  setTheme: (theme: Theme) => void;
}

export const useUIStore = create<UIStore>()((set, get) => ({
  sidebarCollapsed: false,
  toasts: [],
  theme: 'light' as Theme,
  resolvedTheme: 'light' as 'light' | 'dark',
  
  toggleSidebar: () =>
    set((state) => ({ sidebarCollapsed: !state.sidebarCollapsed })),
  
  setSidebarCollapsed: (collapsed) =>
    set({ sidebarCollapsed: collapsed }),
  
  addToast: (toast) =>
    set((state) => ({
      toasts: [
        ...state.toasts,
        { ...toast, id: Math.random().toString(36).slice(2) },
      ],
    })),
  
  removeToast: (id) =>
    set((state) => ({
      toasts: state.toasts.filter((t) => t.id !== id),
    })),
  
  setTheme: (theme) => {
    // Update CSS class on document element
    if (typeof window !== 'undefined') {
      const root = window.document.documentElement
      root.classList.remove('light', 'dark')
      
      let resolved: 'light' | 'dark' = 'light'
      if (theme === 'dark') {
        resolved = 'dark'
      } else if (theme === 'system') {
        resolved = window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
      }
      
      root.classList.add(resolved)
      
      // Persist to localStorage (client-side only)
      try {
        localStorage.setItem('theme', theme)
      } catch (e) {
        // Ignore localStorage errors
      }
      
      set({ theme, resolvedTheme: resolved })
    } else {
      set({ theme })
    }
  },
}))