/**
 * Hooks Index
 * Central export for all custom hooks
 */

export {
  useAuthStore,
  useIsAuthenticated,
  useCurrentUser,
} from './use-auth'

export { useSearch } from './use-search'
export type { SearchResult, SearchTab, SearchFilters } from './use-search'

export { useToast, useToastMessage } from './use-toast'
export type { ToastType } from './use-toast'