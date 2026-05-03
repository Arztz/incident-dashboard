"use client"

import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { useState, useEffect } from "react"
import { useUIStore } from "@/lib/store"

function makeQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 60 * 1000,
        refetchOnWindowFocus: false,
      },
    },
  })
}

let browserQueryClient: QueryClient | undefined = undefined

function getQueryClient() {
  if (typeof window === "undefined") {
    return makeQueryClient()
  } else {
    if (!browserQueryClient) browserQueryClient = makeQueryClient()
    return browserQueryClient
  }
}

export function Providers({ children }: { children: React.ReactNode }) {
  const queryClient = getQueryClient()
  const setTheme = useUIStore((state) => state.setTheme)
  
  // Initialize theme on mount (client-side only)
  useEffect(() => {
    // Get theme from localStorage or default to system preference
    let theme: "light" | "dark" | "system" = "light"
    
    try {
      const storedTheme = localStorage.getItem("theme") as "light" | "dark" | "system" | null
      if (storedTheme) {
        theme = storedTheme
      } else {
        // Check system preference
        if (window.matchMedia("(prefers-color-scheme: dark)").matches) {
          theme = "dark"
        }
      }
    } catch (e) {
      // localStorage not available, use default
    }
    
    setTheme(theme)
  }, [setTheme])

  return (
    <QueryClientProvider client={queryClient}>
      {children}
    </QueryClientProvider>
  )
}

// Hook to use theme in components
export function useTheme() {
  const { theme, resolvedTheme, setTheme } = useUIStore()
  return { theme, resolvedTheme, setTheme }
}